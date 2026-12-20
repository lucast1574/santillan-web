package main

import (
	"net/http"
	"strings"
)

const claimPrefix = "santillan_quote_"

func (s *server) claimCookie(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/api/leads/claim", MaxAge: age,
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteStrictMode})
}

// A matching email alone must never expose an anonymous inquiry.
func (s *server) claimLeads(w http.ResponseWriter, r *http.Request) {
	user, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if !user.Admin {
		for _, cookie := range r.Cookies() {
			if !strings.HasPrefix(cookie.Name, claimPrefix) || len(cookie.Value) != 43 {
				continue
			}
			result, err := s.db.Exec(r.Context(), `WITH claimed AS (
 UPDATE leads SET claim_hash=NULL WHERE claim_hash=$1 AND email=$2
 AND created_at > now() - interval '24 hours' RETURNING id,message
 ) INSERT INTO requests (account_id,title,description,lead_id)
 SELECT $3,'Cotización #' || id::text,message,id FROM claimed`,
				sessionHash(cookie.Value), user.Email, user.ID)
			if err != nil {
				failure(w)
				return
			}
			if result.RowsAffected() > 0 {
				s.claimCookie(w, cookie.Name, "", -1)
			}
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
