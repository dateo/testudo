package confapi

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

func TestEnforcementAsksOnlyForWhatTheCallerMayRead(t *testing.T) {
	r := newRig(t)
	var asked string
	r.api.Enforcement = func(kind model.Kind, ids []string) any {
		asked = fmt.Sprintf("%s %s", kind, strings.Join(ids, ","))
		return map[string]any{"kinds": map[string]any{}}
	}
	zone := r.do("admin", "POST", "/api/v1/zones", map[string]any{"name": "lan", "default_action": "drop"}).json(t)
	r.eng.Confirm("admin")
	user := r.do("admin", "POST", "/api/v1/users", map[string]any{"name": "carol", "username": "carol", "source": "local", "roles": []string{}}).json(t)
	zid, _ := zone["id"].(string)
	uid, _ := user["id"].(string)
	if zid == "" || uid == "" {
		t.Fatalf("not created: %v %v", zone, user)
	}
	r.eng.Confirm("admin")

	if res := r.do("fwonly", "GET", "/api/v1/enforcement?kind=filter_rule", nil); res.status != 200 || asked != "filter_rule " {
		t.Fatalf("filter rules as fwonly: %d %q", res.status, asked)
	}
	if res := r.do("fwonly", "GET", "/api/v1/enforcement?kind=route", nil); res.status != 403 {
		t.Errorf("routes as fwonly: %d", res.status)
	}
	// An id of a kind the caller cannot read is left out.
	r.do("fwonly", "GET", "/api/v1/enforcement?ids="+zid+","+uid, nil)
	if asked != " "+zid {
		t.Errorf("ids as fwonly: %q", asked)
	}
	if res := r.do("fwonly", "GET", "/api/v1/enforcement?kind=nothing", nil); res.status != 404 {
		t.Errorf("an unknown kind: %d", res.status)
	}
}

// A right to view a kind at one site reads the kind's enforcement, with
// only that site's objects (the console's lists for site-scoped users).
func TestEnforcementForASiteScopedReader(t *testing.T) {
	r := newRig(t)
	hq := r.mustCreate("admin", "sites", map[string]any{"name": "hq"})["id"].(string)
	branch := r.mustCreate("admin", "sites", map[string]any{"name": "branch"})["id"].(string)
	mine := r.mustCreate("admin", "zones", map[string]any{"name": "hq-lan", "default_action": "drop", "scope": "site:" + hq})["id"].(string)
	other := r.mustCreate("admin", "zones", map[string]any{"name": "branch-lan", "default_action": "drop", "scope": "site:" + branch})["id"].(string)
	r.api.Enforcement = func(kind model.Kind, ids []string) any {
		return map[string]any{"kinds": map[string]any{}, "objects": map[string]any{mine: map[string]any{"state": "applied"}, other: map[string]any{"state": "applied"}}}
	}
	users["hq-fw"] = Identity{Name: "hq-fw", Permissions: []string{"firewall:read@site:" + hq}}
	t.Cleanup(func() { delete(users, "hq-fw") })

	res := r.do("hq-fw", "GET", "/api/v1/enforcement?kind=zone", nil)
	if res.status != 200 {
		t.Fatalf("zones as a reader of hq: %d %s", res.status, res.body)
	}
	objs, _ := res.json(t)["objects"].(map[string]any)
	if _, ok := objs[mine]; !ok || objs[other] != nil {
		t.Errorf("objects: %v", objs)
	}
}
