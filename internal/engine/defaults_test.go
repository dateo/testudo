package engine

import (
	"bytes"
	"context"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/fwrender"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
)

func seed(t *testing.T, store *confstore.Store, mode, rel string) int {
	t.Helper()
	fresh, _ := store.OnlyBy("system")
	ops, err := defaultOps(store.Current(), mode, rel, fresh, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) == 0 {
		return 0
	}
	if _, err := store.Commit(context.Background(), "system", "system defaults", ops); err != nil {
		t.Fatal(err)
	}
	return len(ops)
}

func sources(st *confstore.State) map[string]*model.IntelSource {
	out := map[string]*model.IntelSource{}
	for _, o := range st.List(model.KindIntelSource) {
		out[o.GetMeta().Name] = o.(*model.IntelSource)
	}
	return out
}

// The first start makes the sources of its mode, made with the ledger;
// the next start makes nothing; a deleted default stays deleted.
func TestDefaultDataFirstStart(t *testing.T) {
	for mode, want := range map[string]int{"all": len(intel.Defaults("all")), "reference": len(intel.Defaults("reference")), "none": 0} {
		e := credEngine(t)
		seed(t, e.conf.store, mode, "r1")
		st := e.conf.store.Current()
		got := sources(st)
		if len(got) != want {
			t.Fatalf("%s: %d sources, want %d", mode, len(got), want)
		}
		l := ledger(st)
		if l == nil || l.Mode != mode || len(l.Offered) != want+len(model.BuiltInRegions) {
			t.Fatalf("%s: ledger %+v", mode, l)
		}
		// The built-in regions (ADR P3) are made in every mode: data,
		// nothing fetched, nothing enforced until a rule names one.
		if n := len(st.List(model.KindGeoRegion)); n != len(model.BuiltInRegions) {
			t.Fatalf("%s: %d regions", mode, n)
		}
		for _, s := range got {
			if s.MadeWith == nil || s.MadeWith.ID != l.ID || s.Labels["default"] != s.Name || !s.Enabled {
				t.Fatalf("%s: %+v", s.Name, s.Meta)
			}
		}
		if n := seed(t, e.conf.store, mode, "r1"); n != 0 {
			t.Fatalf("%s: the second start did %d ops", mode, n)
		}
		e.conf.store.Close()
	}
	if len(intel.Defaults("reference")) >= len(intel.Defaults("all")) {
		t.Fatal("reference leaves out no threat list")
	}
}

func TestDefaultDataDeletedStaysDeleted(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	seed(t, e.conf.store, "reference", "r1")
	tor := sources(e.conf.store.Current())["tor-exits"]
	if err := e.conf.store.Delete(context.Background(), "admin", model.KindIntelSource, tor.ID, tor.Version); err != nil {
		t.Fatal(err)
	}
	if n := seed(t, e.conf.store, "reference", "r2"); n != 0 {
		t.Fatalf("a deleted default came back: %d ops", n)
	}
}

// A default new in a later release is offered, not made.
func TestDefaultDataLaterReleaseOffers(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	seed(t, e.conf.store, "all", "r1")
	l := *ledger(e.conf.store.Current())
	l.Offered = l.Offered[1:] // as if the first default came with r2
	if _, err := e.conf.store.Update(context.Background(), "system", &l, l.Version); err != nil {
		t.Fatal(err)
	}
	before := len(sources(e.conf.store.Current()))
	if n := seed(t, e.conf.store, "all", "r2"); n != 1 {
		t.Fatalf("%d ops, want the ledger only", n)
	}
	after := ledger(e.conf.store.Current())
	last := after.Offered[len(after.Offered)-1]
	if len(sources(e.conf.store.Current())) != before || last.Made || last.Release != "r2" {
		t.Fatalf("offered: %+v", last)
	}
}

// Data, not enforcement: the seeded model renders the same firewall as
// an empty one.
func TestDefaultDataEnforcesNothing(t *testing.T) {
	empty := credEngine(t)
	defer empty.conf.store.Close()
	seeded := credEngine(t)
	defer seeded.conf.store.Close()
	seed(t, seeded.conf.store, "all", "r1")
	a, err := fwrender.Render(empty.conf.store.Current(), fwrender.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := fwrender.Render(seeded.conf.store.Current(), fwrender.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("the default data changed the firewall:\n%s\n---\n%s", a, b)
	}
}

// An installation in use before the ledger existed is upgraded: every
// default is offered, none made.
func TestDefaultDataUpgradeOffersOnly(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	z := &model.Zone{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f1", Name: "lan"}, DefaultAction: "accept"}
	if _, err := e.conf.store.Create(context.Background(), "admin", z); err != nil {
		t.Fatal(err)
	}
	seed(t, e.conf.store, "all", "r2")
	l := ledger(e.conf.store.Current())
	if len(sources(e.conf.store.Current())) != 0 || l == nil || len(l.Offered) != len(intel.Defaults("all"))+len(model.BuiltInRegions) || l.Offered[0].Made {
		t.Fatalf("upgrade: %d sources, ledger %+v", len(sources(e.conf.store.Current())), l)
	}
}
