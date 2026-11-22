package confapi

import (
	"net/http"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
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
		if !id.Can(Area(info), "read") {
			fail(w, http.StatusForbidden, "forbidden", "needs "+Area(info)+":read")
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
	writeJSON(w, http.StatusOK, s.Enforcement(kind, ids))
}
