package engine

import (
	"context"
	"log"
	"net/netip"
	"reflect"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/dirauth"
	"github.com/noahzmr/testudo/internal/lanid"
	"github.com/noahzmr/testudo/internal/model"
)

// LAN user identity: RADIUS accounting from the switches, access points
// and VPN concentrators tells who is behind which address; WireGuard peers
// that name their user add theirs. Identity aliases put those addresses
// into the packet filter, and the console shows the user next to flows.

type lanIdentity struct {
	m *lanid.Map

	mu   sync.Mutex
	runs map[string]*acctRun
}

type acctRun struct {
	cfg  acctConfig
	stop context.CancelFunc
}

// acctConfig is what a listener is built from; a change restarts it.
type acctConfig struct {
	Listen, Secret, GroupAttribute string
	Clients                        []netip.Prefix
	TTL                            time.Duration
	Directory                      *dirauth.LDAP
}

// runtimeElements is the content of the run-time aliases for a state:
// URL tables and GeoIP from the feed, identity aliases from the map.
func (e *Engine) runtimeElements(st *confstore.State) map[string][]string {
	out := e.conf.feed.Snapshot()
	e.intelElements(st, out)
	entries := lanid.PeerEntries(st)
	if e.lan.m != nil {
		entries = append(entries, e.lan.m.List()...)
	}
	for id, addrs := range lanid.Elements(st, entries) {
		out[id] = addrs
	}
	return out
}

// Identities lists who is behind which address now.
func (e *Engine) Identities() []lanid.Entry {
	var out []lanid.Entry
	if e.conf.store != nil {
		out = lanid.PeerEntries(e.conf.store.Current())
	}
	if e.lan.m != nil {
		out = append(out, e.lan.m.List()...)
	}
	return out
}

func (e *Engine) accountingConfigs(st *confstore.State) map[string]acctConfig {
	want := map[string]acctConfig{}
	site, node := e.locate(st)
	for _, o := range st.List(model.KindRADIUSAcct) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			continue
		}
		a := eff.(*model.RADIUSAccounting)
		if !a.Enabled {
			continue
		}
		c := acctConfig{Listen: a.Listen, Secret: a.Secret, GroupAttribute: a.GroupAttribute}
		for _, s := range a.Clients {
			if p, err := netip.ParsePrefix(s); err == nil {
				c.Clients = append(c.Clients, p.Masked())
			}
		}
		if a.SessionTimeout != "" {
			c.TTL, _ = time.ParseDuration(a.SessionTimeout)
		}
		if !a.Directory.IsZero() {
			if d, ok := st.Get(model.KindLDAPDirectory, a.Directory.ID); ok {
				l := dirauth.FromModel(d.(*model.LDAPDirectory))
				c.Directory = &l
			}
		}
		want[a.ID] = c
	}
	return want
}

// reconcileAccounting starts, restarts and stops the listeners to match
// the model.
func (e *Engine) reconcileAccounting(ctx context.Context) {
	want := e.accountingConfigs(e.conf.store.Current())
	l := &e.lan
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.runs == nil {
		l.runs = map[string]*acctRun{}
	}
	for id, r := range l.runs {
		if c, ok := want[id]; !ok || !reflect.DeepEqual(c, r.cfg) {
			r.stop()
			delete(l.runs, id)
		}
	}
	for id, c := range want {
		if _, ok := l.runs[id]; ok {
			continue
		}
		a := &lanid.Accounting{Addr: c.Listen, Secret: []byte(c.Secret), Clients: c.Clients, GroupAttribute: c.GroupAttribute,
			TTL: c.TTL, Map: l.m}
		if c.Directory != nil {
			a.Groups = c.Directory.Groups
		}
		if err := a.Listen(); err != nil {
			log.Printf("lanid: %v", err)
			continue
		}
		rctx, cancel := context.WithCancel(ctx)
		l.runs[id] = &acctRun{cfg: c, stop: cancel}
		go func() {
			if err := a.Serve(rctx); err != nil {
				log.Printf("lanid: %v", err)
			}
		}()
	}
}

// startLANIdentity follows the model's accounting listeners, expires
// sessions and reloads the ruleset when who is behind an address changed.
func (e *Engine) startLANIdentity(ctx context.Context) {
	if e.conf.store == nil || e.lan.m == nil {
		return
	}
	e.reconcileAccounting(ctx)
	changes, cancel := e.conf.store.Subscribe(16)
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		defer cancel()
		expire := time.NewTicker(30 * time.Second)
		defer expire.Stop()
		// Reloads are held back a moment: a switch that comes back reports
		// many sessions at once.
		var reload <-chan time.Time
		for {
			select {
			case <-ctx.Done():
				e.lan.mu.Lock()
				for _, r := range e.lan.runs {
					r.stop()
				}
				e.lan.mu.Unlock()
				return
			case ev := <-changes:
				for _, c := range ev.Changes {
					if c.Kind == model.KindRADIUSAcct || c.Kind == model.KindLDAPDirectory || c.Kind == model.KindClusterNode {
						e.reconcileAccounting(ctx)
						break
					}
				}
				if ev.Resync {
					e.reconcileAccounting(ctx)
				}
			case <-expire.C:
				e.lan.m.Expire()
			case <-e.lan.m.Changed():
				if reload == nil {
					reload = time.After(2 * time.Second)
				}
			case <-reload:
				reload = nil
				if e.fwNft == nil {
					continue
				}
				if _, pending := e.conf.apply.Pending(); pending {
					// Not while a change waits for its confirmation; once
					// it is settled.
					reload = time.After(2 * time.Second)
					continue
				}
				if err := e.fwNft.Refresh(e.conf.store.Current()); err != nil {
					log.Printf("lanid: reload: %v", err)
				}
			}
		}
	}()
}
