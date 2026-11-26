package authz

import (
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

func TestAIActsWithinThePersonAndTheTags(t *testing.T) {
	kind := func(name string) model.KindInfo {
		k, ok := model.Lookup(name)
		if !ok {
			t.Fatalf("no kind %s", name)
		}
		return k
	}
	reader := Feature{Name: "explain", MaxRisk: "high"}
	low := Feature{Name: "suggest", MaxRisk: "low", MayPropose: true}
	admin := []string{"*:write"}
	cases := []struct {
		name  string
		perms []string
		f     Feature
		kind  string
		r     Request
		want  bool
	}{
		{"view within the person", []string{"firewall:read"}, reader, "filter_rule", Request{Action: "view", Resource: "firewall.filter_rule", Scope: model.ScopeGlobal}, true},
		{"not beyond the person", []string{"nac:read"}, reader, "filter_rule", Request{Action: "view", Resource: "firewall.filter_rule", Scope: model.ScopeGlobal}, false},
		{"credentials are never shown", admin, reader, "credential", Request{Action: "view", Resource: "objects.credential", Scope: model.ScopeGlobal}, false},
		{"over the feature's risk", admin, low, "filter_rule", Request{Action: "view", Resource: "firewall.filter_rule", Scope: model.ScopeGlobal}, false},
		{"a reader proposes nothing", admin, reader, "host", Request{Action: "update", Resource: "objects.host", Groups: []string{"general"}, Scope: model.ScopeGlobal}, false},
	}
	for _, c := range cases {
		d := DecideAI(c.perms, c.f, kind(c.kind), c.r, siteOf)
		if d.Allow != c.want {
			t.Errorf("%s: %v (%s), want %v", c.name, d.Allow, d.Reason, c.want)
		}
	}
	// Proposals need fields that take them; none do until reviewed.
	d := DecideAI(admin, low, kind("host"), Request{Action: "update", Resource: "objects.host", Groups: []string{"general"}, Scope: model.ScopeGlobal}, siteOf)
	if d.Allow {
		t.Errorf("a proposal to fields that take none: %+v", d)
	}
}
