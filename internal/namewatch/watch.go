// Package namewatch keeps DNS names resolved (ADR 0035, DD5): each name is
// asked again when its answer's TTL runs out, within bounds; a name that
// stops resolving keeps its last addresses for a while, then has none.
// The aliases of type fqdn and the WireGuard endpoints that are names use
// it. The lookup is given; the package asks nothing itself.
package namewatch

import (
	"context"
	"slices"
	"sort"
	"sync"
	"time"
)

// Lookup asks for a name's addresses and the TTL of the answer.
type Lookup func(ctx context.Context, name string) (addrs []string, ttl time.Duration, err error)

// Entry is what a name resolves to now.
type Entry struct {
	Addresses []string  `json:"addresses"`
	Resolved  time.Time `json:"resolved,omitzero"`
	Next      time.Time `json:"next,omitzero"`
	Error     string    `json:"error,omitempty"`
	// Expired: the name has not resolved for longer than Keep and its last
	// addresses were dropped.
	Expired bool `json:"expired,omitempty"`
}

// Result says what a round changed.
type Result struct {
	// Changed are the names whose addresses changed.
	Changed []string
	// Expired are the names whose last addresses were dropped this round.
	Expired []string
}

// Watcher keeps names resolved.
type Watcher struct {
	// Min and Max bound the TTL; Keep is how long the last addresses of a
	// name that stopped resolving are kept.
	Min, Max, Keep time.Duration
	Lookup         Lookup
	Now            func() time.Time

	mu    sync.Mutex
	names map[string]*Entry
}

// New is a watcher with the bounds of ADR 0035: 1 minute to 1 hour, kept
// for 24 hours.
func New(lookup Lookup) *Watcher {
	return &Watcher{Min: time.Minute, Max: time.Hour, Keep: 24 * time.Hour, Lookup: lookup}
}

func (w *Watcher) now() time.Time {
	if w.Now != nil {
		return w.Now()
	}
	return time.Now()
}

// Resolve asks the names that are due, forgets those not given, and says
// which changed.
func (w *Watcher) Resolve(ctx context.Context, names []string) Result {
	var res Result
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	w.mu.Lock()
	if w.names == nil {
		w.names = map[string]*Entry{}
	}
	for n := range w.names {
		if !want[n] {
			delete(w.names, n)
		}
	}
	var due []string
	now := w.now()
	for n := range want {
		e, ok := w.names[n]
		if !ok || !now.Before(e.Next) {
			due = append(due, n)
		}
		if !ok {
			w.names[n] = &Entry{}
		}
	}
	w.mu.Unlock()
	sort.Strings(due)
	for _, n := range due {
		addrs, ttl, err := w.Lookup(ctx, n)
		now := w.now()
		w.mu.Lock()
		e := w.names[n]
		old := e.Addresses
		if err != nil {
			e.Error = err.Error()
			e.Next = now.Add(w.Min)
			if len(e.Addresses) > 0 && now.Sub(e.Resolved) > w.Keep {
				e.Addresses, e.Expired = nil, true
				res.Expired = append(res.Expired, n)
			}
		} else {
			addrs = slices.Clone(addrs)
			sort.Strings(addrs)
			e.Addresses, e.Resolved, e.Error, e.Expired = slices.Compact(addrs), now, "", false
			e.Next = now.Add(min(max(ttl, w.Min), w.Max))
		}
		if !slices.Equal(old, e.Addresses) {
			res.Changed = append(res.Changed, n)
		}
		w.mu.Unlock()
	}
	return res
}

// Get is what a name resolves to now.
func (w *Watcher) Get(name string) (Entry, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	e, ok := w.names[name]
	if !ok {
		return Entry{}, false
	}
	return *e, true
}
