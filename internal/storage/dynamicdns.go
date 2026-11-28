package storage

import (
	"context"
	"time"
)

// DynamicDNSStates are the kept states of the dynamic DNS entries, by
// entry id, as the runner wrote them (JSON).
func (s *Store) DynamicDNSStates(ctx context.Context) (map[string][]byte, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT entry_id, state FROM dynamic_dns_state`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]byte{}
	for rows.Next() {
		var id, st string
		if err := rows.Scan(&id, &st); err != nil {
			return nil, err
		}
		out[id] = []byte(st)
	}
	return out, rows.Err()
}

// SaveDynamicDNSState keeps an entry's state.
func (s *Store) SaveDynamicDNSState(ctx context.Context, id string, state []byte) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO dynamic_dns_state (entry_id, state, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(entry_id) DO UPDATE SET state = excluded.state, updated_at = excluded.updated_at`, id, string(state), time.Now().UnixMilli())
	return err
}

// DeleteDynamicDNSState drops the state of an entry that is gone.
func (s *Store) DeleteDynamicDNSState(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM dynamic_dns_state WHERE entry_id = ?`, id)
	return err
}
