package confapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Infra is what the API needs of the engine's infrastructure discovery
// (ADR 0018).
type Infra interface {
	Map(ctx context.Context) (any, error)
	Device(ctx context.Context, id string) (any, error)
	Changes(ctx context.Context, since time.Time, device string) (any, error)
	Poll(ctx context.Context, actor string) (string, error)
	Running() string
	// ReadNow reads every section of a known device at once (network
	// devices ADR N3); false when the device is not read by this node.
	ReadNow(id string) bool
	// DeviceData answers a part of a device's history (network devices
	// ADR N5): snapshots, config (?at=), diff (?from=&to=), macs, traffic
	// (?port=&from=&to=); times are Unix seconds.
	DeviceData(ctx context.Context, id, what string, q url.Values) (any, error)
	// Locate answers where a MAC, address, host or device name is plugged
	// in (N7); ErrNotLocated when no switch learned it.
	Locate(ctx context.Context, q string) (any, error)
	// Findings are the checks against Testudo (N8); device narrows them.
	Findings(ctx context.Context, device string) (any, error)
	// Controllers are the wireless controllers' newest reads (N9).
	Controllers() any
}

// The errors an Infra maps its own to.
var (
	ErrInfraBusy     = errors.New("an infrastructure poll runs already")
	ErrInfraNone     = errors.New("no infrastructure discovery is enabled for this node")
	ErrNoInfraDevice = errors.New("no such device")
	// ErrInfraBadQuery is a query a device's data cannot answer.
	ErrInfraBadQuery = errors.New("bad query")
	// ErrNotLocated is an address no switch has learned.
	ErrNotLocated = errors.New("no switch has learned that address")
	// ErrInfraNotReady wraps why a discovery cannot poll yet.
	ErrInfraNotReady = errors.New("not ready")
)

func (s *Server) canInfra(w http.ResponseWriter, r *http.Request, verb string) bool {
	if !who(r).Can(discoveryArea, verb) {
		fail(w, http.StatusForbidden, "forbidden", "needs "+discoveryArea+":"+verb)
		return false
	}
	if s.Infra == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node keeps no infrastructure map")
		return false
	}
	return true
}

func (s *Server) infraRoutes(m *recordingMux) {
	m.HandleFunc("GET /api/v1/infra", func(w http.ResponseWriter, r *http.Request) {
		if !s.canInfra(w, r, "read") {
			return
		}
		res, err := s.Infra.Map(r.Context())
		if err != nil {
			fail(w, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"map": res, "running": s.Infra.Running()})
	})
	m.HandleFunc("GET /api/v1/infra-devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !s.canInfra(w, r, "read") {
			return
		}
		res, err := s.Infra.Device(r.Context(), r.PathValue("id"))
		if errors.Is(err, ErrNoInfraDevice) {
			fail(w, http.StatusNotFound, "not_found", "no such device")
			return
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
	m.HandleFunc("GET /api/v1/infra-changes", func(w http.ResponseWriter, r *http.Request) {
		if !s.canInfra(w, r, "read") {
			return
		}
		days, _ := strconv.Atoi(r.URL.Query().Get("days"))
		if days <= 0 || days > 30 {
			days = 7
		}
		res, err := s.Infra.Changes(r.Context(), time.Now().Add(-time.Duration(days)*24*time.Hour), r.URL.Query().Get("device"))
		if err != nil {
			fail(w, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
	for _, what := range []string{"snapshots", "config", "diff", "macs", "traffic"} {
		m.HandleFunc("GET /api/v1/infra-devices/{id}/"+what, func(w http.ResponseWriter, r *http.Request) {
			if !s.canInfra(w, r, "read") {
				return
			}
			res, err := s.Infra.DeviceData(r.Context(), r.PathValue("id"), what, r.URL.Query())
			switch {
			case errors.Is(err, ErrNoInfraDevice):
				fail(w, http.StatusNotFound, "not_found", err.Error())
			case errors.Is(err, ErrInfraBadQuery):
				fail(w, http.StatusBadRequest, "bad_request", err.Error())
			case err != nil:
				fail(w, http.StatusInternalServerError, "internal", err.Error())
			default:
				writeJSON(w, http.StatusOK, res)
			}
		})
	}
	m.HandleFunc("GET /api/v1/wlc", func(w http.ResponseWriter, r *http.Request) {
		if !s.canInfra(w, r, "read") {
			return
		}
		writeJSON(w, http.StatusOK, s.Infra.Controllers())
	})
	m.HandleFunc("GET /api/v1/infra-findings", func(w http.ResponseWriter, r *http.Request) {
		if !s.canInfra(w, r, "read") {
			return
		}
		res, err := s.Infra.Findings(r.Context(), r.URL.Query().Get("device"))
		if err != nil {
			fail(w, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, res)
	})
	m.HandleFunc("GET /api/v1/infra-locate", func(w http.ResponseWriter, r *http.Request) {
		if !s.canInfra(w, r, "read") {
			return
		}
		q := r.URL.Query().Get("q")
		if q == "" {
			fail(w, http.StatusBadRequest, "bad_request", "q names a MAC, an address, a host or a device")
			return
		}
		// A user or WireGuard peer (ADR I5): where the address they are
		// signed in at is plugged in.
		if s.Identities != nil {
			for _, bd := range s.Identities().Bindings {
				if bd.UserID == q || bd.DeviceID == q || strings.EqualFold(bd.User, q) || strings.EqualFold(bd.Device, q) && bd.DeviceID != "" {
					q = bd.Address
					break
				}
			}
		}
		res, err := s.Infra.Locate(r.Context(), q)
		switch {
		case errors.Is(err, ErrNotLocated):
			fail(w, http.StatusNotFound, "not_found", err.Error())
		case err != nil:
			fail(w, http.StatusInternalServerError, "internal", err.Error())
		default:
			writeJSON(w, http.StatusOK, res)
		}
	})
	m.HandleFunc("POST /api/v1/infra-devices/{id}/read", func(w http.ResponseWriter, r *http.Request) {
		if !s.canInfra(w, r, "write") {
			return
		}
		if !s.Infra.ReadNow(r.PathValue("id")) {
			fail(w, http.StatusNotFound, "not_found", "this node does not read that device; a discovery finds it first")
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]bool{"reading": true})
	})
	m.HandleFunc("POST /api/v1/infra-poll", func(w http.ResponseWriter, r *http.Request) {
		if !s.canInfra(w, r, "write") {
			return
		}
		job, err := s.Infra.Poll(r.Context(), who(r).Name)
		switch {
		case errors.Is(err, ErrInfraBusy):
			fail(w, http.StatusConflict, "busy", err.Error())
		case errors.Is(err, ErrInfraNone):
			fail(w, http.StatusConflict, "nothing_enabled", err.Error())
		case errors.Is(err, ErrInfraNotReady):
			fail(w, http.StatusConflict, "not_ready", err.Error())
		case err != nil:
			fail(w, http.StatusInternalServerError, "internal", err.Error())
		default:
			writeJSON(w, http.StatusAccepted, map[string]string{"job": job})
		}
	})
}
