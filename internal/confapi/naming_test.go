package confapi

import (
	"net/http"
	"testing"
)

// The effective resolution is the node's to tell; a reader of the
// settings may ask. Testing a name makes the node resolve it: the
// diagnose action, not a read; the test passes the name on.
func TestNamingEndpoints(t *testing.T) {
	r := newRig(t)
	r.api.Naming = func() any { return map[string]any{"dns": map[string]any{"mode": "system"}} }
	var asked string
	r.api.NamingTest = func(_ *http.Request, name string) any { asked = name; return map[string]any{"name": name} }
	if res := r.do("viewer", "GET", "/api/v1/settings/effective", nil); res.status != 200 {
		t.Fatalf("effective as a reader: %d", res.status)
	}
	if res := r.do("fwonly", "GET", "/api/v1/settings/effective", nil); res.status != 403 {
		t.Fatalf("effective without the settings area: %d", res.status)
	}
	if res := r.do("viewer", "POST", "/api/v1/settings/effective/test", map[string]any{"name": "example.org"}); res.status != 403 || asked != "" {
		t.Fatalf("test as a reader: %d %q", res.status, asked)
	}
	if res := r.do("bob", "POST", "/api/v1/settings/effective/test", map[string]any{"name": "example.org"}); res.status != 200 || asked != "example.org" {
		t.Fatalf("test: %d %q", res.status, asked)
	}
}
