package confapi

import (
	"testing"

	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/ips"
)

// The catalogue lists the model's data objects with their stores' status,
// one entry answers by key, and both need firewall.extdata:view (ADR 0032).
func TestExtDataCatalogue(t *testing.T) {
	r := newRig(t)
	src := r.mustCreate("admin", "intel-sources", map[string]any{"name": "our-list", "enabled": true, "importer": "lines",
		"transport": "local", "entries": []string{"192.0.2.7"}, "category": "attacker", "description": "What the SOC blocks."})
	id := src["id"].(string)
	r.api.ExtDataStatus = func() (map[string]intel.Status, map[string]aliasfeed.Status, map[string]ips.SourceStatus) {
		return map[string]intel.Status{id: {Records: 1}}, nil, nil
	}
	list := r.do("viewer", "GET", "/api/v1/extdata", nil).json(t)
	entries, _ := list["entries"].([]any)
	if len(entries) != 2 { // the source and its category
		t.Fatalf("entries: %v", list)
	}
	one := r.do("fwonly", "GET", "/api/v1/extdata/source:"+id, nil).json(t)
	if one["entries"].(float64) != 1 || one["description_origin"] != "operator" {
		t.Errorf("entry: %v", one)
	}
	for path, want := range map[string]int{
		"/api/v1/extdata/country:DEU": 400, "/api/v1/extdata/source:00000000-0000-4000-8000-0000000000ff": 404,
		"/api/v1/extdata?kind=planet": 400, "/api/v1/extdata?kind=category": 200,
	} {
		if got := r.do("viewer", "GET", path, nil).status; got != want {
			t.Errorf("%s: %d, want %d", path, got, want)
		}
	}
	users["nofw"] = Identity{Name: "nofw", Permissions: []string{"routing:read"}}
	defer delete(users, "nofw")
	if got := r.do("nofw", "GET", "/api/v1/extdata", nil).status; got != 403 {
		t.Errorf("without firewall: %d", got)
	}
}
