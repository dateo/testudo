package confapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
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
	// Impact are the sessions the model now in force answers differently
	// from when they started: what confirming a change re-authenticates.
	Impact() any
	// Issue signs a client certificate request with Testudo's authority,
	// bound to an endpoint when one is named.
	Issue(ctx context.Context, csrPEM, cn, endpoint, actor string) (any, error)
	// EnrolmentCode makes a one-time EST code for an endpoint.
	EnrolmentCode(endpoint, cn, authority string, validDays int, actor string) (any, error)
	// Revoke revokes a certificate of Testudo's authority.
	Revoke(ctx context.Context, serial, reason, actor string) error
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
	m.HandleFunc("GET /api/v1/nac/impact", func(w http.ResponseWriter, r *http.Request) {
		if s.canNAC(w, r, "read") {
			writeJSON(w, 200, s.NAC.Impact())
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
	m.HandleFunc("POST /api/v1/nac/certificates", func(w http.ResponseWriter, r *http.Request) {
		if !s.canNAC(w, r, "write") {
			return
		}
		var body struct {
			CSR      string `json:"csr"`
			CN       string `json:"cn"`
			Endpoint string `json:"endpoint"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&body); err != nil {
			fail(w, http.StatusBadRequest, "invalid", "a JSON body with csr (PEM), cn and endpoint")
			return
		}
		res, err := s.NAC.Issue(r.Context(), body.CSR, body.CN, body.Endpoint, who(r).Name)
		if err != nil && res == nil {
			fail(w, http.StatusUnprocessableEntity, "invalid", err.Error())
			return
		}
		writeJSON(w, 201, res)
	})
	m.HandleFunc("POST /api/v1/nac/enrolment-codes", func(w http.ResponseWriter, r *http.Request) {
		if !s.canNAC(w, r, "write") {
			return
		}
		var body struct {
			Endpoint  string `json:"endpoint"`
			CN        string `json:"cn"`
			Authority string `json:"authority"`
			Days      int    `json:"valid_days"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&body); err != nil || body.Endpoint == "" {
			fail(w, http.StatusBadRequest, "invalid", "a JSON body with endpoint, and cn, authority, valid_days if wanted")
			return
		}
		res, err := s.NAC.EnrolmentCode(body.Endpoint, body.CN, body.Authority, body.Days, who(r).Name)
		if err != nil {
			fail(w, http.StatusUnprocessableEntity, "invalid", err.Error())
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 201, res)
	})
	m.HandleFunc("POST /api/v1/nac/certificates/{serial}/revoke", func(w http.ResponseWriter, r *http.Request) {
		if !s.canNAC(w, r, "write") {
			return
		}
		var body struct {
			Reason string `json:"reason"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&body)
		if err := s.NAC.Revoke(r.Context(), r.PathValue("serial"), body.Reason, who(r).Name); err != nil {
			fail(w, http.StatusUnprocessableEntity, "invalid", err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("POST /api/v1/nac/sessions/{mac}/reauthenticate", change("reauthenticate"))
	m.HandleFunc("POST /api/v1/nac/sessions/{mac}/disconnect", change("disconnect"))
}
