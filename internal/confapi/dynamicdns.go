package confapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/ddns"
	"github.com/noahzmr/testudo/internal/model"
)

// DynamicDNSUpdateAction is the operational action "Update now" of a
// dynamic DNS entry (ADR 0035, DD3): it sends an update at once.
const DynamicDNSUpdateAction = "dynamic_dns.update"

// DynamicDNS is what the API asks of the node about dynamic DNS; nil
// refuses.
type DynamicDNS interface {
	DynamicDNSUpdateNow(ctx context.Context, id, actor string) (ddns.Status, error)
	DynamicDNSPresets() ([]ddns.Preset, error)
}

// dynamicDNSUpdate answers POST /api/v1/dynamic-dns/{id}/update: the
// entry is updated now, on this node, audited with the caller. It takes
// the action dynamic_dns.update on the entry (services:write brings it).
func (s *Server) dynamicDNSUpdate(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup(string(model.KindDynamicDNS))
	need := authz.Request{Action: DynamicDNSUpdateAction, Resource: info.Desc.Perm}
	// Whoever may not update any entry is refused before anything is
	// looked up.
	anywhere := need
	anywhere.Anywhere = true
	if !authz.Decide(who(r).Permissions, anywhere, nil).Allow {
		fail(w, http.StatusForbidden, "forbidden", "needs "+info.Desc.Perm+":"+DynamicDNSUpdateAction)
		return
	}
	if s.DDNS == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node keeps no dynamic DNS")
		return
	}
	st := s.Store.Current()
	o, ok := st.Get(model.KindDynamicDNS, r.PathValue("id"))
	if !ok {
		fail(w, http.StatusNotFound, "not_found", "the dynamic DNS entry does not exist")
		return
	}
	scope := o.GetMeta().Scope
	if scope == "" {
		scope = model.ScopeGlobal
	}
	need.Scope = scope
	if !authz.Decide(who(r).Permissions, need, SiteOf(st)).Allow {
		fail(w, http.StatusForbidden, "forbidden", "needs "+info.Desc.Perm+":"+DynamicDNSUpdateAction)
		return
	}
	res, err := s.DDNS.DynamicDNSUpdateNow(r.Context(), o.GetMeta().ID, who(r).Name)
	var nh ddns.ErrNotHolder
	switch {
	case errors.As(err, &nh):
		fail(w, http.StatusConflict, "not_holder", err.Error())
	case err != nil && res.Role == "":
		fail(w, http.StatusUnprocessableEntity, "invalid", err.Error())
	default:
		// An update the provider refused is still an answer: the state
		// says what came of it.
		writeJSON(w, http.StatusOK, res)
	}
}

// dynamicDNSPresets answers GET /api/v1/dynamic-dns/presets: the dyndns2
// providers this node knows, and their update URLs.
func (s *Server) dynamicDNSPresets(w http.ResponseWriter, r *http.Request) {
	if s.DDNS == nil {
		writeJSON(w, http.StatusOK, []ddns.Preset{})
		return
	}
	p, err := s.DDNS.DynamicDNSPresets()
	if err != nil {
		fail(w, http.StatusInternalServerError, "presets", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}
