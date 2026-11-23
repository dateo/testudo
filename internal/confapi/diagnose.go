package confapi

import (
	"encoding/json"
	"net/http"

	"github.com/noahzmr/testudo/internal/diagnose"
)

// diagnoseConn answers POST /api/v1/diagnose: one connection followed
// through this node, step by step. It reads the rule base, so it needs
// firewall:read; it changes nothing.
func (s *Server) diagnoseConn(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can("firewall", "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs firewall:read")
		return
	}
	if s.Diagnose == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node cannot diagnose connections")
		return
	}
	var q diagnose.Query
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q); err != nil {
		fail(w, http.StatusBadRequest, "invalid", "a JSON object with src, dst and optionally proto, port and iif")
		return
	}
	rep, err := s.Diagnose(r.Context(), q)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rep)
}
