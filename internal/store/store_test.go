package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestUpsertOnlyReportsNewerRuns(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	r := Run{ID: 1, Repo: "o/app", Workflow: "CI", Status: "in_progress", StartedAt: at, UpdatedAt: at}

	steps := []struct {
		name string
		run  Run
		want bool
	}{
		{"new run", r, true},
		{"same again", r, false},
		{"finished", func() Run {
			d := r
			d.Status, d.Conclusion, d.UpdatedAt = "completed", "success", at.Add(time.Minute)
			return d
		}(), true},
		{"stale update", r, false},
	}
	for _, st := range steps {
		got, err := s.Upsert(ctx, st.run)
		if err != nil || got != st.want {
			t.Errorf("%s: changed = %v, err %v; want %v", st.name, got, err, st.want)
		}
	}

	runs, _ := s.List(ctx, "", 10)
	if len(runs) != 1 || runs[0].Conclusion != "success" || !runs[0].StartedAt.Equal(at) {
		t.Errorf("stored = %+v", runs)
	}
}
