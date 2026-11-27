package web

import (
	"encoding/json"
	"net/http"

	"github.com/noahzmr/testudo/internal/discovery"
)

// handleTestLivePush pushes live data as if the engine had sent it: the
// body is an object of snapshot parts ({"flows": [...]}). It exists only
// with --test-hooks, which a release build refuses (the browser tests,
// docs/decisions/0027-test-architecture.md T1 layer 7).
func (s *Server) handleTestLivePush(w http.ResponseWriter, r *http.Request) {
	var parts map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&parts); err != nil {
		http.Error(w, "the body is an object of snapshot parts", http.StatusBadRequest)
		return
	}
	s.live.inject(parts)
	w.WriteHeader(http.StatusNoContent)
}

// handleTestObserve records observations in the inventory as if sources
// had made them (the body is a list of discovery.Device): the device
// views' browser tests. Only with --test-hooks, like live-push.
func (s *Server) handleTestObserve(w http.ResponseWriter, r *http.Request) {
	var devs []discovery.Device
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&devs); err != nil {
		http.Error(w, "the body is a list of observations", http.StatusBadRequest)
		return
	}
	inv := s.Engine.Inventory()
	if inv == nil {
		http.Error(w, "no inventory", http.StatusServiceUnavailable)
		return
	}
	for _, d := range devs {
		inv.Observe(d)
	}
	w.WriteHeader(http.StatusNoContent)
}
