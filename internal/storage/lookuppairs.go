package storage

import (
	"context"
	"time"
)

// LookupPair is an address a peer may reach for a resource until a time,
// because the peer's own lookup answered it (ADR 0036, DA5).
type LookupPair struct {
	ResourceID string
	UserID     string
	Peer       string
	Addr       string
	Until      time.Time
}

// SaveLookupPairs replaces the kept pairs with these.
func (s *Store) SaveLookupPairs(ctx context.Context, pairs []LookupPair) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM lookup_pairs`); err != nil {
		return err
	}
	for _, p := range pairs {
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO lookup_pairs (resource_id, user_id, peer, addr, until) VALUES (?, ?, ?, ?, ?)`,
			p.ResourceID, p.UserID, p.Peer, p.Addr, p.Until.UnixMilli()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LookupPairs are the kept pairs whose time has not run out at now.
func (s *Store) LookupPairs(ctx context.Context, now time.Time) ([]LookupPair, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT resource_id, user_id, peer, addr, until FROM lookup_pairs WHERE until > ? ORDER BY resource_id, user_id, peer, addr`, now.UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LookupPair
	for rows.Next() {
		var p LookupPair
		var until int64
		if err := rows.Scan(&p.ResourceID, &p.UserID, &p.Peer, &p.Addr, &until); err != nil {
			return nil, err
		}
		p.Until = time.UnixMilli(until).UTC()
		out = append(out, p)
	}
	return out, rows.Err()
}
