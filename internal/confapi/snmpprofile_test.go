package confapi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// TestSNMPProfileUpdateAndDelete: an SNMP profile answers a real revision
// in its ETag and its body, and can be updated and deleted with If-Match.
// Before schema 6 its SNMP version hid the revision, the ETag was "0" and
// every update and delete was refused (#46).
func TestSNMPProfileUpdateAndDelete(t *testing.T) {
	r := newRig(t)
	cred := &model.Credential{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000046", Name: "community", Scope: model.ScopeGlobal},
		Type: "password", ValueSet: true}
	raw, _ := json.Marshal(cred)
	if _, err := r.store.Commit(context.Background(), "test", "credential", []confstore.Op{
		{Type: confstore.OpCreate, Kind: model.KindCredential, ID: cred.ID, Object: raw}}); err != nil {
		t.Fatal(err)
	}
	settle := func(res resp) {
		t.Helper()
		if res.header.Get("Testudo-Pending") != "" {
			r.settle()
		}
	}

	res := r.do("admin", "POST", "/api/v1/snmp-profiles", map[string]any{
		"name": "switches", "snmp_version": "v2c", "community_credential": cred.ID})
	if res.status != 201 {
		t.Fatalf("create: %d %s", res.status, res.body)
	}
	settle(res)
	obj := res.json(t)
	etag := res.header.Get("ETag")
	if etag == `"0"` || etag == "" {
		t.Fatalf("create answered ETag %s", etag)
	}
	if v, ok := obj["version"].(float64); !ok || v == 0 {
		t.Errorf("version in the body is %v, want the revision", obj["version"])
	}
	if obj["snmp_version"] != "v2c" {
		t.Errorf("snmp_version = %v", obj["snmp_version"])
	}

	obj["retries"] = 2
	res = r.do("admin", "PUT", "/api/v1/snmp-profiles/"+obj["id"].(string), obj, "If-Match: "+etag)
	if res.status != 200 {
		t.Fatalf("update with If-Match %s: %d %s", etag, res.status, res.body)
	}
	settle(res)
	if got := res.json(t); got["snmp_version"] != "v2c" || got["retries"].(float64) != 2 {
		t.Errorf("updated profile: %v", got)
	}
	res = r.do("admin", "DELETE", "/api/v1/snmp-profiles/"+obj["id"].(string), nil, "If-Match: "+res.header.Get("ETag"))
	if res.status != 204 {
		t.Fatalf("delete: %d %s", res.status, res.body)
	}
}
