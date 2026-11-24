package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/noahzmr/testudo/internal/fwrender"
	"github.com/noahzmr/testudo/internal/logstore"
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
	// bound is what the identity log last recorded: address -> user and
	// source (ADR I1: every bind and unbind is logged).
	bound map[string]lanid.Binding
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
	site, node := e.locate(st)
	e.intelElements(st, out)
	e.hostNameElements(out)
	entries := lanid.PeerEntries(st)
	if e.lan.m != nil {
		entries = append(entries, e.lan.m.List()...)
	}
	for id, addrs := range lanid.Elements(st, entries) {
		out[id] = addrs
	}
	// The rules' users and groups (ADR I3): the addresses bound to one of
	// them now. A rule's set is empty while nobody of it is signed in.
	if sels := fwrender.IdentitySelections(st, site, node); len(sels) > 0 {
		var mapped []lanid.Entry
		if e.lan.m != nil {
			mapped = e.lan.m.List()
		}
		view := lanid.Build(st, mapped)
		for key, sel := range sels {
			set := func(ids []string) map[string]bool {
				m := map[string]bool{}
				for _, id := range ids {
					m[id] = true
				}
				return m
			}
			users, groups, devices := set(sel.Users), set(sel.Groups), set(sel.Devices)
			addrs := []string{}
			for _, b := range view.Bindings {
				if b.Matches(users, groups, devices, sel.Anyone) {
					addrs = append(addrs, b.Address)
				}
			}
			out[key] = addrs
		}
	}
	// The devices signed in at each captive portal (the reporter of their
	// entries is the portal).
	for _, en := range entries {
		if en.Source == lanid.SourcePortal {
			out[en.NAS] = append(out[en.NAS], en.Address)
		}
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

// IdentityView is who is at which address now, with how sure, the
// conflicting claims and the peers bound to nobody (ADR I1).
func (e *Engine) IdentityView() lanid.View {
	if e.conf.store == nil {
		return lanid.Build(nil, nil)
	}
	var entries []lanid.Entry
	if e.lan.m != nil {
		entries = e.lan.m.List()
	}
	return lanid.Build(e.conf.store.Current(), entries)
}

// logBindings writes the binds and unbinds since the last call to the
// identity log category.
func (e *Engine) logBindings() {
	v := e.IdentityView()
	now := map[string]lanid.Binding{}
	for _, b := range v.Bindings {
		now[b.Address] = b
	}
	e.lan.mu.Lock()
	prev := e.lan.bound
	e.lan.bound = now
	e.lan.mu.Unlock()
	if prev == nil || e.logs == nil {
		return // the first view: nothing changed yet
	}
	t := time.Now()
	say := func(b lanid.Binding) string {
		s := b.User + " (" + b.Source
		if b.Device != "" {
			s += " " + b.Device
		}
		return s + ", " + b.Confidence + ")"
	}
	for a, b := range now {
		if old, ok := prev[a]; !ok || lanid.Normalize(old.User) != lanid.Normalize(b.User) || old.Source != b.Source {
			e.logs.Add(logstore.Record{Time: t, Category: "identity", Source: b.Source, Action: "bind", Src: a, Message: say(b)})
		}
	}
	for a, old := range prev {
		if b, ok := now[a]; !ok || lanid.Normalize(old.User) != lanid.Normalize(b.User) || old.Source != b.Source {
			e.logs.Add(logstore.Record{Time: t, Category: "identity", Source: old.Source, Action: "unbind", Src: a, Message: say(old)})
		}
	}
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
	want := e.accountingConfigs(e.SecretState())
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
			// The resolver is taken per lookup, so the setting applies as it
			// is now; it stays out of the config, which is compared.
			dir := *c.Directory
			a.Groups = func(ctx context.Context, user string) ([]string, error) {
				d := dir
				d.Resolver = e.Resolver()
				return d.Groups(ctx, user)
			}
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

// partnerIdentities takes what this member's HA partner learned itself:
// reporters need to send accounting to one node of a pair only.
func (e *Engine) partnerIdentities(from string, body []byte) error {
	if e.lan.m == nil {
		return errors.New("this member keeps no identities")
	}
	if p := e.haPartner(e.cluster.id); p == "" || p != from {
		return fmt.Errorf("%s is not this member's HA partner", from)
	}
	var entries []lanid.Entry
	if err := json.Unmarshal(body, &entries); err != nil {
		return err
	}
	e.lan.m.Merge(from, entries)
	return nil
}

// sendIdentities hands the HA partner what this member learned itself;
// force sends it even when it did not change (the partner may have
// restarted).
func (e *Engine) sendIdentities(ctx context.Context, last *string, force bool) {
	mgr := e.cluster.mgr
	if mgr == nil || e.lan.m == nil {
		return
	}
	partner := e.haPartner(e.cluster.id)
	if partner == "" {
		return
	}
	local := e.lan.m.Local()
	raw, _ := json.Marshal(local)
	sum := sha256.Sum256(raw)
	key := partner + "|" + hex.EncodeToString(sum[:])
	if !force && key == *last {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := mgr.SendTo(cctx, partner, "/cluster/v1/lanid", local); err != nil {
		log.Printf("lanid: to the HA partner %s: %v", partner, err)
		*last = ""
		return
	}
	*last = key
}

// startLANIdentity follows the model's accounting listeners, expires
// sessions, reloads the ruleset when who is behind an address changed and
// hands the HA partner what this member learned.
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
		resend := time.NewTicker(time.Minute)
		defer resend.Stop()
		var sent string
		e.logBindings()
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
				for _, c := range ev.Changes {
					if c.Kind == model.KindWGPeer || c.Kind == model.KindUser || c.Kind == model.KindGroup {
						e.logBindings()
						break
					}
				}
				if ev.Resync {
					e.reconcileAccounting(ctx)
				}
			case <-expire.C:
				e.lan.m.Expire()
			case <-resend.C:
				e.sendIdentities(ctx, &sent, true)
			case <-e.lan.m.Changed():
				e.logBindings()
				if reload == nil {
					reload = time.After(2 * time.Second)
				}
				e.sendIdentities(ctx, &sent, false)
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
				e.refreshRuntime(e.conf.store.Current(), "a change of users on the network")
			}
		}
	}()
}
