package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInquiry(t *testing.T) {
	good := inquiry{Name: "  Luz  ", Email: "luz@example.com", Phone: "+51 (999) 123-456", Message: "  Una web  "}
	if good.validate() != "" || good.Phone != "+51999123456" || good.Name != "Luz" || good.Message != "Una web" {
		t.Fatal("valid inquiry failed")
	}
	for _, bad := range []inquiry{
		{"", "luz@example.com", "999123456", "Consulta"},
		{"Luz", "mal", "999123456", "Consulta"},
		{"Luz", "luz@example.com", "123", "Consulta"},
		{"Luz", "luz@example.com", "12345abcd", "Consulta"},
		{"Luz", "luz@example.com", "999123456", "   "},
		{"Luz", "luz@example.com", "999123456", strings.Repeat("x", 3001)},
	} {
		if bad.validate() == "" {
			t.Errorf("accepted invalid inquiry: %+v", bad)
		}
	}
}

func TestLeadAccess(t *testing.T) {
	s := server{origin: "https://example.com"}
	handler := s.routes(t.TempDir())
	for _, test := range []struct {
		method, path, origin, body string
		status                     int
	}{
		{"GET", "/api/leads", "", "", 401},
		{"PATCH", "/api/leads/1", s.origin, "{}", 401},
		{"POST", "/api/leads/claim", s.origin, "", 401},
		{"POST", "/api/leads", "https://other.example", "{}", 403},
		{"POST", "/api/leads", s.origin, `{"stage":"won"}`, 400},
		{"POST", "/api/leads", s.origin, "{}", 400},
	} {
		req := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		req.Header.Set("Origin", test.origin)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != test.status || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s: got %d", test.method, test.path, w.Code)
		}
	}
}
