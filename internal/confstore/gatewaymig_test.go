package confstore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

const (
	gwSettingsID = "0b7f6c39-5b0e-4f39-9d55-3e0f1f3a7a10"
	gwCredID     = "6a1d1f0e-2c4b-4d8e-9b1a-7c3e5d2f4a11"
	gwResID      = "9c2e4b6a-8d1f-4e3a-b5c7-1f2e3d4c5b12"
)

func oldSettings(url string) json.RawMessage {
	o := map[string]any{"id": gwSettingsID, "name": "settings", "scope": "global", "rtt_ms": 77,
		"guacamole_url": url, "guacamole_api_user": "api", "guacamole_conn_id": "7",
		"guacamole_credential": gwCredID, "guacamole_recording_path": "/rec",
		"overrides": []map[string]any{{"scope": "site:a3d1f0e2-2c4b-4d8e-9b1a-7c3e5d2f4a11", "values": map[string]any{"guacamole_url": "https://other"}}}}
	if url == "" {
		delete(o, "guacamole_url")
	}
	b, _ := json.Marshal(o)
	return b
}

func gatewayOf(t *testing.T, s *State) *model.RemoteGateway {
	t.Helper()
	o, ok := s.Get(model.KindRemoteGateway, GatewayOfSettings(gwSettingsID))
	if !ok {
		return nil
	}
	return o.(*model.RemoteGateway)
}

// TestGatewaySplitFromTheLog: node settings of schema 8 with a Guacamole
// become settings without the fields and an external gateway with their
// scope and credential; a later record of schema 8 that clears the address
// or deletes the settings removes the gateway; a resource's broker_ref is
// its template.
func TestGatewaySplitFromTheLog(t *testing.T) {
	res, _ := json.Marshal(map[string]any{"id": gwResID, "name": "bastion", "scope": "global", "type": "ssh",
		"target": "10.1.0.9", "protocol": "tcp", "ports": "22", "broker_ref": "7"})
	s, err := newState().apply(Record{Index: 1, Schema: 8, Changes: []Change{
		{Type: OpCreate, Kind: model.KindNodeSettings, ID: gwSettingsID, After: oldSettings("https://guac.example/guacamole")},
		{Type: OpCreate, Kind: model.KindAccessResource, ID: gwResID, After: res},
	}})
	if err != nil {
		t.Fatal(err)
	}
	g := gatewayOf(t, s)
	if g == nil || g.Mode != model.GatewayExternal || !g.Enabled || g.URL != "https://guac.example/guacamole" ||
		g.APIUser != "api" || g.APICredential.ID != gwCredID || g.Name != "guacamole-settings" || g.Version != 1 {
		t.Fatalf("gateway = %+v", g)
	}
	if g.MadeWith == nil || g.MadeWith.ID != gwSettingsID {
		t.Errorf("made with = %+v", g.MadeWith)
	}
	ns, _ := s.Get(model.KindNodeSettings, gwSettingsID)
	if b, _ := json.Marshal(ns); json.Valid(b) && containsKey(b, "guacamole_url") {
		t.Errorf("settings kept the fields: %s", b)
	}
	if ns.(*model.NodeSettings).RTTMs != 77 || len(ns.GetMeta().Overrides) != 0 {
		t.Errorf("settings = %+v", ns)
	}
	r, _ := s.Get(model.KindAccessResource, gwResID)
	if r.(*model.AccessResource).Template != "7" || r.(*model.AccessResource).Gateway.ID != "" {
		t.Errorf("resource = %+v", r)
	}
	if errs := model.Validate(g); errs != nil {
		t.Errorf("the gateway does not validate: %v", errs)
	}

	cleared, err := s.apply(Record{Index: 2, Schema: 8, Changes: []Change{
		{Type: OpUpdate, Kind: model.KindNodeSettings, ID: gwSettingsID, After: oldSettings("")}}})
	if err != nil || gatewayOf(t, cleared) != nil {
		t.Fatalf("cleared address kept the gateway (%v)", err)
	}
	gone, err := s.apply(Record{Index: 2, Schema: 8, Changes: []Change{{Type: OpDelete, Kind: model.KindNodeSettings, ID: gwSettingsID}}})
	if err != nil || gatewayOf(t, gone) != nil {
		t.Fatalf("deleted settings kept the gateway (%v)", err)
	}

	// Written by this schema, the settings split nothing.
	now, err := gone.apply(Record{Index: 3, Schema: model.SchemaVersion, Changes: []Change{
		{Type: OpCreate, Kind: model.KindNodeSettings, ID: gwSettingsID, After: json.RawMessage(`{"id":"` + gwSettingsID + `","name":"settings","scope":"global"}`)}}})
	if err != nil || gatewayOf(t, now) != nil {
		t.Fatalf("a current record split a gateway (%v)", err)
	}
}

// TestGatewaySplitFromASnapshot: a snapshot of schema 8 loads, and imports,
// with the gateway.
func TestGatewaySplitFromASnapshot(t *testing.T) {
	snap := Snapshot{Schema: 8, Index: 4, Objects: map[model.Kind][]json.RawMessage{
		model.KindNodeSettings: {oldSettings("https://guac.example")}}}
	b, _ := json.Marshal(snap)
	path := filepath.Join(t.TempDir(), snapshotFile)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := loadSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if g := gatewayOf(t, st); g == nil || g.URL != "https://guac.example" || g.Version != 4 {
		t.Fatalf("gateway = %+v", g)
	}
	ops, err := newState().ImportOps(snap)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[model.Kind]int{}
	for _, op := range ops {
		kinds[op.Kind]++
	}
	if kinds[model.KindRemoteGateway] != 1 || kinds[model.KindNodeSettings] != 1 {
		t.Fatalf("import ops = %v", kinds)
	}
}

func TestGatewayOfSettingsIsAVersion4UUID(t *testing.T) {
	id := GatewayOfSettings(gwSettingsID)
	if id != GatewayOfSettings(gwSettingsID) || id == GatewayOfSettings(gwResID) {
		t.Fatal("not stable or not distinct")
	}
	if errs := model.Validate(&model.RemoteGateway{Meta: model.Meta{ID: id, Name: "g", Scope: model.ScopeGlobal}, Mode: model.GatewayManaged}); errs != nil {
		t.Fatalf("%s: %v", id, errs)
	}
}

func containsKey(b []byte, key string) bool {
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	_, ok := m[key]
	return ok
}
