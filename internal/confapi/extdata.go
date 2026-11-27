package confapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/extdata"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/storage"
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
	writeJSON(w, http.StatusOK, extdata.Describe(e, s.enrichment()))
}

func (s *Server) enrichment() *intel.Enrichment {
	if s.Enrichment == nil {
		return nil
	}
	return s.Enrichment()
}

// extdataLookup is GET /api/v1/extdata/lookup?q=: what the external data
// says of an address, a network, a domain or an AS, from the node's own
// stores only.
func (s *Server) extdataLookup(w http.ResponseWriter, r *http.Request) {
	if !who(r).canExtData("view") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+ExtDataResource+":view")
		return
	}
	var x *intel.Index
	if s.Intel != nil {
		x = s.Intel()
	}
	out, err := s.extdataInputs().Lookup(r.URL.Query().Get("q"), x, s.enrichment())
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// ExtDataStatusFunc is what the node's stores say of their sources.
type ExtDataStatusFunc func() (map[string]intel.Status, map[string]aliasfeed.Status, map[string]ips.SourceStatus)

// usageInputs are the model's objects that can name external data.
func usageInputs(st interface {
	List(model.Kind) []model.Entity
}) extdata.UsageInputs {
	var in extdata.UsageInputs
	for _, e := range st.List(model.KindIntelSource) {
		in.Sources = append(in.Sources, e.(*model.IntelSource))
	}
	for _, e := range st.List(model.KindAlias) {
		in.Aliases = append(in.Aliases, e.(*model.Alias))
	}
	for _, e := range st.List(model.KindFilterRule) {
		in.Rules = append(in.Rules, e.(*model.FilterRule))
	}
	for _, e := range st.List(model.KindGeoRegion) {
		in.Regions = append(in.Regions, e.(*model.GeoRegion))
	}
	for _, e := range st.List(model.KindDNSResolver) {
		in.Resolvers = append(in.Resolvers, e.(*model.DNSResolver))
	}
	for _, e := range st.List(model.KindIPSPolicy) {
		in.IPS = append(in.IPS, e.(*model.IPSPolicy))
	}
	return in
}

// extdataMatches is GET /api/v1/extdata/{key}/matches?range=7d|30d|90d:
// per day how often traffic of the data object was blocked, allowed,
// refused by DNS filtering or dropped early, by who counted it; and the
// rules whose only external data object it is, with their hits since they
// were applied (a rule's hits are not split across several objects).
func (s *Server) extdataMatches(w http.ResponseWriter, r *http.Request) {
	k, ok := s.extdataKey(w, r)
	if !ok {
		return
	}
	days := map[string]int{"": 30, "7d": 7, "30d": 30, "90d": 90}[r.URL.Query().Get("range")]
	if days == 0 {
		fail(w, http.StatusBadRequest, "invalid", "range is 7d, 30d or 90d")
		return
	}
	out := map[string]any{"days": []storage.ExtMatch{}, "rules": []map[string]any{}, "range_days": days}
	if s.ExtDataHistory == nil {
		writeJSON(w, http.StatusOK, out)
		return
	}
	ms, err := s.ExtDataHistory.ExtMatches(r.Context(), k.String(), time.Now().AddDate(0, 0, -days+1))
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	if ms != nil {
		out["days"] = ms
	}
	// The rules that use this key and no other external data object.
	usage := extdata.BuildUsage(usageInputs(s.Store.Current()))
	perRule := map[string]map[string]bool{}
	for key, uses := range usage {
		for _, u := range uses {
			if u.Kind == model.KindFilterRule && u.Via == "" {
				if perRule[u.ID] == nil {
					perRule[u.ID] = map[string]bool{}
				}
				perRule[u.ID][key] = true
			}
		}
	}
	hits := s.ExtDataHistory.RuleHits()
	var rules []map[string]any
	for _, u := range usage[k.String()] {
		if u.Kind != model.KindFilterRule || u.Via != "" || len(perRule[u.ID]) != 1 {
			continue
		}
		rules = append(rules, map[string]any{"id": u.ID, "name": u.Name, "packets": hits[u.ID]})
	}
	if rules != nil {
		out["rules"] = rules
	}
	writeJSON(w, http.StatusOK, out)
}

// extdataUsage is GET /api/v1/extdata/{key}/usage: the objects of the
// model that use a data object, derived from the current model (E6).
func (s *Server) extdataUsage(w http.ResponseWriter, r *http.Request) {
	k, ok := s.extdataKey(w, r)
	if !ok {
		return
	}
	uses := extdata.BuildUsage(usageInputs(s.Store.Current()))[k.String()]
	// Only what the caller may see of the model.
	visible := uses[:0]
	for _, u := range uses {
		info, ok := model.Lookup(string(u.Kind))
		if ok && who(r).CanAnywhere(Area(info), "read") {
			visible = append(visible, u)
		}
	}
	if visible == nil {
		visible = []extdata.Use{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"used_by": visible})
}

// ExtDataHistory is the history of external data (ADR 0032, E3).
type ExtDataHistory interface {
	ExtUpdates(ctx context.Context, source string, limit int) ([]storage.ExtUpdate, error)
	ExtUpdate(ctx context.Context, id int64) (storage.ExtUpdate, error)
	HeldBack(source string) (intel.Held, bool)
	AcceptHeld(ctx context.Context, source, actor string) error
	// ExtMatches are a key's counts per day from a day on (E7).
	ExtMatches(ctx context.Context, key string, from time.Time) ([]storage.ExtMatch, error)
	// RuleHits are the packets each rule matched since it was applied.
	RuleHits() map[string]uint64
}

// extdataKey reads and checks the key of a request on a data object.
func (s *Server) extdataKey(w http.ResponseWriter, r *http.Request) (extdata.Key, bool) {
	if !who(r).canExtData("view") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+ExtDataResource+":view")
		return extdata.Key{}, false
	}
	k, err := extdata.ParseKey(r.PathValue("key"))
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid", err.Error())
		return k, false
	}
	if _, err := s.extdataInputs().Get(k); err != nil {
		fail(w, http.StatusNotFound, "not_found", "no such data object")
		return k, false
	}
	return k, true
}

// extdataHistory is GET /api/v1/extdata/{key}/history: the updates of a
// source, newest first, and the version held back, if any. Other data
// objects have no history of their own yet.
func (s *Server) extdataHistory(w http.ResponseWriter, r *http.Request) {
	k, ok := s.extdataKey(w, r)
	if !ok {
		return
	}
	out := map[string]any{"updates": []storage.ExtUpdate{}}
	if k.Kind == extdata.KeySource && s.ExtDataHistory != nil {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		us, err := s.ExtDataHistory.ExtUpdates(r.Context(), k.ID, limit)
		if err != nil {
			fail(w, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		if us != nil {
			out["updates"] = us
		}
		if h, ok := s.ExtDataHistory.HeldBack(k.ID); ok {
			out["held"] = h
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// extdataUpdate is GET /api/v1/extdata/{key}/history/{update}: one update
// with what it added and removed.
func (s *Server) extdataUpdate(w http.ResponseWriter, r *http.Request) {
	k, ok := s.extdataKey(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("update"), 10, 64)
	if err != nil || s.ExtDataHistory == nil || k.Kind != extdata.KeySource {
		fail(w, http.StatusNotFound, "not_found", "no such update")
		return
	}
	u, err := s.ExtDataHistory.ExtUpdate(r.Context(), id)
	if errors.Is(err, storage.ErrNoExtUpdate) || err == nil && u.Source != k.ID {
		fail(w, http.StatusNotFound, "not_found", "no such update of this source")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// extdataAccept is POST /api/v1/extdata/{key}/accept: the version held back
// becomes the source's records. It is an update of the source.
func (s *Server) extdataAccept(w http.ResponseWriter, r *http.Request) {
	k, ok := s.extdataKey(w, r)
	if !ok {
		return
	}
	st := s.Store.Current()
	info, _ := model.Lookup(string(model.KindIntelSource))
	req := authz.Request{Action: "update", Resource: info.Desc.Perm, Anywhere: true}
	if o, ok := st.Get(model.KindIntelSource, k.ID); ok && k.Kind == extdata.KeySource {
		req.Scope, req.Anywhere = o.GetMeta().Scope, false
	}
	d := authz.Decide(who(r).Permissions, req, SiteOf(st))
	if s.Decided != nil {
		s.Decided(who(r).Name, req, d)
	}
	if !d.Allow {
		fail(w, http.StatusForbidden, "forbidden", d.Reason)
		return
	}
	if k.Kind != extdata.KeySource || s.ExtDataHistory == nil {
		fail(w, http.StatusConflict, "nothing_held", "only an intelligence source holds versions back")
		return
	}
	switch err := s.ExtDataHistory.AcceptHeld(r.Context(), k.ID, who(r).Name); {
	case errors.Is(err, intel.ErrNothingHeld):
		fail(w, http.StatusConflict, "nothing_held", "no version of this source is held back")
	case err != nil:
		fail(w, http.StatusInternalServerError, "internal", err.Error())
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// previewCache keeps what a card needs for a minute (E8): cards open on
// hover, many times over.
type previewCache struct {
	mu   sync.Mutex
	byID map[string]previewParts
}

type previewParts struct {
	at    time.Time
	entry extdata.Entry
	today extdata.Today
	uses  []extdata.Use
	held  bool
}

// extdataPreview is GET /api/v1/extdata/{key}/preview: what the
// PreviewCard shows.
func (s *Server) extdataPreview(w http.ResponseWriter, r *http.Request) {
	k, ok := s.extdataKey(w, r)
	if !ok {
		return
	}
	key := k.String()
	now := time.Now()
	s.previews.mu.Lock()
	parts, ok := s.previews.byID[key]
	s.previews.mu.Unlock()
	if !ok || now.Sub(parts.at) > time.Minute {
		in := s.extdataInputs()
		e, _ := in.Get(k)
		parts = previewParts{at: now, entry: extdata.Describe(e, s.enrichment()),
			uses: extdata.BuildUsage(usageInputs(s.Store.Current()))[key]}
		if s.ExtDataHistory != nil {
			day := now.UTC().Format("2006-01-02")
			if ms, err := s.ExtDataHistory.ExtMatches(r.Context(), key, now); err == nil {
				for _, m := range ms {
					if m.Day == day {
						parts.today.Blocked += m.Blocked
						parts.today.Allowed += m.Allowed
						parts.today.DNSBlocked += m.DNSBlocked
					}
				}
			}
			if k.Kind == extdata.KeySource {
				_, parts.held = s.ExtDataHistory.HeldBack(k.ID)
			}
		}
		s.previews.mu.Lock()
		if s.previews.byID == nil || len(s.previews.byID) > 4096 {
			s.previews.byID = map[string]previewParts{}
		}
		s.previews.byID[key] = parts
		s.previews.mu.Unlock()
	}
	// Used by: only what the caller may read.
	var visible []extdata.Use
	for _, u := range parts.uses {
		if info, ok := model.Lookup(string(u.Kind)); ok && who(r).CanAnywhere(Area(info), "read") {
			visible = append(visible, u)
		}
	}
	writeJSON(w, http.StatusOK, extdata.MakePreview(parts.entry, s.enrichment(), parts.today, visible, parts.held, now))
}
