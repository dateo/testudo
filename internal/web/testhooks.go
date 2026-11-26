package web

import (
	"encoding/json"
	"net/http"
)

// handleTestLivePush pushes live data as if the engine had sent it: the
// body is an object of snapshot parts ({"flows": [...]}). It exists only
// with --test-hooks, which a release build refuses (the browser tests,
// docs/testing/adr-testing.md T1 layer 7).
func (s *Server) handleTestLivePush(w http.ResponseWriter, r *http.Request) {
	var parts map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&parts); err != nil {
		http.Error(w, "the body is an object of snapshot parts", http.StatusBadRequest)
		return
	}
	s.live.inject(parts)
	w.WriteHeader(http.StatusNoContent)
}
