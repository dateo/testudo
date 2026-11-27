// Package bindings keeps who had an address when (§6.2 of
// docs/development/testing/journeys.md, ADR I6): the address ↔ device, host, user
// and MAC history that observations are resolved against, so traffic of
// an address that moved is still attributed to whoever had it at the
// time, never to whoever has it now.
//
// Sources report what they see now, each in a round (Report). A binding
// lasts while its source keeps reporting it; one the source no longer
// reports, or reports with another identity, is closed. Lookups take a
// time.
package bindings

import (
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Sources and their quality: what a source says is exact (a lease, a
// static host, an authentication) or derived (the inventory's evidence).
const (
	SourceHost     = "host"     // a host object of the model
	SourceDHCP     = "dhcp"     // a lease
	SourceIdentity = "identity" // the identity map (RADIUS, portal, directory)
	SourceVPN      = "vpn"      // a WireGuard peer's tunnel address
	SourceDevice   = "device"   // the inventory
)

// Quality of a resolution.
const (
	Exact   = "exact"
	Derived = "derived"
	Guessed = "guessed"
	Unknown = "unknown"
)

var quality = map[string]string{SourceHost: Exact, SourceDHCP: Exact, SourceIdentity: Exact, SourceVPN: Exact, SourceDevice: Derived}

// Binding is one source's word that an address belonged to someone from a
// time until a time (zero: still).
type Binding struct {
	Address  string    `json:"address"`
	Source   string    `json:"source"`
	DeviceID string    `json:"device_id,omitempty"`
	HostID   string    `json:"host_id,omitempty"`
	User     string    `json:"user,omitempty"`
	MAC      string    `json:"mac,omitempty"`
	From     time.Time `json:"from"`
	Until    time.Time `json:"until,omitzero"`
}

func (b Binding) same(o Binding) bool {
	return b.DeviceID == o.DeviceID && b.HostID == o.HostID && b.User == o.User && strings.EqualFold(b.MAC, o.MAC)
}

func (b Binding) at(t time.Time) bool {
	return !t.Before(b.From) && (b.Until.IsZero() || t.Before(b.Until))
}

// History is the bindings of every address. Safe for concurrent use.
type History struct {
	mu     sync.RWMutex
	byAddr map[string][]Binding // oldest first
	dirty  map[string]bool
}

// New is an empty history.
func New() *History { return &History{byAddr: map[string][]Binding{}, dirty: map[string]bool{}} }

// Report is one round of a source: every binding it sees now. Bindings it
// reported before and not now are closed at now; one whose identity
// changed is closed and a new one opened.
func (h *History) Report(source string, now time.Time, seen []Binding) {
	h.mu.Lock()
	defer h.mu.Unlock()
	cur := map[string]Binding{}
	for _, b := range seen {
		if b.Address == "" {
			continue
		}
		b.Source = source
		cur[b.Address] = b
	}
	// Close what the source no longer says, or says otherwise.
	for addr, list := range h.byAddr {
		for i := range list {
			b := &list[i]
			if b.Source != source || !b.Until.IsZero() {
				continue
			}
			if n, ok := cur[addr]; !ok || !n.same(*b) {
				b.Until = now
				h.dirty[addr] = true
			}
		}
	}
	// Open what is new.
	for addr, n := range cur {
		open := false
		for _, b := range h.byAddr[addr] {
			if b.Source == source && b.Until.IsZero() && b.same(n) {
				open = true
			}
		}
		if !open {
			n.From, n.Until = now, time.Time{}
			h.byAddr[addr] = append(h.byAddr[addr], n)
			h.dirty[addr] = true
		}
	}
}

// At is every binding of an address that held at t.
func (h *History) At(addr string, t time.Time) []Binding {
	h.mu.RLock()
	defer h.mu.RUnlock()
	var out []Binding
	for _, b := range h.byAddr[addr] {
		if b.at(t) {
			out = append(out, b)
		}
	}
	return out
}

// Resolution is who an address was at a time: the IDs the sources agree
// on, the best quality behind them, and the sources.
type Resolution struct {
	DeviceID string   `json:"device_id,omitempty"`
	HostID   string   `json:"host_id,omitempty"`
	User     string   `json:"user,omitempty"`
	MAC      string   `json:"mac,omitempty"`
	Quality  string   `json:"quality"`
	Sources  []string `json:"sources,omitempty"`
}

// Resolve is who addr was at t. Exact sources win over derived ones for
// each field; with nothing bound the quality is unknown.
func (h *History) Resolve(addr string, t time.Time) Resolution {
	bs := h.At(addr, t)
	if len(bs) == 0 {
		return Resolution{Quality: Unknown}
	}
	// Exact first, then derived; within a quality the newest.
	sort.SliceStable(bs, func(i, j int) bool {
		qi, qj := quality[bs[i].Source] == Exact, quality[bs[j].Source] == Exact
		if qi != qj {
			return qi
		}
		return bs[i].From.After(bs[j].From)
	})
	r := Resolution{Quality: quality[bs[0].Source]}
	if r.Quality == "" {
		r.Quality = Guessed
	}
	for _, b := range bs {
		if r.DeviceID == "" {
			r.DeviceID = b.DeviceID
		}
		if r.HostID == "" {
			r.HostID = b.HostID
		}
		if r.User == "" {
			r.User = b.User
		}
		if r.MAC == "" {
			r.MAC = b.MAC
		}
		if !slices.Contains(r.Sources, b.Source) {
			r.Sources = append(r.Sources, b.Source)
		}
	}
	return r
}

// Changes returns the addresses whose bindings changed since the last
// call, with all their bindings, for the store.
func (h *History) Changes() map[string][]Binding {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := map[string][]Binding{}
	for addr := range h.dirty {
		out[addr] = slices.Clone(h.byAddr[addr])
	}
	h.dirty = map[string]bool{}
	return out
}

// Load puts stored bindings back, at start.
func (h *History) Load(bs []Binding) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, b := range bs {
		h.byAddr[b.Address] = append(h.byAddr[b.Address], b)
	}
	for addr := range h.byAddr {
		sort.SliceStable(h.byAddr[addr], func(i, j int) bool { return h.byAddr[addr][i].From.Before(h.byAddr[addr][j].From) })
	}
}

// Prune drops bindings that ended before cut.
func (h *History) Prune(cut time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for addr, list := range h.byAddr {
		kept := slices.DeleteFunc(list, func(b Binding) bool { return !b.Until.IsZero() && b.Until.Before(cut) })
		if len(kept) != len(list) {
			h.dirty[addr] = true
		}
		if len(kept) == 0 {
			delete(h.byAddr, addr)
			continue
		}
		h.byAddr[addr] = kept
	}
}
