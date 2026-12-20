package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type projectRequest struct {
	QuoteStage  string    `json:"quoteStage,omitempty"`
	Proposal    string    `json:"proposal,omitempty"`
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Note        string    `json:"note"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Email       string    `json:"email,omitempty"`
}

func (s *server) listRequests(w http.ResponseWriter, r *http.Request) {
	user, ok := s.signedIn(w, r)
	if !ok {
		return
	}

	const pageSize = 12
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 || page > 10000 {
		page = 1
	}
	rows, err := s.db.Query(r.Context(), `SELECT p.id, p.title, p.description, p.status, p.update_note, p.updated_at,
		CASE WHEN $2 THEN a.email ELSE '' END, COALESCE(l.stage,''), COALESCE(l.proposal,'')
		FROM requests p JOIN accounts a ON a.id = p.account_id LEFT JOIN leads l ON l.id=p.lead_id
		WHERE p.account_id = $1 OR $2 ORDER BY p.updated_at DESC, p.id DESC LIMIT $3 OFFSET $4`,
		user.ID, user.Admin, pageSize+1, (page-1)*pageSize)
	if err != nil {
		failure(w)
		return
	}
	defer rows.Close()
	projects := make([]projectRequest, 0, pageSize+1)
	for rows.Next() {
		var item projectRequest
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.Status, &item.Note, &item.UpdatedAt, &item.Email, &item.QuoteStage, &item.Proposal); err != nil {
			failure(w)
			return
		}
		projects = append(projects, item)
	}
	if rows.Err() != nil {
		failure(w)
		return
	}

	more := len(projects) > pageSize
	if more {
		projects = projects[:pageSize]
	}
	respond(w, http.StatusOK, map[string]any{"projects": projects, "more": more})
}

func (s *server) createRequest(w http.ResponseWriter, r *http.Request) {
	user, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if user.Admin {
		reject(w, http.StatusForbidden, "Las solicitudes se envían desde una cuenta de cliente")
		return
	}
	var form struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if !decode(w, r, &form) {
		return
	}
	title := strings.TrimSpace(form.Title)
	description := strings.TrimSpace(form.Description)
	if title == "" || description == "" || utf8.RuneCountInString(title) > 100 || utf8.RuneCountInString(description) > 3000 {
		reject(w, http.StatusBadRequest, "Escribe un título de hasta 100 caracteres y una descripción de hasta 3000")
		return
	}
	_, err := s.db.Exec(r.Context(), "INSERT INTO requests (account_id, title, description) VALUES ($1, $2, $3)",
		user.ID, title, description)
	if err != nil {
		failure(w)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *server) updateRequest(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		reject(w, http.StatusNotFound, "No encontramos la solicitud")
		return
	}
	var form struct {
		Status    string    `json:"status"`
		Note      string    `json:"note"`
		UpdatedAt time.Time `json:"updatedAt"`
	}
	if !decode(w, r, &form) {
		return
	}
	switch form.Status {
	case "received", "review", "in_progress", "completed", "closed":
	default:
		reject(w, http.StatusBadRequest, "Elige un estado válido")
		return
	}
	note := strings.TrimSpace(form.Note)
	if utf8.RuneCountInString(note) > 1500 {
		reject(w, http.StatusBadRequest, "La actualización debe tener hasta 1500 caracteres")
		return
	}
	result, err := s.db.Exec(r.Context(), `UPDATE requests SET status = $1, update_note = $2, updated_at = now()
		WHERE id = $3 AND updated_at = $4`, form.Status, note, id, form.UpdatedAt)
	if err != nil {
		failure(w)
		return
	}
	if result.RowsAffected() == 0 {
		reject(w, http.StatusConflict, "La solicitud cambió. Recarga la lista antes de guardar")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
