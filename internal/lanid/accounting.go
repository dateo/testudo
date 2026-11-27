package lanid

import (
	"context"
	"sync"
	"time"
)

// Sources of entries that RADIUS accounting reports. FreeRADIUS takes all
// RADIUS traffic (docs/decisions/0026-nac.md R9) and hands each report to
// Testudo's decision API, which applies it here.
const (
	// SourceRADIUS: a client that only reports accounting (a VPN
	// concentrator, a switch outside network access).
	SourceRADIUS = "radius"
	// Source8021X and SourceMAB: sessions network access decided.
	Source8021X = "802.1X"
	SourceMAB   = "MAB"
)

// Report is one accounting report.
type Report struct {
	// Status is Start, Interim-Update, Stop, Accounting-On or
	// Accounting-Off.
	Status  string
	User    string
	Addrs   []string // framed addresses (IPv4 and IPv6)
	NAS     string   // who reported it
	Session string
	// Interval is the report's Acct-Interim-Interval.
	Interval time.Duration
	// Groups the report carries (Class or Filter-Id, when the client is
	// set to read them); empty asks Lookup.
	Groups []string
	Source string
}

// Accounting applies accounting reports to the map.
type Accounting struct {
	Map *Map

	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	groups []string
	at     time.Time
}

const groupCacheTTL = 10 * time.Minute

// Apply takes one report. ttl is how long a session lives without an
// update (zero: 12h; a report's interim interval shortens it to three
// intervals); lookup finds the groups of a user whose report carries none
// (nil: none), its answers kept for ten minutes.
func (a *Accounting) Apply(ctx context.Context, r Report, ttl time.Duration, lookup func(context.Context, string) ([]string, error)) {
	if r.Source == "" {
		r.Source = SourceRADIUS
	}
	switch r.Status {
	case "Start", "Interim-Update", "Alive":
		if r.User == "" || len(r.Addrs) == 0 {
			return
		}
		if ttl == 0 {
			ttl = 12 * time.Hour
		}
		if r.Interval > 0 && 3*r.Interval < ttl {
			ttl = 3 * r.Interval
		}
		groups := r.Groups
		if len(groups) == 0 && lookup != nil {
			groups = a.groups(ctx, r.User, lookup)
		}
		now := a.Map.now()
		for _, ad := range r.Addrs {
			a.Map.Put(Entry{Address: ad, User: r.User, Groups: groups, Source: r.Source, NAS: r.NAS,
				Session: r.Session, Updated: now, Expires: now.Add(ttl)})
		}
	case "Stop":
		for _, ad := range r.Addrs {
			a.Map.Remove(ad, r.User)
		}
	case "Accounting-On", "Accounting-Off":
		// The reporter restarted: its sessions are gone.
		a.Map.RemoveNAS(r.Source, r.NAS)
	}
}

func (a *Accounting) groups(ctx context.Context, user string, lookup func(context.Context, string) ([]string, error)) []string {
	key := Normalize(user)
	a.mu.Lock()
	c, ok := a.cache[key]
	a.mu.Unlock()
	if ok && time.Since(c.at) < groupCacheTTL {
		return c.groups
	}
	gs, err := lookup(ctx, user)
	if err != nil {
		return c.groups // the last answer, while the directory cannot be asked
	}
	a.mu.Lock()
	if a.cache == nil {
		a.cache = map[string]cached{}
	}
	a.cache[key] = cached{groups: gs, at: time.Now()}
	a.mu.Unlock()
	return gs
}
