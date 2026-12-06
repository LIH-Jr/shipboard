// Package github turns GitHub Actions runs into store.Runs,
// from webhooks (live) or the REST API (backfill and polling).
package github

import (
	"strings"
	"time"

	"github.com/LIH-Jr/shipboard/internal/store"
)

// apiRun is the part of GitHub's workflow_run object we use.
type apiRun struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	HeadBranch   string    `json:"head_branch"`
	HeadSHA      string    `json:"head_sha"`
	Event        string    `json:"event"`
	Status       string    `json:"status"`
	Conclusion   *string   `json:"conclusion"`
	RunNumber    int       `json:"run_number"`
	HTMLURL      string    `json:"html_url"`
	CreatedAt    time.Time `json:"created_at"`
	RunStartedAt time.Time `json:"run_started_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Actor        struct {
		Login string `json:"login"`
	} `json:"actor"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	HeadCommit *struct {
		Message   string    `json:"message"`
		Timestamp time.Time `json:"timestamp"`
	} `json:"head_commit"`
}

func (a apiRun) toRun() store.Run {
	r := store.Run{
		ID: a.ID, Repo: a.Repository.FullName, Workflow: a.Name, Branch: a.HeadBranch,
		Event: a.Event, Status: a.Status, SHA: a.HeadSHA, Actor: a.Actor.Login,
		RunNumber: a.RunNumber, URL: a.HTMLURL, StartedAt: a.RunStartedAt, UpdatedAt: a.UpdatedAt,
	}
	if r.StartedAt.IsZero() {
		r.StartedAt = a.CreatedAt
	}
	if a.Conclusion != nil {
		r.Conclusion = *a.Conclusion
	}
	if a.HeadCommit != nil {
		r.Message, _, _ = strings.Cut(a.HeadCommit.Message, "\n") // first line only
		r.CommitAt = a.HeadCommit.Timestamp
	}
	return r
}
