package confapi

import (
	"testing"
)

// A user who may create vouchers at one site only is told where, and the
// site's name, without the right to read sites (#154).
func TestWhoamiSaysWhereALimitedRightCreates(t *testing.T) {
	r := newRig(t)
	hq := r.mustCreate("admin", "sites", map[string]any{"name": "berlin-hq"})["id"].(string)
	users["desk"] = Identity{Name: "desk", Permissions: []string{"access.voucher_batch:view@site:" + hq, "access.voucher_batch:create@site:" + hq, "access.voucher_batch:export@site:" + hq}}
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
	// The batch is made at the site, for the site's portal (#154).
	zone := r.mustCreate("admin", "zones", map[string]any{"name": "guest", "default_action": "drop", "scope": "site:" + hq})["id"].(string)
	portal := r.mustCreate("admin", "captive-portals", map[string]any{"name": "lobby", "scope": "site:" + hq, "enabled": true,
		"zones": []string{zone}, "methods": []string{"vouchers"}})["id"].(string)
	r.eng.Confirm("admin")
	res := r.do("desk", "POST", "/api/v1/voucher-batches", map[string]any{"name": "lobby", "enabled": true, "portal": portal,
		"count": 2, "duration": "24h", "scope": "site:" + hq})
	if res.status != 201 {
		t.Errorf("create at the site: %d %s", res.status, res.body)
	}
	// She prints the codes of her site's batch, not of another's.
	r.api.VoucherCodes = func(string) (any, error) { return []string{"code"}, nil }
	batch := res.json(t)["id"].(string)
	if res := r.do("desk", "GET", "/api/v1/voucher-batches/"+batch+"/codes", nil); res.status != 200 {
		t.Errorf("codes of her batch: %d %s", res.status, res.body)
	}
	r.eng.Confirm("desk")
	elsewhere := r.mustCreate("admin", "voucher-batches", map[string]any{"name": "global", "enabled": true, "portal": portal,
		"count": 1, "duration": "1h", "scope": "global"})["id"].(string)
	r.eng.Confirm("admin")
	if res := r.do("desk", "GET", "/api/v1/voucher-batches/"+elsewhere+"/codes", nil); res.status != 403 {
		t.Errorf("codes of a batch not hers: %d", res.status)
	}
	if res := r.do("desk", "POST", "/api/v1/voucher-batches", map[string]any{"name": "everywhere", "enabled": true, "portal": portal,
		"count": 2, "duration": "24h", "scope": "global"}); res.status != 403 {
		t.Errorf("create everywhere: %d %s", res.status, res.body)
	}
}
