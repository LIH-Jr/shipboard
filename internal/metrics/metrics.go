// Package metrics turns runs into the four DORA numbers and the
// per-repo health shown on the board.
package metrics

import (
	"math"
	"sort"
	"time"

	"github.com/LIH-Jr/shipboard/internal/store"
)

// IsDeploy decides which runs count as deploys.
type IsDeploy func(store.Run) bool

type Summary struct {
	WindowDays int `json:"windowDays"`

	// DORA
	Deploys           int     `json:"deploys"`
	DeploysPerWeek    float64 `json:"deploysPerWeek"`
	LeadTimeSec       int64   `json:"leadTimeSec"` // median commit → live, -1 if unknown
	ChangeFailureRate float64 `json:"changeFailureRate"`
	RestoreSec        int64   `json:"restoreSec"` // median failed deploy → next good one, -1 if none
	Bands             Bands   `json:"bands"`

	// All runs
	Runs         int     `json:"runs"`
	PassRate     float64 `json:"passRate"`
	MedianRunSec int64   `json:"medianRunSec"`
}

type Bands struct {
	Frequency   string `json:"frequency"`
	LeadTime    string `json:"leadTime"`
	FailureRate string `json:"failureRate"`
	Restore     string `json:"restore"`
}

// Compute works on runs from the window, oldest first.
func Compute(runs []store.Run, isDeploy IsDeploy, days int) Summary {
	s := Summary{WindowDays: days, LeadTimeSec: -1, RestoreSec: -1}

	var leads, durations []int64
	var passed, failed, deployFailed int
	var deploys []store.Run

	for _, r := range runs {
		if !r.Done() {
			continue
		}
		s.Runs++
		switch r.Conclusion {
		case "success":
			passed++
		case "failure", "timed_out":
			failed++
		default:
			continue // cancelled and skipped say nothing about health
		}
		durations = append(durations, int64(r.Duration().Seconds()))

		if !isDeploy(r) {
			continue
		}
		deploys = append(deploys, r)
		if r.Conclusion == "success" {
			s.Deploys++
			if !r.CommitAt.IsZero() {
				leads = append(leads, int64(r.UpdatedAt.Sub(r.CommitAt).Seconds()))
			}
		} else {
			deployFailed++
		}
	}

	if days > 0 {
		s.DeploysPerWeek = float64(s.Deploys) / (float64(days) / 7)
	}
	if n := s.Deploys + deployFailed; n > 0 {
		s.ChangeFailureRate = float64(deployFailed) / float64(n)
	}
	if n := passed + failed; n > 0 {
		s.PassRate = float64(passed) / float64(n)
	}
	s.LeadTimeSec = median(leads)
	s.MedianRunSec = median(durations)
	s.RestoreSec = median(restoreTimes(deploys))
	s.Bands = band(s)
	return s
}

// restoreTimes measures each outage: from the first failed deploy
// to the next successful one of the same repo and workflow.
func restoreTimes(deploys []store.Run) []int64 {
	brokenSince := map[string]time.Time{}
	var out []int64
	for _, r := range deploys {
		key := r.Repo + "/" + r.Workflow
		since, broken := brokenSince[key]
		switch {
		case r.Conclusion != "success" && !broken:
			brokenSince[key] = r.UpdatedAt
		case r.Conclusion == "success" && broken:
			out = append(out, int64(r.UpdatedAt.Sub(since).Seconds()))
			delete(brokenSince, key)
		}
	}
	return out
}

func median(xs []int64) int64 {
	if len(xs) == 0 {
		return -1
	}
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
	m := len(xs) / 2
	if len(xs)%2 == 0 {
		return (xs[m-1] + xs[m]) / 2
	}
	return xs[m]
}

const (
	hour = 3600
	day  = 24 * hour
	week = 7 * day
)

// band places each number in the DORA report's elite/high/medium/low groups.
func band(s Summary) Bands {
	var b Bands
	switch perDay := s.DeploysPerWeek / 7; {
	case s.Deploys == 0:
		b.Frequency = "none"
	case perDay >= 1:
		b.Frequency = "elite"
	case s.DeploysPerWeek >= 1:
		b.Frequency = "high"
	case s.DeploysPerWeek >= 0.25:
		b.Frequency = "medium"
	default:
		b.Frequency = "low"
	}
	b.LeadTime = byTime(s.LeadTimeSec, day, week, 30*day)
	b.Restore = byTime(s.RestoreSec, hour, day, week)
	switch r := s.ChangeFailureRate; {
	case s.Deploys == 0 && r == 0:
		b.FailureRate = "none"
	case r <= 0.05:
		b.FailureRate = "elite"
	case r <= 0.10:
		b.FailureRate = "high"
	case r <= 0.15:
		b.FailureRate = "medium"
	default:
		b.FailureRate = "low"
	}
	return b
}

func byTime(sec, elite, high, medium int64) string {
	switch {
	case sec < 0:
		return "none"
	case sec < elite:
		return "elite"
	case sec < high:
		return "high"
	case sec < medium:
		return "medium"
	default:
		return "low"
	}
}

// Repo is one repo's health card.
type Repo struct {
	Name     string    `json:"name"`
	Last     store.Run `json:"last"`
	PassRate float64   `json:"passRate"`
	Recent   []string  `json:"recent"` // conclusions, oldest first, up to 20
}

// Repos groups runs (oldest first) by repo, most recently active first.
func Repos(runs []store.Run) []Repo {
	byName := map[string]*Repo{}
	counts := map[string][2]int{}
	var order []string
	for _, r := range runs {
		rp, ok := byName[r.Repo]
		if !ok {
			rp = &Repo{Name: r.Repo}
			byName[r.Repo] = rp
			order = append(order, r.Repo)
		}
		rp.Last = r
		if !r.Done() || (r.Conclusion != "success" && r.Conclusion != "failure") {
			continue
		}
		rp.Recent = append(rp.Recent, r.Conclusion)
		if len(rp.Recent) > 20 {
			rp.Recent = rp.Recent[1:]
		}
		c := counts[r.Repo]
		if r.Conclusion == "success" {
			c[0]++
		}
		c[1]++
		counts[r.Repo] = c
	}

	out := make([]Repo, 0, len(order))
	for _, name := range order {
		rp := byName[name]
		if c := counts[name]; c[1] > 0 {
			rp.PassRate = float64(c[0]) / float64(c[1])
		}
		out = append(out, *rp)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Last.StartedAt.After(out[j].Last.StartedAt) })
	return out
}

// Day is one bar of the activity chart.
type Day struct {
	Date    string `json:"date"`
	Success int    `json:"success"`
	Failure int    `json:"failure"`
}

// Daily counts finished runs per UTC day, with empty days filled in.
func Daily(runs []store.Run, days int, now time.Time) []Day {
	start := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -(days - 1))
	out := make([]Day, days)
	for i := range out {
		out[i].Date = start.AddDate(0, 0, i).Format("2006-01-02")
	}
	for _, r := range runs {
		i := int(math.Floor(r.StartedAt.UTC().Sub(start).Hours() / 24)) // floor: runs before the window go negative
		if i < 0 || i >= days || !r.Done() {
			continue
		}
		switch r.Conclusion {
		case "success":
			out[i].Success++
		case "failure", "timed_out":
			out[i].Failure++
		}
	}
	return out
}
