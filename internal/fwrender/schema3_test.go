package fwrender

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// TestSchema3RulesRenderTheSame is the From/To migration's promise (ADR P2
// in docs/development/design-system/policy): rules of every direction and zone combination,
// stored with schema 3 and rendered by the code before the change
// (testdata/schema3.nft), migrate through the store's own migration and
// render the same nftables text.
func TestSchema3RulesRenderTheSame(t *testing.T) {
	raw, err := os.ReadFile("testdata/schema3.snapshot.json")
	if err != nil {
		t.Fatal(err)
	}
	var snap confstore.Snapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Schema != 3 {
		t.Fatalf("the fixture is schema %d", snap.Schema)
	}
	f := newFixture(t)
	ops, err := f.store.Current().ImportOps(snap)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Commit(context.Background(), "test", "import schema 3", ops); err != nil {
		t.Fatal(err)
	}
	got, err := Render(f.store.Current(), opts())
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/schema3.nft")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("the migrated rules render differently:\n%s", lineDiff(string(want), string(got)))
	}
	// And they read as the ADR says.
	r, _ := f.store.Current().Get(model.KindFilterRule, id(302))
	if fr := r.(*model.FilterRule); fr.Direction() != "in" || len(fr.FromZones) != 1 || fr.FromZones[0].ID != id(wan) {
		t.Errorf("in with an ignored destination zone: from %v to %v", fr.FromZones, fr.ToZones)
	}
	r, _ = f.store.Current().Get(model.KindFilterRule, id(305))
	if fr := r.(*model.FilterRule); fr.Direction() != "out" || len(fr.ToZones) != 1 || fr.ToZones[0].ID != id(vpn) {
		t.Errorf("out with an ignored source zone: from %v to %v", fr.FromZones, fr.ToZones)
	}
}

// lineDiff shows the first lines where two texts part.
func lineDiff(a, b string) string {
	al, bl := splitLines(a), splitLines(b)
	out := ""
	for i := 0; i < len(al) || i < len(bl); i++ {
		var x, y string
		if i < len(al) {
			x = al[i]
		}
		if i < len(bl) {
			y = bl[i]
		}
		if x != y {
			out += "- " + x + "\n+ " + y + "\n"
			if len(out) > 4000 {
				break
			}
		}
	}
	return out
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
