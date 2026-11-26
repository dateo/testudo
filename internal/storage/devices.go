package storage

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// DeviceRecord is a device of the inventory as it is stored: its
// evidence, history included, and the IDs folded into it
// (internal/discovery, evidence.go).
type DeviceRecord struct {
	ID        string
	FirstSeen time.Time
	LastSeen  time.Time
	Aliases   []string
	Evidence  []EvidenceRow
}

// EvidenceRow is one statement about a device.
type EvidenceRow struct {
	Attr, Value, Source, Reporter string
	First, Last, Until            time.Time
	Confidence                    int
}

// utcMS reads a stored instant in UTC, as the inventory keeps it.
func utcMS(v int64) time.Time { return fromMS(v).UTC() }

// SaveDevices writes the devices that changed, each replacing what was
// stored for it, and deletes the removed ones, in one transaction.
func (s *Store) SaveDevices(ctx context.Context, changed []DeviceRecord, removed []string) error {
	if len(changed) == 0 && len(removed) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	del := func(id string) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM device_evidence WHERE device_id = ?`, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM device_records WHERE id = ?`, id)
		return err
	}
	for _, id := range removed {
		if err := del(id); err != nil {
			return err
		}
	}
	ins, err := tx.PrepareContext(ctx, `INSERT INTO device_evidence
		(device_id, attr, value, source, reporter, first, last, until, confidence) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer ins.Close()
	for _, d := range changed {
		if err := del(d.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO device_records (id, first_seen, last_seen, aliases) VALUES (?, ?, ?, ?)`,
			d.ID, ms(d.FirstSeen), ms(d.LastSeen), strings.Join(d.Aliases, ",")); err != nil {
			return err
		}
		for _, e := range d.Evidence {
			if _, err := ins.ExecContext(ctx, d.ID, e.Attr, e.Value, e.Source, e.Reporter, ms(e.First), ms(e.Last), ms(e.Until), e.Confidence); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// LoadDevices reads the devices seen since a time, with their evidence.
func (s *Store) LoadDevices(ctx context.Context, since time.Time) ([]DeviceRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, first_seen, last_seen, aliases FROM device_records WHERE last_seen >= ?`, ms(since))
	if err != nil {
		return nil, err
	}
	byID := map[string]*DeviceRecord{}
	var order []string
	for rows.Next() {
		var d DeviceRecord
		var first, last int64
		var aliases string
		if err := rows.Scan(&d.ID, &first, &last, &aliases); err != nil {
			rows.Close()
			return nil, err
		}
		d.FirstSeen, d.LastSeen = utcMS(first), utcMS(last)
		if aliases != "" {
			d.Aliases = strings.Split(aliases, ",")
		}
		byID[d.ID] = &d
		order = append(order, d.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ev, err := s.db.QueryContext(ctx, `SELECT device_id, attr, value, source, reporter, first, last, until, confidence
		FROM device_evidence ORDER BY device_id, first`)
	if err != nil {
		return nil, err
	}
	defer ev.Close()
	for ev.Next() {
		var id string
		var e EvidenceRow
		var first, last, until int64
		var reporter sql.NullString
		if err := ev.Scan(&id, &e.Attr, &e.Value, &e.Source, &reporter, &first, &last, &until, &e.Confidence); err != nil {
			return nil, err
		}
		d := byID[id]
		if d == nil {
			continue
		}
		e.Reporter, e.First, e.Last, e.Until = reporter.String, utcMS(first), utcMS(last), utcMS(until)
		d.Evidence = append(d.Evidence, e)
	}
	if err := ev.Err(); err != nil {
		return nil, err
	}
	out := make([]DeviceRecord, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	return out, nil
}

// PruneDevices deletes the devices not seen since before and returns how
// many.
func (s *Store) PruneDevices(ctx context.Context, before time.Time) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	if _, err := tx.ExecContext(ctx, `DELETE FROM device_evidence WHERE device_id IN (SELECT id FROM device_records WHERE last_seen < ?)`, ms(before)); err != nil {
		return 0, err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM device_records WHERE last_seen < ?`, ms(before))
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), tx.Commit()
}
