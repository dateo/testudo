package confapi

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/noahzmr/testudo/internal/extdata"
	"github.com/noahzmr/testudo/internal/intel"
)

// ExtDataStore reads the entries of external data (ADR 0032, E9).
type ExtDataStore interface {
	ExtEntries(id, q, typ string, cursor, limit int) (intel.EntryPage, error)
	ListElements(id string) []string
	ExtExport(w io.Writer, id, name, format string) error
}

// entry is one entry of a data object as the page shows it.
type entry struct {
	Value string `json:"value"`
	Type  string `json:"type"`
	intel.Record
}

func pageOf(values []string, typ, q string, cursor, limit int) ([]entry, int, int) {
	q = strings.ToLower(q)
	var out []entry
	total, next := 0, -1
	for _, v := range values {
		if q != "" && !strings.Contains(strings.ToLower(v), q) {
			continue
		}
		if total >= cursor && len(out) < limit {
			out = append(out, entry{Value: v, Type: typ})
		} else if total >= cursor && next < 0 {
			next = total
		}
		total++
	}
	return out, total, next
}

// extdataEntries is GET /api/v1/extdata/{key}/entries?q=&type=&cursor=&limit=:
// a source's records, a list's networks, a country's or AS's ranges, a
// region's countries, a category's sources; searched and paged.
func (s *Server) extdataEntries(w http.ResponseWriter, r *http.Request) {
	k, ok := s.extdataKey(w, r)
	if !ok {
		return
	}
	qs := r.URL.Query()
	q, typ := strings.TrimSpace(qs.Get("q")), qs.Get("type")
	cursor, _ := strconv.Atoi(qs.Get("cursor"))
	limit, _ := strconv.Atoi(qs.Get("limit"))
	if cursor < 0 {
		cursor = 0
	}
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	var out []entry
	total, next := 0, -1
	in := s.extdataInputs()
	switch k.Kind {
	case extdata.KeySource:
		if s.ExtDataStore == nil {
			break
		}
		p, err := s.ExtDataStore.ExtEntries(k.ID, q, typ, cursor, limit)
		if err != nil && !errors.Is(err, intel.ErrNoRecords) {
			fail(w, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		for _, rec := range p.Entries {
			out = append(out, entry{Value: rec.Value, Type: string(rec.Type), Record: rec})
		}
		total, next = p.Total, p.Next
	case extdata.KeyList:
		if s.ExtDataStore != nil {
			out, total, next = pageOf(s.ExtDataStore.ListElements(k.ID), "net", q, cursor, limit)
		}
	case extdata.KeyCountry, extdata.KeyAS:
		cc, asn := "", uint64(0)
		if k.Kind == extdata.KeyCountry {
			cc = k.ID
		} else {
			asn, _ = strconv.ParseUint(k.ID, 10, 32)
		}
		var vals []string
		vals, total, next = s.enrichment().RangesOf(cc, uint32(asn), cursor, limit)
		for _, v := range vals {
			out = append(out, entry{Value: v, Type: "net"})
		}
		if q != "" { // a search within a country's ranges pages its matches
			all, _, _ := s.enrichment().RangesOf(cc, uint32(asn), 0, 1<<30)
			out, total, next = pageOf(all, "net", q, cursor, limit)
		}
	case extdata.KeyRegion:
		e, _ := in.Get(k)
		var cs []string
		for _, src := range in.Regions {
			if src.ID == k.ID {
				cs = append(cs, src.Countries...)
			}
		}
		sort.Strings(cs)
		out, total, next = pageOf(cs, "country", q, cursor, limit)
		_ = e
	case extdata.KeyCategory:
		var keys []string
		for _, src := range in.Sources {
			if src.Category == k.ID {
				keys = append(keys, extdata.Key{Kind: extdata.KeySource, ID: src.ID}.String())
			}
		}
		out, total, next = pageOf(keys, "source", q, cursor, limit)
	}
	if out == nil {
		out = []entry{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": out, "total": total, "next": next})
}

// extdataExport is GET /api/v1/extdata/{key}/export?format=: a source in
// its export formats, a list's, a country's or an AS's networks as plain
// text or CSV. Every export names its source's attribution and licence:
// in headers, and in a first comment line where the format has comments.
func (s *Server) extdataExport(w http.ResponseWriter, r *http.Request) {
	k, ok := s.extdataKey(w, r)
	if !ok {
		return
	}
	if !who(r).canExtData("export") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+ExtDataResource+":export")
		return
	}
	e, _ := s.extdataInputs().Get(k)
	format := r.URL.Query().Get("format")
	if format == "" || format == "plain" {
		format = "list"
	}
	var body bytes.Buffer
	switch k.Kind {
	case extdata.KeySource:
		if _, ok := intel.ExportFormats[format]; !ok || s.ExtDataStore == nil {
			fail(w, http.StatusBadRequest, "invalid", "format is plain, csv, json or stix21")
			return
		}
		if err := s.ExtDataStore.ExtExport(&body, k.ID, e.Name, format); err != nil {
			fail(w, http.StatusConflict, "no_records", err.Error())
			return
		}
	case extdata.KeyList, extdata.KeyCountry, extdata.KeyAS:
		if format != "list" && format != "csv" {
			fail(w, http.StatusBadRequest, "invalid", "format is plain or csv")
			return
		}
		var vals []string
		switch k.Kind {
		case extdata.KeyList:
			if s.ExtDataStore != nil {
				vals = s.ExtDataStore.ListElements(k.ID)
			}
		default:
			cc, asn := "", uint64(0)
			if k.Kind == extdata.KeyCountry {
				cc = k.ID
			} else {
				asn, _ = strconv.ParseUint(k.ID, 10, 32)
			}
			vals, _, _ = s.enrichment().RangesOf(cc, uint32(asn), 0, 1<<30)
		}
		if format == "csv" {
			body.WriteString("network\n")
		}
		for _, v := range vals {
			body.WriteString(v + "\n")
		}
	default:
		fail(w, http.StatusBadRequest, "invalid", "this data object has no entries to export")
		return
	}
	attribution, licence := e.Attribution, e.Licence
	if k.Kind == extdata.KeyCountry || k.Kind == extdata.KeyAS {
		attribution, licence = s.referenceAttribution()
	}
	ext := map[string]string{"list": "txt", "csv": "csv", "json": "json", "stix21": "stix.json"}[format]
	ct := map[string]string{"list": "text/plain; charset=utf-8", "csv": "text/csv; charset=utf-8"}[format]
	if ct == "" {
		ct = intel.ExportFormats[format]
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.%s"`, strings.NewReplacer(":", "-", "/", "-").Replace(e.Name), ext))
	if attribution != "" {
		w.Header().Set("X-Attribution", attribution)
	}
	if licence != "" {
		w.Header().Set("X-Licence", licence)
	}
	if (format == "list" || format == "csv") && (attribution != "" || licence != "") {
		fmt.Fprintf(w, "# %s%s\n", attribution, map[bool]string{true: " · " + licence, false: ""}[licence != ""])
	}
	_, _ = w.Write(body.Bytes())
}

// referenceAttribution names the reference sources (countries and AS) of
// the node, for what the enrichment answers.
func (s *Server) referenceAttribution() (string, string) {
	var attr, lic []string
	for _, e := range s.extdataInputs().Catalogue() {
		if e.Kind == extdata.KindReference && e.Enabled && e.Entries > 0 {
			if e.Attribution != "" {
				attr = append(attr, e.Attribution)
			}
			if e.Licence != "" {
				lic = append(lic, e.Licence)
			}
		}
	}
	return strings.Join(attr, "; "), strings.Join(lic, "; ")
}

// extdataAttribution is GET /api/v1/extdata/attribution: what to show next
// to enriched values (E11): the reference sources that answer countries and
// networks, and every source with its terms, for the About page.
func (s *Server) extdataAttribution(w http.ResponseWriter, r *http.Request) {
	if !who(r).canExtData("view") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+ExtDataResource+":view")
		return
	}
	type src struct {
		Key         string `json:"key"`
		Name        string `json:"name"`
		Kind        string `json:"kind"`
		Publisher   string `json:"publisher,omitempty"`
		Link        string `json:"link,omitempty"`
		Licence     string `json:"licence,omitempty"`
		Attribution string `json:"attribution,omitempty"`
	}
	var refs, all []src
	for _, e := range s.extdataInputs().Catalogue() {
		if e.Kind == extdata.KindCategory || e.Kind == extdata.KindRegion || !e.Enabled {
			continue
		}
		x := src{Key: e.Key, Name: e.Name, Kind: e.Kind, Publisher: e.Publisher, Link: e.Link, Licence: e.Licence, Attribution: e.Attribution}
		all = append(all, x)
		if e.Kind == extdata.KindReference && e.Entries > 0 {
			refs = append(refs, x)
		}
	}
	// Data the node uses besides its sources.
	builtin := []src{
		{Name: "IEEE registration authority (OUI)", Kind: "builtin", Publisher: "IEEE", Link: "https://standards.ieee.org/products-programs/regauth/",
			Licence: "public registry, compiled into the endobit/oui module (Apache-2.0)", Attribution: "Vendor names from the IEEE OUI registry"},
		{Name: "IANA special-purpose address registries", Kind: "builtin", Publisher: "IANA", Link: "https://www.iana.org/assignments/iana-ipv4-special-registry/",
			Licence: "public registry", Attribution: "Special-purpose address ranges from IANA"},
	}
	if refs == nil {
		refs = []src{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"reference": refs, "sources": all, "builtin": builtin})
}
