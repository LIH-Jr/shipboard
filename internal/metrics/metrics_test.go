package metrics

import (
	"testing"
	"time"

	"github.com/LIH-Jr/shipboard/internal/store"
)

var t0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func deploy(at time.Duration, conclusion string) store.Run {
	start := t0.Add(at)
	return store.Run{
		Repo: "o/app", Workflow: "Deploy", Status: "completed", Conclusion: conclusion,
		CommitAt: start.Add(-30 * time.Minute), StartedAt: start, UpdatedAt: start.Add(5 * time.Minute),
	}
}

func isDeploy(r store.Run) bool { return r.Workflow == "Deploy" }

func TestCompute(t *testing.T) {
	runs := []store.Run{
		deploy(0, "success"),
		deploy(1*time.Hour, "failure"),
		deploy(2*time.Hour, "failure"), // same outage, not a new one
		deploy(3*time.Hour, "success"), // restored 2h after the first failure
		deploy(4*time.Hour, "cancelled"),
		{Repo: "o/app", Workflow: "CI", Status: "in_progress", StartedAt: t0},
	}
	s := Compute(runs, isDeploy, 7)

	if s.Deploys != 2 {
		t.Errorf("deploys = %d, want 2", s.Deploys)
	}
	if s.ChangeFailureRate != 0.5 {
		t.Errorf("failure rate = %v, want 0.5", s.ChangeFailureRate)
	}
	if s.LeadTimeSec != 35*60 {
		t.Errorf("lead time = %ds, want %ds", s.LeadTimeSec, 35*60)
	}
	if s.RestoreSec != 2*3600 {
		t.Errorf("restore = %ds, want %ds", s.RestoreSec, 2*3600)
	}
	if s.PassRate != 0.5 {
		t.Errorf("pass rate = %v, want 0.5", s.PassRate)
	}
	if s.Bands.FailureRate != "low" || s.Bands.LeadTime != "elite" || s.Bands.Restore != "high" {
		t.Errorf("bands = %+v", s.Bands)
	}
}

func TestComputeEmpty(t *testing.T) {
	s := Compute(nil, isDeploy, 30)
	if s.LeadTimeSec != -1 || s.RestoreSec != -1 || s.Bands.Frequency != "none" {
		t.Errorf("empty window should report unknowns, got %+v", s)
	}
}

func TestDaily(t *testing.T) {
	now := t0.Add(10 * time.Hour)
	days := Daily([]store.Run{deploy(0, "success"), deploy(time.Hour, "failure"), deploy(-48*time.Hour, "success")}, 3, now)
	if len(days) != 3 || days[2].Success != 1 || days[2].Failure != 1 || days[0].Success != 1 {
		t.Errorf("daily = %+v", days)
	}

	// A run a few hours before the first day must not land on it.
	early := Daily([]store.Run{deploy(-60*time.Hour, "success")}, 3, now)
	if early[0].Success != 0 {
		t.Errorf("run before the window counted: %+v", early)
	}
}

func TestReposKeepsLast20(t *testing.T) {
	var runs []store.Run
	for i := range 25 {
		runs = append(runs, deploy(time.Duration(i)*time.Hour, "success"))
	}
	repos := Repos(runs)
	if len(repos) != 1 || len(repos[0].Recent) != 20 || repos[0].PassRate != 1 {
		t.Errorf("repos = %+v", repos)
	}
}
