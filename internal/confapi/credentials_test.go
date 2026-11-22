package confapi

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

type fakeKeeper struct {
	values map[string]string
	tried  []string
}

func (f *fakeKeeper) ReplaceCredential(id string, value []byte) (func(), error) {
	old, had := f.values[id]
	f.values[id] = string(value)
	return func() {
		if had {
			f.values[id] = old
		} else {
			delete(f.values, id)
		}
	}, nil
}

func (f *fakeKeeper) DeleteCredential(id string) error { delete(f.values, id); return nil }

func (f *fakeKeeper) TestCredential(_ context.Context, id string, user model.Entity) error {
	f.tried = append(f.tried, user.GetMeta().Name)
	if f.values[id] != "good" {
		return errors.New("401 Unauthorized")
	}
	return nil
}

// TestCredentialValuesAreWriteOnly: a value goes to the keeper, the
// credential records that it is set, and no answer carries it.
func TestCredentialValuesAreWriteOnly(t *testing.T) {
	r := newRig(t)
	keep := &fakeKeeper{values: map[string]string{}}
	r.srv.Config.Handler.(*Server).Credentials = keep
	cred := r.mustCreate("admin", "credentials", map[string]any{"name": "feed-key", "type": "query", "param": "key"})
	id := cred["id"].(string)
	r.mustCreate("admin", "intel-sources", map[string]any{"name": "feed", "importer": "addresses",
		"url": "https://intel.example.com/list", "credential": id})

	if res := r.do("viewer", "PUT", "/api/v1/credentials/"+id+"/value", map[string]string{"value": "good"}); res.status != 403 {
		t.Errorf("a reader sets a value: %d", res.status)
	}
	if len(keep.values) != 0 {
		t.Fatal("a refused write reached the secret store")
	}
	res := r.do("admin", "PUT", "/api/v1/credentials/"+id+"/value", map[string]string{"value": "good"})
	if res.status != 200 || strings.Contains(string(res.body), "good") {
		t.Fatalf("set: %d %s", res.status, res.body)
	}
	r.settle()
	if got := res.json(t); got["value_set"] != true || got["set_by"] != "admin" || keep.values[id] != "good" {
		t.Errorf("after set: %v, stored %q", got, keep.values[id])
	}
	if res := r.do("admin", "GET", "/api/v1/credentials/"+id, nil); strings.Contains(string(res.body), "good") {
		t.Errorf("read back: %s", res.body)
	}

	if res := r.do("viewer", "POST", "/api/v1/credentials/"+id+"/test", nil); res.status != 403 {
		t.Errorf("a reader tests a credential: %d", res.status)
	}
	res = r.do("admin", "POST", "/api/v1/credentials/"+id+"/test", nil)
	if res.status != 200 || !strings.Contains(string(res.body), `"ok":true`) || len(keep.tried) != 1 || keep.tried[0] != "feed" {
		t.Errorf("test: %d %s, tried %v", res.status, res.body, keep.tried)
	}
	if res := r.do("viewer", "GET", "/api/v1/credentials/status", nil); !strings.Contains(string(res.body), id) {
		t.Errorf("status: %d %s", res.status, res.body)
	}

	// A certificate credential has no value.
	m := r.mustCreate("admin", "credentials", map[string]any{"name": "client-cert", "type": "mtls"})
	if res := r.do("admin", "PUT", "/api/v1/credentials/"+m["id"].(string)+"/value", map[string]string{"value": "x"}); res.status != 422 {
		t.Errorf("a value for mtls: %d %s", res.status, res.body)
	}
	// Keys are not written into sources any more.
	res = r.do("admin", "POST", "/api/v1/intel-sources", map[string]any{"name": "inline", "importer": "addresses",
		"url": "https://intel.example.com/list?key={token}", "token": "s3cret"})
	if res.status != 422 || !strings.Contains(string(res.body), "Credentials") {
		t.Errorf("an inline token: %d %s", res.status, res.body)
	}

	// A client cannot say a value is set.
	res = r.do("admin", "POST", "/api/v1/credentials", map[string]any{"name": "liar", "type": "bearer", "value_set": true})
	if res.status != 201 || res.json(t)["value_set"] == true {
		t.Errorf("value_set from the client: %d %s", res.status, res.body)
	}
	r.settle()
	// A value comes with the credential, applied or in a change set; a
	// discarded set takes its value along.
	res = r.do("admin", "POST", "/api/v1/credentials", map[string]any{"name": "with-value", "type": "bearer", "value": "v1"})
	if got := res.json(t); res.status != 201 || got["value_set"] != true || keep.values[got["id"].(string)] != "v1" || strings.Contains(string(res.body), "v1") {
		t.Errorf("create with a value: %d %s", res.status, res.body)
	}
	r.settle()
	cs := r.do("admin", "POST", "/api/v1/changesets", map[string]any{"name": "src"}).json(t)["id"].(string)
	staged := "00000000-0000-4000-8000-000000000099"
	if res := r.do("admin", "POST", "/api/v1/credentials?changeset="+cs, map[string]any{"id": staged, "name": "staged", "type": "bearer", "value": "v2"}); res.status != 202 || keep.values[staged] != "v2" {
		t.Fatalf("staged with a value: %d %s", res.status, res.body)
	}
	if res := r.do("admin", "DELETE", "/api/v1/changesets/"+cs, nil); res.status != 204 || keep.values[staged] != "" {
		t.Errorf("discarded: %d, value %q", res.status, keep.values[staged])
	}
}
