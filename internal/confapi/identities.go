package confapi

import (
	"net/http"
	"net/netip"
	"strings"

	"github.com/noahzmr/testudo/internal/lanid"
	"github.com/noahzmr/testudo/internal/model"
)

// identityBindings answers GET /api/v1/identity-bindings (ADR I1 in
// docs/development/design-system/identity): who is at which address now, with how sure, the
// conflicting claims and the peers bound to nobody; ?address=, ?user= (a
// name or ID), ?group= (a name or ID) and ?source= narrow it.
func (s *Server) identityBindings(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup("users")
	if !who(r).CanAnywhere(Area(info), "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+Area(info)+":read")
		return
	}
	if s.Identities == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node does not follow who is signed in")
		return
	}
	v := s.Identities()
	q := r.URL.Query()
	keep := func(b lanid.Binding) bool {
		if a := q.Get("address"); a != "" && b.Address != a {
			return false
		}
		if u := q.Get("user"); u != "" && b.UserID != u && !strings.EqualFold(b.User, u) && lanid.Normalize(b.User) != lanid.Normalize(u) {
			return false
		}
		if g := q.Get("group"); g != "" {
			found := false
			for i, id := range b.Groups {
				if id == g || strings.EqualFold(b.GroupNames[i], g) {
					found = true
				}
			}
			if !found {
				return false
			}
		}
		if src := q.Get("source"); src != "" && b.Source != src {
			return false
		}
		return true
	}
	out := v.Bindings[:0:0]
	for _, b := range v.Bindings {
		if keep(b) {
			out = append(out, b)
		}
	}
	v.Bindings = out
	writeJSON(w, http.StatusOK, v)
}

// identify finds who is at an address, from one view of the bindings for
// the whole request; nil when this node does not follow identities.
func (s *Server) identify() func(netip.Addr) (lanid.Binding, bool) {
	if s.Identities == nil {
		return nil
	}
	return s.Identities().Index()
}
