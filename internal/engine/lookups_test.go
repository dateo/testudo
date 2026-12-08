package engine

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/dateo/testudo/internal/posture"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/dnstap"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/secrets"
	"github.com/dateo/testudo/internal/storage"
)

// TestLookupFollower: a peer of a person with access resolves a name of a
// resource that follows lookups; the answered addresses are opened for
// that peer only, for the answer's TTL (at least a minute), and dropped,
// as pairs to cut, when the person loses access (ADR 0036, DA5).
// lookupFixture is a node with a tunnel, alice (whose policy lets her
// follow the lookups of *.svc.corp.example) and bob (who has none).
func lookupFixture(t *testing.T) (*confstore.Store, *Engine, func(int) string) {
	store, err := confstore.Open(filepath.Join(t.TempDir(), "config"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	id := func(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
	m := func(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }
	node := m(2, "fw1")
	node.Scope = model.ScopeGlobal
	tunMeta := m(4, "wg0")
	tunMeta.Scope = model.NodeScope(id(2))
	ctx := context.Background()
	for _, e := range []model.Entity{
		&model.Site{Meta: m(1, "hq")},
		&model.ClusterNode{Meta: node, Site: model.Ref[model.Site]{ID: id(1)}, Hostname: "fw1", Address: "10.0.0.1"},
		&model.Zone{Meta: m(3, "vpn"), DefaultAction: "reject"},
		&model.WGTunnel{Meta: tunMeta, Enabled: true, Device: "wg0", Mode: "road_warrior", ListenPort: 51820,
			Addresses: []string{"10.8.0.1/24"}, PublicKey: strings.Repeat("A", 43) + "=", Zone: model.Ref[model.Zone]{ID: id(3)}},
		&model.User{Meta: m(10, "alice"), Username: "alice", Source: "local"},
		&model.User{Meta: m(11, "bob"), Username: "bob", Source: "local"},
		&model.WGPeer{Meta: m(20, "alice-laptop"), Enabled: true, Tunnel: model.Ref[model.WGTunnel]{ID: id(4)}, PublicKey: strings.Repeat("B", 43) + "=",
			AllowedIPs: []string{"10.8.0.2/32", "fd08::2/128"}, User: model.Ref[model.User]{ID: id(10)}},
		&model.WGPeer{Meta: m(21, "bob-phone"), Enabled: true, Tunnel: model.Ref[model.WGTunnel]{ID: id(4)}, PublicKey: strings.Repeat("C", 43) + "=",
			AllowedIPs: []string{"10.8.0.3/32"}, User: model.Ref[model.User]{ID: id(11)}},
		&model.AccessResource{Meta: m(30, "svc"), Type: "network", Names: []string{"*.svc.corp.example"}, FollowLookups: true, Protocol: "tcp", Ports: "443"},
		&model.AccessPolicy{Meta: m(31, "svc-for-alice"), Resource: model.Ref[model.AccessResource]{ID: id(30)}, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{{ID: id(10)}}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
	} {
		if _, err := store.Create(ctx, "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	e := &Engine{lookups: newLookupState()}
	e.cfg.NodeName = "fw1"
	e.conf.store = store
	return store, e, id
}

func TestLookupFollower(t *testing.T) {
	store, e, id := lookupFixture(t)
	ctx := context.Background()
	answer := func(client, name string, ttl time.Duration, addrs ...string) {
		a := dnstap.Answer{Client: netip.MustParseAddr(client), Name: name, At: time.Now(), TTL: ttl}
		for _, x := range addrs {
			a.Addrs = append(a.Addrs, netip.MustParseAddr(x))
		}
		e.onLookup(ctx, a)
	}
	answer("10.8.0.2", "api.svc.corp.example", 30*time.Second, "198.51.100.7", "2001:db8::7")
	answer("10.8.0.3", "api.svc.corp.example", time.Minute, "198.51.100.8")  // bob has no access
	answer("10.8.0.2", "other.example", time.Minute, "198.51.100.9")         // not a name of the resource
	answer("10.9.9.9", "api.svc.corp.example", time.Minute, "198.51.100.10") // not a peer
	out := map[string][]string{}
	e.lookupElements(out)
	got := strings.Join(out[fwrender.LookupKey(id(30))], ",")
	if got != "10.8.0.2 . 198.51.100.7,fd08::2 . 2001:db8::7" {
		t.Fatalf("pairs: %q", got)
	}

	// The TTL is at least a minute: still there after 45 s, gone after 2 min.
	st := store.Current()
	if cut := e.lookups.prune(st, time.Now().Add(45*time.Second)); len(cut) != 0 || len(e.lookups.pairs[id(30)]) != 2 {
		t.Fatalf("pruned early: %v %v", cut, e.lookups.pairs)
	}
	if cut := e.lookups.prune(st, time.Now().Add(2*time.Minute)); len(cut) != 0 || len(e.lookups.pairs) != 0 {
		t.Fatalf("expired pairs kept or cut: %v %v", cut, e.lookups.pairs)
	}

	// Access ends: the pairs go, as pairs whose connections are cut.
	answer("10.8.0.2", "api.svc.corp.example", time.Minute, "198.51.100.7")
	pol, _ := st.Get(model.KindAccessPolicy, id(31))
	if err := store.Delete(ctx, "test", model.KindAccessPolicy, id(31), pol.GetMeta().Version); err != nil {
		t.Fatal(err)
	}
	cut := e.lookups.prune(store.Current(), time.Now())
	if len(cut) != 1 || cut[0].peer != "10.8.0.2" || cut[0].addr != "198.51.100.7" || len(e.lookups.pairs) != 0 {
		t.Fatalf("after the policy went: %v %v", cut, e.lookups.pairs)
	}
}

// TestLookupPairsOverRestart: the pairs are kept; a new engine takes back
// those whose time has not run out and whose person still has access, and
// leaves out the others (issue #16).
func TestLookupPairsOverRestart(t *testing.T) {
	store, e, id := lookupFixture(t)
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	e.store = db
	a := dnstap.Answer{Client: netip.MustParseAddr("10.8.0.2"), Name: "api.svc.corp.example", At: time.Now(), TTL: 10 * time.Minute,
		Addrs: []netip.Addr{netip.MustParseAddr("198.51.100.7")}}
	e.onLookup(ctx, a)
	e.saveLookups(ctx)

	restart := func() string {
		e2 := &Engine{lookups: newLookupState(), store: db}
		e2.cfg.NodeName = "fw1"
		e2.conf.store = store
		e2.restoreLookups(ctx)
		out := map[string][]string{}
		e2.lookupElements(out)
		return strings.Join(out[fwrender.LookupKey(id(30))], ",")
	}
	if got := restart(); got != "10.8.0.2 . 198.51.100.7" {
		t.Fatalf("after a restart: %q", got)
	}

	// Alice lost access while the node was down: nothing comes back.
	pol, _ := store.Current().Get(model.KindAccessPolicy, id(31))
	if err := store.Delete(ctx, "test", model.KindAccessPolicy, id(31), pol.GetMeta().Version); err != nil {
		t.Fatal(err)
	}
	if got := restart(); got != "" {
		t.Fatalf("restored for a person without access: %q", got)
	}
}

// TestLookupsInTheAccessLog: under a grant, the first lookup of each name
// is logged with the grant's request; under a policy without a grant, the
// first lookup of the resource per person and day, naming the policy
// (ADR 0036 DA7, issue #17).
func TestLookupsInTheAccessLog(t *testing.T) {
	store, e, id := lookupFixture(t)
	ctx := context.Background()
	type entry struct{ actor, grant, detail string }
	var log []entry
	e.lookups.record = func(_ context.Context, actor, grant, detail string) { log = append(log, entry{actor, grant, detail}) }
	ends := time.Now().Add(time.Hour)
	if _, err := store.Create(ctx, "test", &model.AccessGrant{Meta: model.Meta{ID: id(40), Name: "bob-svc"}, Resource: model.Ref[model.AccessResource]{ID: id(30)},
		User: model.Ref[model.User]{ID: id(11)}, Ends: &ends, Request: "req-1"}); err != nil {
		t.Fatal(err)
	}
	answer := func(client, name string) {
		e.onLookup(ctx, dnstap.Answer{Client: netip.MustParseAddr(client), Name: name, At: time.Now(), TTL: time.Minute,
			Addrs: []netip.Addr{netip.MustParseAddr("198.51.100.7")}})
	}
	answer("10.8.0.2", "a.svc.corp.example") // alice, under her policy: logged
	answer("10.8.0.2", "b.svc.corp.example") // the same day, the same resource: not again
	answer("10.8.0.3", "a.svc.corp.example") // bob, under his grant: logged
	answer("10.8.0.3", "a.svc.corp.example") // the same name: not again
	answer("10.8.0.3", "b.svc.corp.example") // another name under the grant: logged
	if len(log) != 3 {
		t.Fatalf("%d entries: %+v", len(log), log)
	}
	if log[0].actor != "alice" || log[0].grant != "" || !strings.Contains(log[0].detail, "under policy svc-for-alice ("+id(31)+")") ||
		!strings.Contains(log[0].detail, "a.svc.corp.example -> 198.51.100.7") {
		t.Errorf("policy entry: %+v", log[0])
	}
	if log[1].actor != "bob" || log[1].grant != "req-1" || strings.Contains(log[1].detail, "policy") || log[2].grant != "req-1" {
		t.Errorf("grant entries: %+v", log[1:])
	}

	// The next day the policy's first lookup is logged again.
	e.lookups.prune(store.Current(), time.Now().Add(24*time.Hour))
	e.lookups.mu.Lock()
	for k := range e.lookups.logged {
		if strings.HasPrefix(k, "policy|") {
			t.Errorf("yesterday's entry is still held: %s", k)
		}
	}
	e.lookups.mu.Unlock()
}

// TestLookupPairsToTheHAPartner: in an HA pair, a node gives its pairs to
// the partner through the replicated secret store; the partner takes
// them when it becomes the active one, checked against the model as it
// is then (issue #23).
func TestLookupPairsToTheHAPartner(t *testing.T) {
	store, a, id := lookupFixture(t)
	ctx := context.Background()
	shared := secrets.Store{Dir: t.TempDir()}
	a.conf.secrets = shared
	a.lookups.role = func(*confstore.State) haRole {
		return haRole{inPair: true, active: true, self: "node-a", partner: "node-b"}
	}
	a.onLookup(ctx, dnstap.Answer{Client: netip.MustParseAddr("10.8.0.2"), Name: "api.svc.corp.example", At: time.Now(), TTL: 10 * time.Minute,
		Addrs: []netip.Addr{netip.MustParseAddr("198.51.100.7")}})
	a.saveLookups(ctx)
	if !shared.Has(haLookupEntry + "node-a") {
		t.Fatal("the pairs were not given to the partner")
	}

	partner := func() string {
		b := &Engine{lookups: newLookupState()}
		b.cfg.NodeName = "fw1"
		b.conf.store = store
		b.conf.secrets = shared
		b.lookups.role = func(*confstore.State) haRole {
			return haRole{inPair: true, active: true, self: "node-b", partner: "node-a"}
		}
		b.takeOverLookups(store.Current(), "node-a", time.Now())
		out := map[string][]string{}
		b.lookupElements(out)
		return strings.Join(out[fwrender.LookupKey(id(30))], ",")
	}
	if got := partner(); got != "10.8.0.2 . 198.51.100.7" {
		t.Fatalf("the partner took over %q", got)
	}

	// Alice lost access before the takeover: the partner takes nothing.
	pol, _ := store.Current().Get(model.KindAccessPolicy, id(31))
	if err := store.Delete(ctx, "test", model.KindAccessPolicy, id(31), pol.GetMeta().Version); err != nil {
		t.Fatal(err)
	}
	if got := partner(); got != "" {
		t.Fatalf("taken over for a person without access: %q", got)
	}

	// Outside a pair nothing goes to the store.
	single := secrets.Store{Dir: t.TempDir()}
	a.conf.secrets = single
	a.lookups.role = func(*confstore.State) haRole { return haRole{} }
	a.saveLookups(ctx)
	if names, _ := single.List(); len(names) != 0 {
		t.Fatalf("a single node wrote %v", names)
	}
}

// TestActiveGrantOneAtATime: a lookup follows the user's grants in force:
// both of them, as grants combine (ADR 0045); under a policy that makes
// the two resources one at a time, only the one in force first, until it
// is gone.
func TestActiveGrantOneAtATime(t *testing.T) {
	store, _, id := lookupFixture(t)
	ctx := context.Background()
	now := time.Now()
	ends := now.Add(time.Hour)
	for _, e := range []model.Entity{
		&model.AccessResource{Meta: model.Meta{ID: id(40), Name: "git"}, Type: "network", Target: "10.50.0.40", Protocol: "tcp", Ports: "22"},
		&model.AccessGrant{Meta: model.Meta{ID: id(50), Name: "alice-svc"}, Resource: model.Ref[model.AccessResource]{ID: id(30)}, User: model.Ref[model.User]{ID: id(10)}, Ends: &ends},
	} {
		if _, err := store.Create(ctx, "test", e); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(10 * time.Millisecond) // the git grant is made later
	if _, err := store.Create(ctx, "test", &model.AccessGrant{Meta: model.Meta{ID: id(51), Name: "alice-git"}, Resource: model.Ref[model.AccessResource]{ID: id(40)},
		User: model.Ref[model.User]{ID: id(10)}, Ends: &ends}); err != nil {
		t.Fatal(err)
	}
	st := store.Current()
	if g := activeGrant(st, id(30), id(10), now); g == nil || g.ID != id(50) {
		t.Errorf("grants combine, yet the svc grant does not count: %v", g)
	}
	if g := activeGrant(st, id(40), id(10), now); g == nil || g.ID != id(51) {
		t.Errorf("grants combine, yet the git grant does not count: %v", g)
	}
	if _, err := store.Create(ctx, "test", &model.AccessPolicy{Meta: model.Meta{ID: id(60), Name: "git-alone"}, Resource: model.Ref[model.AccessResource]{ID: id(40)},
		Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepApproval},
			{Type: model.StepGrant, MaxDuration: "1h", ExclusiveWith: []model.Ref[model.AccessResource]{{ID: id(30)}}}}}); err != nil {
		t.Fatal(err)
	}
	st = store.Current()
	if g := activeGrant(st, id(40), id(10), now); g != nil {
		t.Errorf("the later grant counts while the one before is in force: %s", g.Name)
	}
	cur, _ := st.Get(model.KindAccessGrant, id(50))
	if err := store.Delete(ctx, "test", model.KindAccessGrant, id(50), cur.GetMeta().Version); err != nil {
		t.Fatal(err)
	}
	if g := activeGrant(store.Current(), id(40), id(10), now); g == nil || g.ID != id(51) {
		t.Errorf("the later grant is not in force after the one before is gone: %v", g)
	}

}

// A resource's more targets as addresses and networks (ADR 0041): what
// grants are cut off, counted and recorded at.
func TestResourceTargets(t *testing.T) {
	store, _, id := lookupFixture(t)
	ctx := context.Background()
	res := &model.AccessResource{Meta: model.Meta{ID: id(45), Name: "data-tier"}, Type: "network", Protocol: "tcp", Ports: "5432",
		Targets: []model.Match{{Ref: id(41)}, {Ref: id(42)}, {Ref: id(43)}, {Ref: id(44)}, {Literal: "10.61.0.9"}, {Literal: "10.61.1.0/24"}}}
	for _, e := range []model.Entity{
		&model.Host{Meta: model.Meta{ID: id(41), Name: "db1"}, Addresses: []string{"10.60.0.5"}},
		&model.Host{Meta: model.Meta{ID: id(46), Name: "db2"}, Addresses: []string{"10.60.0.6", "2001:db8::6"}},
		&model.HostGroup{Meta: model.Meta{ID: id(42), Name: "dbs"}, Members: []model.ObjRef{{ID: id(46)}, {ID: id(41)}}},
		&model.Alias{Meta: model.Meta{ID: id(43), Name: "backup"}, Type: "network", Entries: []string{"10.62.0.0/24"}},
		&model.Host{Meta: model.Meta{ID: id(44), Name: "dyn"}, FQDNs: []string{"pg.corp.example"}},
		res,
	} {
		if _, err := store.Create(ctx, "test", e); err != nil {
			t.Fatal(err)
		}
	}
	got := resourceTargets(store.Current(), res, map[string][]string{id(44): {"10.63.0.7"}})
	want := "10.60.0.5/32,10.60.0.6/32,10.61.0.9/32,10.61.1.0/24,10.62.0.0/24,10.63.0.7/32,2001:db8::6/128"
	if strings.Join(got, ",") != want {
		t.Errorf("targets %v, want %s", got, want)
	}
}

// A grant under a policy used from zones (ADR 0041) is used from the
// devices tied to the user now, not only their peers; other grants from
// the peers as before.
func TestPeerIPsFromZones(t *testing.T) {
	store, e, id := lookupFixture(t)
	ctx := context.Background()
	if _, err := store.Create(ctx, "test", &model.AccessPolicy{Meta: model.Meta{ID: id(32), Name: "svc-from-vpn"}, Resource: model.Ref[model.AccessResource]{ID: id(30)}, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{{ID: id(10)}}}, {Type: model.StepFrom, Zones: []model.Ref[model.Zone]{{ID: id(3)}}}, {Type: model.StepApproval}, {Type: model.StepGrant, MaxDuration: "8h"}}}); err != nil {
		t.Fatal(err)
	}
	cat := accessCatalog{e}
	if ips, zones := cat.PeerIPs("alice", id(31)); zones || strings.Join(ips, ",") != "10.8.0.2/32,fd08::2/128" {
		t.Errorf("VPN only: %v %v", ips, zones)
	}
	ips, zones := cat.PeerIPs("alice", id(32))
	if !zones || !slices.Contains(ips, "10.8.0.2/32") || slices.Contains(ips, "10.8.0.3/32") {
		t.Errorf("from zones: %v %v (alice's devices, not bob's)", ips, zones)
	}
}

// TestPoliciesByPath (ADR 0043): the access manager is offered a policy
// with the terms of the person's own path through its workflow: a second
// factor for a local sign-in, none after OIDC (standing, so nothing to
// ask for), and nothing for a source a signed-in-through step refuses.
func TestPoliciesByPath(t *testing.T) {
	store, e, id := lookupFixture(t)
	ctx := context.Background()
	for _, ent := range []model.Entity{
		&model.User{Meta: model.Meta{ID: id(12), Name: "olga"}, Username: "olga", Source: "oidc"},
		&model.User{Meta: model.Meta{ID: id(13), Name: "rita"}, Username: "rita", Source: "radius"},
		&model.AccessPolicy{Meta: model.Meta{ID: id(33), Name: "svc-guarded"}, Resource: model.Ref[model.AccessResource]{ID: id(30)}, Steps: []model.AccessStep{
			{Type: model.StepWho, Everyone: true},
			{Type: model.StepSignedInThrough, Sources: []string{"local", "oidc"}},
			{Type: model.StepSecondFactor, When: &model.StepGuard{SignedInThrough: []string{"local"}}},
			{Type: model.StepGrant, MaxDuration: "2h"}}},
	} {
		if _, err := store.Create(ctx, "test", ent); err != nil {
			t.Fatalf("create %s: %v", ent.GetMeta().Name, err)
		}
	}
	cat := accessCatalog{e}
	byName := func(user string) []string {
		var out []string
		for _, p := range cat.Policies(pam.Subject{Name: user}, id(30)) {
			out = append(out, fmt.Sprintf("%s mfa=%v approval=%v ttl=%d", p.Name, p.RequiresMFA, p.RequiresApproval, p.MaxTTL))
		}
		return out
	}
	if got := byName("bob"); len(got) != 1 || got[0] != "svc-guarded mfa=true approval=false ttl=7200" {
		t.Errorf("local user: %v", got)
	}
	if got := byName("olga"); len(got) != 0 {
		t.Errorf("OIDC user (standing, nothing to ask for): %v", got)
	}
	if got := byName("rita"); len(got) != 0 {
		t.Errorf("RADIUS user (refused by signed in through): %v", got)
	}
	if !standingAccess(store.Current(), id(30), modelUser(store.Current(), "olga"), &model.WGPeer{}) {
		t.Error("the OIDC user has no standing access")
	}
	if standingAccess(store.Current(), id(30), modelUser(store.Current(), "bob"), &model.WGPeer{}) {
		t.Error("the local user has standing access without a second factor")
	}
}

// TestPausedStanding (ADR 0045): a grant in force to a resource that
// pauses standing access takes its user's standing access away, and
// standingReach names what to cut; any other resource leaves it.
func TestPausedStanding(t *testing.T) {
	store, e, id := lookupFixture(t)
	ctx := context.Background()
	ends := time.Now().Add(time.Hour)
	for _, ent := range []model.Entity{
		&model.AccessResource{Meta: model.Meta{ID: id(40), Name: "wiki"}, Type: "network", Target: "10.50.0.11", Protocol: "tcp", Ports: "443"},
		&model.AccessPolicy{Meta: model.Meta{ID: id(41), Name: "wiki-for-alice"}, Resource: model.Ref[model.AccessResource]{ID: id(40)}, Steps: []model.AccessStep{
			{Type: model.StepWho, Users: []model.Ref[model.User]{{ID: id(10)}}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		&model.AccessResource{Meta: model.Meta{ID: id(42), Name: "db"}, Type: "network", Target: "10.50.0.10", Protocol: "tcp", Ports: "5432", PausesStanding: true},
		&model.AccessGrant{Meta: model.Meta{ID: id(43), Name: "db-alice"}, Resource: model.Ref[model.AccessResource]{ID: id(42)}, User: model.Ref[model.User]{ID: id(10)}, Ends: &ends},
	} {
		if _, err := store.Create(ctx, "test", ent); err != nil {
			t.Fatalf("create %s: %v", ent.GetMeta().Name, err)
		}
	}
	st := store.Current()
	alice := modelUser(st, "alice")
	if standingAccess(st, id(40), alice, &model.WGPeer{}) {
		t.Error("standing access stays beside a grant that pauses it")
	}
	reach := standingReach(st, accessCatalog{e}, id(10), id(42))
	var targets []string
	for _, r := range reach {
		targets = append(targets, r.targets...)
	}
	if !slices.Contains(targets, "10.50.0.11/32") || slices.Contains(targets, "10.50.0.10/32") {
		t.Errorf("standing reach to cut: %v", reach)
	}
	obj, _ := st.Get(model.KindAccessResource, id(42))
	db := *obj.(*model.AccessResource)
	db.PausesStanding = false
	if _, err := store.Update(ctx, "test", &db, db.Version); err != nil {
		t.Fatal(err)
	}
	if !standingAccess(store.Current(), id(40), alice, &model.WGPeer{}) {
		t.Error("a grant that does not pause standing access took it away")
	}
}

// TestPoliciesDeviceStep (ADR 0043): a policy whose device step none of
// the person's phones meets is not offered to ask for; once a phone
// reports a posture that meets it, it is, with its approval.
func TestPoliciesDeviceStep(t *testing.T) {
	store, e, id := lookupFixture(t)
	e.conf.secrets = secrets.Store{Dir: filepath.Join(t.TempDir(), "secrets")}
	ctx := context.Background()
	if _, err := store.Create(ctx, "test", &model.AccessPolicy{Meta: model.Meta{ID: id(34), Name: "svc-from-phone"}, Resource: model.Ref[model.AccessResource]{ID: id(30)}, Steps: []model.AccessStep{
		{Type: model.StepWho, Everyone: true}, {Type: model.StepDevice, OS: "ios", MinOSVersion: "17.4"}, {Type: model.StepApproval}, {Type: model.StepGrant, MaxDuration: "1h"}}}); err != nil {
		t.Fatal(err)
	}
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	dev, err := store.Create(ctx, "test", &model.MobileDevice{Meta: model.Meta{Name: "bob-phone"}, User: model.Ref[model.User]{ID: modelUser(store.Current(), "bob").ID},
		Platform: "ios", PublicKey: base64.StdEncoding.EncodeToString(der)})
	if err != nil {
		t.Fatal(err)
	}
	offered := func() bool {
		for _, p := range (accessCatalog{e}).Policies(pam.Subject{Name: "bob"}, id(30)) {
			if p.ID == id(34) {
				return p.RequiresApproval
			}
		}
		return false
	}
	if offered() {
		t.Error("offered without a posture report")
	}
	if err := posture.Write(e.conf.secrets, model.DevicePosture{Device: dev.GetMeta().ID, OS: "ios", OSVersion: "17.5", ReportedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if !offered() {
		t.Error("not offered with a phone that meets the step")
	}
}

// TestStartGrantOp (ADR 0045): a grant that comes into force without an
// end is given its start now and its end its length later; one without a
// length is left alone.
func TestStartGrantOp(t *testing.T) {
	now := time.Date(2026, 12, 8, 18, 0, 0, 0, time.UTC)
	op, ok := startGrantOp(&model.AccessGrant{Meta: model.Meta{ID: "g", Version: 3}, Duration: "90m"}, now)
	if !ok || op.Type != confstore.OpUpdate || op.IfMatch != 3 {
		t.Fatalf("op %+v %v", op, ok)
	}
	var g model.AccessGrant
	if err := json.Unmarshal(op.Object, &g); err != nil || g.Started == nil || !g.Started.Equal(now) || g.Ends == nil || !g.Ends.Equal(now.Add(90*time.Minute)) {
		t.Fatalf("started %v ends %v (%v)", g.Started, g.Ends, err)
	}
	if _, ok := startGrantOp(&model.AccessGrant{Meta: model.Meta{ID: "h"}}, now); ok {
		t.Fatal("a grant without a length was started")
	}
}
