package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

type server struct {
	db     *pgxpool.Pool
	origin string
	secure bool
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("Could not load database configuration")
	}
	defer db.Close()

	origin := os.Getenv("PUBLIC_ORIGIN")
	if origin == "" {
		log.Fatal("PUBLIC_ORIGIN is required")
	}
	if _, err := db.Exec(ctx, schema); err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	if encoded := os.Getenv("ADMIN_PASSWORD_HASH_B64"); encoded != "" {
		hash, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || !validEmail(os.Getenv("ADMIN_EMAIL")) {
			log.Fatal("Invalid administrative account configuration")
		}
		_, err = db.Exec(ctx, `INSERT INTO accounts (email, password_hash, is_admin)
			VALUES ($1, $2, true) ON CONFLICT (email) DO NOTHING`, os.Getenv("ADMIN_EMAIL"), string(hash))
		if err != nil {
			log.Fatal("Administrative account setup failed")
		}
	}

	app := &server{db: db, origin: origin, secure: strings.HasPrefix(origin, "https://")}
	webDir := os.Getenv("WEB_DIR")
	if webDir == "" {
		webDir = "/app/web"
	}
	srv := &http.Server{
		Addr: ":8080", Handler: app.routes(webDir),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

func (s *server) routes(webDir string) http.Handler {
	mux := http.NewServeMux()
	signInLimit := newLimiter(25, 10*time.Minute)
	signupLimit := newLimiter(8, time.Hour)
	requestLimit := newLimiter(12, time.Hour)
	mux.HandleFunc("GET /api/session", s.session)
	mux.HandleFunc("POST /api/signup", s.write(signupLimit.wrap(s.signup)))
	mux.HandleFunc("POST /api/login", s.write(signInLimit.wrap(s.login)))
	mux.HandleFunc("POST /api/logout", s.write(s.logout))
	mux.HandleFunc("POST /api/password", s.write(signInLimit.wrap(s.password)))
	mux.HandleFunc("POST /api/leads", s.write(newLimiter(6, time.Hour).wrap(s.createLead)))
	mux.HandleFunc("POST /api/leads/claim", s.write(s.claimLeads))
	mux.HandleFunc("GET /api/leads", s.listLeads)
	mux.HandleFunc("PATCH /api/leads/{id}", s.write(s.moveLead))
	mux.HandleFunc("GET /api/requests", s.listRequests)
	mux.HandleFunc("POST /api/requests", s.write(requestLimit.wrap(s.createRequest)))
	mux.HandleFunc("PATCH /api/requests/{id}", s.write(s.updateRequest))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		reject(w, http.StatusNotFound, "Parece que esa página no existe")
	})
	mux.Handle("/", http.FileServer(http.Dir(webDir)))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if s.secure {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		} else if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
