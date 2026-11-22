package confapi

import (
	"fmt"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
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
