package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunsSendsTokenAndParses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" || r.URL.Path != "/repos/o/app/actions/runs" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.Write([]byte(`{"workflow_runs":[{"id":1,"name":"CI","status":"in_progress","conclusion":null,
"created_at":"2026-12-01T09:00:00Z","updated_at":"2026-12-01T09:01:00Z","repository":{"full_name":"o/app"}}]}`))
	}))
	defer srv.Close()

	c := NewClient("tok")
	c.BaseURL = srv.URL
	runs, err := c.Runs(context.Background(), "o/app", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].Conclusion != "" || runs[0].StartedAt.IsZero() {
		t.Errorf("runs = %+v", runs)
	}
}
