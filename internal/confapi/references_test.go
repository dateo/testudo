package confapi

import (
	"strings"
	"testing"
)

// References name the role of each reference and say how it is related.
func TestReferencesEndpoint(t *testing.T) {
	r := newRig(t)
	zone := r.mustCreate("admin", "zones", map[string]any{"name": "lan", "default_action": "drop"})
	rule := r.mustCreate("admin", "filter-rules", map[string]any{"name": "to-lan", "action": "accept", "direction": "forward",
		"protocol": "any", "enabled": true, "destination_zone": zone["id"]})
	res := r.do("viewer", "GET", "/api/v1/zones/"+zone["id"].(string)+"/references", nil)
	if res.status != 200 {
		t.Fatalf("references: %d %s", res.status, res.body)
	}
	items := res.json(t)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items: %s", res.body)
	}
	it := items[0].(map[string]any)
	if it["id"] != rule["id"] || it["role"] != "matches_to" || it["phrase"] != "matches traffic to" || it["how"] != "direct" || it["depth"] != 1.0 {
		t.Errorf("the rule's reference: %v", it)
	}
	uses := r.do("viewer", "GET", "/api/v1/filter-rules/"+rule["id"].(string)+"/references?direction=uses", nil).json(t)["items"].([]any)
	if len(uses) != 1 || uses[0].(map[string]any)["id"] != zone["id"] {
		t.Errorf("uses: %v", uses)
	}
	if r.do("viewer", "GET", "/api/v1/zones/"+zone["id"].(string)+"/references?direction=sideways", nil).status != 400 {
		t.Error("a direction that does not exist")
	}
}

// A new alias of addresses or ports is refused with where they went.
func TestLegacyAliasTypesAreRefused(t *testing.T) {
	r := newRig(t)
	for typ, where := range map[string]string{"host": "Hosts", "network": "Hosts", "port": "Services"} {
		res := r.do("admin", "POST", "/api/v1/aliases", map[string]any{"name": "x-" + typ, "type": typ, "entries": []string{"1"}})
		if res.status != 422 || !strings.Contains(string(res.body), where) {
			t.Errorf("%s: %d %s", typ, res.status, res.body)
		}
	}
	if res := r.do("admin", "POST", "/api/v1/aliases", map[string]any{"name": "geo", "type": "geoip", "entries": []string{"DE"}}); res.status != 201 {
		t.Errorf("a GeoIP alias: %d %s", res.status, res.body)
	}
}
