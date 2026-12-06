// Package demo fills the board with made-up runs and keeps new ones
// coming, so the UI can be shown without connecting real repos.
// The UI labels this mode "Demo data".
package demo

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/LIH-Jr/shipboard/internal/store"
)

type pipeline struct {
	repo, workflow, branch string
	perDay                 float64 // average runs a day
	failRate               float64
	minutes                [2]int // run length range
}

var pipelines = []pipeline{
	{"demo/api", "CI", "main", 9, 0.08, [2]int{2, 5}},
	{"demo/api", "Deploy", "main", 3, 0.06, [2]int{3, 6}},
	{"demo/web", "CI", "main", 7, 0.10, [2]int{1, 4}},
	{"demo/web", "Deploy", "main", 2.5, 0.04, [2]int{2, 4}},
	{"demo/mobile", "Checks", "develop", 5, 0.12, [2]int{3, 8}},
	{"demo/mobile", "Release", "main", 0.4, 0.15, [2]int{18, 30}},
	{"demo/infra", "Playbook", "main", 1, 0.05, [2]int{2, 4}},
}

var messages = []string{
	"Fix token refresh on slow networks", "Add pagination to orders", "Bump Go to 1.27",
	"Cache build dependencies", "Split payments into its own service", "Retry failed webhooks",
	"Show empty state on search", "Tighten CSP headers", "Speed up image uploads",
	"Move secrets to the vault", "Add health check to worker", "Fix flaky checkout test",
}

var actors = []string{"lih", "ada", "kofi", "mira", "sam"}

type gen struct {
	rng *rand.Rand
	id  int64
}

func (g *gen) run(p pipeline, start time.Time) store.Run {
	g.id++
	mins := p.minutes[0] + g.rng.IntN(p.minutes[1]-p.minutes[0]+1)
	r := store.Run{
		ID: g.id, Repo: p.repo, Workflow: p.workflow, Branch: p.branch, Event: "push",
		Status: "completed", Conclusion: "success",
		SHA:       fmt.Sprintf("%07x", g.rng.Uint32()&0xfffffff),
		Message:   messages[g.rng.IntN(len(messages))],
		Actor:     actors[g.rng.IntN(len(actors))],
		RunNumber: int(g.id), URL: "#",
		CommitAt:  start.Add(-time.Duration(5+g.rng.IntN(240)) * time.Minute),
		StartedAt: start,
		UpdatedAt: start.Add(time.Duration(mins)*time.Minute + time.Duration(g.rng.IntN(60))*time.Second),
	}
	if g.rng.Float64() < p.failRate {
		r.Conclusion = "failure"
	}
	return r
}

// Run seeds 90 days of history, then starts a new run every few seconds.
func Run(ctx context.Context, ingest func(store.Run)) {
	g := &gen{rng: rand.New(rand.NewPCG(7, 42)), id: 1_000_000}
	now := time.Now().UTC()

	for _, p := range pipelines {
		t := now.AddDate(0, 0, -90)
		for {
			t = t.Add(time.Duration(g.rng.ExpFloat64() / p.perDay * float64(24*time.Hour)))
			if t.After(now.Add(-time.Hour)) {
				break // history stops an hour ago; live runs take over
			}
			ingest(g.run(p, t))
		}
	}

	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			go live(ctx, g.run(pipelines[g.rng.IntN(len(pipelines))], time.Now().UTC()), ingest)
		}
	}
}

// live plays one run through queued → in progress → done, sped up.
func live(ctx context.Context, final store.Run, ingest func(store.Run)) {
	steps := []struct {
		status string
		wait   time.Duration
	}{{"queued", 0}, {"in_progress", 3 * time.Second}, {"completed", 20 * time.Second}}

	length := final.UpdatedAt.Sub(final.StartedAt)
	for _, s := range steps {
		select {
		case <-ctx.Done():
			return
		case <-time.After(s.wait):
		}
		r := final
		r.Status = s.status
		r.UpdatedAt = time.Now().UTC()
		if s.status != "completed" {
			r.Conclusion = ""
		} else {
			r.StartedAt = r.UpdatedAt.Add(-length) // keep realistic durations
		}
		ingest(r)
	}
}
