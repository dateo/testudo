package confapi

import (
	"errors"
	"net/http"
	"slices"

	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/extdata"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
)

// ExtDataResource is the permission resource of external data (ADR 0032,
// E9): view and export. Accepting a held-back version is an update of the
// source.
const ExtDataResource = "firewall.extdata"

func (i Identity) canExtData(action string) bool {
	return authz.Decide(i.Permissions, authz.Request{Action: action, Resource: ExtDataResource}, nil).Allow
}

// extdataInputs puts the model's data objects beside what the stores say.
func (s *Server) extdataInputs() extdata.Inputs {
	st := s.Store.Current()
	var in extdata.Inputs
	for _, e := range st.List(model.KindIntelSource) {
		in.Sources = append(in.Sources, e.(*model.IntelSource))
	}
	for _, e := range st.List(model.KindAlias) {
		in.Aliases = append(in.Aliases, e.(*model.Alias))
	}
	for _, e := range st.List(model.KindIPSRuleSource) {
		in.IPS = append(in.IPS, e.(*model.IPSRuleSource))
	}
	for _, e := range st.List(model.KindGeoRegion) {
		in.Regions = append(in.Regions, e.(*model.GeoRegion))
	}
	if s.ExtDataStatus != nil {
		in.Intel, in.Feeds, in.IPSStatus = s.ExtDataStatus()
	}
	return in
}

// extdataList is GET /api/v1/extdata: the catalogue, optionally of one
// kind.
func (s *Server) extdataList(w http.ResponseWriter, r *http.Request) {
	if !who(r).canExtData("view") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+ExtDataResource+":view")
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind != "" && !extdata.ValidKind(kind) {
		fail(w, http.StatusBadRequest, "invalid", "kind is one of the catalogue's kinds")
		return
	}
	all := s.extdataInputs().Catalogue()
	if kind != "" {
		all = slices.DeleteFunc(all, func(e extdata.Entry) bool { return e.Kind != kind })
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": all, "kinds": extdata.Kinds})
}

// extdataGet is GET /api/v1/extdata/{key}: one data object's entry.
func (s *Server) extdataGet(w http.ResponseWriter, r *http.Request) {
	if !who(r).canExtData("view") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+ExtDataResource+":view")
		return
	}
	k, err := extdata.ParseKey(r.PathValue("key"))
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	e, err := s.extdataInputs().Get(k)
	if errors.Is(err, extdata.ErrNotFound) {
		fail(w, http.StatusNotFound, "not_found", "no such data object")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// ExtDataStatusFunc is what the node's stores say of their sources.
type ExtDataStatusFunc func() (map[string]intel.Status, map[string]aliasfeed.Status, map[string]ips.SourceStatus)
