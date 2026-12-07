package confapi

import (
	"testing"
)

// TestAccessTry (ADR 0043): the editor's Try it runs an unsaved workflow
// for a person: an OIDC user skips the guarded second factor (standing),
// a local one is left with it, a person the who step does not name fails
// there; the caller needs access_policy:view.
func TestAccessTry(t *testing.T) {
	r := newRig(t)
	olga := r.mustCreate("admin", "users", map[string]any{"name": "olga", "username": "olga", "source": "oidc"})["id"].(string)
	lars := r.mustCreate("admin", "users", map[string]any{"name": "lars", "username": "lars", "source": "local"})["id"].(string)
	steps := []map[string]any{
		{"type": "who", "users": []string{olga, lars}},
		{"type": "second_factor", "when": map[string]any{"signed_in_through": []string{"local", "ldap"}}},
		{"type": "grant", "max_duration": "4h"},
	}
	try := func(user, as string) map[string]any {
		t.Helper()
		res := r.do(as, "POST", "/api/v1/access-policies/try", map[string]any{"steps": steps, "user": user})
		if res.status != 200 {
			t.Fatalf("try %s: %d %s", user, res.status, res.body)
		}
		return res.json(t)
	}
	if o := try(olga, "viewer"); o["standing"] != true || o["path"] != "who, second_factor skipped (signed in through oidc), grant" {
		t.Errorf("OIDC user: %v", o)
	}
	if o := try(lars, "viewer"); o["standing"] != false || o["path"] != "who, second_factor pending, grant" {
		t.Errorf("local user: %v", o)
	}
	steps[0]["users"] = []string{olga}
	if o := try(lars, "viewer"); o["named"] != false || o["path"] != "who fail (not named by users, groups or everyone)" {
		t.Errorf("not named: %v", o)
	}
	if res := r.do("fwonly", "POST", "/api/v1/access-policies/try", map[string]any{"steps": steps, "user": olga}); res.status != 403 {
		t.Errorf("without access_policy:view: %d", res.status)
	}
	if res := r.do("viewer", "POST", "/api/v1/access-policies/try", map[string]any{"steps": steps}); res.status != 400 {
		t.Errorf("without a user: %d", res.status)
	}
}
