package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/update"
)

// System › Updates (docs/decisions/0047-appliance-updates.md): this
// node's version, slots, the release its policy offers, the last backup,
// and install, reboot and roll back. Every member answers for itself.

func (s *Server) handleUpdates(w http.ResponseWriter, r *http.Request) {
	st, err := s.Engine.UpdateStatus()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	writeJSONResp(w, st)
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	rel, err := s.Engine.CheckUpdates(r.Context())
	if err != nil {
		updateError(w, err)
		return
	}
	writeJSONResp(w, map[string]any{"available": rel})
}

// handleUpdateInstall installs a release: when "now" reboots into an
// image at once, "window" waits for the policy's window (or a reboot by
// hand when the policy says manual).
func (s *Server) handleUpdateInstall(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Version string `json:"version"`
		When    string `json:"when"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<12))
	if err != nil || (len(body) > 0 && json.Unmarshal(body, &in) != nil) {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if in.Version != "" && !update.ValidVersion(in.Version) {
		http.Error(w, "bad version", http.StatusBadRequest)
		return
	}
	if in.When != "" && in.When != "now" && in.When != "window" {
		http.Error(w, `when is "now" or "window"`, http.StatusBadRequest)
		return
	}
	// The install runs on by itself; System › Updates follows its state.
	if err := s.Engine.StartInstall(s.actorName(r), in.Version, in.When == "now"); err != nil {
		updateError(w, err)
		return
	}
	writeJSONStatus(w, http.StatusAccepted, map[string]any{"started": true})
}

func (s *Server) handleUpdateReboot(w http.ResponseWriter, r *http.Request) {
	if err := s.Engine.RebootUpdate(s.actorName(r)); err != nil {
		updateError(w, err)
		return
	}
	writeJSONResp(w, map[string]any{"rebooting": true})
}

func (s *Server) handleUpdateRollback(w http.ResponseWriter, r *http.Request) {
	if err := s.Engine.RollbackUpdate(s.actorName(r)); err != nil {
		updateError(w, err)
		return
	}
	writeJSONResp(w, map[string]any{"rebooting": true})
}

func updateError(w http.ResponseWriter, err error) {
	code := http.StatusUnprocessableEntity
	switch {
	case errors.Is(err, engine.ErrUpdatesOff), errors.Is(err, engine.ErrNoUpdatePolicy):
		code = http.StatusConflict
	case errors.Is(err, update.ErrBusy):
		code = http.StatusConflict
	}
	http.Error(w, err.Error(), code)
}

func (s *Server) actorName(r *http.Request) string {
	if rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord); rec != nil && rec.user != "" {
		return rec.user
	}
	return "unknown"
}
