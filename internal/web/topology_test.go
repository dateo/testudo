package web

import (
	"context"
	"errors"
	"testing"

	"github.com/noahzmr/testudo/internal/confapi"
	"github.com/noahzmr/testudo/internal/topograph"
)

// The fixtures are served only with the flag, and the views are checked.
func TestTopologyFixtures(t *testing.T) {
	ctx := context.Background()
	off := &Server{}
	if _, err := off.topology(ctx, confapi.TopologyQuery{View: "physical", Q: "", Fixture: "physical"}); !errors.Is(err, confapi.ErrTopologyFixtures) {
		t.Fatalf("without the flag: %v", err)
	}
	on := &Server{TopologyFixtures: true}
	t.Cleanup(func() {
		for _, sc := range on.fixtures.open {
			sc.Close()
		}
	})
	if _, err := on.topology(ctx, confapi.TopologyQuery{View: "logical", Q: "", Fixture: "nonsense"}); !errors.Is(err, confapi.ErrNoTopologyFixture) {
		t.Fatalf("unknown fixture: %v", err)
	}
	for _, c := range []struct{ view, fixture string }{{"logical", "logical"}, {"sites", "logical"}, {"physical", "physical"}, {"physical", "scale"}} {
		res, err := on.topology(ctx, confapi.TopologyQuery{View: c.view, Q: "", Fixture: c.fixture})
		if err != nil {
			t.Fatalf("%s/%s: %v", c.view, c.fixture, err)
		}
		g := res.(topograph.Graph)
		if g.View != c.view || g.Fixture != c.fixture || len(g.Nodes) == 0 {
			t.Fatalf("%s/%s: view %q fixture %q, %d nodes", c.view, c.fixture, g.View, g.Fixture, len(g.Nodes))
		}
	}
	// A search on a fixture answers its path.
	res, err := on.topology(ctx, confapi.TopologyQuery{View: "physical", Q: "10.30.0.41", Fixture: "scale"})
	if g := res.(topograph.Graph); err != nil || g.Path == nil || g.Path.Node != "edge:sw-b-floor1-1" {
		t.Fatalf("search: %v %+v", err, g.Path)
	}
	// Each scenario is loaded once, however often it is asked for.
	if len(on.fixtures.open) != 3 {
		t.Fatalf("scenarios loaded: %d, want 3", len(on.fixtures.open))
	}
}
