package confapi

import (
	"testing"
)

// A policy set placed twice: the sync makes each instance's rules in one
// change set, a change to the set touches every instance, a second sync
// has nothing to do, and a detach leaves ordinary rules.
func TestPolicySetSyncAndDetach(t *testing.T) {
	r := newRig(t)
	lan := r.mustCreate("admin", "zones", map[string]any{"name": "lan", "default_action": "drop"})["id"]
	guest := r.mustCreate("admin", "zones", map[string]any{"name": "guest", "default_action": "drop"})["id"]
	dns := r.mustCreate("admin", "services", map[string]any{"name": "dns", "protocol": "tcp+udp", "ports": []string{"53"}})["id"]
	set := r.mustCreate("admin", "policy-sets", map[string]any{"name": "basics", "rules": []map[string]any{
		{"name": "dns", "action": "accept", "protocol": "any", "services": []any{dns}},
	}})
	for i, z := range []any{lan, guest} {
		r.mustCreate("admin", "policy-set-instances", map[string]any{"name": []string{"lan-basics", "guest-basics"}[i], "set": set["id"],
			"enabled": true, "direction": "forward", "source_zone": z, "sequence": 100 + 100*i})
	}
	sync := func() map[string]any {
		res := r.do("admin", "POST", "/api/v1/policy-sets/"+set["id"].(string)+"/sync", nil)
		if res.status != 200 {
			t.Fatalf("sync: %d %s", res.status, res.body)
		}
		out := res.json(t)
		if cs, _ := out["changeset"].(string); cs != "" {
			if res := r.do("admin", "POST", "/api/v1/apply", map[string]any{"changesets": []string{cs}}); res.status != 200 {
				t.Fatalf("apply: %d %s", res.status, res.body)
			}
			r.settle()
		}
		return out
	}
	out := sync()
	insts := out["instances"].([]any)
	if len(insts) != 2 || insts[0].(map[string]any)["created"] != 1.0 {
		t.Fatalf("first sync: %v", out)
	}
	if n := len(r.store.Current().List("filter_rule")); n != 2 {
		t.Fatalf("%d rules after the first sync", n)
	}
	// The set gains a rule: each instance gains it, in one change.
	cur := r.do("admin", "GET", "/api/v1/policy-sets/"+set["id"].(string), nil).json(t)
	cur["rules"] = append(cur["rules"].([]any), map[string]any{"name": "ping", "action": "accept", "protocol": "icmp"})
	if res := r.do("admin", "PUT", "/api/v1/policy-sets/"+set["id"].(string), cur, `If-Match: "`+fmtVersion(cur)+`"`); res.status != 200 {
		t.Fatalf("edit the set: %d %s", res.status, res.body)
	}
	r.settle()
	out = sync()
	for _, i := range out["instances"].([]any) {
		if m := i.(map[string]any); m["created"] != 1.0 || m["updated"] != 0.0 {
			t.Errorf("after the set changed: %v", m)
		}
	}
	if out := sync(); out["changeset"] != nil {
		t.Errorf("a second sync changes: %v", out)
	}
	// Detach the guest instance: its rules stay, unlinked.
	var guestInst string
	for _, e := range r.store.Current().List("policy_set_instance") {
		if e.GetMeta().Name == "guest-basics" {
			guestInst = e.GetMeta().ID
		}
	}
	res := r.do("admin", "POST", "/api/v1/policy-set-instances/"+guestInst+"/detach", nil)
	cs := res.json(t)["changeset"].(string)
	if res := r.do("admin", "POST", "/api/v1/apply", map[string]any{"changesets": []string{cs}}); res.status != 200 {
		t.Fatalf("apply the detach: %d %s", res.status, res.body)
	}
	r.settle()
	linked := 0
	for _, e := range r.store.Current().List("filter_rule") {
		if e.GetMeta().MadeWith != nil {
			linked++
		}
	}
	if n := len(r.store.Current().List("filter_rule")); n != 4 || linked != 2 {
		t.Errorf("after the detach: %d rules, %d linked", n, linked)
	}
}

func fmtVersion(o map[string]any) string {
	v, _ := o["version"].(float64)
	return itoa(int64(v))
}
