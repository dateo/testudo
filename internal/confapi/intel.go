package confapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"

	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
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

// intelUpload takes a file for an upload source (ADR 0010): its records
// replace the source's. Writers of the sources may send one.
func (s *Server) intelUpload(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup(string(model.KindIntelSource))
	if !who(r).Can(Area(info), "write") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+Area(info)+":write")
		return
	}
	if s.IntelUpload == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node keeps no intelligence")
		return
	}
	st, err := s.IntelUpload(r.PathValue("id"), http.MaxBytesReader(w, r.Body, maxIntelUpload))
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, "invalid", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// maxIntelUpload is the largest file a source takes.
const maxIntelUpload = 256 << 20

// intelPreview reads an unsaved source once (ADR 0010): from the content
// sent with it, else from where it says. It makes the node fetch a URL,
// so it needs write permission on the sources; nothing is kept.
func (s *Server) intelPreview(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup(string(model.KindIntelSource))
	if !who(r).Can(Area(info), "write") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+Area(info)+":write")
		return
	}
	if s.IntelPreview == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node keeps no intelligence")
		return
	}
	var b struct {
		Source  model.IntelSource `json:"source"`
		Content *string           `json:"content"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxIntelUpload)).Decode(&b); err != nil {
		fail(w, http.StatusBadRequest, "invalid", `a JSON object {"source": {...}, "content": "optional text"}`)
		return
	}
	var content io.Reader
	if b.Content != nil {
		content = strings.NewReader(*b.Content)
	}
	p, err := s.IntelPreview(r.Context(), &b.Source, content)
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, "invalid", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// intelExport writes a source's records for other systems: list, csv,
// json or stix21 (ADR 0010). Readers of the sources may take it.
func (s *Server) intelExport(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup(string(model.KindIntelSource))
	if !who(r).Can(Area(info), "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+Area(info)+":read")
		return
	}
	o, ok := s.Store.Current().Get(model.KindIntelSource, r.PathValue("id"))
	if !ok {
		fail(w, http.StatusNotFound, "not_found", "no such source")
		return
	}
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "list"
	}
	ct, ok := intel.ExportFormats[format]
	if !ok || s.IntelExport == nil {
		fail(w, http.StatusBadRequest, "invalid", "format is list, csv, json or stix21")
		return
	}
	name := o.GetMeta().Name
	ext := map[string]string{"list": "txt", "csv": "csv", "json": "json", "stix21": "stix.json"}[format]
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.%s"`, name, ext))
	var buf bytes.Buffer
	if err := s.IntelExport(&buf, o.GetMeta().ID, name, format); err != nil {
		w.Header().Del("Content-Disposition")
		fail(w, http.StatusConflict, "no_records", err.Error())
		return
	}
	_, _ = w.Write(buf.Bytes())
}
