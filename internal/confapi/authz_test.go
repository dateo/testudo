package confapi

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/model"
)

// A permission limited to a kind's field groups (ADR P1, Z2): logging of
// rules may be changed, what a rule matches may not, and nothing may be
// made or removed.
func TestFieldGroupsLimitAnUpdate(t *testing.T) {
	r := newRig(t)
	users["logger"] = Identity{Name: "logger", Permissions: []string{"*:read", "firewall.filter_rule:update[logging]"}}
	t.Cleanup(func() { delete(users, "logger") })
	rule := r.mustCreate("admin", "filter-rules", map[string]any{"name": "web-in", "enabled": true, "action": "accept",
		"to_zones": []string{model.ThisFirewall}, "protocol": "tcp"})
	get := func() map[string]any {
		cur, _ := r.store.Current().Get(model.KindFilterRule, rule["id"].(string))
		b, _ := json.Marshal(cur)
		var m map[string]any
		json.Unmarshal(b, &m)
		return m
	}
	put := func(m map[string]any) resp {
		return r.do("logger", "PUT", "/api/v1/filter-rules/"+rule["id"].(string), m, "If-Match: "+itoa(int64(m["version"].(float64))))
	}
	m := get()
	m["log"] = true
	if res := put(m); res.status != 200 {
		t.Fatalf("turning logging on (logging): %d %s", res.status, res.body)
	}
	r.settle()
	m = get()
	m["protocol"] = "udp"
	if res := put(m); res.status != 403 {
		t.Errorf("changing what the rule matches: %d %s", res.status, res.body)
	}
	if res := r.do("logger", "POST", "/api/v1/filter-rules", map[string]any{"name": "x", "action": "accept", "protocol": "any"}); res.status != 403 {
		t.Errorf("creating a rule: %d", res.status)
	}
	if res := r.do("logger", "DELETE", "/api/v1/filter-rules/"+rule["id"].(string), nil, "If-Match: "+itoa(int64(get()["version"].(float64)))); res.status != 403 {
		t.Errorf("deleting a rule: %d", res.status)
	}
	// The list still shows: the principal may change some rules.
	if res := r.do("logger", "GET", "/api/v1/filter-rules", nil); res.status != 200 {
		t.Errorf("reading the rules: %d", res.status)
	}
}

// The built-in roles are generated (ADR P3): a client may copy one, not
// change or remove it.
func TestBuiltinRolesAreReadOnly(t *testing.T) {
	r := newRig(t)
	role := r.mustCreate("admin", "roles", map[string]any{"name": "operator", "permissions": []string{"*:read"}})
	v := int64(role["version"].(float64))
	role["permissions"] = []string{"*:write"}
	if res := r.do("admin", "PUT", "/api/v1/roles/"+role["id"].(string), role, "If-Match: "+itoa(v)); res.status != 403 {
		t.Errorf("changing a built-in role: %d %s", res.status, res.body)
	}
	if res := r.do("admin", "DELETE", "/api/v1/roles/"+role["id"].(string), nil, "If-Match: "+itoa(v)); res.status != 403 {
		t.Errorf("deleting a built-in role: %d", res.status)
	}
	r.mustCreate("admin", "roles", map[string]any{"name": "operator-copy", "permissions": []string{"*:read", "firewall:write"}})
}

// Personal data goes only to whom may see it (ADR P4, Z2): the fields are
// left out and named in Testudo-Withheld. The read permissions of before
// keep showing them.
func TestPersonalDataNeedsViewPersonal(t *testing.T) {
	r := newRig(t)
	users["peek"] = Identity{Name: "peek", Permissions: []string{"iam.user:view"}}
	users["hr"] = Identity{Name: "hr", Permissions: []string{"iam.user:view", "iam.user:view.personal"}}
	t.Cleanup(func() { delete(users, "peek"); delete(users, "hr") })
	u := r.mustCreate("admin", "users", map[string]any{"name": "carol", "username": "carol", "source": "local", "email": "carol@example.org"})
	path := "/api/v1/users/" + u["id"].(string)
	res := r.do("peek", "GET", path, nil)
	if res.status != 200 {
		t.Fatalf("view: %d %s", res.status, res.body)
	}
	m := res.json(t)
	if m["email"] != nil || m["username"] != "" || !strings.Contains(res.header.Get("Testudo-Withheld"), "email") {
		t.Errorf("without view.personal: %v, withheld %q", m, res.header.Get("Testudo-Withheld"))
	}
	for _, who := range []string{"hr", "viewer"} {
		if m := r.do(who, "GET", path, nil).json(t); m["email"] != "carol@example.org" {
			t.Errorf("%s does not see the mail: %v", who, m)
		}
	}
}

// Every decision on a write is recorded, allowed or denied, with the
// permission that decided it or what was missing (ADR Z3).
func TestDecisionsAreRecorded(t *testing.T) {
	r := newRig(t)
	type rec struct {
		actor string
		allow bool
		perm  string
	}
	var got []rec
	r.api.Decided = func(actor string, req authz.Request, d authz.Decision) {
		got = append(got, rec{actor, d.Allow, d.Permission + d.Reason})
	}
	r.do("viewer", "POST", "/api/v1/aliases", map[string]any{"name": "x", "type": "geoip"})
	r.do("admin", "POST", "/api/v1/aliases", map[string]any{"name": "y", "type": "geoip"})
	if len(got) != 2 || got[0].actor != "viewer" || got[0].allow || !strings.Contains(got[0].perm, "needs firewall.alias:create") ||
		got[1].actor != "admin" || !got[1].allow || got[1].perm != "*:write" {
		t.Errorf("recorded: %+v", got)
	}
}

// What a person may change, and one access checked (ADR Z4): from the
// roles the model gives them, with the deciding permission.
func TestUserRightsAndCheckAccess(t *testing.T) {
	r := newRig(t)
	role := r.mustCreate("admin", "roles", map[string]any{"name": "opts", "permissions": []string{"*:read", "firewall.filter_rule:update[options]"}})
	u := r.mustCreate("admin", "users", map[string]any{"name": "dora", "username": "dora", "source": "local", "roles": []string{role["id"].(string)}})
	res := r.do("viewer", "GET", "/api/v1/users/"+u["id"].(string)+"/rights?resource=firewall.filter_rule&action=update&groups=options", nil)
	if res.status != 200 {
		t.Fatalf("rights: %d %s", res.status, res.body)
	}
	m := res.json(t)
	fr := m["may"].(map[string]any)["filter_rule"].(map[string]any)
	if fr["create"] != false || len(fr["update"].([]any)) != 1 {
		t.Errorf("filter_rule rights: %v", fr)
	}
	if c := m["check"].(map[string]any); c["allow"] != true || c["permission"] != "firewall.filter_rule:update[options]" {
		t.Errorf("check: %v", c)
	}
	res = r.do("viewer", "GET", "/api/v1/users/"+u["id"].(string)+"/rights?resource=firewall.filter_rule&action=create", nil)
	if c := res.json(t)["check"].(map[string]any); c["allow"] != false || c["reason"] == "" {
		t.Errorf("a create they may not: %v", c)
	}
	if res := r.do("fwonly", "GET", "/api/v1/users/"+u["id"].(string)+"/rights", nil); res.status != 403 {
		t.Errorf("without iam view: %d", res.status)
	}
}

// Settling someone else's pending change needs confirm.any or
// rollback.any on what it touched (ADR P1): a firewall writer no longer
// confirms a routing change, its author does.
func TestSettlingAnotherPersonsChange(t *testing.T) {
	r := newRig(t)
	res := r.do("alice", "POST", "/api/v1/vrfs", map[string]any{"name": "tenant", "table": 100})
	if res.status != 201 {
		t.Fatalf("alice's change: %d %s", res.status, res.body)
	}
	if res := r.do("bob", "POST", "/api/v1/apply/confirm", nil); res.status != 403 {
		t.Errorf("bob confirming alice's routing change: %d %s", res.status, res.body)
	}
	if res := r.do("bob", "POST", "/api/v1/apply/rollback", nil); res.status != 403 {
		t.Errorf("bob rolling back alice's routing change: %d %s", res.status, res.body)
	}
	if res := r.do("alice", "POST", "/api/v1/apply/confirm", nil); res.status != 204 {
		t.Errorf("alice confirming her own change: %d %s", res.status, res.body)
	}
}

// Another person's change set shows only to who may view every change in
// it (ADR Z1).
func TestChangeSetsShowWhatTheReaderMayView(t *testing.T) {
	r := newRig(t)
	cs := r.do("admin", "POST", "/api/v1/changesets", map[string]any{"name": "new user"})
	id := cs.json(t)["id"].(string)
	if res := r.do("admin", "POST", "/api/v1/users?changeset="+id, map[string]any{"name": "eve", "username": "eve", "source": "local"}); res.status != 202 {
		t.Fatalf("staging: %d %s", res.status, res.body)
	}
	if res := r.do("fwonly", "GET", "/api/v1/changesets/"+id, nil); res.status != 404 {
		t.Errorf("a firewall reader sees a change to users: %d", res.status)
	}
	if res := r.do("viewer", "GET", "/api/v1/changesets/"+id, nil); res.status != 200 {
		t.Errorf("a reader of everything: %d", res.status)
	}
	list := r.do("fwonly", "GET", "/api/v1/changesets", nil)
	if strings.Contains(string(list.body), id) {
		t.Errorf("listed to a firewall reader: %s", list.body)
	}
}

// A permission for the printers: hosts tagged printers may be changed,
// others not, and a host may not be moved out of reach by removing its
// tag (ADR P2).
func TestTagScopeThroughTheAPI(t *testing.T) {
	r := newRig(t)
	users["printers"] = Identity{Name: "printers", Permissions: []string{"objects.host:view@tag:printers", "objects.host:update@tag:printers"}}
	t.Cleanup(func() { delete(users, "printers") })
	p := r.mustCreate("admin", "hosts", map[string]any{"name": "pr1", "addresses": []string{"192.0.2.5"}, "tags": []string{"printers"}})
	o := r.mustCreate("admin", "hosts", map[string]any{"name": "pc1", "addresses": []string{"192.0.2.6"}})
	if res := r.do("printers", "GET", "/api/v1/hosts", nil); res.status != 200 || !strings.Contains(string(res.body), "pr1") || strings.Contains(string(res.body), "pc1") {
		t.Errorf("list: %d %s", res.status, res.body)
	}
	p["description"] = "second floor"
	if res := r.do("printers", "PUT", "/api/v1/hosts/"+p["id"].(string), p, "If-Match: "+itoa(int64(p["version"].(float64)))); res.status != 200 {
		t.Fatalf("a printer: %d %s", res.status, res.body)
	}
	r.settle()
	o["description"] = "x"
	if res := r.do("printers", "PUT", "/api/v1/hosts/"+o["id"].(string), o, "If-Match: "+itoa(int64(o["version"].(float64)))); res.status != 404 && res.status != 403 {
		t.Errorf("another host: %d", res.status)
	}
	cur := r.do("admin", "GET", "/api/v1/hosts/"+p["id"].(string), nil).json(t)
	cur["tags"] = []string{}
	o2 := r.do("printers", "PUT", "/api/v1/hosts/"+p["id"].(string), cur, "If-Match: "+itoa(int64(cur["version"].(float64))))
	if o2.status != 403 {
		t.Errorf("removing the tag that gives access: %d %s", o2.status, o2.body)
	}
}

// References show only the objects the caller may see (ADR Z1).
func TestReferencesShowWhatTheCallerMaySee(t *testing.T) {
	r := newRig(t)
	users["printers"] = Identity{Name: "printers", Permissions: []string{"objects.host_group:view", "objects.host:view@tag:printers"}}
	t.Cleanup(func() { delete(users, "printers") })
	p := r.mustCreate("admin", "hosts", map[string]any{"name": "pr1", "addresses": []string{"192.0.2.5"}, "tags": []string{"printers"}})
	o := r.mustCreate("admin", "hosts", map[string]any{"name": "pc1", "addresses": []string{"192.0.2.6"}})
	g := r.mustCreate("admin", "host-groups", map[string]any{"name": "floor2", "members": []string{p["id"].(string), o["id"].(string)}})
	for _, path := range []string{"/uses", "/references?direction=uses"} {
		res := r.do("printers", "GET", "/api/v1/host-groups/"+g["id"].(string)+path, nil)
		if res.status != 200 || !strings.Contains(string(res.body), p["id"].(string)) || strings.Contains(string(res.body), o["id"].(string)) {
			t.Errorf("%s: %d %s", path, res.status, res.body)
		}
	}
}
