package a2ui

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Validate checks a message against the protocol and the catalog before
// it is sent. The error names the first problem.
func (c *Catalog) Validate(m Message) error {
	if m.Version != Version {
		return fmt.Errorf("version %q, not %q", m.Version, Version)
	}
	parts := 0
	for _, set := range []bool{m.CreateSurface != nil, m.UpdateComponents != nil, m.UpdateDataModel != nil, m.DeleteSurface != nil} {
		if set {
			parts++
		}
	}
	if parts != 1 {
		return fmt.Errorf("a message has exactly one part, this one %d", parts)
	}
	switch {
	case m.CreateSurface != nil:
		cs := m.CreateSurface
		if cs.SurfaceID == "" {
			return fmt.Errorf("createSurface without a surfaceId")
		}
		if cs.CatalogID != c.CatalogID {
			return fmt.Errorf("catalog %q, not %q", cs.CatalogID, c.CatalogID)
		}
		return c.tree(cs.Components, true)
	case m.UpdateComponents != nil:
		if m.UpdateComponents.SurfaceID == "" || len(m.UpdateComponents.Components) == 0 {
			return fmt.Errorf("updateComponents needs a surfaceId and components")
		}
		return c.tree(m.UpdateComponents.Components, false)
	case m.UpdateDataModel != nil:
		if m.UpdateDataModel.SurfaceID == "" {
			return fmt.Errorf("updateDataModel without a surfaceId")
		}
		if p := m.UpdateDataModel.Path; p != "" && !strings.HasPrefix(p, "/") {
			return fmt.Errorf("path %q is no JSON pointer", p)
		}
	case m.DeleteSurface != nil:
		if m.DeleteSurface.SurfaceID == "" {
			return fmt.Errorf("deleteSurface without a surfaceId")
		}
	}
	return nil
}

// tree checks components and, for a whole surface, its shape: one root,
// every child defined, no cycles, nothing unreachable.
func (c *Catalog) tree(cs []Component, whole bool) error {
	byID := map[string]Component{}
	for _, comp := range cs {
		if !identifier(comp.ID) {
			return fmt.Errorf("component ID %q does not follow UAX #31", comp.ID)
		}
		if _, dup := byID[comp.ID]; dup {
			return fmt.Errorf("component ID %q twice", comp.ID)
		}
		byID[comp.ID] = comp
		if err := c.component(comp); err != nil {
			return fmt.Errorf("%s (%s): %w", comp.ID, comp.Type, err)
		}
	}
	if !whole {
		return nil
	}
	if _, ok := byID["root"]; !ok {
		return fmt.Errorf("no root component")
	}
	seen := map[string]bool{}
	var walk func(id string, path map[string]bool) error
	walk = func(id string, path map[string]bool) error {
		comp, ok := byID[id]
		if !ok {
			return fmt.Errorf("child %q is not defined", id)
		}
		if path[id] {
			return fmt.Errorf("component %q contains itself", id)
		}
		path[id] = true
		defer delete(path, id)
		seen[id] = true
		for _, ch := range c.children(comp) {
			if err := walk(ch, path); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk("root", map[string]bool{}); err != nil {
		return err
	}
	var lost []string
	for id := range byID {
		if !seen[id] {
			lost = append(lost, id)
		}
	}
	if len(lost) > 0 {
		sort.Strings(lost)
		return fmt.Errorf("components not under root: %s", strings.Join(lost, ", "))
	}
	return nil
}

// children are the child IDs a component names.
func (c *Catalog) children(comp Component) []string {
	s := c.Components[comp.Type]
	var out []string
	for name, ps := range s.Properties {
		if ps.Ref != ChildList {
			continue
		}
		for _, v := range asList(comp.Props[name]) {
			if id, ok := v.(string); ok {
				out = append(out, id)
			}
		}
	}
	sort.Strings(out)
	return out
}

func asList(v any) []any {
	switch l := v.(type) {
	case []any:
		return l
	case []string:
		out := make([]any, len(l))
		for i, s := range l {
			out[i] = s
		}
		return out
	}
	return nil
}

// component checks one component's props against its schema.
func (c *Catalog) component(comp Component) error {
	s, ok := c.Components[comp.Type]
	if !ok {
		return fmt.Errorf("not in the catalog")
	}
	for k := range comp.Props {
		if strings.HasPrefix(k, "@") {
			if k != "@accessibility" {
				return fmt.Errorf("%s is not allowed", k)
			}
			continue
		}
		if _, ok := s.Properties[k]; !ok || k == "component" {
			return fmt.Errorf("no property %q", k)
		}
	}
	for _, r := range s.Required {
		if r == "component" {
			continue
		}
		if _, ok := comp.Props[r]; !ok {
			return fmt.Errorf("%s is missing", r)
		}
	}
	for k, v := range comp.Props {
		if strings.HasPrefix(k, "@") {
			continue
		}
		ps := s.Properties[k]
		if ps.Ref == ChildList {
			for _, ch := range asList(v) {
				if id, ok := ch.(string); !ok || !identifier(id) {
					return fmt.Errorf("%s: %v is no component ID", k, ch)
				}
			}
			if asList(v) == nil {
				return fmt.Errorf("%s: a list of component IDs", k)
			}
			continue
		}
		if err := value(ps, v); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
	}
	if comp.Type == "Text" {
		if t, _ := comp.Props["text"].(string); t != "" {
			return textPolicy(t)
		}
	}
	if comp.Type == "ChangeSetReview" {
		id, _ := comp.Props["proposal"].(string)
		hash, _ := comp.Props["hash"].(string)
		if !proposalID.MatchString(id) || !hashRe.MatchString(hash) {
			return fmt.Errorf("a proposal needs an ID proposal:<hex> and a SHA-256 hash")
		}
	}
	if comp.Type == "NavigateButton" {
		r, _ := comp.Props["route"].(string)
		q, _ := comp.Props["query"].(string)
		return addressPolicy(r, q)
	}
	return nil
}

var (
	proposalID = regexp.MustCompile(`^proposal:[0-9a-f]{8}$`)
	hashRe     = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

var consoleRoute = regexp.MustCompile(`^#/[a-z0-9][a-z0-9/-]*$`)

// addressPolicy: a NavigateButton opens a console route, with a query of
// the table's terms, an object, a view, and Diagnose's src and dst only
// (ADR 0034, AI4: no URLs).
func addressPolicy(route, query string) error {
	if !consoleRoute.MatchString(route) {
		return fmt.Errorf("route %q: only console routes #/…", route)
	}
	if query == "" {
		return nil
	}
	v, err := url.ParseQuery(query)
	if err != nil {
		return fmt.Errorf("query %q: %w", query, err)
	}
	for k, vs := range v {
		switch k {
		case "q", "open", "view", "src", "dst":
		default:
			return fmt.Errorf("query key %q: only q, open, view, src and dst", k)
		}
		for _, x := range vs {
			if len(x) > 300 || strings.ContainsAny(x, "<>`\\") {
				return fmt.Errorf("query %s: not a filter", k)
			}
		}
	}
	return nil
}

// value checks a value against a schema of the subset the catalog uses.
func value(s *Schema, v any) error {
	switch s.Type {
	case "string":
		str, ok := v.(string)
		if !ok {
			return fmt.Errorf("%v is not a string", v)
		}
		if len(s.Enum) > 0 {
			for _, e := range s.Enum {
				if e == str {
					return nil
				}
			}
			return fmt.Errorf("%q is not one of %s", str, strings.Join(s.Enum, ", "))
		}
	case "number":
		switch v.(type) {
		case int, int64, float64, float32:
		default:
			return fmt.Errorf("%v is not a number", v)
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("%v is not true or false", v)
		}
	case "array":
		l := asList(v)
		if l == nil {
			if m, ok := v.([]map[string]any); ok {
				for _, x := range m {
					l = append(l, x)
				}
			} else {
				return fmt.Errorf("not a list")
			}
		}
		for i, x := range l {
			if err := value(s.Items, x); err != nil {
				return fmt.Errorf("[%d]: %w", i, err)
			}
		}
	case "object":
		m, ok := v.(map[string]any)
		if !ok {
			return fmt.Errorf("not an object")
		}
		for k, x := range m {
			ps, ok := s.Properties[k]
			if !ok {
				return fmt.Errorf("no property %q", k)
			}
			if err := value(ps, x); err != nil {
				return fmt.Errorf("%s: %w", k, err)
			}
		}
		for _, r := range s.Required {
			if _, ok := m[r]; !ok {
				return fmt.Errorf("%s is missing", r)
			}
		}
	}
	return nil
}

var (
	mdLink  = regexp.MustCompile(`\]\(([^)\s]*)\)`)
	rawHTML = regexp.MustCompile(`<[A-Za-z/!]`)
)

// textPolicy: no images, no HTML, links only inside the console (ADR 0034,
// AI3: nothing in the UI fetches from outside).
func textPolicy(t string) error {
	if strings.Contains(t, "![") {
		return fmt.Errorf("text with an image")
	}
	if rawHTML.MatchString(t) {
		return fmt.Errorf("text with HTML")
	}
	for _, m := range mdLink.FindAllStringSubmatch(t, -1) {
		if !strings.HasPrefix(m[1], "#/") && !strings.HasPrefix(m[1], "docs:") {
			return fmt.Errorf("a link to %q: only console routes and concepts", m[1])
		}
	}
	return nil
}

// identifier: a UAX #31 identifier (a letter or _ first, then letters,
// digits and _).
func identifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if r == '_' || unicode.IsLetter(r) || (i > 0 && (unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r))) {
			continue
		}
		return false
	}
	return true
}
