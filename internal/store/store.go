// Package store keeps workflow runs in SQLite.
package store

import (
	"context"
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

// Run is one GitHub Actions workflow run.
type Run struct {
	ID         int64     `json:"id"`
	Repo       string    `json:"repo"`
	Workflow   string    `json:"workflow"`
	Branch     string    `json:"branch"`
	Event      string    `json:"event"`
	Status     string    `json:"status"`     // queued, in_progress, completed
	Conclusion string    `json:"conclusion"` // success, failure, cancelled, skipped or empty
	SHA        string    `json:"sha"`
	Message    string    `json:"message"`
	Actor      string    `json:"actor"`
	RunNumber  int       `json:"runNumber"`
	URL        string    `json:"url"`
	CommitAt   time.Time `json:"commitAt"`
	StartedAt  time.Time `json:"startedAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// Done is true once the run has a final result.
func (r Run) Done() bool { return r.Status == "completed" }

// Duration of a finished run.
func (r Run) Duration() time.Duration { return r.UpdatedAt.Sub(r.StartedAt) }

const schema = `
CREATE TABLE IF NOT EXISTS runs (
  id INTEGER PRIMARY KEY,
  repo TEXT NOT NULL, workflow TEXT NOT NULL, branch TEXT, event TEXT,
  status TEXT NOT NULL, conclusion TEXT, sha TEXT, message TEXT, actor TEXT,
  run_number INTEGER, url TEXT,
  commit_at INTEGER, started_at INTEGER NOT NULL, updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS runs_started ON runs(started_at DESC);
CREATE INDEX IF NOT EXISTS runs_repo ON runs(repo, started_at DESC);`

type Store struct{ db *sql.DB }

// Open uses a file, or memory when path is ":memory:".
func Open(path string) (*Store, error) {
	dsn := path
	if path != ":memory:" {
		dsn += "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite has one writer; one connection also keeps :memory: shared.
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Upsert saves a run. It returns false when nothing newer was stored,
// so the live feed only hears about real changes.
func (s *Store) Upsert(ctx context.Context, r Run) (bool, error) {
	res, err := s.db.ExecContext(ctx, `
INSERT INTO runs (id, repo, workflow, branch, event, status, conclusion, sha, message, actor, run_number, url, commit_at, started_at, updated_at)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET
  status=excluded.status, conclusion=excluded.conclusion, updated_at=excluded.updated_at,
  started_at=excluded.started_at, message=excluded.message, commit_at=excluded.commit_at
WHERE excluded.updated_at > runs.updated_at
   OR (excluded.updated_at = runs.updated_at AND excluded.status != runs.status)`,
		r.ID, r.Repo, r.Workflow, r.Branch, r.Event, r.Status, r.Conclusion, r.SHA, r.Message, r.Actor,
		r.RunNumber, r.URL, unix(r.CommitAt), r.StartedAt.Unix(), r.UpdatedAt.Unix())
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// List returns the newest runs, optionally for one repo.
func (s *Store) List(ctx context.Context, repo string, limit int) ([]Run, error) {
	q := `SELECT * FROM runs WHERE (? = '' OR repo = ?) ORDER BY started_at DESC LIMIT ?`
	return s.query(ctx, q, repo, repo, limit)
}

// Since returns every run started after t, oldest first.
func (s *Store) Since(ctx context.Context, t time.Time) ([]Run, error) {
	return s.query(ctx, `SELECT * FROM runs WHERE started_at >= ? ORDER BY started_at ASC`, t.Unix())
}

func (s *Store) query(ctx context.Context, q string, args ...any) ([]Run, error) {
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Run
	for rows.Next() {
		var r Run
		var commit, started, updated int64
		var branch, event, conclusion, sha, msg, actor, url sql.NullString
		var num sql.NullInt64
		if err := rows.Scan(&r.ID, &r.Repo, &r.Workflow, &branch, &event, &r.Status, &conclusion,
			&sha, &msg, &actor, &num, &url, &commit, &started, &updated); err != nil {
			return nil, err
		}
		r.Branch, r.Event, r.Conclusion = branch.String, event.String, conclusion.String
		r.SHA, r.Message, r.Actor, r.URL = sha.String, msg.String, actor.String, url.String
		r.RunNumber = int(num.Int64)
		r.CommitAt, r.StartedAt, r.UpdatedAt = fromUnix(commit), fromUnix(started), fromUnix(updated)
		out = append(out, r)
	}
	return out, rows.Err()
}

func unix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func fromUnix(n int64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(n, 0).UTC()
}
