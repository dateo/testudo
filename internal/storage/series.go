package storage

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Series are the node's figures over time for the console's charts:
// throughput per interface, packets dropped per second, the connection
// table's fill. One row per figure, label and moment (unix milliseconds,
// like samples), recorded every 30 seconds and kept 15 days: long enough
// to draw a week next to the week before.
const seriesSchema = `
CREATE TABLE IF NOT EXISTS series (
    name   TEXT    NOT NULL,
    label  TEXT    NOT NULL DEFAULT '',
    ts     INTEGER NOT NULL,
    value  REAL    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_series_name_ts ON series(name, ts);
`

// SeriesPoint is one figure at one moment.
type SeriesPoint struct {
	Name  string
	Label string
	TS    time.Time
	Value float64
}

// SeriesLine is one label's points, [unix milliseconds, value], in time
// order; a bucket without data is absent, not zero.
type SeriesLine struct {
	Label  string       `json:"label"`
	Points [][2]float64 `json:"points"`
}

// SeriesRetention is how long series are kept.
const SeriesRetention = 15 * 24 * time.Hour

// AppendSeries stores points in one transaction.
func (s *Store) AppendSeries(ctx context.Context, pts []SeriesPoint) error {
	if len(pts) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO series (name, label, ts, value) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, p := range pts {
		if _, err := stmt.ExecContext(ctx, p.Name, p.Label, p.TS.UnixMilli(), p.Value); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PruneSeries drops points older than before.
func (s *Store) PruneSeries(ctx context.Context, before time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM series WHERE ts < ?`, before.UnixMilli())
	return err
}

// QuerySeries averages a series per label into buckets of step between
// from and to. A name of the form "sample:<kind>" reads the probes'
// samples of that kind instead (latency, packet_loss, dns), labelled by
// target, leaving out failed probes.
func (s *Store) QuerySeries(ctx context.Context, name string, from, to time.Time, step time.Duration) ([]SeriesLine, error) {
	if step < time.Second {
		return nil, errors.New("step must be at least a second")
	}
	if !to.After(from) {
		return nil, errors.New("the range ends before it starts")
	}
	if to.Sub(from)/step > 5000 {
		return nil, fmt.Errorf("%s in steps of %s is more than 5000 points", to.Sub(from), step)
	}
	ms := step.Milliseconds()
	q := `SELECT label, (ts / ?) * ? AS b, AVG(value) FROM series WHERE name = ? AND ts >= ? AND ts < ?
		GROUP BY label, b ORDER BY label, b`
	args := []any{ms, ms, name, from.UnixMilli(), to.UnixMilli()}
	if kind, ok := cutPrefix(name, "sample:"); ok {
		q = `SELECT COALESCE(label, ''), (ts / ?) * ? AS b, AVG(value) FROM samples
			WHERE kind = ? AND failed = 0 AND ts >= ? AND ts < ? GROUP BY label, b ORDER BY label, b`
		args[2] = kind
	}
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SeriesLine
	for rows.Next() {
		var label string
		var b int64
		var v float64
		if err := rows.Scan(&label, &b, &v); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].Label != label {
			out = append(out, SeriesLine{Label: label})
		}
		l := &out[len(out)-1]
		l.Points = append(l.Points, [2]float64{float64(b), v})
	}
	return out, rows.Err()
}

func cutPrefix(s, prefix string) (string, bool) { // strings.CutPrefix, which also wants a non-empty rest
	if len(s) > len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):], true
	}
	return "", false
}
