package storage

import (
	"context"
	"time"

	"github.com/noahzmr/testudo/internal/bindings"
)

// SaveBindings replaces the stored bindings of each address given, in one
// transaction (an address with none left is cleared).
func (s *Store) SaveBindings(ctx context.Context, byAddr map[string][]bindings.Binding) error {
	if len(byAddr) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	ins, err := tx.PrepareContext(ctx, `INSERT INTO address_bindings (address, source, device_id, host_id, user_name, mac, since, until) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer ins.Close()
	for addr, bs := range byAddr {
		if _, err := tx.ExecContext(ctx, `DELETE FROM address_bindings WHERE address = ?`, addr); err != nil {
			return err
		}
		for _, b := range bs {
			if _, err := ins.ExecContext(ctx, addr, b.Source, b.DeviceID, b.HostID, b.User, b.MAC, ms(b.From), ms(b.Until)); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// LoadBindings reads the bindings that held at some time since.
func (s *Store) LoadBindings(ctx context.Context, since time.Time) ([]bindings.Binding, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT address, source, device_id, host_id, user_name, mac, since, until FROM address_bindings
		WHERE until = 0 OR until >= ? ORDER BY since`, ms(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []bindings.Binding
	for rows.Next() {
		var b bindings.Binding
		var from, until int64
		if err := rows.Scan(&b.Address, &b.Source, &b.DeviceID, &b.HostID, &b.User, &b.MAC, &from, &until); err != nil {
			return nil, err
		}
		b.From, b.Until = utcMS(from), utcMS(until)
		out = append(out, b)
	}
	return out, rows.Err()
}
