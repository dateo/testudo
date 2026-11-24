package confstore

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

func rid(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }

// scanUsedBy is what UsedBy answered before the index: a walk over the
// whole model.
func scanUsedBy(st *State, id string) []Use {
	var out []Use
	for _, info := range model.Kinds() {
		for _, e := range st.objects[info.Kind] {
			for _, r := range model.Refs(e) {
				if r.ID == id {
					out = append(out, Use{Kind: e.Kind(), ID: e.GetMeta().ID, Name: e.GetMeta().Name, Field: r.Field, Role: r.Role})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return string(out[i].Kind)+out[i].Name+out[i].Field < string(out[j].Kind)+out[j].Name+out[j].Field
	})
	return out
}

// TestReverseIndexAfterRandomChanges: after any sequence of creates,
// updates and deletes, the index answers what a full scan answers.
func TestReverseIndexAfterRandomChanges(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	rng := rand.New(rand.NewSource(7))
	zones := []string{}
	for i := 0; i < 4; i++ {
		z, err := store.Create(ctx, "t", &model.Zone{Meta: model.Meta{ID: rid(100 + i), Name: fmt.Sprintf("z%d", i), Scope: model.ScopeGlobal}, DefaultAction: "drop"})
		if err != nil {
			t.Fatal(err)
		}
		zones = append(zones, z.GetMeta().ID)
	}
	rules := map[string]int64{}
	for step := 0; step < 200; step++ {
		n := 1000 + rng.Intn(30)
		id := rid(n)
		v, exists := rules[id]
		zr := func() model.Ref[model.Zone] {
			if rng.Intn(3) == 0 {
				return model.Ref[model.Zone]{}
			}
			return model.Ref[model.Zone]{ID: zones[rng.Intn(len(zones))]}
		}
		r := &model.FilterRule{Meta: model.Meta{ID: id, Name: fmt.Sprintf("r%d", n), Scope: model.ScopeGlobal}, Enabled: true, Sequence: n, Action: "accept",
			FromZones: []model.Ref[model.Zone]{zr()}, ToZones: []model.Ref[model.Zone]{zr()}, Protocol: "any"}
		switch {
		case !exists:
			e, err := store.Create(ctx, "t", r)
			if err != nil {
				t.Fatal(err)
			}
			rules[id] = e.GetMeta().Version
		case rng.Intn(2) == 0:
			e, err := store.Update(ctx, "t", r, v)
			if err != nil {
				t.Fatal(err)
			}
			rules[id] = e.GetMeta().Version
		default:
			if err := store.Delete(ctx, "t", model.KindFilterRule, id, v); err != nil {
				t.Fatal(err)
			}
			delete(rules, id)
		}
		st := store.Current()
		for _, z := range zones {
			got, want := st.UsedBy(model.KindZone, z), scanUsedBy(st, z)
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("step %d, zone %s: index %v, scan %v", step, z, got, want)
			}
		}
	}
}

// TestReferencesDirectGeneratedDerived: an interface's references name
// its zone (direct), the rule a wizard made with it (generated) and the
// DNS record whose address is in its network (derived).
func TestReferencesDirectGeneratedDerived(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	for _, e := range []model.Entity{
		&model.Site{Meta: model.Meta{ID: rid(1), Name: "hq", Scope: model.ScopeGlobal}},
		&model.ClusterNode{Meta: model.Meta{ID: rid(2), Name: "fw1", Scope: model.ScopeGlobal}, Site: model.Ref[model.Site]{ID: rid(1)}, Hostname: "fw1", Address: "10.1.0.1"},
		&model.Zone{Meta: model.Meta{ID: rid(3), Name: "lan", Scope: model.ScopeGlobal}, DefaultAction: "drop"},
		&model.Interface{Meta: model.Meta{ID: rid(4), Name: "lan0", Scope: model.NodeScope(rid(2))}, Device: "lan0", Enabled: true,
			Zone: model.Ref[model.Zone]{ID: rid(3)}, Addresses: []string{"10.1.0.1/24"}},
		&model.DNSRecord{Meta: model.Meta{ID: rid(5), Name: "nas", Scope: model.ScopeGlobal}, Host: "nas", Type: "A", Value: "10.1.0.10"},
		&model.FilterRule{Meta: model.Meta{ID: rid(6), Name: "to-lan", Scope: model.ScopeGlobal, MadeWith: &model.OwnerRef{Kind: model.KindInterface, ID: rid(4)}},
			Enabled: true, Action: "accept", ToZones: []model.Ref[model.Zone]{model.Ref[model.Zone]{ID: rid(3)}}, Protocol: "any"},
	} {
		if _, err := store.Create(ctx, "t", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	st := store.Current()
	uses, err := st.References(model.KindInterface, rid(4), "uses", 1)
	if err != nil {
		t.Fatal(err)
	}
	has := func(list []Reference, id, how, role string) bool {
		for _, r := range list {
			if r.ID == id && r.How == how && (role == "" || r.Role == role) {
				return true
			}
		}
		return false
	}
	if !has(uses, rid(3), Direct, "in_zone") {
		t.Errorf("the interface uses its zone: %+v", uses)
	}
	used, _ := st.References(model.KindInterface, rid(4), "used_by", 1)
	if !has(used, rid(6), Generated, "") || !has(used, rid(5), Derived, "") {
		t.Errorf("used by: %+v", used)
	}
	// Two steps from the zone: the interface in it, then the rule made with
	// the interface.
	deep, _ := st.References(model.KindZone, rid(3), "used_by", 2)
	var rule Reference
	for _, r := range deep {
		if r.ID == rid(6) && r.How == Direct {
			rule = r
		}
	}
	if rule.Depth != 1 || rule.Role != "matches_to" {
		t.Errorf("the rule matches traffic to the zone directly: %+v", deep)
	}
}

// TestInterfaceNamesBecomeReferences: a DHCP scope written with a device
// name references the interface object of that device; one is made, once,
// when there is none, and it changes nothing on the device.
func TestInterfaceNamesBecomeReferences(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	if _, err := store.Create(ctx, "t", &model.Site{Meta: model.Meta{ID: rid(50), Name: "hq", Scope: model.ScopeGlobal}}); err != nil {
		t.Fatal(err)
	}
	lan, err := store.Create(ctx, "t", &model.Interface{Meta: model.Meta{ID: rid(1), Name: "lan", Scope: model.ScopeGlobal}, Device: "eth1", Enabled: true,
		Addresses: []string{"10.1.0.1/24"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, "t", &model.Site{Meta: model.Meta{ID: rid(51), Name: "branch", Scope: model.ScopeGlobal}}); err != nil {
		t.Fatal(err)
	}
	mk := func(n int, device string) *model.DHCPScope {
		site := rid(50)
		if n == 4 {
			site = rid(51) // another site, the same device name
		}
		return &model.DHCPScope{Meta: model.Meta{ID: rid(n), Name: fmt.Sprintf("s%d", n), Scope: model.SiteScope(site)}, Enabled: true,
			Interface: model.Ref[model.Interface]{ID: device}, Subnet: fmt.Sprintf("10.%d.0.0/24", n)}
	}
	if _, err := store.Create(ctx, "t", mk(2, "eth1")); err != nil {
		t.Fatal(err)
	}
	got, _ := store.Current().Get(model.KindDHCPScope, rid(2))
	if id := got.(*model.DHCPScope).Interface.ID; id != lan.GetMeta().ID {
		t.Errorf("eth1 is interface lan, got %q", id)
	}
	// A device without an object: one is made, the same for the second
	// scope that names it.
	for _, n := range []int{3, 4} {
		if _, err := store.Create(ctx, "t", mk(n, "eth2")); err != nil {
			t.Fatal(err)
		}
	}
	var made []*model.Interface
	for _, e := range store.Current().List(model.KindInterface) {
		if i := e.(*model.Interface); i.Device == "eth2" {
			made = append(made, i)
		}
	}
	if len(made) != 1 || len(made[0].Addresses) != 0 || made[0].DHCP || made[0].Zone.ID != "" {
		t.Fatalf("one interface object that only names eth2: %+v", made)
	}
	a, _ := store.Current().Get(model.KindDHCPScope, rid(3))
	b, _ := store.Current().Get(model.KindDHCPScope, rid(4))
	if a.(*model.DHCPScope).Interface.ID != made[0].ID || b.(*model.DHCPScope).Interface.ID != made[0].ID {
		t.Errorf("both scopes reference the made object")
	}
	if store.Current().Device(made[0].ID, "", "") != "eth2" {
		t.Error("the made object names eth2")
	}
	// The interface cannot go while a scope uses it.
	if err := store.Delete(ctx, "t", model.KindInterface, made[0].ID, made[0].Version); err == nil {
		t.Error("deleted an interface a DHCP scope serves")
	}
}

// TestTypeInterfaceNamesUpgradesAnOldModel: objects stored with device
// names (as a log written before ADR 0008 holds them) are upgraded in one
// change by the actor system, and a second run has nothing to do.
func TestTypeInterfaceNamesUpgradesAnOldModel(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := store.Create(ctx, "t", &model.Site{Meta: model.Meta{ID: rid(50), Name: "hq", Scope: model.ScopeGlobal}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, "t", &model.DNSResolver{Meta: model.Meta{ID: rid(7), Name: "home", Scope: model.SiteScope(rid(50))}, Enabled: true, Mode: "recursive",
		Interfaces: model.IfaceNames("lan0", "lan1")}); err != nil {
		t.Fatal(err)
	}
	// Put device names back, as an old log would hold them.
	st := store.Current()
	r := st.objects[model.KindDNSResolver][rid(7)].(*model.DNSResolver)
	r.Interfaces = model.IfaceNames("lan0", "lan1")
	n, err := store.TypeInterfaceNames(ctx)
	if err != nil || n != 1 {
		t.Fatalf("upgrade: %d, %v", n, err)
	}
	got, _ := store.Current().Get(model.KindDNSResolver, rid(7))
	devs := store.Current().Devices(got.(*model.DNSResolver).Interfaces, rid(50), "")
	if fmt.Sprint(devs) != "[lan0 lan1]" || hasInterfaceNames(got) {
		t.Errorf("after the upgrade: %v %+v", devs, got)
	}
	if n, err := store.TypeInterfaceNames(ctx); n != 0 || err != nil {
		t.Errorf("a second run: %d, %v", n, err)
	}
	store.Close()
	// The upgrade is in the log: a reopened store has it.
	store, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	got, _ = store.Current().Get(model.KindDNSResolver, rid(7))
	if hasInterfaceNames(got) {
		t.Error("reopened: device names again")
	}
}
