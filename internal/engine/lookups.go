package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/netip"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/dnstap"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/storage"
)

// Access by lookup (docs/decisions/0036-access-by-name.md, DA5 and DA7).
// The resolver tells, through dnstap, what it answered whom. When a peer of
// a person with access to a resource that follows lookups resolves one of
// its names, the answered addresses are opened for that peer for the
// answer's TTL (1 minute to 1 hour): pairs of the peer and the address,
// in the resource's set. A person who loses access loses the pairs, and
// their connections to those addresses are cut. The first lookup of a
// resource's name under a grant is written to the access log.

const (
	lookupMinTTL = time.Minute
	lookupMaxTTL = time.Hour
	lookupTick   = 5 * time.Second
)

type lookupPair struct {
	user string // the model user's id
	peer string // the peer's address
	addr string // the answered address
}

type lookupState struct {
	mu sync.Mutex
	// pairs: resource id -> pair -> until.
	pairs map[string]map[lookupPair]time.Time
	// logged: grant id + name, written to the access log once.
	logged map[string]bool
	// role is this node's place in an HA pair; nil asks the model and the
	// addresses (tests put their own). wasActive: it was the active node
	// at the last look.
	role      func(*confstore.State) haRole
	wasActive bool
	// record writes to the access log; nil is the access manager's (tests
	// put their own).
	record func(ctx context.Context, actor, grantID, detail string)
	// dirty: the sets changed and are loaded again; changed: what is kept
	// on disk is behind (a longer time counts too).
	dirty, changed bool
}

func newLookupState() *lookupState {
	return &lookupState{pairs: map[string]map[lookupPair]time.Time{}, logged: map[string]bool{}}
}

// lookupPeer is the enabled peer an address belongs to, and its user.
func lookupPeer(st *confstore.State, client netip.Addr) (*model.WGPeer, *model.User) {
	for _, e := range st.List(model.KindWGPeer) {
		p := e.(*model.WGPeer)
		if !p.Enabled || p.User.ID == "" {
			continue
		}
		for _, a := range p.AllowedIPs {
			if pre, err := netip.ParsePrefix(a); err == nil && pre.IsSingleIP() && pre.Addr().Unmap() == client {
				u, ok := st.Get(model.KindUser, p.User.ID)
				if !ok || u.(*model.User).Disabled {
					return nil, nil
				}
				return p, u.(*model.User)
			}
		}
	}
	return nil, nil
}

// activeGrant is the user's grant for the resource that has not ended.
func activeGrant(st *confstore.State, res, user string, now time.Time) *model.AccessGrant {
	var out *model.AccessGrant
	inForce := model.GrantsInForce(grantsOf(st), policiesOf(st))
	for _, e := range st.List(model.KindAccessGrant) {
		g := e.(*model.AccessGrant)
		if g.Resource.ID == res && g.User.ID == user && g.Ends != nil && now.Before(*g.Ends) && inForce[g.ID] && (out == nil || g.ID < out.ID) {
			out = g
		}
	}
	return out
}

// standingPolicy is a policy for the resource whose workflow gives the
// user standing access (nothing to ask for on their path, ADR 0043) and
// names the user, a group of theirs or of the peer, or everyone (as the
// packet filter renders it); nil when none. The one with the lowest id
// when several do.
func standingPolicy(st *confstore.State, res string, user *model.User, peer *model.WGPeer) *model.AccessPolicy {
	if standingPausedBy(st)[user.ID] != nil {
		return nil // a grant that pauses standing access is in force (ADR 0045)
	}
	groups := map[string]bool{}
	for _, g := range user.Groups {
		groups[g.ID] = true
	}
	for _, g := range peer.Groups {
		groups[g.ID] = true
	}
	var out *model.AccessPolicy
	for _, e := range st.List(model.KindAccessPolicy) {
		p := e.(*model.AccessPolicy)
		if p.Resource.ID != res || !p.StandingAt(user.Source, time.Now(), model.CalendarsOf(st)) || (out != nil && out.ID < p.ID) {
			continue
		}
		// A device step is passed only by the peers of paired phones; the
		// packet filter checks their posture (ADR 0043).
		if p.DeviceStep() != nil && peer.Device.ID == "" {
			continue
		}
		if p.Names(user.ID, func(g string) bool { return groups[g] }) {
			out = p
		}
	}
	return out
}

// standingPausedBy are the users whose grant in force opens a resource
// that pauses standing access (ADR 0045), mapped to that grant.
func standingPausedBy(st *confstore.State) map[string]*model.AccessGrant {
	return model.StandingPausedBy(grantsOf(st), policiesOf(st), func(id string) *model.AccessResource {
		if obj, ok := st.Get(model.KindAccessResource, id); ok {
			return obj.(*model.AccessResource)
		}
		return nil
	})
}

func standingAccess(st *confstore.State, res string, user *model.User, peer *model.WGPeer) bool {
	return standingPolicy(st, res, user, peer) != nil
}

// onLookup takes one answer of the resolver.
func (e *Engine) onLookup(ctx context.Context, a dnstap.Answer) {
	st := e.conf.store.Current()
	if st == nil || e.lookups == nil {
		return
	}
	peer, user := lookupPeer(st, a.Client)
	if user == nil {
		return
	}
	site, node := e.locate(st)
	now := time.Now()
	ttl := min(max(a.TTL, lookupMinTTL), lookupMaxTTL)
	l := e.lookups
	for _, obj := range st.List(model.KindAccessResource) {
		res := obj.(*model.AccessResource)
		if !model.AppliesTo(res, site, node) || !res.MatchesName(a.Name) {
			continue
		}
		grant := activeGrant(st, res.ID, user.ID, now)
		var policy *model.AccessPolicy
		if grant == nil {
			policy = standingPolicy(st, res.ID, user, peer)
		}
		// The access log (DA7, issue #17): under a grant, the first lookup
		// of each name; under a policy without a grant, the first lookup of
		// the resource per person and day.
		var key, grantID, under string
		switch {
		case grant != nil && grant.Request != "":
			key, grantID = grant.ID+"|"+a.Name, grant.Request
		case policy != nil:
			key = "policy|" + policy.ID + "|" + user.ID + "|" + res.ID + "|" + now.UTC().Format("2006-01-02")
			under = fmt.Sprintf(" under policy %s (%s)", policy.Name, policy.ID)
		}
		if key != "" {
			l.mu.Lock()
			first := !l.logged[key]
			l.logged[key] = true
			l.mu.Unlock()
			if first {
				addrs := make([]string, len(a.Addrs))
				for i, ad := range a.Addrs {
					addrs[i] = ad.String()
				}
				e.recordLookup(ctx, user.Username, grantID,
					fmt.Sprintf("%s resolved %s -> %s (peer %s)%s", user.Username, a.Name, strings.Join(addrs, ","), a.Client, under))
			}
		}
		if !res.FollowLookups || (grant == nil && policy == nil) {
			continue
		}
		l.mu.Lock()
		if l.pairs[res.ID] == nil {
			l.pairs[res.ID] = map[lookupPair]time.Time{}
		}
		for _, ad := range a.Addrs {
			for _, pa := range peer.AllowedIPs {
				pre, err := netip.ParsePrefix(pa)
				if err != nil || !pre.IsSingleIP() || pre.Addr().Is4() != ad.Unmap().Is4() {
					continue
				}
				k := lookupPair{user: user.ID, peer: pre.Addr().String(), addr: ad.Unmap().String()}
				if until := now.Add(ttl); until.After(l.pairs[res.ID][k]) {
					if l.pairs[res.ID][k].IsZero() {
						l.dirty = true // a new pair; a longer one needs no reload
					}
					l.changed = true
					l.pairs[res.ID][k] = until
				}
			}
		}
		l.mu.Unlock()
	}
}

// lookupLoop drops pairs whose time ran out or whose person lost access,
// cuts the latter's connections, and loads the sets when they changed.
func (e *Engine) lookupLoop(ctx context.Context) {
	tick := time.NewTicker(lookupTick)
	defer tick.Stop()
	for {
		// Once at the start too: what was restored is loaded at once.
		if st := e.conf.store.Current(); st != nil {
			now := time.Now()
			// Becoming the active node of an HA pair: the partner's pairs.
			var took []lookupPair
			if role := e.lookupRole(st); role.active && !e.lookups.wasActive {
				took = e.takeOverLookups(st, role.partner, now)
				e.lookups.wasActive = true
			} else if !role.active {
				e.lookups.wasActive = false
			}
			cut := append(took, e.lookups.prune(st, now)...)
			e.cutLookupFlows(cut)
			e.lookups.mu.Lock()
			dirty := e.lookups.dirty || len(cut) > 0
			changed := e.lookups.changed || dirty
			e.lookups.dirty, e.lookups.changed = false, false
			e.lookups.mu.Unlock()
			if changed {
				e.saveLookups(ctx)
			}
			if dirty {
				e.refreshRuntime(st, "lookups")
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// saveLookups keeps the pairs, so that a restart opens again what clients
// still have cached (issue #16).
func (e *Engine) saveLookups(ctx context.Context) {
	pairs := e.lookups.snapshot()
	if e.store != nil {
		if err := e.store.SaveLookupPairs(ctx, pairs); err != nil {
			log.Printf("access: keep lookup pairs: %v", err)
		}
	}
	// In an HA pair the partner gets them too, through the replicated
	// secret store, for when it takes over (issue #23).
	if st := e.conf.store.Current(); st != nil && e.conf.secrets.Dir != "" {
		if role := e.lookupRole(st); role.inPair && role.self != "" {
			b, err := json.Marshal(pairs)
			if err == nil {
				err = e.conf.secrets.Put(haLookupEntry+role.self, b)
			}
			if err != nil {
				log.Printf("access: lookup pairs for the HA partner: %v", err)
			}
		}
	}
}

// haLookupEntry starts the secret-store entry of a node's lookup pairs:
// "lookups-<node id>". They are not secret; the store is what the cluster
// replicates to the partner.
const haLookupEntry = "lookups-"

// haRole is this node's place in an HA pair.
type haRole struct {
	inPair, active bool
	self, partner  string // node ids
}

// lookupRole is this node's place in an enabled HA pair; tests put their
// own through lookupState.role.
func (e *Engine) lookupRole(st *confstore.State) haRole {
	if e.lookups != nil && e.lookups.role != nil {
		return e.lookups.role(st)
	}
	inPair, active := e.pairRole(st)
	if !inPair {
		return haRole{}
	}
	site, node := e.locate(st)
	out := haRole{inPair: true, active: active, self: node}
	for _, obj := range st.List(model.KindHAPair) {
		p := obj.(*model.HAPair)
		if !p.Enabled || !model.AppliesTo(p, site, node) || len(p.Nodes) != 2 {
			continue
		}
		for i, n := range p.Nodes {
			if n.ID == node {
				out.partner = p.Nodes[1-i].ID
			}
		}
	}
	return out
}

// takeOverLookups adds the pairs the partner kept to this node's, when this
// node becomes the active one of the pair (issue #23): those whose time
// has not run out, checked again as after a restart.
func (e *Engine) takeOverLookups(st *confstore.State, partner string, now time.Time) []lookupPair {
	if partner == "" || e.conf.secrets.Dir == "" {
		return nil
	}
	b, err := e.conf.secrets.Get(haLookupEntry + partner)
	if err != nil {
		return nil
	}
	var kept []storage.LookupPair
	if err := json.Unmarshal(b, &kept); err != nil {
		log.Printf("access: the HA partner's lookup pairs: %v", err)
		return nil
	}
	l := e.lookups
	l.mu.Lock()
	n := 0
	for _, p := range kept {
		if !p.Until.After(now) {
			continue
		}
		if l.pairs[p.ResourceID] == nil {
			l.pairs[p.ResourceID] = map[lookupPair]time.Time{}
		}
		k := lookupPair{user: p.UserID, peer: p.Peer, addr: p.Addr}
		if p.Until.After(l.pairs[p.ResourceID][k]) {
			l.pairs[p.ResourceID][k] = p.Until
			n++
		}
	}
	if n > 0 {
		l.dirty, l.changed = true, true
	}
	l.mu.Unlock()
	if n > 0 {
		log.Printf("access: took over %d lookup pair(s) of the HA partner", n)
	}
	// What the partner had is checked against the model as it is now.
	return l.prune(st, now)
}

func (l *lookupState) snapshot() []storage.LookupPair {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []storage.LookupPair
	for res, pairs := range l.pairs {
		for k, until := range pairs {
			out = append(out, storage.LookupPair{ResourceID: res, UserID: k.user, Peer: k.peer, Addr: k.addr, Until: until})
		}
	}
	return out
}

// restoreLookups takes back the pairs kept before a restart whose time has
// not run out. Pairs of people who lost access in between are dropped, and
// their connections cut (conntrack outlives the restart), before anything
// is loaded.
func (e *Engine) restoreLookups(ctx context.Context) {
	st := e.conf.store.Current()
	if e.store == nil || st == nil {
		return
	}
	now := time.Now()
	kept, err := e.store.LookupPairs(ctx, now)
	if err != nil {
		log.Printf("access: lookup pairs: %v", err)
		return
	}
	l := e.lookups
	l.mu.Lock()
	for _, p := range kept {
		if l.pairs[p.ResourceID] == nil {
			l.pairs[p.ResourceID] = map[lookupPair]time.Time{}
		}
		l.pairs[p.ResourceID][lookupPair{user: p.UserID, peer: p.Peer, addr: p.Addr}] = p.Until
	}
	l.mu.Unlock()
	cut := l.prune(st, now)
	e.cutLookupFlows(cut)
	l.mu.Lock()
	l.dirty, l.changed = len(kept) > 0, len(cut) > 0
	l.mu.Unlock()
}

// prune drops expired pairs and those of people without access now; it
// returns the latter, whose connections are cut. A grant's log entries go
// with the grant.
func (l *lookupState) prune(st *confstore.State, now time.Time) []lookupPair {
	l.mu.Lock()
	defer l.mu.Unlock()
	var cut []lookupPair
	for res, pairs := range l.pairs {
		obj, ok := st.Get(model.KindAccessResource, res)
		resource, _ := obj.(*model.AccessResource)
		for k, until := range pairs {
			allowed := ok && resource.FollowLookups && l.allowed(st, res, k, now)
			switch {
			case !allowed:
				cut = append(cut, k)
				delete(pairs, k)
				l.dirty = true
			case now.After(until):
				delete(pairs, k)
				l.dirty = true
			}
		}
		if len(pairs) == 0 {
			delete(l.pairs, res)
		}
	}
	today := now.UTC().Format("2006-01-02")
	for key := range l.logged {
		if rest, ok := strings.CutPrefix(key, "policy|"); ok {
			// A policy's entries hold for their day.
			if !strings.HasSuffix(rest, "|"+today) {
				delete(l.logged, key)
			}
			continue
		}
		id, _, _ := strings.Cut(key, "|")
		if _, ok := st.Get(model.KindAccessGrant, id); !ok {
			delete(l.logged, key)
		}
	}
	return cut
}

func (l *lookupState) allowed(st *confstore.State, res string, k lookupPair, now time.Time) bool {
	u, ok := st.Get(model.KindUser, k.user)
	if !ok || u.(*model.User).Disabled {
		return false
	}
	peer, user := lookupPeer(st, netip.MustParseAddr(k.peer))
	if user == nil || user.ID != k.user {
		return false
	}
	return activeGrant(st, res, k.user, now) != nil || standingAccess(st, res, user, peer)
}

// cutLookupFlows ends the connections of the pairs whose person lost
// access: the grant's rule went, and an established connection would
// outlive it.
func (e *Engine) cutLookupFlows(cut []lookupPair) {
	if e.netops == nil {
		return
	}
	for _, k := range cut {
		res, err := e.netops.ListConntrackQuery(netops.ConntrackQuery{SrcIPs: []string{k.peer}, DstCIDR: k.addr})
		if err != nil {
			log.Printf("access: connections of %s to %s: %v", k.peer, k.addr, err)
			continue
		}
		for _, f := range res.Flows {
			// Checked again here: a backend that ignored the filter must
			// not make us cut someone else's connection.
			if f.OrigSrc == k.peer && f.OrigDst == k.addr {
				_ = e.netops.FlushConntrack(f)
			}
		}
	}
}

// lookupElements adds the pairs to the run-time elements.
func (e *Engine) lookupElements(out map[string][]string) {
	if e.lookups == nil {
		return
	}
	e.lookups.mu.Lock()
	defer e.lookups.mu.Unlock()
	for res, pairs := range e.lookups.pairs {
		var list []string
		for k := range pairs {
			list = append(list, k.peer+" . "+k.addr)
		}
		sort.Strings(list)
		out[fwrender.LookupKey(res)] = list
	}
}

// recordLookup writes a lookup to the hash-chained access log.
func (e *Engine) recordLookup(ctx context.Context, actor, grantID, detail string) {
	switch {
	case e.lookups != nil && e.lookups.record != nil:
		e.lookups.record(ctx, actor, grantID, detail)
	case e.pam != nil:
		e.pam.RecordLookup(ctx, actor, grantID, detail)
	}
}

// policiesOf are the model's access policies.
func policiesOf(st *confstore.State) []*model.AccessPolicy {
	list := st.List(model.KindAccessPolicy)
	out := make([]*model.AccessPolicy, 0, len(list))
	for _, e := range list {
		out = append(out, e.(*model.AccessPolicy))
	}
	return out
}

// grantsOf are the model's access grants; which are in force is
// model.GrantsInForce.
func grantsOf(st *confstore.State) []*model.AccessGrant {
	list := st.List(model.KindAccessGrant)
	out := make([]*model.AccessGrant, 0, len(list))
	for _, e := range list {
		out = append(out, e.(*model.AccessGrant))
	}
	return out
}
