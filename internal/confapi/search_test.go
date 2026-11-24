package confapi

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestSearchForThePicker: names, addresses both ways (an address finds the
// networks around it, a network the hosts in it), canonical literals, and
// only the sources the caller may read.
func TestSearchForThePicker(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	for _, e := range []model.Entity{
		&model.Host{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000011", Name: "web-01", Description: "public web server"}, Addresses: []string{"10.20.0.15"}},
		&model.Host{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000012", Name: "db-01"}, Addresses: []string{"10.30.0.5"}},
		&model.Alias{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000013", Name: "lan"}, Type: "network", Entries: []string{"10.20.0.0/16"}},
	} {
		if _, err := r.store.Create(ctx, "test", e); err != nil {
			t.Fatal(err)
		}
	}
	type answer struct {
		Groups []struct {
			Source string
			Total  int
			Items  []struct{ ID, Name, Value string }
		}
		Literal *struct{ Type, Canonical string }
	}
	ask := func(user, q string) answer {
		t.Helper()
		res := r.do(user, "GET", "/api/v1/search?sources=host,alias&q="+q, nil)
		if res.status != 200 {
			t.Fatalf("search %q: %d %s", q, res.status, res.body)
		}
		var a answer
		if err := json.Unmarshal(res.body, &a); err != nil {
			t.Fatal(err)
		}
		return a
	}
	names := func(a answer) map[string]bool {
		out := map[string]bool{}
		for _, g := range a.Groups {
			for _, it := range g.Items {
				out[it.Name] = true
			}
		}
		return out
	}
	if n := names(ask("viewer", "web")); !n["web-01"] || n["db-01"] {
		t.Errorf("by name: %v", n)
	}
	if n := names(ask("viewer", "public")); !n["web-01"] {
		t.Errorf("by description: %v", n)
	}
	a := ask("viewer", "10.20.0.15")
	if n := names(a); !n["web-01"] || !n["lan"] || n["db-01"] {
		t.Errorf("an address finds its host and the network around it: %v", n)
	}
	if a.Literal == nil || a.Literal.Type != "address" {
		t.Errorf("literal: %+v", a.Literal)
	}
	a = ask("viewer", "10.20.0.0%20255.255.0.0")
	if a.Literal == nil || a.Literal.Canonical != "10.20.0.0/16" || !names(a)["web-01"] {
		t.Errorf("address and mask: %+v %v", a.Literal, names(a))
	}
	if a := ask("viewer", "8000:8100"); a.Literal == nil || a.Literal.Type != "port" || a.Literal.Canonical != "8000-8100" {
		t.Errorf("port range: %+v", a.Literal)
	}
	if a := ask("viewer", "web"); len(a.Groups) != 2 || a.Groups[0].Items[0].Value != "10.20.0.15" {
		t.Errorf("value beside the name: %+v", a.Groups)
	}
	if res := r.do("nobody", "GET", "/api/v1/search?sources=host,alias&q=web", nil); res.status == 200 && string(res.body) != `{"groups":null}`+"\n" {
		t.Errorf("a caller without read permission sees nothing: %d %s", res.status, res.body)
	}
}
