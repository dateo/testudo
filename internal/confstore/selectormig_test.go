package confstore

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// Intel aliases' source selectors come to name their source by ID; names
// no source has stay, and a second run changes nothing.
func TestIntelSelectorsNameSourcesByID(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	op := func(kind model.Kind, e model.Entity) Op {
		js, _ := json.Marshal(e)
		return Op{Type: OpCreate, Kind: kind, ID: e.GetMeta().ID, Object: js}
	}
	if _, err := store.Commit(ctx, "test", "sources and an alias", []Op{
		op(model.KindIntelSource, &model.IntelSource{Meta: model.Meta{ID: rid(1), Name: "feodo-tracker"}, Importer: "addresses", URL: "https://example.com/a"}),
		op(model.KindAlias, &model.Alias{Meta: model.Meta{ID: rid(2), Name: "bad"}, Type: "intel",
			Entries: []string{"source:feodo-tracker", "category:c2&source:feodo-tracker", "source:gone", "country:DE"}}),
	}); err != nil {
		t.Fatal(err)
	}
	n, err := store.MigrateIntelSelectors(ctx)
	if err != nil || n != 1 {
		t.Fatalf("migrated %d: %v", n, err)
	}
	e, _ := store.Current().Get(model.KindAlias, rid(2))
	got := e.(*model.Alias).Entries
	want := []string{"source:" + rid(1), "category:c2&source:" + rid(1), "source:gone", "country:DE"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entries %v, want %v", got, want)
			break
		}
	}
	if n, _ := store.MigrateIntelSelectors(ctx); n != 0 {
		t.Errorf("second run changed %d", n)
	}
}
