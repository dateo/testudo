package assistant

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/model"
)

// The console's navigation as the assistant knows it (ADR 0034, slice 2):
// generated from index.html and config.js (navgen), so a page the console
// gains or loses is found or forgotten without a list kept by hand. Only
// what a live view shows is written here (viewDocs), and a test fails on a
// view without it.

//go:generate go run ./navgen

//go:embed nav.json
var navJSON []byte

type navFile struct {
	Sections []struct{ Tab, Title, Group, Route string } `json:"sections"`
	Pane     map[string]string                           `json:"pane"`
	Views    []struct {
		Section, Pane, Label string
		After                bool
	} `json:"views"`
	Extras []struct {
		Section, Plural, Label string
		First                  bool
	} `json:"extras"`
	Moved map[string]string `json:"moved"`
}

// Target is a place in the console the assistant may send a person to.
type Target struct {
	ID    string   // page:<plural> or page:live/<view>
	Path  []string // Area › Page › Tab
	Route string   // #/<plural> or #/live/<view>
	Query string   // a fixed query of the view (view=physical)
	Kind  model.Kind
	Perm  string // the kind's permission resource
	// Action is what a person lacks on Perm in a not-permitted note: view
	// for a page (the default), create for a proposal.
	Action string
	// Area are the permission resources of the kinds of the target's
	// sidebar entry: a live view is for a person who may view one of them
	// (as the console hides an entry the role can read nothing on). Empty
	// for entries without kinds (logs, traffic): any person who may ask.
	Area []string
	Doc  string
	// Fields are the kind's fields a filter may name (field:value).
	Fields map[string]bool
	words  map[string]float64
}

// Title is the target's name for a person: its last two path parts.
func (t Target) Title() string {
	if len(t.Path) >= 2 {
		return t.Path[len(t.Path)-1] + " · " + t.Path[len(t.Path)-2]
	}
	return strings.Join(t.Path, " › ")
}

// Navigation is the console's pages.
type Navigation struct {
	Targets []Target
	byID    map[string]int
	byKind  map[model.Kind]int
}

// LoadNavigation builds the targets from nav.json and the model's kinds.
func LoadNavigation() (*Navigation, error) {
	var f navFile
	if err := json.Unmarshal(navJSON, &f); err != nil {
		return nil, fmt.Errorf("nav.json: %w", err)
	}
	n := &Navigation{byID: map[string]int{}, byKind: map[model.Kind]int{}}
	type sec struct{ title, group, route string }
	secs := map[string]sec{}
	for _, s := range f.Sections {
		secs[s.Tab] = sec{s.Title, s.Group, s.Route}
	}
	path := func(section, tab string) []string {
		s := secs[section]
		var p []string
		if s.group != "" {
			p = append(p, s.group)
		}
		p = append(p, s.title)
		if tab != "" && tab != s.title {
			p = append(p, tab)
		}
		return p
	}
	add := func(t Target) {
		if _, dup := n.byID[t.ID]; dup {
			return
		}
		n.byID[t.ID] = len(n.Targets)
		if t.Kind != "" {
			n.byKind[t.Kind] = len(n.Targets)
		}
		n.Targets = append(n.Targets, t)
	}
	hasTabs := map[string]bool{}
	kinds := model.Kinds()
	area := map[string][]string{}
	for _, k := range kinds {
		if section, ok := f.Pane[string(k.Kind)]; ok && k.Desc.Perm != "" {
			area[section] = append(area[section], k.Desc.Perm)
		}
	}
	for _, v := range f.Views {
		pane, q, _ := strings.Cut(v.Pane, "?")
		hasTabs[v.Section] = true
		add(Target{ID: "page:live/" + v.Pane, Path: path(v.Section, v.Label), Route: "#/live/" + pane, Query: q, Doc: viewDocs[v.Pane], Area: area[v.Section]})
	}
	fields := kindFields()
	sort.SliceStable(kinds, func(i, j int) bool { return kinds[i].Plural < kinds[j].Plural })
	for _, k := range kinds {
		section, ok := f.Pane[string(k.Kind)]
		if !ok || k.Desc.AI == "none" || k.Desc.AI == "" {
			continue
		}
		hasTabs[section] = true
		label := k.Desc.Label
		if label == "" {
			label = k.Title
		}
		add(Target{ID: "page:" + k.Plural, Path: path(section, plural(label)), Route: "#/" + k.Plural, Kind: k.Kind, Perm: k.Desc.Perm,
			Doc: firstSentences(k.Desc.Doc, 2), Fields: fields[k.Kind]})
	}
	for _, x := range f.Extras {
		hasTabs[x.Section] = true
		add(Target{ID: "page:" + x.Plural, Path: path(x.Section, x.Label), Route: "#/" + x.Plural, Doc: viewDocs[x.Plural], Area: area[x.Section]})
	}
	// Entries without tabs (the Overview, Replay, Topology) are pages of
	// their own, unless their address has moved.
	for _, s := range f.Sections {
		if hasTabs[s.Tab] || !strings.HasPrefix(s.Route, "#/") || f.Moved[strings.TrimPrefix(s.Route, "#/")] != "" {
			continue
		}
		add(Target{ID: "page:" + strings.TrimPrefix(s.Route, "#/"), Path: path(s.Tab, ""), Route: s.Route, Doc: viewDocs["section:"+s.Tab]})
	}
	for i := range n.Targets {
		n.Targets[i].words = targetWords(n.Targets[i])
	}
	return n, nil
}

// Needs is the permission a person lacks to open the target, or "" when
// they may: the kind's view, or a view on one of the entry's kinds.
func (t Target) Needs(perms []string) string {
	ok := func(res string) bool {
		return authz.Decide(perms, authz.Request{Resource: res, Action: "view", Anywhere: true}, nil).Allow
	}
	if t.Perm != "" {
		if ok(t.Perm) {
			return ""
		}
		return t.Perm
	}
	if len(t.Area) == 0 {
		return ""
	}
	for _, res := range t.Area {
		if ok(res) {
			return ""
		}
	}
	return t.Area[0]
}

// Get is a target by its ID.
func (n *Navigation) Get(id string) (Target, bool) {
	i, ok := n.byID[id]
	if !ok {
		return Target{}, false
	}
	return n.Targets[i], true
}

// OfKind is the page that lists a kind.
func (n *Navigation) OfKind(k model.Kind) (Target, bool) {
	i, ok := n.byKind[k]
	if !ok {
		return Target{}, false
	}
	return n.Targets[i], true
}

// Search ranks the targets for a question.
func (n *Navigation) Search(q string, max int) []Target {
	qs := words(q)
	type hit struct {
		i     int
		score float64
	}
	var hits []hit
	for i, t := range n.Targets {
		s := 0.0
		for _, w := range qs {
			s += t.words[w]
		}
		if s > 0 {
			hits = append(hits, hit{i, s})
		}
	}
	sort.SliceStable(hits, func(a, b int) bool { return hits[a].score > hits[b].score })
	var out []Target
	for _, h := range hits {
		if len(out) == max {
			break
		}
		out = append(out, n.Targets[h.i])
	}
	return out
}

// Link is a target's address with a filter and an object: the query is
// built here, never taken from the model. Filter terms are kept only when
// they are free text or name a field of the kind; values are quoted as the
// console's table reads them.
func (t Target) Link(filter, object string) (route, query string, dropped []string) {
	v := url.Values{}
	if t.Query != "" {
		if fixed, err := url.ParseQuery(t.Query); err == nil {
			for k, vs := range fixed {
				v[k] = vs
			}
		}
	}
	var keep []string
	for _, term := range filterTerms(filter) {
		field, _, hasField := strings.Cut(strings.TrimPrefix(term, "-"), ":")
		if hasField && (t.Fields == nil || !t.Fields[strings.ToLower(field)]) {
			dropped = append(dropped, term)
			continue
		}
		keep = append(keep, term)
		if len(keep) == 6 {
			break
		}
	}
	if len(keep) > 0 {
		v.Set("q", strings.Join(keep, " "))
	}
	if object != "" {
		v.Set("open", object)
	}
	return t.Route, strings.ReplaceAll(v.Encode(), "+", "%20"), dropped
}

var termRe = regexp.MustCompile(`-?(?:[A-Za-z_][\w.-]*:)?(?:"[^"]*"|[^\s"]+)`)

// filterTerms splits a filter into its terms ("zone:dmz", "web", "name:\"two words\"").
func filterTerms(f string) []string {
	if len(f) > 300 {
		f = f[:300]
	}
	var out []string
	for _, t := range termRe.FindAllString(f, -1) {
		if strings.ContainsAny(t, "<>`\\") {
			continue
		}
		out = append(out, t)
	}
	return out
}

// kindFields are the fields of each kind a filter may name: the ones the
// kind shows to AI, by their name in the API (the console's columns).
func kindFields() map[model.Kind]map[string]bool {
	out := map[model.Kind]map[string]bool{}
	for _, a := range model.Annotations() {
		if a.Note.AI == "none" || a.Note.Sensitive == "secret" {
			continue
		}
		name := strings.TrimPrefix(a.Path, "meta.")
		if strings.Contains(name, ".") {
			continue
		}
		if out[a.Kind] == nil {
			out[a.Kind] = map[string]bool{}
		}
		out[a.Kind][name] = true
	}
	return out
}

// stop words of the questions people ask (English and German).
var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`the a an of to in on for and or is are be can i my me we our you your where which what how do does show see find open page tab
		change set edit configure configured with by from at it this that there here all any get go want need list view
		der die das ein eine und oder ist sind wo wie was welche ich mein meine zeige finde öffne seite ändern einstellen für von mit im auf den dem zu`) {
		stop[w] = true
	}
}

// words are a text's search words: lower case, without stop words, with
// a plain English plural folded ("rules" → "rule").
func words(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len(w) < 2 || stop[w] {
			continue
		}
		out = append(out, fold(w))
	}
	return out
}

func fold(w string) string {
	switch {
	case strings.HasSuffix(w, "ies") && len(w) > 4:
		return w[:len(w)-3] + "y"
	case strings.HasSuffix(w, "sses") || strings.HasSuffix(w, "ches") || strings.HasSuffix(w, "shes") || strings.HasSuffix(w, "xes"):
		return w[:len(w)-2]
	case strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") && len(w) > 3:
		return w[:len(w)-1]
	}
	return w
}

// targetWords weighs a target's words: its path most, its kind's name
// and its synonyms, then what it shows.
func targetWords(t Target) map[string]float64 {
	m := map[string]float64{}
	put := func(s string, wt float64) {
		for _, w := range words(s) {
			if m[w] < wt {
				m[w] = wt
			}
		}
	}
	put(t.Doc, 1)
	for i, p := range t.Path {
		wt := 2.0
		if i == len(t.Path)-1 {
			wt = 4
		}
		put(p, wt)
	}
	if t.Kind != "" {
		put(strings.ReplaceAll(string(t.Kind), "_", " "), 3)
	}
	put(synonyms[t.ID], 3)
	return m
}

func plural(label string) string {
	switch {
	case label == "" || strings.HasSuffix(label, "s") || strings.Contains(label, " & ") || strings.HasSuffix(label, "ing") || strings.HasSuffix(label, "ion"):
		return label
	case strings.HasSuffix(label, "y") && !strings.HasSuffix(label, "ay") && !strings.HasSuffix(label, "ey"):
		return label[:len(label)-1] + "ies"
	}
	return label + "s"
}

func firstSentences(s string, n int) string {
	out := s
	for i, c := 0, 0; i < len(s); i++ {
		if s[i] == '.' && (i+1 == len(s) || s[i+1] == ' ') {
			c++
			if c == n {
				out = s[:i+1]
				break
			}
		}
	}
	if len(out) > 300 {
		out = out[:300] + "…"
	}
	return out
}
