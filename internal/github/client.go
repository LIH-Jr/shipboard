package github

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/LIH-Jr/shipboard/internal/store"
)

// Client reads workflow runs from the GitHub REST API.
type Client struct {
	BaseURL string // https://api.github.com, swapped in tests
	Token   string // optional: raises the rate limit, needed for private repos
	HTTP    *http.Client
}

func NewClient(token string) *Client {
	return &Client{BaseURL: "https://api.github.com", Token: token, HTTP: &http.Client{Timeout: 15 * time.Second}}
}

// Runs fetches the newest runs of one repo ("owner/name").
func (c *Client) Runs(ctx context.Context, repo string, perPage int) ([]store.Run, error) {
	url := fmt.Sprintf("%s/repos/%s/actions/runs?per_page=%d", c.BaseURL, repo, perPage)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}

	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: github returned %s", repo, res.Status)
	}

	var page struct {
		WorkflowRuns []apiRun `json:"workflow_runs"`
	}
	if err := json.NewDecoder(res.Body).Decode(&page); err != nil {
		return nil, err
	}
	runs := make([]store.Run, 0, len(page.WorkflowRuns))
	for _, a := range page.WorkflowRuns {
		runs = append(runs, a.toRun())
	}
	return runs, nil
}

// Poll backfills every repo once, then keeps checking on an interval.
// Webhooks are faster; polling means the board works without them.
func (c *Client) Poll(ctx context.Context, repos []string, every time.Duration, ingest Ingest) {
	sync := func(perPage int) {
		for _, repo := range repos {
			runs, err := c.Runs(ctx, repo, perPage)
			if err != nil {
				slog.Warn("poll failed", "repo", repo, "err", err)
				continue
			}
			for _, r := range runs {
				ingest(r)
			}
		}
	}

	sync(100)
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			sync(20)
		}
	}
}
