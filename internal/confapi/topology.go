package confapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/noahzmr/testudo/internal/model"
)

// The topology's graph (docs/design/topology, ADR T4): built from the
// model and what the node observes by the web server's Topology.

// TopologyViews are the views the graph answers.
var TopologyViews = []string{"logical", "physical", "sites"}

// The errors a Topology maps its own to.
var (
	// ErrTopologyFixtures: the console was not started with
	// --topology-fixtures, so ?fixture= is refused.
	ErrTopologyFixtures = errors.New("fixtures are served only by a console started with --topology-fixtures")
	// ErrNoTopologyFixture: no scenario has that name.
	ErrNoTopologyFixture = errors.New("no such fixture")
)

// topologyKinds are what each view shows; reading it needs read on each
// kind's area (Physical: the discovery's).
var topologyKinds = map[string][]model.Kind{
	"logical": {model.KindZone, model.KindInterface, model.KindGateway, model.KindClusterNode},
	"sites":   {model.KindSite, model.KindClusterNode},
}

func (s *Server) topologyRoutes(m *recordingMux) {
	m.HandleFunc("GET /api/v1/topology", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		view := q.Get("view")
		if view == "" {
			view = "logical"
		}
		known := false
		for _, v := range TopologyViews {
			known = known || v == view
		}
		if !known {
			fail(w, http.StatusBadRequest, "bad_request", "view is one of logical, physical, sites")
			return
		}
		id := who(r)
		if view == "physical" && !id.Can(discoveryArea, "read") {
			fail(w, http.StatusForbidden, "forbidden", "needs "+discoveryArea+":read")
			return
		}
		for _, k := range topologyKinds[view] {
			if info, ok := model.Lookup(string(k)); ok && !id.Can(Area(info), "read") {
				fail(w, http.StatusForbidden, "forbidden", "needs "+Area(info)+":read")
				return
			}
		}
		if s.Topology == nil {
			fail(w, http.StatusServiceUnavailable, "unavailable", "the topology is not available on this node")
			return
		}
		g, err := s.Topology(r.Context(), view, q.Get("q"), q.Get("fixture"))
		switch {
		case errors.Is(err, ErrTopologyFixtures):
			fail(w, http.StatusNotFound, "not_found", err.Error())
		case errors.Is(err, ErrNoTopologyFixture):
			fail(w, http.StatusBadRequest, "bad_request", err.Error())
		case err != nil:
			fail(w, http.StatusUnprocessableEntity, "unprocessable", err.Error())
		default:
			writeJSON(w, http.StatusOK, g)
		}
	})
}

// Topology answers the graph of a view (?q= searches, ?fixture= names a
// built-in scenario).
type Topology func(ctx context.Context, view, q, fixture string) (any, error)
