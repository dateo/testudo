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
CREATE TABLE IF NOT EXISTS infra_macs (
    device TEXT NOT NULL, mac TEXT NOT NULL, vlan INTEGER NOT NULL, port INTEGER NOT NULL,
    first_seen INTEGER NOT NULL, last_seen INTEGER NOT NULL, PRIMARY KEY (device, mac, vlan));
CREATE INDEX IF NOT EXISTS idx_infra_macs_mac ON infra_macs(mac);
`

// InfraRetention is how long changes are kept (network devices ADR N5).
const InfraRetention = 90 * 24 * time.Hour

// InfraDeviceRetention is how long a device no read found any more, and a
// MAC no device learned any more, are kept.
const InfraDeviceRetention = 30 * 24 * time.Hour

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
func (s *Store) PruneInfra(ctx context.Context, now time.Time) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM infra_changes WHERE ts < ?`, now.Add(-InfraRetention).UnixMilli()); err != nil {
		return err
	}
	old := now.Add(-InfraDeviceRetention).UnixMilli()
	if _, err := s.db.ExecContext(ctx, `DELETE FROM infra_macs WHERE last_seen < ?`, old); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM infra_devices WHERE polled_at < ?`, old)
	return err
}

// MACSeen is a MAC a device learned: on which port, in which VLAN, since
// when, until when.
type MACSeen struct {
	Device    string    `json:"device"`
	MAC       string    `json:"mac"`
	VLAN      int       `json:"vlan"`
	Port      int       `json:"port"` // ifIndex
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
}

// MACMove is a MAC that a device now learns on another port than before.
type MACMove struct {
	MAC      string `json:"mac"`
	VLAN     int    `json:"vlan"`
	FromPort int    `json:"from_port"`
	ToPort   int    `json:"to_port"`
}

// SeeMACs records a device's forwarding table at now: a new MAC gets its
// first seen, a known one its last seen; one on another port than before
// is a move (and starts again on its new port).
func (s *Store) SeeMACs(ctx context.Context, device string, fdb []infra.FDBEntry, now time.Time) ([]MACMove, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var moves []MACMove
	ms := now.UnixMilli()
	for _, e := range fdb {
		if e.Status == "self" || e.Status == "mgmt" || e.IfIndex == 0 {
			continue
		}
		var port int
		err := tx.QueryRowContext(ctx, `SELECT port FROM infra_macs WHERE device = ? AND mac = ? AND vlan = ?`, device, e.MAC, e.VLAN).Scan(&port)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			_, err = tx.ExecContext(ctx, `INSERT INTO infra_macs (device, mac, vlan, port, first_seen, last_seen) VALUES (?, ?, ?, ?, ?, ?)`,
				device, e.MAC, e.VLAN, e.IfIndex, ms, ms)
		case err != nil:
		case port != e.IfIndex:
			moves = append(moves, MACMove{MAC: e.MAC, VLAN: e.VLAN, FromPort: port, ToPort: e.IfIndex})
			_, err = tx.ExecContext(ctx, `UPDATE infra_macs SET port = ?, first_seen = ?, last_seen = ? WHERE device = ? AND mac = ? AND vlan = ?`,
				e.IfIndex, ms, ms, device, e.MAC, e.VLAN)
		default:
			_, err = tx.ExecContext(ctx, `UPDATE infra_macs SET last_seen = ? WHERE device = ? AND mac = ? AND vlan = ?`, ms, device, e.MAC, e.VLAN)
		}
		if err != nil {
			return nil, err
		}
	}
	return moves, tx.Commit()
}

// MACs lists what a device learned (device ""), or where a MAC was seen
// (mac set), newest first.
func (s *Store) MACs(ctx context.Context, device, mac string) ([]MACSeen, error) {
	q := `SELECT device, mac, vlan, port, first_seen, last_seen FROM infra_macs WHERE 1=1`
	var args []any
	if device != "" {
		q += ` AND device = ?`
		args = append(args, device)
	}
	if mac != "" {
		q += ` AND mac = ?`
		args = append(args, mac)
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY last_seen DESC, mac`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MACSeen
	for rows.Next() {
		var m MACSeen
		var first, last int64
		if err := rows.Scan(&m.Device, &m.MAC, &m.VLAN, &m.Port, &first, &last); err != nil {
			return nil, err
		}
		m.FirstSeen, m.LastSeen = time.UnixMilli(first).UTC(), time.UnixMilli(last).UTC()
		out = append(out, m)
	}
	return out, rows.Err()
}
