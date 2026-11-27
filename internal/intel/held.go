package intel

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Held is a version of a source that the sanity bounds held back (ADR
// 0032, E3): its file is kept, the last one per source, until a good
// version comes or an operator accepts it.
type Held struct {
	At      time.Time    `json:"at"`
	Reason  string       `json:"reason"`
	Records int          `json:"records"`
	SHA256  string       `json:"sha256"`
	Types   map[Type]int `json:"types,omitempty"`
}

func (s *Store) heldPath(id string) string     { return filepath.Join(s.Dir, id, "held.jsonl.gz") }
func (s *Store) heldInfoPath(id string) string { return filepath.Join(s.Dir, id, "held.json") }

// holdBack keeps a held-back records file and what is known of it.
func (s *Store) holdBack(id, file string, h Held) {
	raw, err := json.Marshal(h)
	if err != nil {
		return
	}
	if err := os.Chmod(file, 0o600); err != nil {
		return
	}
	if err := os.Rename(file, s.heldPath(id)); err != nil {
		return
	}
	_ = os.WriteFile(s.heldInfoPath(id), raw, 0o600)
}

func (s *Store) dropHeld(id string) {
	_ = os.Remove(s.heldPath(id))
	_ = os.Remove(s.heldInfoPath(id))
}

// HeldBack is the version of a source held back, if there is one.
func (s *Store) HeldBack(id string) (Held, bool) {
	raw, err := os.ReadFile(s.heldInfoPath(id))
	if err != nil {
		return Held{}, false
	}
	var h Held
	if json.Unmarshal(raw, &h) != nil {
		return Held{}, false
	}
	if _, err := os.Stat(s.heldPath(id)); err != nil {
		return Held{}, false
	}
	return h, true
}

// ErrNothingHeld is a source with no held-back version.
var ErrNothingHeld = errors.New("intel: no version of this source is held back")

// AcceptHeld makes the held-back version of a source its records, as an
// operator decided (by, for the history). The caller audits it.
func (s *Store) AcceptHeld(src Source, by string) error {
	h, ok := s.HeldBack(src.ID)
	if !ok {
		return ErrNothingHeld
	}
	imp, ok := ImporterNamed(src.Importer)
	if !ok {
		return fmt.Errorf("intel: unknown importer %s", src.Importer)
	}
	f, err := os.Open(s.heldPath(src.ID))
	if err != nil {
		return err
	}
	b := newBuilder(src.ID, src.Name, imp.Kind, src.Priority)
	hdr, err := readRecords(f, func(r Record) error { b.add(r); return nil })
	f.Close()
	if err != nil {
		return err
	}
	t := b.done()
	s.mu.Lock()
	old := s.tables[src.ID]
	s.mu.Unlock()
	if old != nil {
		old = s.full(old) // before the held file takes the stub's place
	}
	if err := os.Rename(s.heldPath(src.ID), s.recordsPath(src.ID)); err != nil {
		return err
	}
	_ = os.Remove(s.heldInfoPath(src.ID))
	now := s.now()
	u := &Update{Result: ResultApplied, Reason: "held-back version accepted by " + by, Records: t.count, SHA256: h.SHA256, Types: h.Types}
	diff(old, t, u)
	s.mu.Lock()
	st := s.status[src.ID]
	st.Records, st.SHA256, st.Types, st.Meta, st.Updated, st.Error = t.count, h.SHA256, h.Types, hdr.Meta, now, ""
	s.tables[src.ID] = t
	s.status[src.ID] = st
	s.rebuildLocked()
	s.mu.Unlock()
	s.saveStatus(st)
	s.report(u, src, imp, now)
	return nil
}
