package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/noahzmr/testudo/internal/intel"
)

// The history of external data (ADR 0032, E3): one row per update of a
// source that read a version, the added and removed entries of lists, and
// for reference sources the per-country and per-AS summary with moves.
const extdataSchema = `
CREATE TABLE IF NOT EXISTS extdata_update (
    id INTEGER PRIMARY KEY AUTOINCREMENT, source TEXT NOT NULL, name TEXT NOT NULL, kind TEXT NOT NULL,
    at INTEGER NOT NULL, result TEXT NOT NULL, reason TEXT, sha256 TEXT, records INTEGER NOT NULL,
    types TEXT, added INTEGER NOT NULL, removed INTEGER NOT NULL, truncated INTEGER NOT NULL,
    by_facet TEXT, areas TEXT, moves TEXT);
CREATE INDEX IF NOT EXISTS idx_extdata_update_source ON extdata_update(source, at);
CREATE INDEX IF NOT EXISTS idx_extdata_update_at ON extdata_update(at);
CREATE TABLE IF NOT EXISTS extdata_change (
    update_id INTEGER NOT NULL, op TEXT NOT NULL, type TEXT NOT NULL, value TEXT NOT NULL, facet TEXT);
CREATE INDEX IF NOT EXISTS idx_extdata_change_update ON extdata_change(update_id);
`

// ExtDataRetention is how long the history is kept.
const ExtDataRetention = 90 * 24 * time.Hour

// ExtUpdate is an update as kept: its ID, and without its changes when
// listed.
type ExtUpdate struct {
	ID int64 `json:"id"`
	intel.Update
}

// ErrNoExtUpdate is an update ID the store does not know.
var ErrNoExtUpdate = errors.New("no such update")

func jsonOrNull(v any, empty bool) any {
	if empty {
		return nil
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// SaveExtUpdate keeps an update and its changes.
func (s *Store) SaveExtUpdate(ctx context.Context, u intel.Update) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO extdata_update (source, name, kind, at, result, reason, sha256, records, types,
		added, removed, truncated, by_facet, areas, moves) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.Source, u.Name, string(u.Kind), u.At.UnixMilli(), u.Result, u.Reason, u.SHA256, u.Records,
		jsonOrNull(u.Types, len(u.Types) == 0), u.Added, u.Removed, u.Truncated,
		jsonOrNull(u.ByFacet, len(u.ByFacet) == 0), jsonOrNull(u.Areas, len(u.Areas) == 0), jsonOrNull(u.Moves, len(u.Moves) == 0))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if len(u.Changes) > 0 {
		st, err := tx.PrepareContext(ctx, `INSERT INTO extdata_change (update_id, op, type, value, facet) VALUES (?, ?, ?, ?, ?)`)
		if err != nil {
			return 0, err
		}
		defer st.Close()
		for _, c := range u.Changes {
			if _, err := st.ExecContext(ctx, id, c.Op, string(c.Type), c.Value, c.Facet); err != nil {
				return 0, err
			}
		}
	}
	return id, tx.Commit()
}

const extUpdateCols = `id, source, name, kind, at, result, reason, sha256, records, types, added, removed, truncated, by_facet, areas, moves`

func scanExtUpdate(sc interface{ Scan(...any) error }) (ExtUpdate, error) {
	var u ExtUpdate
	var kind string
	var at int64
	var reason, sha, types, byFacet, areas, moves sql.NullString
	if err := sc.Scan(&u.ID, &u.Source, &u.Name, &kind, &at, &u.Result, &reason, &sha, &u.Records, &types,
		&u.Added, &u.Removed, &u.Truncated, &byFacet, &areas, &moves); err != nil {
		return u, err
	}
	u.Kind, u.At, u.Reason, u.SHA256 = intel.Kind(kind), time.UnixMilli(at).UTC(), reason.String, sha.String
	for _, f := range []struct {
		s sql.NullString
		v any
	}{{types, &u.Types}, {byFacet, &u.ByFacet}, {areas, &u.Areas}, {moves, &u.Moves}} {
		if f.s.Valid && f.s.String != "" {
			_ = json.Unmarshal([]byte(f.s.String), f.v)
		}
	}
	return u, nil
}

// ExtUpdates are a source's updates, newest first, without their changes.
func (s *Store) ExtUpdates(ctx context.Context, source string, limit int) ([]ExtUpdate, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+extUpdateCols+` FROM extdata_update WHERE source = ? ORDER BY at DESC, id DESC LIMIT ?`, source, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExtUpdate
	for rows.Next() {
		u, err := scanExtUpdate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// ExtUpdate is one update with its changes.
func (s *Store) ExtUpdate(ctx context.Context, id int64) (ExtUpdate, error) {
	u, err := scanExtUpdate(s.db.QueryRowContext(ctx, `SELECT `+extUpdateCols+` FROM extdata_update WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrNoExtUpdate
	}
	if err != nil {
		return u, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT op, type, value, facet FROM extdata_change WHERE update_id = ? ORDER BY rowid`, id)
	if err != nil {
		return u, err
	}
	defer rows.Close()
	for rows.Next() {
		var c intel.Change
		var typ string
		var facet sql.NullString
		if err := rows.Scan(&c.Op, &typ, &c.Value, &facet); err != nil {
			return u, err
		}
		c.Type, c.Facet = intel.Type(typ), facet.String
		u.Changes = append(u.Changes, c)
	}
	return u, rows.Err()
}

// PruneExtData drops the history older than ExtDataRetention.
func (s *Store) PruneExtData(ctx context.Context, now time.Time) error {
	before := now.Add(-ExtDataRetention).UnixMilli()
	if _, err := s.db.ExecContext(ctx, `DELETE FROM extdata_change WHERE update_id IN (SELECT id FROM extdata_update WHERE at < ?)`, before); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM extdata_update WHERE at < ?`, before)
	return err
}

// The matches of external data per object and day (ADR 0032, E7): how
// often traffic to or from a data object's addresses or names was blocked,
// allowed, refused by DNS filtering or dropped early, and who counted it.
const extmatchSchema = `
CREATE TABLE IF NOT EXISTS extdata_match (
    key TEXT NOT NULL, day TEXT NOT NULL, source TEXT NOT NULL,
    blocked INTEGER NOT NULL DEFAULT 0, allowed INTEGER NOT NULL DEFAULT 0,
    dns_blocked INTEGER NOT NULL DEFAULT 0, early_dropped INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (key, day, source));
CREATE INDEX IF NOT EXISTS idx_extdata_match_day ON extdata_match(day);
`

// ExtMatch is a day's counts of one key from one counter.
type ExtMatch struct {
	Key          string `json:"key"`
	Day          string `json:"day"`    // YYYY-MM-DD, UTC
	Source       string `json:"source"` // flows, firewall_log, dns, early_drop
	Blocked      int64  `json:"blocked"`
	Allowed      int64  `json:"allowed"`
	DNSBlocked   int64  `json:"dns_blocked"`
	EarlyDropped int64  `json:"early_dropped"`
}

// AddExtMatches adds counts to the days they belong to.
func (s *Store) AddExtMatches(ctx context.Context, ms []ExtMatch) error {
	if len(ms) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	st, err := tx.PrepareContext(ctx, `INSERT INTO extdata_match (key, day, source, blocked, allowed, dns_blocked, early_dropped)
		VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT(key, day, source) DO UPDATE SET
		blocked = blocked + excluded.blocked, allowed = allowed + excluded.allowed,
		dns_blocked = dns_blocked + excluded.dns_blocked, early_dropped = early_dropped + excluded.early_dropped`)
	if err != nil {
		return err
	}
	defer st.Close()
	for _, m := range ms {
		if _, err := st.ExecContext(ctx, m.Key, m.Day, m.Source, m.Blocked, m.Allowed, m.DNSBlocked, m.EarlyDropped); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ExtMatches are a key's counts from a day on, oldest first.
func (s *Store) ExtMatches(ctx context.Context, key, from string) ([]ExtMatch, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key, day, source, blocked, allowed, dns_blocked, early_dropped FROM extdata_match
		WHERE key = ? AND day >= ? ORDER BY day, source`, key, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExtMatch
	for rows.Next() {
		var m ExtMatch
		if err := rows.Scan(&m.Key, &m.Day, &m.Source, &m.Blocked, &m.Allowed, &m.DNSBlocked, &m.EarlyDropped); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// PruneExtMatches drops counts older than ExtDataRetention.
func (s *Store) PruneExtMatches(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM extdata_match WHERE day < ?`, now.Add(-ExtDataRetention).UTC().Format("2006-01-02"))
	return err
}
