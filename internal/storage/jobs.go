package storage

import (
	"context"
	"encoding/json"

	"github.com/noahzmr/testudo/internal/jobs"
)

// The node's finished long tasks (internal/jobs), the last jobs.Keep of
// them, so the activity centre still shows them after a restart. The job
// is stored whole as JSON; nothing secret goes into a job.
const jobsSchema = `
CREATE TABLE IF NOT EXISTS jobs (
    id       TEXT    PRIMARY KEY,
    started  INTEGER NOT NULL,
    body     TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_jobs_started ON jobs(started);
`

// SaveJob stores a job and forgets the oldest beyond jobs.Keep.
func (s *Store) SaveJob(ctx context.Context, j jobs.Job) error {
	b, err := json.Marshal(j)
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO jobs (id, started, body) VALUES (?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET started = excluded.started, body = excluded.body`, j.ID, j.Started.UnixMilli(), string(b)); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM jobs WHERE id NOT IN (SELECT id FROM jobs ORDER BY started DESC LIMIT ?)`, jobs.Keep)
	return err
}

// ListJobs returns the newest stored jobs.
func (s *Store) ListJobs(ctx context.Context, limit int) ([]jobs.Job, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT body FROM jobs ORDER BY started DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []jobs.Job
	for rows.Next() {
		var body string
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		var j jobs.Job
		if json.Unmarshal([]byte(body), &j) == nil {
			out = append(out, j)
		}
	}
	return out, rows.Err()
}
