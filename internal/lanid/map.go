// Package lanid knows which user is behind an address of the LAN: the
// switches and access points that authenticate users with 802.1X, and VPN
// concentrators, report sessions over RADIUS accounting; WireGuard peers
// name their user in the model. The packet filter fills identity aliases
// from this map, so rules can name users and groups instead of addresses.
package lanid

import (
	"encoding/json"
	"net/netip"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// SourcePortal marks an entry a captive portal made: a device that signed
// in there (its NAS is the portal's ID).
const SourcePortal = "portal"

// Entry is one address and the user behind it.
type Entry struct {
	Address string    `json:"address"`
	User    string    `json:"user"` // as reported
	Groups  []string  `json:"groups,omitempty"`
	Source  string    `json:"source"`        // radius, wireguard
	NAS     string    `json:"nas,omitempty"` // who reported it
	Session string    `json:"session,omitempty"`
	Updated time.Time `json:"updated"`
	// Since is when the address got this user; a renewal keeps it.
	Since time.Time `json:"since,omitzero"`
	// Expires is when the entry goes unless renewed; zero never.
	Expires time.Time `json:"expires,omitzero"`
	// Via names the HA partner that reported the entry to it; empty for
	// what this node learned itself.
	Via string `json:"via,omitempty"`
	// Ended marks a session that ended here (a sign-out): it goes to the
	// HA partner, which drops what it holds of the address from before.
	// It lets nobody through, and has expired already, so a partner that
	// does not know the mark drops it at its next expiry.
	Ended bool `json:"ended,omitempty"`
}

// endedKeep is how long an ended session is handed to the HA partner:
// longer than a session lasts, so a partner that comes back drops its own.
const endedKeep = 24 * time.Hour

// Normalize is the form user names are compared in: lower case, without a
// Windows domain (CORP\alice) or a realm (alice@corp.example).
func Normalize(user string) string {
	u := strings.ToLower(strings.TrimSpace(user))
	if i := strings.LastIndexByte(u, '\\'); i >= 0 {
		u = u[i+1:]
	}
	if i := strings.IndexByte(u, '@'); i > 0 {
		u = u[:i]
	}
	return u
}

// Map holds the entries by address.
type Map struct {
	// Path keeps the entries over a restart (0600); empty keeps nothing.
	Path string
	Now  func() time.Time

	mu      sync.Mutex
	byAddr  map[netip.Addr]Entry
	ended   map[netip.Addr]Entry // sessions that ended here, for the partner
	changed chan struct{}
}

// New loads the map kept at path.
func New(path string) *Map {
	m := &Map{Path: path, byAddr: map[netip.Addr]Entry{}, ended: map[netip.Addr]Entry{}, changed: make(chan struct{}, 1)}
	if raw, err := os.ReadFile(path); err == nil && path != "" {
		var list []Entry
		if json.Unmarshal(raw, &list) == nil {
			for _, e := range list {
				if a, err := netip.ParseAddr(e.Address); err == nil {
					m.byAddr[a] = e
				}
			}
		}
	}
	return m
}

func (m *Map) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

// Changed is signalled when who is behind an address changes.
func (m *Map) Changed() <-chan struct{} { return m.changed }

// changedLocked notes a change and keeps the map; m.mu is held.
func (m *Map) changedLocked() {
	select {
	case m.changed <- struct{}{}:
	default:
	}
	if m.Path == "" {
		return
	}
	list := m.listLocked()
	raw, _ := json.Marshal(list)
	tmp := m.Path + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) == nil {
		_ = os.Rename(tmp, m.Path)
	}
}

func same(a, b Entry) bool {
	return a.User == b.User && a.Source == b.Source && slices.Equal(a.Groups, b.Groups)
}

// Put records an entry; a renewal of the same user only moves its times.
func (m *Map) Put(e Entry) {
	a, err := netip.ParseAddr(e.Address)
	if err != nil {
		return
	}
	a = a.Unmap()
	e.Address = a.String()
	if e.Updated.IsZero() {
		e.Updated = m.now()
	}
	sort.Strings(e.Groups)
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.byAddr[a]
	switch {
	case ok && Normalize(old.User) == Normalize(e.User) && !old.Since.IsZero():
		e.Since = old.Since
	case e.Since.IsZero():
		e.Since = e.Updated
	}
	m.byAddr[a] = e
	delete(m.ended, a) // a new session after one that ended here
	if !ok || !same(old, e) {
		m.changedLocked()
	}
}

// Local returns the entries this node learned itself, by address: what it
// hands its HA partner.
func (m *Map) Local() []Entry {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Entry
	for _, e := range m.listLocked() {
		if e.Via == "" {
			out = append(out, e)
		}
	}
	now := m.now()
	for a, e := range m.ended {
		if now.Sub(e.Updated) > endedKeep {
			delete(m.ended, a)
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Address < out[j].Address })
	return out
}

// Merge takes what the HA partner from learned itself: it replaces what
// came from that partner before. An entry this node learned itself and
// that is not older stays.
func (m *Map) Merge(from string, entries []Entry) {
	m.mu.Lock()
	defer m.mu.Unlock()
	keep := map[netip.Addr]bool{}
	n := 0
	for _, e := range entries {
		a, err := netip.ParseAddr(e.Address)
		if err != nil || e.Via != "" {
			continue
		}
		a = a.Unmap()
		e.Address, e.Via = a.String(), from
		sort.Strings(e.Groups)
		old, ok := m.byAddr[a]
		if e.Ended {
			// The session ended on the partner: what this node holds of
			// the address from before goes, its own entry too.
			if ok && old.Updated.Before(e.Updated) {
				delete(m.byAddr, a)
				n++
			}
			continue
		}
		if t, gone := m.ended[a]; gone && !e.Updated.After(t.Updated) {
			continue // it ended here after the partner learned it
		}
		if ok && old.Via == "" && !old.Updated.Before(e.Updated) {
			continue
		}
		keep[a] = true
		m.byAddr[a] = e
		if !ok || !same(old, e) || old.Via != from {
			n++
		}
	}
	for a, e := range m.byAddr {
		if e.Via == from && !keep[a] {
			delete(m.byAddr, a)
			n++
		}
	}
	if n > 0 {
		m.changedLocked()
	}
}

// Remove drops the entry of addr when it is still user's (a stop that
// arrives after another user took the address changes nothing).
func (m *Map) Remove(addr, user string) {
	a, err := netip.ParseAddr(addr)
	if err != nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if e, ok := m.byAddr[a.Unmap()]; ok && Normalize(e.User) == Normalize(user) {
		delete(m.byAddr, a.Unmap())
		m.changedLocked()
	}
}

// End ends the session of addr when it is still user's, wherever it was
// learned: it goes here, and the HA partner, which may hold an entry of
// its own for the address (the device signed in there before a failover),
// drops that one when it gets the end.
func (m *Map) End(addr, user string) {
	a, err := netip.ParseAddr(addr)
	if err != nil {
		return
	}
	a = a.Unmap()
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.byAddr[a]
	if !ok || Normalize(e.User) != Normalize(user) {
		return
	}
	delete(m.byAddr, a)
	now := m.now()
	m.ended[a] = Entry{Address: a.String(), User: e.User, Source: e.Source, NAS: e.NAS, Updated: now, Expires: now, Ended: true}
	m.changedLocked()
}

// RemoveNAS drops what one reporter said: it restarted or went away.
func (m *Map) RemoveNAS(source, nas string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for a, e := range m.byAddr {
		if e.Source == source && e.NAS == nas {
			delete(m.byAddr, a)
			n++
		}
	}
	if n > 0 {
		m.changedLocked()
	}
}

// Expire drops entries that were not renewed in time.
func (m *Map) Expire() {
	now := m.now()
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for a, e := range m.byAddr {
		if !e.Expires.IsZero() && now.After(e.Expires) {
			delete(m.byAddr, a)
			n++
		}
	}
	if n > 0 {
		m.changedLocked()
	}
}

// Lookup returns who is behind addr.
func (m *Map) Lookup(addr netip.Addr) (Entry, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.byAddr[addr.Unmap()]
	return e, ok
}

func (m *Map) listLocked() []Entry {
	out := make([]Entry, 0, len(m.byAddr))
	for _, e := range m.byAddr {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Address < out[j].Address })
	return out
}

// List returns every entry, by address.
func (m *Map) List() []Entry {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.listLocked()
}
