package confapi

import (
	"testing"
)

// A user who may create vouchers at one site only is told where, and the
// site's name, without the right to read sites (#154).
func TestWhoamiSaysWhereALimitedRightCreates(t *testing.T) {
	r := newRig(t)
	hq := r.mustCreate("admin", "sites", map[string]any{"name": "berlin-hq"})["id"].(string)
	users["desk"] = Identity{Name: "desk", Permissions: []string{"access.voucher_batch:view@site:" + hq, "access.voucher_batch:create@site:" + hq}}
	t.Cleanup(func() { delete(users, "desk") })

	out := r.do("desk", "GET", "/api/v1/whoami", nil).json(t)
	vb := out["may"].(map[string]any)["voucher_batch"].(map[string]any)
	if at, _ := vb["create_at"].([]any); vb["create"] != true || len(at) != 1 || at[0] != "site:"+hq {
		t.Errorf("voucher rights: %v", vb)
	}
	if places, _ := out["places"].(map[string]any); places["site:"+hq] != "berlin-hq" {
		t.Errorf("places: %v", out["places"])
	}
	// Everywhere needs no list.
	adm := r.do("admin", "GET", "/api/v1/whoami", nil).json(t)
	if _, has := adm["may"].(map[string]any)["voucher_batch"].(map[string]any)["create_at"]; has {
		t.Errorf("an unlimited right lists scopes: %v", adm["may"].(map[string]any)["voucher_batch"])
	}
	// The right lets the create through at the site (whether the kind may
	// be scoped there is the model's to say).
	res := r.do("desk", "POST", "/api/v1/voucher-batches", map[string]any{"name": "lobby", "enabled": true, "count": 2, "duration": "24h", "scope": "site:" + hq})
	if res.status == 403 {
		t.Errorf("create at the site: %d %s", res.status, res.body)
	}
}
