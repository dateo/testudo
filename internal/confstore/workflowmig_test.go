package confstore

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

// TestMigrateWorkflow: an access policy of schema 6 becomes a workflow
// that asks what it asked (who, from, second factor, approval, grant) and
// passes validation; a resource of schema 6 becomes combinable, so the
// upgrade cuts no sessions; other kinds stay as they are.
func TestMigrateWorkflow(t *testing.T) {
	const (
		pol  = "00000000-0000-4000-8000-000000000431"
		res  = "00000000-0000-4000-8000-000000000432"
		user = "00000000-0000-4000-8000-000000000433"
		grp  = "00000000-0000-4000-8000-000000000434"
		zone = "00000000-0000-4000-8000-000000000435"
	)
	old := `{"id":"` + pol + `","name":"db","scope":"global","resource":"` + res + `","users":["` + user + `"],"groups":["` + grp + `"],
		"max_duration":"4h","requires_mfa":true,"requires_approval":true,"from_zones":["` + zone + `"]}`
	got, err := migrateWorkflow(model.KindAccessPolicy, json.RawMessage(old))
	if err != nil {
		t.Fatal(err)
	}
	var p model.AccessPolicy
	if err := json.Unmarshal(got, &p); err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, s := range p.Steps {
		types = append(types, s.Type)
	}
	users, groups, _ := p.Who()
	if want := "who from second_factor approval grant"; strings.Join(types, " ") != want || len(users) != 1 || len(groups) != 1 ||
		len(p.FromZones()) != 1 || p.MaxDuration() != "4h" {
		t.Errorf("steps %v from %s", types, got)
	}
	if err := model.Validate(&p); err != nil {
		t.Errorf("migrated policy is not valid: %v", err)
	}
	var o map[string]any
	_ = json.Unmarshal(got, &o)
	for _, k := range []string{"users", "groups", "everyone", "max_duration", "requires_mfa", "requires_approval", "from_zones"} {
		if _, left := o[k]; left {
			t.Errorf("%s is still there: %s", k, got)
		}
	}
	standing, _ := migrateWorkflow(model.KindAccessPolicy, json.RawMessage(`{"id":"p","name":"p","everyone":true,"max_duration":"8h"}`))
	_ = json.Unmarshal(standing, &p)
	if !p.StandingFor("local") || len(p.Steps) != 2 {
		t.Errorf("a policy without approval or second factor is no longer standing: %s", standing)
	}
	r, _ := migrateWorkflow(model.KindAccessResource, json.RawMessage(`{"id":"r","name":"r","type":"network"}`))
	var ar model.AccessResource
	if err := json.Unmarshal(r, &ar); err != nil || !ar.Combinable {
		t.Errorf("an existing resource became exclusive: %s", r)
	}
	z := json.RawMessage(`{"id":"z","name":"z"}`)
	if same, _ := migrateWorkflow(model.KindZone, z); string(same) != string(z) {
		t.Error("another kind changed")
	}
}
