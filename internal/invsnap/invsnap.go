// Package invsnap keeps hourly snapshots of the inventory-like state the
// overviews compare over time (ADR O4, docs/development/design-system/dashboards/
// adr-overviews.md): devices, neighbours, tunnels, intel feeds,
// certificates, listening services, destination countries and networks.
// A snapshot is one compressed JSON file per hour; 30 days are kept. Diff
// answers what is new, gone and changed between a moment and now.
package invsnap

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Retention is how long snapshots are kept.
const Retention = 30 * 24 * time.Hour

// Item is one thing of one kind: what it is called, a line about it (its
// address, its records, its expiry), and where it leads.
type Item struct {
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
	Href   string `json:"href,omitempty"`
}

// Snapshot is the inventory at one moment: kind -> key -> item.
type Snapshot struct {
	At    time.Time                  `json:"at"`
	Items map[string]map[string]Item `json:"items"`
}

// Add puts an item of a kind into the snapshot.
func (s *Snapshot) Add(kind, key string, it Item) {
	if s.Items == nil {
		s.Items = map[string]map[string]Item{}
	}
	if s.Items[kind] == nil {
		s.Items[kind] = map[string]Item{}
	}
	s.Items[kind][key] = it
}

// Store keeps snapshots in a directory.
type Store struct{ dir string }

// Open opens (and creates) the store.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

func (st *Store) file(at time.Time) string {
	return filepath.Join(st.dir, strconv.FormatInt(at.Unix(), 10)+".json.gz")
}

// Save writes a snapshot and drops the ones older than Retention.
func (st *Store) Save(s Snapshot) error {
	tmp := st.file(s.At) + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return err
	}
	zw := gzip.NewWriter(f)
	err = json.NewEncoder(zw).Encode(s)
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, st.file(s.At)); err != nil {
		return err
	}
	return st.prune(s.At.Add(-Retention))
}

// times lists the snapshots' moments, oldest first.
func (st *Store) times() ([]time.Time, error) {
	ents, err := os.ReadDir(st.dir)
	if err != nil {
		return nil, err
	}
	var out []time.Time
	for _, e := range ents {
		n, ok := strings.CutSuffix(e.Name(), ".json.gz")
		if !ok {
			continue
		}
		if sec, err := strconv.ParseInt(n, 10, 64); err == nil {
			out = append(out, time.Unix(sec, 0))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out, nil
}

func (st *Store) prune(before time.Time) error {
	ts, err := st.times()
	if err != nil {
		return err
	}
	for _, t := range ts {
		if t.Before(before) {
			_ = os.Remove(st.file(t))
		}
	}
	return nil
}

// ErrNone says no snapshot is kept yet.
var ErrNone = errors.New("invsnap: no snapshot yet")

// At answers the newest snapshot taken at or before t, or the oldest kept
// when t lies before every snapshot (then reachesBack is true: the diff
// reaches back only so far).
func (st *Store) At(t time.Time) (s Snapshot, reachesBack bool, err error) {
	ts, err := st.times()
	if err != nil {
		return Snapshot{}, false, err
	}
	if len(ts) == 0 {
		return Snapshot{}, false, ErrNone
	}
	pick := ts[0]
	reachesBack = t.Before(ts[0])
	for _, x := range ts {
		if !x.After(t) {
			pick = x
		}
	}
	f, err := os.Open(st.file(pick))
	if err != nil {
		return Snapshot{}, false, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return Snapshot{}, false, err
	}
	defer zr.Close()
	if err := json.NewDecoder(zr).Decode(&s); err != nil {
		return Snapshot{}, false, fmt.Errorf("invsnap: %w", err)
	}
	return s, reachesBack, nil
}

// Latest is the moment of the newest snapshot (zero without one).
func (st *Store) Latest() time.Time {
	ts, err := st.times()
	if err != nil || len(ts) == 0 {
		return time.Time{}
	}
	return ts[len(ts)-1]
}

// Entry is one difference.
type Entry struct {
	Kind   string `json:"kind"`
	Key    string `json:"key"`
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
	Was    string `json:"was,omitempty"`
	Href   string `json:"href,omitempty"`
}

// Changes are what differs between two snapshots.
type Changes struct {
	Since   time.Time `json:"since"`
	New     []Entry   `json:"new"`
	Gone    []Entry   `json:"gone"`
	Changed []Entry   `json:"changed"`
}

// Diff answers what is new, gone and changed from old to cur, every list
// in a stable order (kind, then label).
func Diff(old, cur Snapshot) Changes {
	c := Changes{Since: old.At, New: []Entry{}, Gone: []Entry{}, Changed: []Entry{}}
	kinds := map[string]bool{}
	for k := range old.Items {
		kinds[k] = true
	}
	for k := range cur.Items {
		kinds[k] = true
	}
	for kind := range kinds {
		was, now := old.Items[kind], cur.Items[kind]
		for key, it := range now {
			prev, ok := was[key]
			switch {
			case !ok:
				c.New = append(c.New, Entry{Kind: kind, Key: key, Label: it.Label, Detail: it.Detail, Href: it.Href})
			case prev.Detail != it.Detail:
				c.Changed = append(c.Changed, Entry{Kind: kind, Key: key, Label: it.Label, Detail: it.Detail, Was: prev.Detail, Href: it.Href})
			}
		}
		for key, it := range was {
			if _, ok := now[key]; !ok {
				c.Gone = append(c.Gone, Entry{Kind: kind, Key: key, Label: it.Label, Detail: it.Detail, Href: it.Href})
			}
		}
	}
	for _, l := range [][]Entry{c.New, c.Gone, c.Changed} {
		sort.Slice(l, func(i, j int) bool {
			if l[i].Kind != l[j].Kind {
				return l[i].Kind < l[j].Kind
			}
			return l[i].Label < l[j].Label
		})
	}
	return c
}
