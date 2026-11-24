package model

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestRuleMatchesValidate: an entry is an object or a typed value, typed
// values are addresses or networks (ports for services), negation is not
// accepted yet; legacy fields still decode.
func TestRuleMatchesValidate(t *testing.T) {
	base := func() *FilterRule {
		return &FilterRule{Meta: Meta{ID: "11111111-1111-4111-8111-111111111111", Name: "r", Scope: ScopeGlobal}, Action: "accept", Protocol: "tcp"}
	}
	ok := base()
	ok.FromAddresses = append(RefMatches("22222222-2222-4222-8222-222222222222"), LiteralMatches("10.0.0.0/8", "2001:db8::1")...)
	ok.Services = LiteralMatches("443", "8000-8100")
	if err := Validate(ok); err != nil {
		t.Fatalf("a valid rule: %v", err)
	}
	neg := base()
	neg.FromAddresses = []Match{{Literal: "10.0.0.0/8"}, {Literal: "10.9.0.0/16", Negate: true}}
	if err := Validate(neg); err != nil {
		t.Fatalf("a negated address: %v", err)
	}
	for name, mutate := range map[string]func(*FilterRule){
		"address as a port":  func(r *FilterRule) { r.Services = LiteralMatches("10.0.0.1") },
		"port as an address": func(r *FilterRule) { r.ToAddresses = LiteralMatches("443") },
		"both object and value": func(r *FilterRule) {
			r.FromAddresses = []Match{{Ref: "22222222-2222-4222-8222-222222222222", Literal: "10.0.0.1"}}
		},
		"negated service": func(r *FilterRule) { r.Services = []Match{{Literal: "443", Negate: true}} },
		"negation with SYN proxy": func(r *FilterRule) {
			r.SynProxy, r.ToAddresses = true, []Match{{Literal: "10.0.0.0/8", Negate: true}}
		},
		"range out of order": func(r *FilterRule) { r.Services = LiteralMatches("9000-8000") },
	} {
		r := base()
		mutate(r)
		if err := Validate(r); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	var legacy FilterRule
	if err := json.Unmarshal([]byte(`{"name":"l","action":"drop","direction":"in","protocol":"tcp","source":["22222222-2222-4222-8222-222222222222"],"source_nets":["10.0.0.0/8"],"ports":["22"]}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if len(legacy.FromAddresses) != 2 || legacy.FromAddresses[0].Ref == "" || legacy.FromAddresses[1].Literal != "10.0.0.0/8" || len(legacy.Services) != 1 || legacy.Services[0].Literal != "22" {
		t.Errorf("legacy decode: %+v %+v", legacy.FromAddresses, legacy.Services)
	}
	// Schema 3: direction in is To This firewall (ADR P2), and the API is
	// told which old fields it used.
	if len(legacy.ToZones) != 1 || legacy.ToZones[0].ID != ThisFirewall || len(legacy.FromZones) != 0 || legacy.Direction() != "in" {
		t.Errorf("direction in: from %v to %v (%s)", legacy.FromZones, legacy.ToZones, legacy.Direction())
	}
	if d := DeprecatedRuleFields([]byte(`{"direction":"in","source":[],"from_zones":[]}`)); len(d) != 2 || d[0] != "direction" || d[1] != "source" {
		t.Errorf("deprecated: %v", d)
	}
	if err := json.Unmarshal([]byte(`{"name":"l","srouce":[]}`), &legacy); err == nil || !strings.Contains(err.Error(), "srouce") {
		t.Errorf("an unknown field must fail: %v", err)
	}
}
