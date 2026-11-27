package intel

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Generic formats (ADR 0010): a feed described by a form instead of code.
// Options say where the values are; each format yields records and counts
// what it could not read.

// Options describe a generic feed.
type Options struct {
	// ValueType is what the values are: net, domain or url; empty: each
	// value's type is told from its form.
	ValueType Type `json:"value_type,omitempty"`
	// Column is the 1-based column of the value (csv); 0 is the first.
	Column int `json:"column,omitempty"`
	// CategoryColumn and TagsColumn are 1-based columns of a record's
	// category and tags (csv), 0 for none.
	CategoryColumn int `json:"category_column,omitempty"`
	TagsColumn     int `json:"tags_column,omitempty"`
	// Delimiter is the csv field separator: comma (default), semicolon,
	// tab or pipe.
	Delimiter string `json:"delimiter,omitempty"`
	// Header skips the first row (csv).
	Header bool `json:"header,omitempty"`
	// Path is where the values are in a JSON document: dotted names down
	// to an array, then the field of each element ("data.ip"); empty: the
	// document is an array of values.
	Path string `json:"path,omitempty"`
	// Reject, when set, hears each value that is not a record and why.
	Reject func(raw, why string) `json:"-"`
}

// detect tells a value's type from its form.
func detect(v string) Type {
	switch {
	case strings.Contains(v, "://"):
		return URL
	case func() bool { _, err := netip.ParsePrefix(v); return err == nil }(), func() bool { _, err := netip.ParseAddr(v); return err == nil }():
		return Network
	}
	return Domain
}

func valueRecord(v string, typ Type) Record {
	v = strings.TrimSpace(v)
	if typ == "" {
		typ = detect(v)
	}
	if typ == URL {
		if u, err := url.Parse(v); err != nil || u.Host == "" {
			return Record{Type: URL, Value: ""}
		}
	}
	return Record{Type: typ, Value: v}
}

// add counts a record or a reject, and tells Reject why.
func (t *tolerant) addWhy(r Record, raw string, o *Options) error {
	if err := r.Normalize(); err != nil {
		if o.Reject != nil {
			o.Reject(raw, err.Error())
		}
	}
	return t.add(r, raw)
}

func init() {
	register(Importer{Name: "lines", Kind: KindThreat, Doc: "One address, network, domain or URL per line, each told by its form (# starts a comment)",
		ParseOpts: func(r io.Reader, o Options, emit func(Record) error) error {
			t := &tolerant{emit: emit}
			if err := lines(r, false, func(_ int, line string) error {
				return t.addWhy(valueRecord(strings.Fields(line)[0], o.ValueType), line, &o)
			}); err != nil {
				return err
			}
			return t.done()
		}})
	register(Importer{Name: "csv", Kind: KindThreat, Doc: "Comma- or otherwise separated values: the value, and optionally the category and tags, by column",
		ParseOpts: parseCSV})
	register(Importer{Name: "json", Kind: KindThreat, Doc: "A JSON document: the values at a dotted path, such as data.ip",
		ParseOpts: parseJSON})
	register(Importer{Name: "stix21", Kind: KindThreat, Refresh: time.Hour, MinRefresh: 5 * time.Minute,
		Doc:       "STIX 2.1: a bundle (or a TAXII envelope) of indicators and observables of addresses, domains and URLs",
		ParseOpts: parseSTIX})
}

func parseCSV(r io.Reader, o Options, emit func(Record) error) error {
	cr := csv.NewReader(r)
	cr.Comment = '#'
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	switch o.Delimiter {
	case "semicolon", ";":
		cr.Comma = ';'
	case "tab":
		cr.Comma = '\t'
	case "pipe", "|":
		cr.Comma = '|'
	}
	col := func(row []string, n int) string {
		if n < 1 || n > len(row) {
			return ""
		}
		return strings.TrimSpace(row[n-1])
	}
	vcol := max(o.Column, 1)
	t := &tolerant{emit: emit}
	for first := true; ; first = false {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.bad++
			if t.firstBad == "" {
				t.firstBad = err.Error()
			}
			if e := t.check(); e != nil {
				return e
			}
			continue
		}
		if first && o.Header {
			continue
		}
		raw := strings.Join(row, string(cr.Comma))
		rec := valueRecord(col(row, vcol), o.ValueType)
		rec.Category = Category(strings.ToLower(col(row, o.CategoryColumn)))
		if tags := col(row, o.TagsColumn); tags != "" {
			rec.Tags = strings.FieldsFunc(tags, func(r rune) bool { return r == ',' || r == ' ' || r == ';' })
		}
		if err := t.addWhy(rec, raw, &o); err != nil {
			return err
		}
	}
	return t.done()
}

func parseJSON(r io.Reader, o Options, emit func(Record) error) error {
	var doc any
	dec := json.NewDecoder(io.LimitReader(r, maxDownload))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return fmt.Errorf("intel: not JSON: %w", err)
	}
	var path []string
	if o.Path != "" {
		path = strings.Split(o.Path, ".")
	}
	t := &tolerant{emit: emit}
	var walk func(v any, path []string) error
	walk = func(v any, path []string) error {
		if arr, ok := v.([]any); ok {
			for _, x := range arr {
				if err := walk(x, path); err != nil {
					return err
				}
			}
			return nil
		}
		if len(path) == 0 {
			s, ok := v.(string)
			if !ok {
				s = fmt.Sprint(v)
			}
			return t.addWhy(valueRecord(s, o.ValueType), s, &o)
		}
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		next, ok := m[path[0]]
		if !ok {
			return nil
		}
		return walk(next, path[1:])
	}
	if err := walk(doc, path); err != nil {
		return err
	}
	if t.good == 0 && t.bad == 0 {
		return fmt.Errorf("intel: nothing at the path %q", o.Path)
	}
	return t.done()
}

// STIX 2.1, the subset of ADR 0010: indicators whose pattern is one
// comparison or an OR of comparisons on ipv4-addr, ipv6-addr,
// domain-name or url values, and observables of those types. Anything
// else is rejected with the reason.
func parseSTIX(r io.Reader, o Options, emit func(Record) error) error {
	var doc struct {
		Type    string            `json:"type"`
		Objects []json.RawMessage `json:"objects"`
	}
	if err := json.NewDecoder(io.LimitReader(r, maxDownload)).Decode(&doc); err != nil {
		return fmt.Errorf("intel: not STIX JSON: %w", err)
	}
	t := &tolerant{emit: emit}
	reject := func(raw, why string) {
		t.bad++
		if t.firstBad == "" {
			t.firstBad = why
		}
		if o.Reject != nil {
			o.Reject(raw, why)
		}
	}
	for _, raw := range doc.Objects {
		var obj struct {
			Type       string   `json:"type"`
			ID         string   `json:"id"`
			Pattern    string   `json:"pattern"`
			PatternTyp string   `json:"pattern_type"`
			Value      string   `json:"value"`
			Labels     []string `json:"labels"`
			Confidence *int     `json:"confidence"`
			Revoked    bool     `json:"revoked"`
			ValidUntil string   `json:"valid_until"`
			ValidFrom  string   `json:"valid_from"`
			Created    string   `json:"created"`
		}
		if json.Unmarshal(raw, &obj) != nil {
			reject(string(raw), "not a STIX object")
			continue
		}
		var values []Record
		switch obj.Type {
		case "indicator":
			if obj.Revoked {
				continue
			}
			if obj.ValidUntil != "" {
				if until, err := time.Parse(time.RFC3339, obj.ValidUntil); err == nil && until.Before(time.Now()) {
					continue
				}
			}
			if obj.PatternTyp != "" && obj.PatternTyp != "stix" {
				reject(obj.ID, "pattern type "+obj.PatternTyp+" is not read")
				continue
			}
			vs, err := stixPattern(obj.Pattern)
			if err != nil {
				reject(obj.ID, err.Error())
				continue
			}
			values = vs
		case "ipv4-addr", "ipv6-addr":
			values = []Record{{Type: Network, Value: obj.Value}}
		case "domain-name":
			values = []Record{{Type: Domain, Value: obj.Value}}
		case "url":
			values = []Record{{Type: URL, Value: obj.Value}}
		default:
			continue // relationships, identities, malware, …: not lists
		}
		for _, rec := range values {
			rec.Tags = obj.Labels
			// When the source first listed it: the indicator's valid_from,
			// else when the object was created (ADR 0032, E2).
			rec.FirstListed = obj.ValidFrom
			if rec.FirstListed == "" {
				rec.FirstListed = obj.Created
			}
			if obj.ID != "" {
				rec.Extra = map[string]string{"stix_id": obj.ID}
			}
			if obj.Confidence != nil && *obj.Confidence > 0 && *obj.Confidence <= 100 {
				rec.Confidence = uint8(*obj.Confidence)
			}
			if err := t.addWhy(rec, obj.ID, &o); err != nil {
				return err
			}
		}
	}
	return t.done()
}

// stixPattern reads "[ipv4-addr:value = '198.51.100.7']" and ORs of such
// comparisons, within one or several brackets.
func stixPattern(p string) ([]Record, error) {
	p = strings.TrimSpace(p)
	if strings.Contains(p, " AND ") || strings.Contains(p, " FOLLOWEDBY ") || strings.Contains(p, " WITHIN ") || strings.Contains(p, " REPEATS ") {
		return nil, errors.New("only one comparison or an OR of comparisons is read")
	}
	p = strings.NewReplacer("[", " ", "]", " ").Replace(p)
	var out []Record
	for _, c := range strings.Split(p, " OR ") {
		c = strings.TrimSpace(c)
		lhs, rhs, ok := strings.Cut(c, "=")
		if !ok || strings.HasSuffix(lhs, "!") {
			return nil, fmt.Errorf("%q is not an equality", c)
		}
		lhs, rhs = strings.TrimSpace(lhs), strings.TrimSpace(rhs)
		if len(rhs) < 2 || rhs[0] != '\'' || rhs[len(rhs)-1] != '\'' {
			return nil, fmt.Errorf("%q has no quoted value", c)
		}
		v, err := strconv.Unquote(`"` + strings.ReplaceAll(rhs[1:len(rhs)-1], `"`, `\"`) + `"`)
		if err != nil {
			v = rhs[1 : len(rhs)-1]
		}
		switch lhs {
		case "ipv4-addr:value", "ipv6-addr:value":
			out = append(out, Record{Type: Network, Value: v})
		case "domain-name:value":
			out = append(out, Record{Type: Domain, Value: v})
		case "url:value":
			out = append(out, Record{Type: URL, Value: v})
		default:
			return nil, fmt.Errorf("%s is not read (addresses, domains and URLs are)", lhs)
		}
	}
	return out, nil
}
