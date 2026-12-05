package confapi

import (
	"encoding/json"
	"net/http"

	"github.com/dateo/testudo/internal/model"
)

// The node's own name resolution and time (ADR 0015): what is in effect,
// with where each value comes from, and a test that resolves a name and
// reads the clock's offset. Readers of the node settings may ask both.

func (s *Server) settingsArea() string {
	if info, ok := model.Lookup(string(model.KindNodeSettings)); ok {
		return Area(info)
	}
	return SystemArea
}

func (s *Server) namingEffective(w http.ResponseWriter, r *http.Request) {
	if a := s.settingsArea(); !who(r).Can(a, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+a+":read")
		return
	}
	if s.Naming == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node does not report its name resolution")
		return
	}
	writeJSON(w, http.StatusOK, s.Naming())
}

func (s *Server) namingTest(w http.ResponseWriter, r *http.Request) {
	// The node resolves the name it is sent: an active probe.
	if !mayDiagnose(who(r)) {
		fail(w, http.StatusForbidden, "forbidden", "testing a name makes the node reach out: needs diagnose on interfaces, firewall or routing")
		return
	}
	if s.NamingTest == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node cannot test its name resolution")
		return
	}
	var b struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&b); err != nil || len(b.Name) > 253 {
		fail(w, http.StatusBadRequest, "invalid", `a JSON object such as {"name": "example.org"}`)
		return
	}
	writeJSON(w, http.StatusOK, s.NamingTest(r, b.Name))
}
