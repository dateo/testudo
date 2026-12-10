package confapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/dateo/testudo/internal/authz"
	"github.com/dateo/testudo/internal/model"
)

// enforcement answers GET /api/v1/enforcement[?kind=][&ids=a,b]: what the
// engine applies (ADR 0013). Objects are reported only for kinds the
// caller may read.
func (s *Server) enforcement(w http.ResponseWriter, r *http.Request) {
	if s.Enforcement == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node reports no enforcement")
		return
	}
	id := who(r)
	var kind model.Kind
	if k := r.URL.Query().Get("kind"); k != "" {
		info, ok := model.Lookup(k)
		if !ok {
			fail(w, http.StatusNotFound, "not_found", "no such kind")
			return
		}
		// A right to view the kind somewhere, perhaps at one site, is
		// enough; the objects it may not see are left out below.
		if !authz.Decide(id.Permissions, authz.Request{Action: "view", Resource: info.Desc.Perm, Anywhere: true}, nil).Allow {
			fail(w, http.StatusForbidden, "forbidden", "needs "+info.Desc.Perm+":view")
			return
		}
		kind = info.Kind
	}
	var ids []string
	if v := r.URL.Query().Get("ids"); v != "" {
		st := s.Store.Current()
		for _, x := range strings.Split(v, ",") {
			for _, info := range model.Kinds() {
				if _, ok := st.Get(info.Kind, x); ok {
					if id.Can(Area(info), "read") {
						ids = append(ids, x)
					}
					break
				}
			}
		}
	}
	rep := s.Enforcement(kind, ids)
	if kind != "" {
		rep = s.withoutUnseen(id, kind, rep)
	}
	writeJSON(w, http.StatusOK, rep)
}

// withoutUnseen drops from an engine.EnforcementReport the objects of kind
// the identity may not view.
func (s *Server) withoutUnseen(id Identity, kind model.Kind, rep any) any {
	info, _ := model.Lookup(string(kind))
	if id.Can(Area(info), "read") {
		return rep
	}
	raw, err := json.Marshal(rep)
	if err != nil {
		return rep
	}
	var m map[string]json.RawMessage
	var objs map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil || json.Unmarshal(m["objects"], &objs) != nil {
		return rep
	}
	st := s.Store.Current()
	for oid := range objs {
		o, ok := st.Get(kind, oid)
		if !ok || !id.mayView(st, info, o.GetMeta().Scope, o) {
			delete(objs, oid)
		}
	}
	m["objects"], _ = json.Marshal(objs)
	return m
}
