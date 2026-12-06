// Package api serves the JSON API, the live stream, the webhook and the UI.
package api

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/LIH-Jr/shipboard/internal/github"
	"github.com/LIH-Jr/shipboard/internal/metrics"
	"github.com/LIH-Jr/shipboard/internal/store"
)

type Server struct {
	Store         *store.Store
	Hub           *Hub
	IsDeploy      metrics.IsDeploy
	WebhookSecret string
	Demo          bool
	UI            fs.FS
}

// Ingest stores a run and tells the browsers if anything changed.
func (s *Server) Ingest(r store.Run) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	changed, err := s.Store.Upsert(ctx, r)
	if err != nil {
		slog.Error("store run", "id", r.ID, "err", err)
		return
	}
	if changed {
		s.Hub.Publish(r)
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.Handle("POST /webhooks/github", github.Webhook(s.WebhookSecret, s.Ingest))
	mux.HandleFunc("GET /api/runs", s.runs)
	mux.HandleFunc("GET /api/summary", s.summary)
	mux.Handle("GET /api/stream", s.Hub)
	mux.Handle("GET /", spa(s.UI))
	return securityHeaders(mux)
}

func (s *Server) runs(w http.ResponseWriter, r *http.Request) {
	limit := clamp(atoi(r.URL.Query().Get("limit"), 50), 1, 200)
	runs, err := s.Store.List(r.Context(), r.URL.Query().Get("repo"), limit)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, runs)
}

func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	days := clamp(atoi(r.URL.Query().Get("days"), 30), 1, 365)
	now := time.Now()
	runs, err := s.Store.Since(r.Context(), now.AddDate(0, 0, -days))
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, map[string]any{
		"metrics": metrics.Compute(runs, s.IsDeploy, days),
		"repos":   metrics.Repos(runs),
		"daily":   metrics.Daily(runs, days, now),
		"demo":    s.Demo,
	})
}

// spa serves the built UI and falls back to index.html for client routes.
func spa(ui fs.FS) http.Handler {
	files := http.FileServerFS(ui)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if _, err := fs.Stat(ui, path); path != "" && err != nil {
			r.URL.Path = "/"
		}
		if strings.HasPrefix(path, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://github.com https://avatars.githubusercontent.com")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func serverError(w http.ResponseWriter, err error) {
	slog.Error("request failed", "err", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func atoi(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

func clamp(n, lo, hi int) int { return max(lo, min(n, hi)) }
