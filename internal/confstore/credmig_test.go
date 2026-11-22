package confstore

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestSourceTokensMoveIntoCredentials: inline keys become credentials
// whose values went to the secret store, the sources reference them and
// keep no key, and a second run changes nothing.
func TestSourceTokensMoveIntoCredentials(t *testing.T) {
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
	ops := []Op{
		op(model.KindIntelSource, &model.IntelSource{Meta: model.Meta{ID: rid(1), Name: "feed"}, Importer: "addresses",
			URL: "https://intel.example.com/list?key={token}", Token: "s3cret"}),
		op(model.KindIntelSource, &model.IntelSource{Meta: model.Meta{ID: rid(2), Name: "geo"}, Importer: "mmdb",
			URL: "https://geo.example.com/db?user={token}", Token: "acct:pw"}),
		op(model.KindIntelSource, &model.IntelSource{Meta: model.Meta{ID: rid(3), Name: "open"}, Importer: "addresses",
			URL: "https://open.example.com/list"}),
		op(model.KindIPSRuleSource, &model.IPSRuleSource{Meta: model.Meta{ID: rid(4), Name: "feed"}, URL: "https://rules.example.com/{token}.tar.gz", Token: "oink"}),
	}
	// A source that never had its key; written before the check existed.
	never := &model.IntelSource{Meta: model.Meta{ID: rid(5), Name: "never"}, Importer: "addresses", URL: "https://k.example.com/{token}", Enabled: true}
	if _, err := store.Commit(ctx, "test", "a source without its key", []Op{op(model.KindIntelSource, never)}); err == nil {
		t.Fatal("an enabled source without the key its URL takes was accepted")
	}
	never.Enabled = false
	ops = append(ops, op(model.KindIntelSource, never))
	if _, err := store.Commit(ctx, "test", "sources", ops); err != nil {
		t.Fatal(err)
	}
	put := map[string]string{}
	n, err := store.MoveSourceTokens(ctx, func(id string, v []byte) error { put[id] = string(v); return nil })
	if err != nil || n != 3 {
		t.Fatalf("moved %d: %v", n, err)
	}
	st := store.Current()
	names := map[string]bool{}
	check := func(kind model.Kind, id, wantType, wantValue string) {
		t.Helper()
		e, _ := st.Get(kind, id)
		var cred model.Ref[model.Credential]
		switch s := e.(type) {
		case *model.IntelSource:
			if s.Token != "" {
				t.Errorf("%s still keeps its token", s.Name)
			}
			cred = s.Credential
		case *model.IPSRuleSource:
			if s.Token != "" {
				t.Errorf("%s still keeps its token", s.Name)
			}
			cred = s.Credential
		}
		c, ok := st.Get(model.KindCredential, cred.ID)
		if !ok {
			t.Fatalf("%s references no credential", e.GetMeta().Name)
		}
		cr := c.(*model.Credential)
		if cr.Type != wantType || !cr.ValueSet || put[cr.ID] != wantValue || names[cr.Name] {
			t.Errorf("%s: %+v, value %q", e.GetMeta().Name, cr, put[cr.ID])
		}
		names[cr.Name] = true
	}
	check(model.KindIntelSource, rid(1), "bearer", "s3cret")
	check(model.KindIntelSource, rid(2), "basic", "pw")
	check(model.KindIPSRuleSource, rid(4), "bearer", "oink")
	if e, _ := st.Get(model.KindIntelSource, rid(3)); e.(*model.IntelSource).Credential.ID != "" {
		t.Error("a source without a key got a credential")
	}
	if n, err := store.MoveSourceTokens(ctx, func(string, []byte) error { t.Error("a second run wrote a value"); return nil }); n != 0 || err != nil {
		t.Errorf("second run: %d %v", n, err)
	}
}
