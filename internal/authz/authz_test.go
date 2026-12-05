package authz

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/perm"
)

const (
	siteA = "site:11111111-1111-4111-8111-111111111111"
	siteB = "site:22222222-2222-4222-8222-222222222222"
	nodeA = "node:33333333-3333-4333-8333-333333333333" // at site A
	nodeB = "node:44444444-4444-4444-8444-444444444444" // at site B
)

func siteOf(node string) string {
	switch node {
	case "33333333-3333-4333-8333-333333333333":
		return "11111111-1111-4111-8111-111111111111"
	case "44444444-4444-4444-8444-444444444444":
		return "22222222-2222-4222-8222-222222222222"
	}
	return ""
}

// The permissions of before mean what they meant (P5): for every area,
// verb and object scope, Decide answers as perm.HasAt did, for the
// built-in roles and for limited custom ones. Nothing is widened.
func TestOldPermissionsAreNotWidened(t *testing.T) {
	sets := [][]string{
		{"*:write"}, {"*:read"},
		{"*:read", "firewall:write", "routing:write", "vpn:write", "loadbalancer:write", "interfaces:write", "access:write", "services:write", "discovery:write", "nac:write"},
		{"*:read", "access:write"},
		{"firewall:write@" + siteA}, {"firewall:read@" + nodeA}, {"nac:write@" + nodeB, "objects:read"},
		{"*:write@" + siteB}, {"*:read@" + nodeA, "routing:write@" + siteA},
	}
	areas := []string{"firewall", "routing", "objects", "nac", "system", "access"}
	scopes := []model.Scope{model.ScopeGlobal, siteA, siteB, nodeA, nodeB}
	for _, perms := range sets {
		for _, area := range areas {
			res := area + ".some_kind"
			for _, sc := range scopes {
				for verb, actions := range map[string][]string{"read": {"view"}, "write": {"create", "update", "delete"}} {
					old := perm.HasAt(perms, area, verb, sc, siteOf)
					for _, a := range actions {
						r := Request{Action: a, Resource: res, Scope: sc}
						if a == "update" {
							r.Groups = []string{"general"}
						}
						if got := Decide(perms, r, siteOf).Allow; got != old {
							t.Errorf("%v %s %s at %s: new %v, old %v", perms, a, res, sc, got, old)
						}
					}
				}
			}
			// Not an object (history, export): only an unlimited grant.
			for verb, a := range map[string]string{"read": "view", "write": "create"} {
				old := perm.Has(perms, area, verb)
				if got := Decide(perms, Request{Action: a, Resource: area + ".*"}, siteOf).Allow; got != old {
					t.Errorf("%v %s %s (not an object): new %v, old %v", perms, a, area, got, old)
				}
			}
		}
	}
}

// An area's write brings only its own operational actions: a nac writer
// no longer dumps packets (the legacy operator rank gave it to any writer).
func TestOperationalActionsComeWithTheirArea(t *testing.T) {
	cases := []struct {
		perms  []string
		action string
		res    string
		want   bool
	}{
		{[]string{"nac:write"}, "tcpdump.start", "firewall.*", false},
		{[]string{"firewall:write"}, "tcpdump.start", "firewall.*", true},
		{[]string{"interfaces:write"}, "capture.start", "interfaces.*", true},
		{[]string{"firewall:write"}, "scan.start", "discovery.*", false},
		{[]string{"discovery:write"}, "scan.start", "discovery.*", true},
		{[]string{"*:write"}, "credential.use", "objects.credential", true},
		{[]string{"objects:write"}, "credential.use", "objects.credential", false},
	}
	for _, c := range cases {
		if got := Decide(c.perms, Request{Action: c.action, Resource: c.res}, siteOf).Allow; got != c.want {
			t.Errorf("%v %s on %s: %v, want %v", c.perms, c.action, c.res, got, c.want)
		}
	}
}

// The new form limits by resource, action, field groups and scope.
func TestFineGrainedPermissions(t *testing.T) {
	logOnly := []string{"firewall.filter_rule:view", "firewall.filter_rule:update[options]@" + siteA}
	cases := []struct {
		r    Request
		want bool
	}{
		{Request{Action: "update", Resource: "firewall.filter_rule", Groups: []string{"options"}, Scope: nodeA}, true}, // a site's grant reaches its nodes
		{Request{Action: "update", Resource: "firewall.filter_rule", Groups: []string{"options", "match"}, Scope: siteA}, false},
		{Request{Action: "update", Resource: "firewall.filter_rule", Groups: []string{"options"}, Scope: siteB}, false},
		{Request{Action: "create", Resource: "firewall.filter_rule", Scope: siteA}, false},
		{Request{Action: "update", Resource: "firewall.nat_rule", Groups: []string{"options"}, Scope: siteA}, false},
		{Request{Action: "view", Resource: "firewall.filter_rule", Scope: siteB}, true},
	}
	for _, c := range cases {
		d := Decide(logOnly, c.r, siteOf)
		if d.Allow != c.want {
			t.Errorf("%+v: %v (%s), want %v", c.r, d.Allow, d.Reason, c.want)
		}
		if !d.Allow && d.Reason == "" {
			t.Errorf("%+v: a denial without a reason", c.r)
		}
	}
	if d := Decide([]string{"firewall.*:*"}, Request{Action: "apply", Resource: "firewall.nat_rule", Scope: siteA}, siteOf); !d.Allow || d.Permission != "firewall.*:*" {
		t.Errorf("an area's every action: %+v", d)
	}
	for _, bad := range []string{"firewall", "firewall.filter_rule:", "Firewall.x:view", "x:view@site:nope", "x:view[]"} {
		if Valid(bad) {
			t.Errorf("%q is valid", bad)
		}
	}
}

// What is handed on (a token, a role edited by someone limited) is never
// wider than what its maker holds.
func TestWithin(t *testing.T) {
	have := []string{"firewall:write@" + siteA, "objects:read"}
	cases := map[string]bool{
		"firewall:write@" + siteA:                            true,
		"firewall:write@" + nodeA:                            true,
		"firewall:write":                                     false,
		"firewall.filter_rule:update[options]@" + siteA:      true,
		"firewall.filter_rule:update[options]":               false,
		"objects.host:view":                                  true,
		"objects.host:update[general]":                       false,
		"*:read":                                             false,
		fmt.Sprintf("firewall.filter_rule:delete@%s", siteB): false,
	}
	for want, ok := range cases {
		if got := Within(have, want, siteOf); got != ok {
			t.Errorf("Within(%v, %q) = %v, want %v", have, want, got, ok)
		}
	}
}

// The system area of before is split (QP1): its permissions keep reaching
// every part; a part's permission reaches that part only.
func TestSystemIsSplit(t *testing.T) {
	for _, res := range []string{"iam.user", "pki.certificate", "settings.node_settings", "logging.log_export", "system.cluster_x"} {
		if !Decide([]string{"system:write"}, Request{Action: "create", Resource: res}, siteOf).Allow {
			t.Errorf("system:write no longer reaches %s", res)
		}
		if !Decide([]string{"system:read"}, Request{Action: "view", Resource: res}, siteOf).Allow {
			t.Errorf("system:read no longer reaches %s", res)
		}
	}
	if Decide([]string{"pki:write"}, Request{Action: "create", Resource: "iam.user"}, siteOf).Allow {
		t.Error("certificate administration edits users")
	}
	if !Decide([]string{"pki:write"}, Request{Action: "update", Resource: "pki.certificate", Groups: []string{"general"}}, siteOf).Allow {
		t.Error("pki:write cannot change certificates")
	}
	if !Within([]string{"system:write"}, "iam:write", siteOf) || Within([]string{"iam:write"}, "system:write", siteOf) {
		t.Error("Within across the split")
	}
}

// Scopes that look at the object (P2): a tag, the objects one made, the
// members of a host group, a section of the rule base.
func TestObjectScopes(t *testing.T) {
	const zA, zB = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	printer := &model.Host{Meta: model.Meta{ID: "h1", CreatedBy: "alice"}, Tags: []string{"printers"}}
	other := &model.Host{Meta: model.Meta{ID: "h2", CreatedBy: "bob", Labels: map[string]string{"printers": "yes"}}}
	plain := &model.Host{Meta: model.Meta{ID: "h3", CreatedBy: "bob"}}
	rule := &model.FilterRule{FromZones: []model.Ref[model.Zone]{{ID: zA}}, ToZones: []model.Ref[model.Zone]{{ID: zB}}}
	inGroup := func(g string, o model.Entity) bool {
		return g == "11111111-2222-4333-8444-555555555555" && o.GetMeta().ID == "h3"
	}
	dec := func(perm, action string, obj model.Entity, who string) bool {
		return Decide([]string{perm}, Request{Action: action, Resource: "objects.host", Groups: []string{"general"}, Scope: model.ScopeGlobal,
			Object: obj, Principal: who, MemberOf: inGroup}, siteOf).Allow
	}
	if !dec("objects.host:update@tag:printers", "update", printer, "x") || !dec("objects.host:update@tag:printers", "update", other, "x") || dec("objects.host:update@tag:printers", "update", plain, "x") {
		t.Error("tag scope")
	}
	if !dec("objects.host:delete@owner", "delete", printer, "alice") || dec("objects.host:delete@owner", "delete", plain, "alice") || !dec("objects.host:create@owner", "create", plain, "alice") {
		t.Error("owner scope")
	}
	if !dec("objects.host:view@group:11111111-2222-4333-8444-555555555555", "view", plain, "x") || dec("objects.host:view@group:11111111-2222-4333-8444-555555555555", "view", printer, "x") {
		t.Error("group scope")
	}
	sec := "firewall.filter_rule:update@section:" + zA + "," + zB
	if !Decide([]string{sec}, Request{Action: "update", Resource: "firewall.filter_rule", Groups: []string{"general"}, Scope: model.ScopeGlobal, Object: rule}, siteOf).Allow {
		t.Error("section scope: a rule of the section")
	}
	rule.ToZones = []model.Ref[model.Zone]{{ID: zA}}
	if Decide([]string{sec}, Request{Action: "update", Resource: "firewall.filter_rule", Groups: []string{"general"}, Scope: model.ScopeGlobal, Object: rule}, siteOf).Allow {
		t.Error("section scope: a rule of another section")
	}
	if !Within([]string{"objects.host:update@tag:printers"}, "objects.host:update@tag:printers", siteOf) || Within([]string{"objects.host:update@tag:printers"}, "objects.host:update", siteOf) ||
		Within([]string{"objects.host:update@tag:printers"}, "objects.host:update@tag:cameras", siteOf) {
		t.Error("Within with object scopes")
	}
	for _, ok := range []string{"objects.host:view@owner", "objects.host:view@tag:print-ers.1", "firewall.filter_rule:view@section:" + zA + "," + zB} {
		if !Valid(ok) {
			t.Errorf("%s is not valid", ok)
		}
	}
	if Valid("objects:read@tag:x") {
		t.Error("an area permission of before with an object scope is valid")
	}
}

// The audit log is for administrators and auditors: a plain read carries
// view.personal for objects, not for who did what.
func TestReadsAudit(t *testing.T) {
	for perms, want := range map[string]bool{
		"*:write":                true,
		"*:read *:view.personal": true,
		"*:read system:write":    true,
		"system.*:view.personal": true,
		"*:read":                 false,
		"system:read":            false,
		"*:read iam:write":       false,
		"*:read firewall:write":  false,
		"*:view.personal@site:00000000-0000-4000-8000-000000000001": false,
	} {
		if got := ReadsAudit(strings.Fields(perms)); got != want {
			t.Errorf("%s: %v, want %v", perms, got, want)
		}
	}
}
