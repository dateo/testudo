package confapi

import (
	"context"
	"errors"
	"net/http"
)

// NAC is what the API needs of network access (docs/design/nac/adr-nac.md).
type NAC interface {
	// Sessions are the sessions in force on this node with their
	// decisions ("Why this role").
	Sessions() any
	// Change re-authenticates (action "reauthenticate") or disconnects a
	// session, audited with the actor.
	Change(ctx context.Context, mac, action, actor string) (any, error)
	// Engine is FreeRADIUS on this node: the build check, the HA role, the
	// last apply, the plan's findings.
	Engine() any
}

// ErrNACNoSession is a MAC with no session here.
var ErrNACNoSession = errors.New("no session")

const nacArea = "nac"

func (s *Server) canNAC(w http.ResponseWriter, r *http.Request, verb string) bool {
	if !who(r).Can(nacArea, verb) {
		fail(w, http.StatusForbidden, "forbidden", "needs "+nacArea+":"+verb)
		return false
	}
	if s.NAC == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "network access is not running on this node")
		return false
	}
	return true
}

func (s *Server) nacRoutes(m *recordingMux) {
	m.HandleFunc("GET /api/v1/nac/sessions", func(w http.ResponseWriter, r *http.Request) {
		if s.canNAC(w, r, "read") {
			writeJSON(w, 200, s.NAC.Sessions())
		}
	})
	m.HandleFunc("GET /api/v1/nac/engine", func(w http.ResponseWriter, r *http.Request) {
		if s.canNAC(w, r, "read") {
			writeJSON(w, 200, s.NAC.Engine())
		}
	})
	change := func(action string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !s.canNAC(w, r, "write") {
				return
			}
			res, err := s.NAC.Change(r.Context(), r.PathValue("mac"), action, who(r).Name)
			switch {
			case errors.Is(err, ErrNACNoSession):
				fail(w, http.StatusNotFound, "not_found", err.Error())
			case err != nil && res == nil:
				fail(w, http.StatusConflict, "conflict", err.Error())
			default:
				// The switch's answer, also when it refused (NAK).
				writeJSON(w, 200, res)
			}
		}
	}
	m.HandleFunc("POST /api/v1/nac/sessions/{mac}/reauthenticate", change("reauthenticate"))
	m.HandleFunc("POST /api/v1/nac/sessions/{mac}/disconnect", change("disconnect"))
}
