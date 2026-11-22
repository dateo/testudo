// Package query filters and sorts lists of JSON objects with the console
// table's terms (internal/web/assets/table.js, TQ): free text,
// field:value, -field:value to exclude, a,b for any of, "quoted values",
// addresses by containment (src:10.1.0.0/16), numbers by comparison
// (hits:>1000, 100-200). The API answers large lists with it, so the
// browser never has to hold them whole.
package query

import (
	"fmt"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Term is one part of a query.
type Term struct {
	Field  string // empty: free text
	Neg    bool
	Values []string
}

var termRe = regexp.MustCompile(`(-?)(?:([A-Za-z_][\w.-]*):)?("(?:[^"\\]|\\.)*"|[^\s"]+)?`)

// Parse reads a query.
func Parse(q string) []Term {
	var out []Term
	for _, m := range termRe.FindAllStringSubmatch(q, -1) {
		if m[0] == "" || strings.TrimSpace(m[0]) == "" {
			continue
		}
		t := Term{Field: strings.ToLower(m[2]), Neg: m[1] == "-"}
		body := m[3]
		switch {
		case strings.HasPrefix(body, `"`) && len(body) >= 2:
			t.Values = []string{strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(body[1 : len(body)-1])}
		case body != "":
			for _, v := range strings.Split(body, ",") {
				if v != "" {
					t.Values = append(t.Values, v)
				}
			}
		}
		if len(t.Values) == 0 {
			if t.Field == "" {
				continue
			}
			t.Values = []string{""}
		}
		out = append(out, t)
	}
	return out
}

// Match reports whether obj (a decoded JSON object) meets every term.
// Fields are the object's keys, case-insensitive; an unknown field
// matches nothing.
func Match(obj map[string]any, terms []Term) bool {
	keys := map[string]string{}
	for k := range obj {
		keys[strings.ToLower(k)] = k
	}
	for _, t := range terms {
		hit := false
		if t.Field == "" {
			for _, v := range t.Values {
				for _, x := range obj {
					if anyText(x, v) {
						hit = true
						break
					}
				}
			}
		} else if k, ok := keys[t.Field]; ok {
			for _, v := range t.Values {
				if value(obj[k], v) {
					hit = true
					break
				}
			}
		}
		if hit == t.Neg {
			return false
		}
	}
	return true
}

func lower(s string) string { return strings.ToLower(s) }

// anyText is free text: a case-insensitive part of a string anywhere in
// the value.
func anyText(x any, want string) bool {
	switch v := x.(type) {
	case string:
		return strings.Contains(lower(v), lower(want))
	case float64:
		return strings.Contains(strconv.FormatFloat(v, 'f', -1, 64), want)
	case []any:
		for _, e := range v {
			if anyText(e, want) {
				return true
			}
		}
	case map[string]any:
		for _, e := range v {
			if anyText(e, want) {
				return true
			}
		}
	}
	return false
}

// value matches one field value against one term value by its kind.
func value(x any, want string) bool {
	switch v := x.(type) {
	case []any:
		for _, e := range v {
			if value(e, want) {
				return true
			}
		}
		return false
	case float64:
		return compare(v, want)
	case bool:
		return strconv.FormatBool(v) == lower(want) || (want == "yes" && v) || (want == "no" && !v)
	case string:
		if n, ok := prefix(want); ok {
			if a, ok := prefix(v); ok {
				return a.Addr().BitLen() == n.Addr().BitLen() && a.Bits() >= n.Bits() && n.Contains(a.Addr())
			}
		}
		if f, err := strconv.ParseFloat(v, 64); err == nil && strings.ContainsAny(want, "<>=") {
			return compare(f, want)
		}
		return strings.Contains(lower(v), lower(want))
	case nil:
		return want == ""
	}
	return false
}

// prefix reads an address or a network, also "addr:port" and "[v6]:port".
func prefix(s string) (netip.Prefix, bool) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") {
		if i := strings.Index(s, "]"); i > 0 {
			s = s[1:i]
		}
	} else if strings.Count(s, ":") == 1 && strings.Count(s, ".") == 3 {
		s = s[:strings.Index(s, ":")]
	}
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Masked(), true
	}
	if a, err := netip.ParseAddr(s); err == nil {
		return netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen()), true
	}
	return netip.Prefix{}, false
}

var cmpRe = regexp.MustCompile(`^(<=|>=|<|>|=)?(-?\d+(?:\.\d+)?)([kmg]?)$`)
var rangeRe = regexp.MustCompile(`^(\d+(?:\.\d+)?)-(\d+(?:\.\d+)?)$`)

// compare matches "<5", ">=10", "=3", "100-200", "1.5k" or a bare number.
func compare(v float64, want string) bool {
	want = lower(strings.TrimSpace(want))
	if m := rangeRe.FindStringSubmatch(want); m != nil {
		lo, _ := strconv.ParseFloat(m[1], 64)
		hi, _ := strconv.ParseFloat(m[2], 64)
		return v >= lo && v <= hi
	}
	m := cmpRe.FindStringSubmatch(want)
	if m == nil {
		return false
	}
	n, _ := strconv.ParseFloat(m[2], 64)
	n *= map[string]float64{"": 1, "k": 1e3, "m": 1e6, "g": 1e9}[m[3]]
	switch m[1] {
	case "<":
		return v < n
	case "<=":
		return v <= n
	case ">":
		return v > n
	case ">=":
		return v >= n
	}
	return v == n
}

// Key is one sort key: a field, descending or not.
type Key struct {
	Field string
	Desc  bool
}

// ParseSort reads "-hits,name".
func ParseSort(s string) []Key {
	var out []Key
	for _, f := range strings.Split(s, ",") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		out = append(out, Key{Field: strings.TrimPrefix(f, "-"), Desc: strings.HasPrefix(f, "-")})
	}
	return out
}

// Sort orders objects by the keys, stably; numbers as numbers, the rest
// as text, absent values last.
func Sort(objs []map[string]any, keys []Key) {
	sort.SliceStable(objs, func(i, j int) bool {
		for _, k := range keys {
			a, b := objs[i][k.Field], objs[j][k.Field]
			// Absent values go last in either direction.
			if (a == nil) != (b == nil) {
				return b == nil
			}
			c := cmp(a, b)
			if c == 0 {
				continue
			}
			if k.Desc {
				return c > 0
			}
			return c < 0
		}
		return false
	})
}

func cmp(a, b any) int {
	if a == nil || b == nil {
		switch {
		case a == nil && b == nil:
			return 0
		case a == nil:
			return 1
		default:
			return -1
		}
	}
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			switch {
			case x < y:
				return -1
			case x > y:
				return 1
			}
			return 0
		}
	}
	return strings.Compare(lower(fmt.Sprint(a)), lower(fmt.Sprint(b)))
}
