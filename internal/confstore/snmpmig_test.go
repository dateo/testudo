package confstore

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

const (
	snmpCredID    = "00000000-0000-4000-8000-000000000046"
	snmpProfileID = "00000000-0000-4000-8000-000000000146"
)

// oldSNMPProfile is an SNMP profile as schema 5 stored it: its SNMP version
// in "version", which hid the revision.
var oldSNMPProfile = `{"id":"` + snmpProfileID + `","name":"v2c","scope":"global","version":"v2c",
	"community_credential":"` + snmpCredID + `"}`

// TestMigrateSNMPVersion: a string version moves to snmp_version; a
// numeric one (a revision) and other kinds stay as they are.
func TestMigrateSNMPVersion(t *testing.T) {
	got, err := migrateSNMPVersion(model.KindSNMPProfile, json.RawMessage(oldSNMPProfile))
	if err != nil {
		t.Fatal(err)
	}
	var o map[string]any
	_ = json.Unmarshal(got, &o)
	if o["snmp_version"] != "v2c" {
		t.Errorf("snmp_version = %v in %s", o["snmp_version"], got)
	}
	if _, left := o["version"]; left {
		t.Errorf("the old version is still there: %s", got)
	}
	current := json.RawMessage(`{"id":"p","name":"p","version":12,"snmp_version":"v3"}`)
	if same, _ := migrateSNMPVersion(model.KindSNMPProfile, current); string(same) != string(current) {
		t.Errorf("a schema-6 profile changed: %s", same)
	}
	zone := json.RawMessage(`{"id":"z","name":"z","version":"x"}`)
	if same, _ := migrateSNMPVersion(model.KindZone, zone); string(same) != string(zone) {
		t.Error("another kind changed")
	}
}

// TestSNMPProfileRevisionRestored: a schema-5 profile, from a snapshot or
// from a log record, loads with its SNMP version and a revision, and can
// then be updated and deleted with If-Match: before schema 6 it was stuck
// at revision 0, which If-Match refuses (#46).
func TestSNMPProfileRevisionRestored(t *testing.T) {
	cred := mustJSON(&model.Credential{Meta: model.Meta{ID: snmpCredID, Name: "community", Scope: model.ScopeGlobal, Version: 3},
		Type: "password", ValueSet: true})

	t.Run("snapshot", func(t *testing.T) {
		s, err := Open(filepath.Join(t.TempDir(), "c"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		snap := Snapshot{Schema: 5, Index: 9, Objects: map[model.Kind][]json.RawMessage{
			model.KindCredential:  {cred},
			model.KindSNMPProfile: {json.RawMessage(oldSNMPProfile)},
		}}
		if err := s.RestoreSnapshot(snap); err != nil {
			t.Fatal(err)
		}
		p := snmpProfile(t, s.Current())
		if p.Version != 9 {
			t.Errorf("revision %d, want the snapshot's index 9", p.Version)
		}
		if c, _ := s.Current().Get(model.KindCredential, snmpCredID); c.GetMeta().Version != 3 {
			t.Errorf("an object with a revision got another: %d", c.GetMeta().Version)
		}
		p.Retries = 2
		if _, err := s.Commit(context.Background(), "test", "update", []Op{{Type: OpUpdate, Kind: model.KindSNMPProfile, ID: p.ID,
			Object: mustJSON(p), IfMatch: 9}}); err != nil {
			t.Fatalf("update with If-Match 9: %v", err)
		}
		p = snmpProfile(t, s.Current())
		if _, err := s.Commit(context.Background(), "test", "delete", []Op{{Type: OpDelete, Kind: model.KindSNMPProfile, ID: p.ID,
			IfMatch: p.Version}}); err != nil {
			t.Fatalf("delete with If-Match %d: %v", p.Version, err)
		}
	})

	t.Run("log record", func(t *testing.T) {
		st, err := newState().apply(Record{Index: 7, Schema: 5, Changes: []Change{
			{Type: OpCreate, Kind: model.KindCredential, ID: snmpCredID, After: cred},
			{Type: OpCreate, Kind: model.KindSNMPProfile, ID: snmpProfileID, After: json.RawMessage(oldSNMPProfile)},
		}})
		if err != nil {
			t.Fatal(err)
		}
		if p := snmpProfile(t, st); p.Version != 7 {
			t.Errorf("revision %d, want the record's index 7", p.Version)
		}
	})
}

func snmpProfile(t *testing.T, st *State) *model.SNMPProfile {
	t.Helper()
	e, ok := st.Get(model.KindSNMPProfile, snmpProfileID)
	if !ok {
		t.Fatal("the profile is gone")
	}
	p := e.(*model.SNMPProfile)
	if p.SNMPVersion != "v2c" {
		t.Errorf("snmp_version %q, want v2c", p.SNMPVersion)
	}
	return p
}
