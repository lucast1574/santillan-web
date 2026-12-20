package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

const sessionLifetime = 7 * 24 * time.Hour

type account struct {
	ID    int64  `json:"-"`
	Email string `json:"email"`
	Admin bool   `json:"admin"`
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func validPassword(password string) bool {
	return utf8.RuneCountInString(password) >= 12 && len(password) <= 72
}

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return len(email) <= 254 && err == nil && address.Address == email && strings.Contains(email, ".")
}

func sessionHash(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

func (s *server) readAccount(r *http.Request) (account, error) {
	var user account
	cookie, err := r.Cookie("santillan_session")
	if err != nil {
		return user, pgx.ErrNoRows
	}
	err = s.db.QueryRow(r.Context(), `SELECT a.id, a.email, a.is_admin FROM accounts a
		JOIN sessions s ON s.account_id = a.id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND s.credential_version = a.credential_version`, sessionHash(cookie.Value)).
		Scan(&user.ID, &user.Email, &user.Admin)
	return user, err
}

func (s *server) signedIn(w http.ResponseWriter, r *http.Request) (account, bool) {
	user, err := s.readAccount(r)
	if errors.Is(err, pgx.ErrNoRows) {
		reject(w, http.StatusUnauthorized, "Entra a tu cuenta para continuar")
	} else if err != nil {
		failure(w)
	}
	return user, err == nil
}

func (s *server) session(w http.ResponseWriter, r *http.Request) {
	user, ok := s.signedIn(w, r)
	if ok {
		respond(w, http.StatusOK, user)
	}
}

func (s *server) cookie(w http.ResponseWriter, token string, age int) {
	http.SetCookie(w, &http.Cookie{
		Name: "santillan_session", Value: token, Path: "/", MaxAge: age,
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode,
	})
}

func sessionToken() (string, time.Time) {
	var bytes [32]byte
	rand.Read(bytes[:])
	return base64.RawURLEncoding.EncodeToString(bytes[:]), time.Now().Add(sessionLifetime)
}

func (s *server) signup(w http.ResponseWriter, r *http.Request) {
	var form credentials
	if !decode(w, r, &form) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(form.Email))
	if !validEmail(email) || !validPassword(form.Password) {
		reject(w, http.StatusBadRequest, "Escribe un correo válido y una contraseña de al menos 12 caracteres")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(form.Password), bcrypt.DefaultCost)
	if err != nil {
		failure(w)
		return
	}
	token, expiry := sessionToken()
	_, err = s.db.Exec(r.Context(), `WITH created AS (
		INSERT INTO accounts (email, password_hash) VALUES ($1, $2) RETURNING id
	) INSERT INTO sessions (token_hash, account_id, expires_at) SELECT $3, id, $4 FROM created`,
		email, string(hash), sessionHash(token), expiry)
	var conflict *pgconn.PgError
	if errors.As(err, &conflict) && conflict.Code == "23505" {
		reject(w, http.StatusConflict, "Ya hay una cuenta con este correo. Puedes entrar desde Acceder")
		return
	}
	if err != nil {
		failure(w)
		return
	}
	s.cookie(w, token, int(sessionLifetime.Seconds()))
	respond(w, http.StatusCreated, account{Email: email})
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var form credentials
	if !decode(w, r, &form) {
		return
	}
	var user account
	var hash string
	var version int64
	err := s.db.QueryRow(r.Context(), `SELECT id, email, is_admin, password_hash, credential_version
		FROM accounts WHERE email = $1`, strings.ToLower(strings.TrimSpace(form.Email))).
		Scan(&user.ID, &user.Email, &user.Admin, &hash, &version)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		failure(w)
		return
	}
	if err != nil || len(form.Password) > 72 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(form.Password)) != nil {
		reject(w, http.StatusUnauthorized, "El correo o la contraseña no coinciden")
		return
	}
	token, expiry := sessionToken()
	_, err = s.db.Exec(r.Context(), `INSERT INTO sessions (token_hash, account_id, expires_at, credential_version)
		VALUES ($1, $2, $3, $4)`, sessionHash(token), user.ID, expiry, version)
	if err != nil {
		failure(w)
		return
	}
	s.cookie(w, token, int(sessionLifetime.Seconds()))
	respond(w, http.StatusOK, user)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("santillan_session"); err == nil {
		if _, err := s.db.Exec(r.Context(), "DELETE FROM sessions WHERE token_hash = $1", sessionHash(cookie.Value)); err != nil {
			failure(w)
			return
		}
	}
	s.cookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) password(w http.ResponseWriter, r *http.Request) {
	user, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	var form struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if !decode(w, r, &form) {
		return
	}
	if !validPassword(form.New) {
		reject(w, http.StatusBadRequest, "Usa una contraseña nueva de al menos 12 caracteres")
		return
	}
	var oldHash string
	if err := s.db.QueryRow(r.Context(), "SELECT password_hash FROM accounts WHERE id = $1", user.ID).Scan(&oldHash); err != nil {
		failure(w)
		return
	}
	if len(form.Current) > 72 || bcrypt.CompareHashAndPassword([]byte(oldHash), []byte(form.Current)) != nil {
		reject(w, http.StatusBadRequest, "La contraseña actual no coincide")
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(form.New), bcrypt.DefaultCost)
	if err != nil {
		failure(w)
		return
	}
	token, expiry := sessionToken()
	tag, err := s.db.Exec(r.Context(), `WITH changed AS (
		UPDATE accounts SET password_hash = $1, credential_version = credential_version + 1
 WHERE id = $2 AND password_hash = $3 RETURNING id, credential_version
	), revoked AS (
		DELETE FROM sessions WHERE account_id IN (SELECT id FROM changed)
	) INSERT INTO sessions (token_hash, account_id, expires_at, credential_version)
 SELECT $4, id, $5, credential_version FROM changed`,
		string(newHash), user.ID, oldHash, sessionHash(token), expiry)
	if err != nil || tag.RowsAffected() != 1 {
		failure(w)
		return
	}
	s.cookie(w, token, int(sessionLifetime.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	user, ok := s.signedIn(w, r)
	if ok && !user.Admin {
		reject(w, http.StatusForbidden, "Esta acción requiere acceso de administración")
	}
	return ok && user.Admin
}
