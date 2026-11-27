package storage

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/intel"
)

func TestExtDataHistory(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Date(2026, 11, 27, 6, 0, 0, 0, time.UTC)
	old := intel.Update{Source: "s1", Name: "list", Kind: intel.KindThreat, At: now.Add(-100 * 24 * time.Hour), Result: intel.ResultApplied, Records: 1}
	if _, err := st.SaveExtUpdate(ctx, old); err != nil {
		t.Fatal(err)
	}
	u := intel.Update{Source: "s1", Name: "list", Kind: intel.KindThreat, At: now, Result: intel.ResultApplied, Records: 2, Added: 1, Removed: 1,
		Types: map[intel.Type]int{"net": 2}, ByFacet: map[string][2]int{"attacker": {1, 1}},
		Changes: []intel.Change{{Op: "add", Type: intel.Network, Value: "192.0.2.3/32", Facet: "attacker"}, {Op: "remove", Type: intel.Network, Value: "192.0.2.1/32", Facet: "attacker"}}}
	id, err := st.SaveExtUpdate(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	geo := intel.Update{Source: "g", Name: "geo", Kind: intel.KindGeo, At: now, Result: intel.ResultApplied,
		Areas: []intel.AreaChange{{Key: "country:FR", V4Added: 128}}, Moves: []intel.Move{{From: "country:DE", To: "country:FR", V4: 128, Examples: []string{"192.0.2.128/25"}}}}
	gid, _ := st.SaveExtUpdate(ctx, geo)
	list, err := st.ExtUpdates(ctx, "s1", 10)
	if err != nil || len(list) != 2 || list[0].ID != id || list[0].Changes != nil || list[0].ByFacet["attacker"] != [2]int{1, 1} {
		t.Fatalf("list: %+v %v", list, err)
	}
	one, err := st.ExtUpdate(ctx, id)
	if err != nil || len(one.Changes) != 2 || one.Changes[0].Value != "192.0.2.3/32" || one.Types["net"] != 2 || !one.At.Equal(now) {
		t.Fatalf("one: %+v %v", one, err)
	}
	g, _ := st.ExtUpdate(ctx, gid)
	if len(g.Moves) != 1 || g.Moves[0].Examples[0] != "192.0.2.128/25" || g.Areas[0].V4Added != 128 {
		t.Errorf("geo: %+v", g)
	}
	if err := st.PruneExtData(ctx, now); err != nil {
		t.Fatal(err)
	}
	if list, _ := st.ExtUpdates(ctx, "s1", 10); len(list) != 1 {
		t.Errorf("after prune: %d", len(list))
	}
	if _, err := st.ExtUpdate(ctx, 9999); !errors.Is(err, ErrNoExtUpdate) {
		t.Errorf("unknown: %v", err)
	}
}

func TestExtMatches(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	_ = st.AddExtMatches(ctx, []ExtMatch{{Key: "country:DE", Day: "2026-11-27", Source: "flows", Allowed: 3},
		{Key: "country:DE", Day: "2026-11-27", Source: "firewall_log", Blocked: 2}, {Key: "country:DE", Day: "2026-08-01", Source: "flows", Allowed: 9}})
	_ = st.AddExtMatches(ctx, []ExtMatch{{Key: "country:DE", Day: "2026-11-27", Source: "flows", Allowed: 2}})
	got, err := st.ExtMatches(ctx, "country:DE", "2026-11-01")
	if err != nil || len(got) != 2 || got[1].Source != "flows" || got[1].Allowed != 5 || got[0].Blocked != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	_ = st.PruneExtMatches(ctx, time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC))
	if all, _ := st.ExtMatches(ctx, "country:DE", "2000-01-01"); len(all) != 2 {
		t.Errorf("after prune: %+v", all)
	}
}
