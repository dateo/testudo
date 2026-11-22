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
			Direction: "forward", Protocol: "any", SourceZone: zr(), DestinationZone: zr()}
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
			Enabled: true, Action: "accept", Direction: "forward", Protocol: "any", DestinationZone: model.Ref[model.Zone]{ID: rid(3)}},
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
