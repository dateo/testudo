package confapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/noahzmr/testudo/internal/discovery"
)

// Discovery scans (ADR 0012): readers of discovery see the scans and
// their results, writers start and stop them.

// Scanner is what the API needs of the engine's scans.
type Scanner interface {
	StartScan(ctx context.Context, actor, target, profile, ports string) (any, error)
	StopScan(ctx context.Context, id string) error
	// ScanResult compares with against, or with the scan before when it
	// is empty.
	ScanResult(ctx context.Context, id, against string) (any, error)
	Scans(ctx context.Context, limit int) (any, error)
	ScansSeeing(ctx context.Context, ip string) (any, error)
}

// ScanErrors lets the engine's errors map to answers.
var (
	ErrScanBusy = errors.New("busy")
	ErrNoScan   = errors.New("no such scan")
	// ErrScanCompare is a comparison that cannot be made; the message
	// says why.
	ErrScanCompare = errors.New("these scans cannot be compared")
)

// ScanQuota is a user over the hourly number of scans.
type ScanQuota interface{ RetryAfterSeconds() int }

const discoveryArea = "discovery"

func (s *Server) canDiscovery(w http.ResponseWriter, r *http.Request, verb string) bool {
	if !who(r).Can(discoveryArea, verb) {
		fail(w, http.StatusForbidden, "forbidden", "needs "+discoveryArea+":"+verb)
		return false
	}
	if s.Scanner == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node does not scan")
		return false
	}
	return true
}

func (s *Server) scanProfiles(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can(discoveryArea, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+discoveryArea+":read")
		return
	}
	type view struct {
		Name          string `json:"name"`
		Title         string `json:"title"`
		Doc           string `json:"doc"`
		Root          bool   `json:"root,omitempty"`
		Intrusiveness string `json:"intrusiveness"`
		// Available is false for a profile that needs raw sockets the
		// daemon does not have.
		Available bool `json:"available"`
	}
	out := []view{}
	raw := discovery.RawSockets() != discovery.RawNone
	for _, p := range discovery.Profiles {
		out = append(out, view{p.Name, p.Title, p.Doc, p.Root, p.Intrusiveness, !p.Root || raw})
	}
	writeJSON(w, http.StatusOK, map[string]any{"profiles": out, "nmap": discovery.NmapAvailable()})
}

func (s *Server) scanStart(w http.ResponseWriter, r *http.Request) {
	if !s.canDiscovery(w, r, "write") {
		return
	}
	var b struct{ Target, Profile, Ports string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&b); err != nil {
		fail(w, http.StatusBadRequest, "invalid", `a JSON object {"target": "10.1.0.0/24", "profile": "quick"}`)
		return
	}
	sc, err := s.Scanner.StartScan(r.Context(), who(r).Name, b.Target, b.Profile, b.Ports)
	var q ScanQuota
	switch {
	case errors.Is(err, discovery.ErrNoNmap):
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"code": "missing", "message": err.Error() + ": install it (apt install nmap), then scan again", "missing": "nmap"})
	case errors.Is(err, ErrScanBusy):
		fail(w, http.StatusConflict, "busy", "a scan already runs on this node; stop it or wait for it")
	case errors.As(err, &q):
		w.Header().Set("Retry-After", strconv.Itoa(q.RetryAfterSeconds()))
		fail(w, http.StatusTooManyRequests, "quota", err.Error())
	case err != nil:
		fail(w, http.StatusBadRequest, "invalid", err.Error())
	default:
		writeJSON(w, http.StatusAccepted, sc)
	}
}

func (s *Server) scanList(w http.ResponseWriter, r *http.Request) {
	if !s.canDiscovery(w, r, "read") {
		return
	}
	if ip := r.URL.Query().Get("address"); ip != "" {
		seen, err := s.Scanner.ScansSeeing(r.Context(), ip)
		if err != nil {
			fail(w, http.StatusBadRequest, "invalid", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, seen)
		return
	}
	list, err := s.Scanner.Scans(r.Context(), 200)
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) scanGet(w http.ResponseWriter, r *http.Request) {
	if !s.canDiscovery(w, r, "read") {
		return
	}
	res, err := s.Scanner.ScanResult(r.Context(), r.PathValue("id"), r.URL.Query().Get("against"))
	if errors.Is(err, ErrNoScan) {
		fail(w, http.StatusNotFound, "not_found", "no such scan")
		return
	}
	if errors.Is(err, ErrScanCompare) {
		fail(w, http.StatusUnprocessableEntity, "invalid", err.Error())
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) scanStop(w http.ResponseWriter, r *http.Request) {
	if !s.canDiscovery(w, r, "write") {
		return
	}
	if err := s.Scanner.StopScan(r.Context(), r.PathValue("id")); err != nil {
		code := http.StatusConflict
		if errors.Is(err, ErrNoScan) {
			code = http.StatusNotFound
		}
		fail(w, code, "not_running", fmt.Sprint(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
