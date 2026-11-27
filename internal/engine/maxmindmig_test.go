package engine

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// The MaxMind settings become one mmdb source per edition with a basic
// credential holding the old key, the setting is switched off, and a
// second run makes nothing new.
func TestMigrateMaxMind(t *testing.T) {
	e := credEngine(t)
	ctx := context.Background()
	nsID, oldID := uuid.NewString(), uuid.NewString()
	old := &model.Credential{Meta: model.Meta{ID: oldID, Name: "maxmind", Scope: model.ScopeGlobal}, Type: "bearer", ValueSet: true}
	if err := e.conf.secrets.Put(credName(oldID), []byte("licence-key")); err != nil {
		t.Fatal(err)
	}
	ns := &model.NodeSettings{Meta: model.Meta{ID: nsID, Name: "global", Scope: model.ScopeGlobal},
		MaxMindEnabled: true, MaxMindAccountID: "12345", MaxMindEditions: "GeoLite2-City, GeoLite2-ASN",
		MaxMindRefreshHours: 48, MaxMindCredential: model.Ref[model.Credential]{ID: oldID}}
	if _, err := e.conf.store.Commit(ctx, "test", "seed", []confstore.Op{{Type: confstore.OpCreate, Kind: model.KindCredential, ID: oldID, Object: jsonOf(old)}, {Type: confstore.OpCreate, Kind: model.KindNodeSettings, ID: ns.ID, Object: jsonOf(ns)}}); err != nil {
		t.Fatal(err)
	}
	made, err := e.migrateMaxMind(ctx)
	if err != nil || made != 2 {
		t.Fatalf("made %d, %v", made, err)
	}
	st := e.conf.store.Current()
	srcs := st.List(model.KindIntelSource)
	if len(srcs) != 2 {
		t.Fatalf("%d sources", len(srcs))
	}
	for _, o := range srcs {
		s := o.(*model.IntelSource)
		if s.Importer != "mmdb" || !s.Enabled || s.Refresh != "48h" || s.Credential.ID == "" {
			t.Fatalf("source %+v", s)
		}
		cred, ok := st.Get(model.KindCredential, s.Credential.ID)
		if !ok || cred.(*model.Credential).Type != "basic" || cred.(*model.Credential).Username != "12345" {
			t.Fatalf("credential %+v", cred)
		}
		if v, err := e.conf.secrets.Get(credName(s.Credential.ID)); err != nil || string(v) != "licence-key" {
			t.Fatalf("key %q, %v", v, err)
		}
	}
	got, _ := st.Get(model.KindNodeSettings, nsID)
	if got.(*model.NodeSettings).MaxMindEnabled {
		t.Fatal("the setting stayed on")
	}
	if made, err := e.migrateMaxMind(ctx); err != nil || made != 0 {
		t.Fatalf("second run made %d, %v", made, err)
	}
}
