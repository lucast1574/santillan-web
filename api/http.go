package main

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

func respond(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func reject(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func failure(w http.ResponseWriter) {
	reject(w, http.StatusServiceUnavailable, "No pudimos completar la acción. Intenta de nuevo")
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 24*1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(target) != nil || !errors.Is(decoder.Decode(new(any)), io.EOF) {
		reject(w, http.StatusBadRequest, "Revisa los datos e inténtalo de nuevo")
		return false
	}
	return true
}

func (s *server) write(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != s.origin {
			reject(w, http.StatusForbidden, "Vuelve a abrir esta página para continuar")
			return
		}
		next(w, r)
	}
}

type attempt struct {
	count int
	until time.Time
}

type limiter struct {
	mu       sync.Mutex
	attempts map[string]attempt
	max      int
	window   time.Duration
	sweep    time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{attempts: make(map[string]attempt), max: max, window: window}
}

func (l *limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.After(l.sweep) {
		for address, entry := range l.attempts {
			if !entry.until.After(now) {
				delete(l.attempts, address)
			}
		}
		l.sweep = now.Add(time.Minute)
	}
	entry, exists := l.attempts[key]
	if !exists && len(l.attempts) >= 10000 {
		return false
	}
	if !entry.until.After(now) {
		entry = attempt{until: now.Add(l.window)}
	}
	if entry.count >= l.max {
		return false
	}
	entry.count++
	l.attempts[key] = entry
	return true
}

func (l *limiter) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		// Production reaches this unexposed port through Dokploy's Traefik.
		if proxy := net.ParseIP(host); proxy != nil && proxy.IsPrivate() {
			forwarded := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
			if ip := net.ParseIP(strings.TrimSpace(forwarded[len(forwarded)-1])); ip != nil {
				host = ip.String()
			}
		}
		if !l.allow(host, time.Now()) {
			reject(w, http.StatusTooManyRequests, "Hay demasiados intentos. Espera un momento y vuelve a intentarlo")
			return
		}
		next(w, r)
	}
}
