package confapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/noahzmr/testudo/internal/model"
)

// The topology's graph (docs/development/design-system/topology, ADR T4): built from the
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
		rng := q.Get("range")
		if rng != "" && rng != "now" && rng != "1h" && rng != "24h" && rng != "7d" {
			fail(w, http.StatusBadRequest, "bad_request", "range is one of now, 1h, 24h, 7d")
			return
		}
		g, err := s.Topology(r.Context(), TopologyQuery{View: view, Q: q.Get("q"), Fixture: q.Get("fixture"), Site: q.Get("site"), Range: rng})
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

// TopologyQuery is what GET /api/v1/topology asks: a view, a search
// (?q=), a built-in scenario (?fixture=), a site other than this node's
// (?site=) and the time the links' traffic covers (?range=now|1h|24h|7d).
type TopologyQuery struct {
	View, Q, Fixture, Site, Range string
}

// Topology answers the graph of a view.
type Topology func(ctx context.Context, q TopologyQuery) (any, error)
