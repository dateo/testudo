package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Discovery scans (ADR 0012): each scan and the hosts it found, kept for
// ScanRetention, so a result can be looked at again and compared with the
// scan before it.
const scansSchema = `
CREATE TABLE IF NOT EXISTS scans (
    id TEXT PRIMARY KEY, started INTEGER NOT NULL, ended INTEGER, target TEXT NOT NULL,
    profile TEXT NOT NULL, ports TEXT, actor TEXT, state TEXT NOT NULL, error TEXT, hosts INTEGER, job TEXT);
CREATE INDEX IF NOT EXISTS idx_scans_started ON scans(started);
CREATE INDEX IF NOT EXISTS idx_scans_target ON scans(target, started);
CREATE TABLE IF NOT EXISTS scan_hosts (
    scan_id TEXT NOT NULL, ip TEXT NOT NULL, mac TEXT, hostname TEXT, vendor TEXT,
    ports TEXT, services TEXT, os TEXT, os_family TEXT NOT NULL DEFAULT '', os_accuracy INTEGER NOT NULL DEFAULT 0);
CREATE INDEX IF NOT EXISTS idx_scan_hosts ON scan_hosts(scan_id);
`

// ScanRetention is how long scans are kept.
const ScanRetention = 30 * 24 * time.Hour

// Scan is one scan.
type Scan struct {
	ID      string    `json:"id"`
	Started time.Time `json:"started"`
	Ended   time.Time `json:"ended,omitzero"`
	Target  string    `json:"target"`
	Profile string    `json:"profile"`
	Ports   string    `json:"ports,omitempty"`
	Actor   string    `json:"actor"`
	State   string    `json:"state"` // running, done, failed, cancelled
	Error   string    `json:"error,omitempty"`
	Hosts   int       `json:"hosts"`
	Job     string    `json:"job,omitempty"`
}

// ScanHost is one host a scan found.
type ScanHost struct {
	IP       string   `json:"ip"`
	MAC      string   `json:"mac,omitempty"`
	Hostname string   `json:"hostname,omitempty"`
	Vendor   string   `json:"vendor,omitempty"`
	Ports    []uint16 `json:"ports,omitempty"`
	Services []string `json:"services,omitempty"`
	OS       string   `json:"os,omitempty"`
	// OSFamily and OSAccuracy are nmap's class of the match ("Linux
	// 5.X") and its accuracy in percent.
	OSFamily   string `json:"os_family,omitempty"`
	OSAccuracy int    `json:"os_accuracy,omitempty"`
}

func msOrNull(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UnixMilli()
}

// SaveScan stores a scan, or its new state.
func (s *Store) SaveScan(ctx context.Context, sc Scan) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO scans (id, started, ended, target, profile, ports, actor, state, error, hosts, job)
		VALUES (?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET ended=excluded.ended, state=excluded.state,
		error=excluded.error, hosts=excluded.hosts, job=COALESCE(NULLIF(excluded.job, ''), scans.job)`,
		sc.ID, sc.Started.UnixMilli(), msOrNull(sc.Ended), sc.Target, sc.Profile, sc.Ports, sc.Actor, sc.State, sc.Error, sc.Hosts, sc.Job)
	return err
}

// SetScanJob names the job a scan runs as.
func (s *Store) SetScanJob(ctx context.Context, id, job string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE scans SET job = ? WHERE id = ?`, job, id)
	return err
}

// SaveScanHosts stores what a scan found, in place of what it had.
func (s *Store) SaveScanHosts(ctx context.Context, id string, hosts []ScanHost) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck
	if _, err := tx.ExecContext(ctx, `DELETE FROM scan_hosts WHERE scan_id = ?`, id); err != nil {
		return err
	}
	for _, h := range hosts {
		ports := make([]string, len(h.Ports))
		for i, p := range h.Ports {
			ports[i] = strconv.Itoa(int(p))
		}
		svc, _ := json.Marshal(h.Services)
		if _, err := tx.ExecContext(ctx, `INSERT INTO scan_hosts (scan_id, ip, mac, hostname, vendor, ports, services, os, os_family, os_accuracy) VALUES (?,?,?,?,?,?,?,?,?,?)`,
			id, h.IP, h.MAC, h.Hostname, h.Vendor, strings.Join(ports, ","), string(svc), h.OS, h.OSFamily, h.OSAccuracy); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func scanRow(sc interface{ Scan(...any) error }) (Scan, error) {
	var x Scan
	var started int64
	var ended, hosts sql.NullInt64
	var ports, actor, errS, job sql.NullString
	if err := sc.Scan(&x.ID, &started, &ended, &x.Target, &x.Profile, &ports, &actor, &x.State, &errS, &hosts, &job); err != nil {
		return x, err
	}
	x.Started = time.UnixMilli(started)
	if ended.Valid {
		x.Ended = time.UnixMilli(ended.Int64)
	}
	x.Ports, x.Actor, x.Error, x.Hosts, x.Job = ports.String, actor.String, errS.String, int(hosts.Int64), job.String
	return x, nil
}

const scanCols = `id, started, ended, target, profile, ports, actor, state, error, hosts, job`

// ListScans returns the newest scans.
func (s *Store) ListScans(ctx context.Context, limit int) ([]Scan, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+scanCols+` FROM scans ORDER BY started DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Scan
	for rows.Next() {
		x, err := scanRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// ErrNoScan is a scan this node does not keep.
var ErrNoScan = errors.New("no such scan")

// GetScan returns one scan.
func (s *Store) GetScan(ctx context.Context, id string) (Scan, error) {
	x, err := scanRow(s.db.QueryRowContext(ctx, `SELECT `+scanCols+` FROM scans WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return x, ErrNoScan
	}
	return x, err
}

// PreviousScan is the last finished scan of the same target before sc.
func (s *Store) PreviousScan(ctx context.Context, sc Scan) (Scan, error) {
	x, err := scanRow(s.db.QueryRowContext(ctx, `SELECT `+scanCols+` FROM scans WHERE target = ? AND started < ? AND state = 'done'
		ORDER BY started DESC LIMIT 1`, sc.Target, sc.Started.UnixMilli()))
	if errors.Is(err, sql.ErrNoRows) {
		return x, ErrNoScan
	}
	return x, err
}

// ScanHosts returns the hosts a scan found, by address.
func (s *Store) ScanHosts(ctx context.Context, id string) ([]ScanHost, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT ip, mac, hostname, vendor, ports, services, os, os_family, os_accuracy FROM scan_hosts WHERE scan_id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScanHost
	for rows.Next() {
		var h ScanHost
		var mac, hn, vendor, ports, svc, os sql.NullString
		if err := rows.Scan(&h.IP, &mac, &hn, &vendor, &ports, &svc, &os, &h.OSFamily, &h.OSAccuracy); err != nil {
			return nil, err
		}
		h.MAC, h.Hostname, h.Vendor, h.OS = mac.String, hn.String, vendor.String, os.String
		for _, p := range strings.Split(ports.String, ",") {
			if n, err := strconv.Atoi(p); err == nil {
				h.Ports = append(h.Ports, uint16(n))
			}
		}
		_ = json.Unmarshal([]byte(svc.String), &h.Services)
		out = append(out, h)
	}
	return out, rows.Err()
}

// PruneScans forgets scans started before t, with their hosts.
func (s *Store) PruneScans(ctx context.Context, before time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM scan_hosts WHERE scan_id IN (SELECT id FROM scans WHERE started < ?);
		DELETE FROM scans WHERE started < ?`, before.UnixMilli(), before.UnixMilli())
	return err
}

// ScansWithAddress lists the scans that found an address, newest first,
// with what they saw of it.
func (s *Store) ScansWithAddress(ctx context.Context, ip string, limit int) ([]Scan, []ScanHost, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+prefixed("s.", scanCols)+`, h.ip, h.mac, h.hostname, h.vendor, h.ports, h.services, h.os
		FROM scan_hosts h JOIN scans s ON s.id = h.scan_id WHERE h.ip = ? ORDER BY s.started DESC LIMIT ?`, ip, limit)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var scans []Scan
	var hosts []ScanHost
	for rows.Next() {
		var x Scan
		var h ScanHost
		var started int64
		var ended, n sql.NullInt64
		var ports, actor, errS, job, mac, hn, vendor, hp, svc, os sql.NullString
		if err := rows.Scan(&x.ID, &started, &ended, &x.Target, &x.Profile, &ports, &actor, &x.State, &errS, &n, &job,
			&h.IP, &mac, &hn, &vendor, &hp, &svc, &os); err != nil {
			return nil, nil, err
		}
		x.Started = time.UnixMilli(started)
		if ended.Valid {
			x.Ended = time.UnixMilli(ended.Int64)
		}
		x.Ports, x.Actor, x.Error, x.Hosts, x.Job = ports.String, actor.String, errS.String, int(n.Int64), job.String
		h.MAC, h.Hostname, h.Vendor, h.OS = mac.String, hn.String, vendor.String, os.String
		for _, p := range strings.Split(hp.String, ",") {
			if v, err := strconv.Atoi(p); err == nil {
				h.Ports = append(h.Ports, uint16(v))
			}
		}
		_ = json.Unmarshal([]byte(svc.String), &h.Services)
		scans, hosts = append(scans, x), append(hosts, h)
	}
	return scans, hosts, rows.Err()
}

func prefixed(p, cols string) string {
	parts := strings.Split(cols, ", ")
	for i := range parts {
		parts[i] = p + parts[i]
	}
	return strings.Join(parts, ", ")
}

// migrateScanHosts adds the columns scan hosts gained: nmap's OS class and
// accuracy (older rows keep ” and 0).
func migrateScanHosts(db *sql.DB) error {
	for _, c := range []struct{ name, ddl string }{
		{"os_family", "ALTER TABLE scan_hosts ADD COLUMN os_family TEXT NOT NULL DEFAULT ''"},
		{"os_accuracy", "ALTER TABLE scan_hosts ADD COLUMN os_accuracy INTEGER NOT NULL DEFAULT 0"},
	} {
		has, err := columnExists(db, "scan_hosts", c.name)
		if err != nil {
			return err
		}
		if !has {
			if _, err := db.Exec(c.ddl); err != nil {
				return fmt.Errorf("add scan_hosts %s: %w", c.name, err)
			}
		}
	}
	return nil
}
