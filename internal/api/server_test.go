package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/LIH-Jr/shipboard/internal/store"
)

func newServer(t *testing.T) *Server {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &Server{
		Store: db, Hub: NewHub(),
		IsDeploy: func(r store.Run) bool { return r.Workflow == "Deploy" },
		UI:       fstest.MapFS{"index.html": {Data: []byte("<html>board</html>")}},
	}
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestSummaryCountsIngestedDeploy(t *testing.T) {
	s := newServer(t)
	now := time.Now().UTC()
	s.Ingest(store.Run{ID: 1, Repo: "o/app", Workflow: "Deploy", Status: "completed", Conclusion: "success",
		StartedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-55 * time.Minute)})

	rec := get(s.Routes(), "/api/summary?days=7")
	var body struct {
		Metrics struct{ Deploys int }   `json:"metrics"`
		Repos   []struct{ Name string } `json:"repos"`
		Daily   []any                   `json:"daily"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Metrics.Deploys != 1 || len(body.Repos) != 1 || len(body.Daily) != 7 {
		t.Errorf("summary = %+v", body)
	}
}

func TestClientRoutesServeTheApp(t *testing.T) {
	rec := get(newServer(t).Routes(), "/repos/o/app")
	if rec.Code != http.StatusOK || rec.Body.String() != "<html>board</html>" {
		t.Errorf("code %d body %q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("missing security headers")
	}
}

func TestWebhookWithoutSecretIsRefused(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/github", nil)
	req.Header.Set("X-GitHub-Event", "workflow_run")
	newServer(t).Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("code %d, want 401", rec.Code)
	}
}
