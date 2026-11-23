package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/noahzmr/testudo/internal/infra"
)

// Infrastructure discovery (ADR 0018): the newest record of every device
// polled, and what changed between polls, kept for InfraRetention.
const infraSchema = `
CREATE TABLE IF NOT EXISTS infra_devices (
    id TEXT PRIMARY KEY, address TEXT NOT NULL, polled_at INTEGER NOT NULL, data TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS infra_changes (
    ts INTEGER NOT NULL, device TEXT NOT NULL, name TEXT, kind TEXT NOT NULL, port TEXT,
    detail TEXT NOT NULL, severity TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS idx_infra_changes_ts ON infra_changes(ts);
CREATE INDEX IF NOT EXISTS idx_infra_changes_device ON infra_changes(device, ts);
`

// InfraRetention is how long changes, and devices no poll found any more,
// are kept.
const InfraRetention = 30 * 24 * time.Hour

// ErrNoInfraDevice is a device id the store does not know.
var ErrNoInfraDevice = errors.New("no such device")

// SaveInfraDevice keeps a device's newest record and returns the one it
// replaces (nil for a new device).
func (s *Store) SaveInfraDevice(ctx context.Context, d infra.Device) (*infra.Device, error) {
	prev, err := s.InfraDevice(ctx, d.ID)
	if errors.Is(err, ErrNoInfraDevice) {
		prev, err = nil, nil
	}
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO infra_devices (id, address, polled_at, data) VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET address = excluded.address, polled_at = excluded.polled_at, data = excluded.data`,
		d.ID, d.Address, d.PolledAt.UnixMilli(), string(raw))
	return prev, err
}

// InfraDevice is one device's newest record.
func (s *Store) InfraDevice(ctx context.Context, id string) (*infra.Device, error) {
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT data FROM infra_devices WHERE id = ?`, id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoInfraDevice
	}
	if err != nil {
		return nil, err
	}
	var d infra.Device
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return nil, err
	}
	return &d, nil
}

// InfraDevices are the newest records of every device, by address.
func (s *Store) InfraDevices(ctx context.Context) ([]infra.Device, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT data FROM infra_devices ORDER BY address`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []infra.Device
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var d infra.Device
		if json.Unmarshal([]byte(raw), &d) == nil {
			out = append(out, d)
		}
	}
	return out, rows.Err()
}

// AddInfraChanges records changes.
func (s *Store) AddInfraChanges(ctx context.Context, changes []infra.Change) error {
	for _, c := range changes {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO infra_changes (ts, device, name, kind, port, detail, severity) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			c.Time.UnixMilli(), c.Device, c.Name, c.Kind, c.Port, c.Detail, c.Severity); err != nil {
			return err
		}
	}
	return nil
}

// InfraChanges are the changes since a time, newest first; device ""
// means all devices.
func (s *Store) InfraChanges(ctx context.Context, since time.Time, device string, limit int) ([]infra.Change, error) {
	if limit <= 0 || limit > 5000 {
		limit = 500
	}
	q := `SELECT ts, device, name, kind, port, detail, severity FROM infra_changes WHERE ts >= ?`
	args := []any{since.UnixMilli()}
	if device != "" {
		q += ` AND device = ?`
		args = append(args, device)
	}
	q += ` ORDER BY ts DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []infra.Change
	for rows.Next() {
		var c infra.Change
		var ts int64
		var name, port sql.NullString
		if err := rows.Scan(&ts, &c.Device, &name, &c.Kind, &port, &c.Detail, &c.Severity); err != nil {
			return nil, err
		}
		c.Time, c.Name, c.Port = time.UnixMilli(ts).UTC(), name.String, port.String
		out = append(out, c)
	}
	return out, rows.Err()
}

// PruneInfra removes changes, and devices not polled, older than before.
func (s *Store) PruneInfra(ctx context.Context, before time.Time) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM infra_changes WHERE ts < ?`, before.UnixMilli()); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM infra_devices WHERE polled_at < ?`, before.UnixMilli())
	return err
}
