package confstore

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

func TestMigrateRADIUSAccounting(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "c"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := func(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
	objs := []model.Entity{
		&model.Credential{Meta: model.Meta{ID: id(1), Name: "acct", Scope: model.ScopeGlobal, Version: 1}, Type: "password", ValueSet: true},
		&model.RADIUSAccounting{Meta: model.Meta{ID: id(2), Name: "vpn", Scope: model.ScopeGlobal, Version: 1}, Enabled: true,
			Listen: "0.0.0.0:11813", Clients: []string{"10.66.30.0/24", "10.66.31.0/24"}, Credential: model.Ref[model.Credential]{ID: id(1)},
			GroupAttribute: "Class", SessionTimeout: "4h"},
		&model.RADIUSAccounting{Meta: model.Meta{ID: id(3), Name: "legacy", Scope: model.ScopeGlobal, Version: 1}, Clients: []string{"10.0.0.0/8"}},
	}
	// A store from before: radius_accounting objects can no longer be
	// written through the API, so they come in as a snapshot.
	snap := Snapshot{Schema: model.SchemaVersion, Index: 1, Objects: map[model.Kind][]json.RawMessage{}}
	for _, e := range objs {
		raw, _ := json.Marshal(e)
		snap.Objects[e.Kind()] = append(snap.Objects[e.Kind()], raw)
	}
	if err := s.RestoreSnapshot(snap); err != nil {
		t.Fatal(err)
	}
	n, skipped, err := s.MigrateRADIUSAccounting(context.Background())
	if err != nil || n != 1 || len(skipped) != 1 || skipped[0] != "legacy" {
		t.Fatalf("moved %d skipped %v: %v", n, skipped, err)
	}
	e, ok := s.Current().Get(model.KindRADIUSClient, id(2))
	if !ok {
		t.Fatal("no radius_client with the old id")
	}
	c := e.(*model.RADIUSClient)
	if !c.AccountingOnly || c.AccountingPort != 11813 || len(c.Addresses) != 2 || c.Secret.ID != id(1) || c.GroupAttribute != "Class" || c.SessionTimeout != "4h" {
		t.Errorf("moved: %+v", c)
	}
	if _, ok := s.Current().Get(model.KindRADIUSAcct, id(2)); ok {
		t.Error("the old object is still there")
	}
	if n, _, _ := s.MigrateRADIUSAccounting(context.Background()); n != 0 {
		t.Error("a second run moved again")
	}
}
