package confstore

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestMigrateRuleMatches: a schema-1 rule's split fields become one list
// per side, references first; it then decodes to the same rule the
// legacy-tolerant decoder makes; other kinds pass unchanged.
func TestMigrateRuleMatches(t *testing.T) {
	old := `{"id":"r1","name":"r","action":"accept","direction":"forward","protocol":"tcp",
		"source":["a1"],"source_nets":["10.0.0.0/8"],"destination_nets":["192.0.2.10"],"port_aliases":["s1"],"ports":["443","8000-8100"]}`
	got, err := migrateRuleMatches(model.KindFilterRule, json.RawMessage(old))
	if err != nil {
		t.Fatal(err)
	}
	var o map[string]any
	_ = json.Unmarshal(got, &o)
	for _, gone := range []string{"source_nets", "destination_nets", "ports", "port_aliases"} {
		if _, ok := o[gone]; ok {
			t.Errorf("%s left after the migration: %s", gone, got)
		}
	}
	var migrated, legacy model.FilterRule
	if err := json.Unmarshal(got, &migrated); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(old), &legacy); err != nil {
		t.Fatal(err)
	}
	want := model.FilterRule{FromAddresses: append(model.RefMatches("a1"), model.LiteralMatches("10.0.0.0/8")...),
		ToAddresses: model.LiteralMatches("192.0.2.10"), Services: append(model.RefMatches("s1"), model.LiteralMatches("443", "8000-8100")...)}
	for _, r := range []model.FilterRule{migrated, legacy} {
		if !reflect.DeepEqual(r.FromAddresses, want.FromAddresses) || !reflect.DeepEqual(r.ToAddresses, want.ToAddresses) || !reflect.DeepEqual(r.Services, want.Services) {
			t.Errorf("sides: %+v %+v %+v", r.FromAddresses, r.ToAddresses, r.Services)
		}
	}
	host := json.RawMessage(`{"id":"h","name":"h","addresses":["10.0.0.1"]}`)
	if same, _ := migrateRuleMatches(model.KindHost, host); string(same) != string(host) {
		t.Error("another kind changed")
	}
}
