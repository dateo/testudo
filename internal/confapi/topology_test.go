package confapi

import (
	"context"
	"testing"
)

// The topology route checks the view and the reader's areas, and maps the
// source's errors (docs/development/design-system/topology, ADR T4 and T9).
func TestTopologyRoute(t *testing.T) {
	r := newRig(t)
	if res := r.do("viewer", "GET", "/api/v1/topology", nil); res.status != 503 {
		t.Fatalf("without a source: %d", res.status)
	}
	var asked []string
	r.api.Topology = func(_ context.Context, tq TopologyQuery) (any, error) {
		view, q, fixture := tq.View, tq.Q, tq.Fixture
		asked = append(asked, view+"|"+q+"|"+fixture)
		switch fixture {
		case "off":
			return nil, ErrTopologyFixtures
		case "nope":
			return nil, ErrNoTopologyFixture
		}
		return map[string]any{"view": view}, nil
	}
	for _, c := range []struct {
		user, path string
		status     int
	}{
		{"viewer", "/api/v1/topology", 200},
		{"viewer", "/api/v1/topology?view=physical&q=sw-1", 200},
		{"viewer", "/api/v1/topology?view=sites", 200},
		{"viewer", "/api/v1/topology?view=nonsense", 400},
		{"viewer", "/api/v1/topology?fixture=off", 404},
		{"viewer", "/api/v1/topology?fixture=nope", 400},
		{"viewer", "/api/v1/topology?range=24h&site=s1", 200},
		{"viewer", "/api/v1/topology?range=1y", 400},
		// Only the firewall's area: no discovery, no zones' area beyond it.
		{"fwonly", "/api/v1/topology?view=physical", 403},
		{"nobody", "/api/v1/topology", 401},
	} {
		if res := r.do(c.user, "GET", c.path, nil); res.status != c.status {
			t.Errorf("%s %s: %d %s, want %d", c.user, c.path, res.status, res.body, c.status)
		}
	}
	if len(asked) < 3 || asked[0] != "logical||" || asked[1] != "physical|sw-1|" {
		t.Fatalf("asked %v", asked)
	}
}
