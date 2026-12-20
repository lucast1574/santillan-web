package main

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type inquiry struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Message string `json:"message"`
}

type lead struct {
	inquiry
	ID        int64     `json:"id"`
	Stage     string    `json:"stage"`
	Proposal  string    `json:"proposal"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

var phonePattern = regexp.MustCompile(`^\+?[0-9]{7,15}$`)
var phoneFormat = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")

func (form *inquiry) validate() string {
	form.Name = strings.TrimSpace(form.Name)
	form.Email = strings.TrimSpace(form.Email)
	form.Phone = phoneFormat.Replace(strings.TrimSpace(form.Phone))
	form.Message = strings.TrimSpace(form.Message)
	switch {
	case form.Name == "" || utf8.RuneCountInString(form.Name) > 100 || strings.ContainsAny(form.Name, "\x00\r\n"):
		return "Escribe tu nombre (hasta 100 caracteres)"
	case !validEmail(form.Email):
		return "Revisa tu correo electrónico"
	case !phonePattern.MatchString(form.Phone):
		return "Escribe un teléfono de 7 a 15 dígitos, incluido el código de país"
	case form.Message == "" || utf8.RuneCountInString(form.Message) > 3000 || strings.ContainsRune(form.Message, 0):
		return "Describe tu proyecto en un máximo de 3000 caracteres"
	}
	return ""
}

func (s *server) createLead(w http.ResponseWriter, r *http.Request) {
	var form inquiry
	if !decode(w, r, &form) {
		return
	}
	if message := form.validate(); message != "" {
		reject(w, http.StatusBadRequest, message)
		return
	}
	token, _ := sessionToken()
	var id int64
	err := s.db.QueryRow(r.Context(), `INSERT INTO leads (name,email,phone,message,claim_hash)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`, form.Name, strings.ToLower(form.Email), form.Phone, form.Message, sessionHash(token)).Scan(&id)
	if err != nil {
		failure(w)
		return
	}
	s.claimCookie(w, claimPrefix+strconv.FormatInt(id, 10), token, 86400)
	user, sessionErr := s.readAccount(r)
	respond(w, http.StatusCreated, map[string]bool{"signedIn": sessionErr == nil && !user.Admin && user.Email == strings.ToLower(form.Email)})
}

func (s *server) listLeads(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	const limit = 100
	rows, err := s.db.Query(r.Context(), `SELECT name,email,phone,message,id,stage,proposal,created_at,updated_at
 FROM leads WHERE $1::bigint=0 OR id<$1 ORDER BY id DESC LIMIT $2`, before, limit+1)
	if err != nil {
		failure(w)
		return
	}
	defer rows.Close()
	leads := make([]lead, 0, limit+1)
	for rows.Next() {
		var l lead
		if rows.Scan(&l.Name, &l.Email, &l.Phone, &l.Message, &l.ID, &l.Stage, &l.Proposal, &l.CreatedAt, &l.UpdatedAt) != nil {
			failure(w)
			return
		}
		leads = append(leads, l)
	}
	if rows.Err() != nil {
		failure(w)
		return
	}
	respond(w, http.StatusOK, map[string]any{"leads": leads[:min(limit, len(leads))], "more": len(leads) > limit})
}

func (s *server) moveLead(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		reject(w, http.StatusNotFound, "No encontramos el contacto")
		return
	}
	var form struct {
		Proposal  *string   `json:"proposal"`
		Stage     string    `json:"stage"`
		UpdatedAt time.Time `json:"updatedAt"`
	}
	if !decode(w, r, &form) {
		return
	}
	switch form.Stage {
	case "new", "contacted", "quoted", "won", "lost":
	default:
		reject(w, http.StatusBadRequest, "Elige una etapa válida")
		return
	}
	if form.Proposal != nil {
		*form.Proposal = strings.TrimSpace(*form.Proposal)
		if *form.Proposal == "" || utf8.RuneCountInString(*form.Proposal) > 3000 {
			reject(w, http.StatusBadRequest, "Escribe la propuesta en un máximo de 3000 caracteres")
			return
		}
	}
	var updated time.Time
	err = s.db.QueryRow(r.Context(), `UPDATE leads SET stage=$1,updated_at=now(),proposal=COALESCE($4,proposal)
 WHERE id=$2 AND updated_at=$3 RETURNING updated_at`, form.Stage, id, form.UpdatedAt, form.Proposal).Scan(&updated)
	if errors.Is(err, pgx.ErrNoRows) {
		reject(w, http.StatusConflict, "Este contacto cambió. Actualiza el tablero para continuar")
		return
	}
	if err != nil {
		failure(w)
		return
	}
	respond(w, http.StatusOK, map[string]time.Time{"updatedAt": updated})
}
