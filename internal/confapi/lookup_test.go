package confapi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestReferencesLookupAndCatalog: an object's references both ways, the
// policy lookup and the service catalogue, with their permissions.
func TestReferencesLookupAndCatalog(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	web := &model.Alias{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000001", Name: "web"}, Type: "host", Entries: []string{"10.0.0.10"}}
	rule := &model.FilterRule{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000002", Name: "to-web"}, Enabled: true, Action: "accept",
		Direction: "forward", Protocol: "tcp", Services: model.LiteralMatches("443"), Destination: model.RefMatches(web.ID)}
	for _, e := range []model.Entity{web, rule} {
		if _, err := r.store.Create(ctx, "test", e); err != nil {
			t.Fatal(err)
		}
	}
	res := r.do("viewer", "GET", "/api/v1/filter-rules/"+rule.ID+"/uses", nil)
	var uses []map[string]any
	json.Unmarshal(res.body, &uses)
	if res.status != 200 || len(uses) != 1 || uses[0]["name"] != "web" || uses[0]["field"] != "destination[0]" {
		t.Errorf("uses: %d %s", res.status, res.body)
	}
	res = r.do("viewer", "GET", "/api/v1/aliases/"+web.ID+"/used-by", nil)
	if res.status != 200 || !strings.Contains(string(res.body), `"to-web"`) {
		t.Errorf("used-by: %d %s", res.status, res.body)
	}
	res = r.do("fwonly", "GET", "/api/v1/policy-lookup?src=192.0.2.1&dst=10.0.0.10&port=443", nil)
	if m := res.json(t); res.status != 200 || m["verdict"] != "accept" || m["rule"].(map[string]any)["name"] != "to-web" {
		t.Errorf("lookup: %d %s", res.status, res.body)
	}
	if res := r.do("fwonly", "GET", "/api/v1/zone-matrix", nil); res.status != 200 || !strings.Contains(string(res.body), `"cells"`) {
		t.Errorf("zone matrix: %d %s", res.status, res.body)
	}
	if res := r.do("fwonly", "GET", "/api/v1/policy-lookup?src=x&dst=10.0.0.10", nil); res.status != 400 {
		t.Errorf("a bad address: %d", res.status)
	}
	if res := r.do("nobody", "GET", "/api/v1/policy-lookup?src=192.0.2.1&dst=10.0.0.10", nil); res.status == 200 {
		t.Error("a lookup without permission")
	}
	res = r.do("viewer", "GET", "/api/v1/services/catalog", nil)
	if res.status != 200 || !strings.Contains(string(res.body), `"name":"SSH"`) {
		t.Errorf("catalog: %d %s", res.status, res.body[:min(len(res.body), 200)])
	}
}

// TestObjectHistory: the history of one object is the records that changed
// it, newest first.
func TestObjectHistory(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	a := &model.Alias{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000001", Name: "a"}, Type: "host", Entries: []string{"10.0.0.1"}}
	b := &model.Alias{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000002", Name: "b"}, Type: "host", Entries: []string{"10.0.0.2"}}
	for _, e := range []model.Entity{a, b} {
		if _, err := r.store.Create(ctx, "test", e); err != nil {
			t.Fatal(err)
		}
	}
	cur, _ := r.store.Current().Get(model.KindAlias, a.ID)
	upd := *cur.(*model.Alias)
	upd.Entries = []string{"10.0.0.9"}
	if _, err := r.store.Update(ctx, "test", &upd, upd.Version); err != nil {
		t.Fatal(err)
	}
	res := r.do("viewer", "GET", "/api/v1/history?kind=alias&id="+a.ID, nil)
	var recs []map[string]any
	json.Unmarshal(res.body, &recs)
	if res.status != 200 || len(recs) != 2 || recs[0]["index"].(float64) < recs[1]["index"].(float64) {
		t.Errorf("history of a: %d %s", res.status, res.body)
	}
	res = r.do("viewer", "GET", "/api/v1/history?limit=10", nil)
	json.Unmarshal(res.body, &recs)
	if len(recs) != 3 {
		t.Errorf("whole history: %d records", len(recs))
	}
}
