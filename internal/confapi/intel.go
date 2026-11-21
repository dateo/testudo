package confapi

import (
	"net/http"
	"net/netip"
	"strings"

	"github.com/noahzmr/testudo/internal/intel"
)

type importerView struct {
	Name string     `json:"name"`
	Kind intel.Kind `json:"kind"`
	Doc  string     `json:"doc"`
}

// intelCatalog lists the formats and the well-known sources.
func (s *Server) intelCatalog(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can("firewall", "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs firewall:read")
		return
	}
	var imps []importerView
	for _, n := range intel.ImporterNames() {
		i, _ := intel.ImporterNamed(n)
		imps = append(imps, importerView{Name: i.Name, Kind: i.Kind, Doc: i.Doc})
	}
	writeJSON(w, http.StatusOK, map[string]any{"importers": imps, "sources": intel.Catalog, "categories": intel.Categories})
}

// intelLookup tells what the node's records say about an address or a
// DNS name. It reads only the local store.
func (s *Server) intelLookup(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can("firewall", "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs firewall:read")
		return
	}
	if s.Intel == nil {
		fail(w, http.StatusNotFound, "unavailable", "no intelligence store on this node")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	x := s.Intel()
	if a, err := netip.ParseAddr(q); err == nil {
		writeJSON(w, http.StatusOK, x.Lookup(a))
		return
	}
	if _, ok := intel.NormalizeDomain(q); ok {
		writeJSON(w, http.StatusOK, x.LookupDomain(q))
		return
	}
	fail(w, http.StatusBadRequest, "invalid", "q is an address or a DNS name")
}
