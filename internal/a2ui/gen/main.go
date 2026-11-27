// Command gen writes the dateo A2UI catalog (internal/a2ui/dateo.json)
// from the props interfaces in the design system's index.d.ts and the
// component list in internal/a2ui (a2ui.Entries). Run by go generate.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/noahzmr/testudo/internal/a2ui"
)

func main() {
	src := filepath.Join("..", "..", "docs", "development", "design-system", "components", "index.d.ts")
	b, err := os.ReadFile(src)
	if err != nil {
		fail(err)
	}
	out, err := Generate(string(b))
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile("dateo.json", out, 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "a2ui gen:", err)
	os.Exit(1)
}

var (
	blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	lineComment  = regexp.MustCompile(`//[^\n]*`)
	ifaceRe      = regexp.MustCompile(`export interface (\w+)(?:<[^>]*>)?\s*\{`)
	aliasRe      = regexp.MustCompile(`type (\w+)\s*=\s*([^;]+);`)
	stringLit    = regexp.MustCompile(`^"([^"]*)"$`)
)

// Generate is the catalog for a2ui.Entries from the text of index.d.ts.
func Generate(ts string) ([]byte, error) {
	ts = lineComment.ReplaceAllString(blockComment.ReplaceAllString(ts, ""), "")
	p := &parser{ifaces: map[string]string{}, aliases: map[string]string{}}
	for _, m := range aliasRe.FindAllStringSubmatch(ts, -1) {
		p.aliases[m[1]] = strings.TrimSpace(m[2])
	}
	for _, loc := range ifaceRe.FindAllStringSubmatchIndex(ts, -1) {
		name := ts[loc[2]:loc[3]]
		body, ok := braced(ts, loc[1]-1)
		if !ok {
			return nil, fmt.Errorf("interface %s: unbalanced braces", name)
		}
		p.ifaces[name] = body
	}
	cat := a2ui.Catalog{
		Schema: "https://json-schema.org/draft/2020-12/schema", ID: a2ui.CatalogID, ProtocolVersion: a2ui.Version,
		Title: "dateo", CatalogID: a2ui.CatalogID, Components: map[string]*a2ui.Schema{},
		Description: "The components Testudo's assistant may compose (docs/decisions/0034-ai-assistant.md). Generated from docs/development/design-system/components/index.d.ts; do not edit.",
	}
	for _, e := range a2ui.Entries {
		body, ok := p.ifaces[e.Props]
		if !ok {
			return nil, fmt.Errorf("%s: no interface %s in index.d.ts", e.Name, e.Props)
		}
		s, err := p.object(body, e.Children, e.Omit)
		if err != nil {
			return nil, fmt.Errorf("%s (%s): %w", e.Name, e.Props, err)
		}
		s.Description = e.Doc
		s.Properties["component"] = &a2ui.Schema{Const: e.Name}
		s.Required = append([]string{"component"}, s.Required...)
		cat.Components[e.Name] = s
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(cat)
	return buf.Bytes(), err
}

// braced is the text between the brace at i and its partner.
func braced(s string, i int) (string, bool) {
	depth := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[i+1 : j], true
			}
		}
	}
	return "", false
}

type parser struct {
	ifaces  map[string]string
	aliases map[string]string
}

// object is the schema of an interface body's properties.
func (p *parser) object(body string, children, omit []string) (*a2ui.Schema, error) {
	s := &a2ui.Schema{Type: "object", Properties: map[string]*a2ui.Schema{}}
	isChild := map[string]bool{}
	for _, c := range children {
		isChild[c] = true
	}
	skip := map[string]bool{}
	for _, o := range omit {
		skip[o] = true
	}
	for _, member := range splitTop(body, ';') {
		member = strings.TrimSpace(member)
		if member == "" {
			continue
		}
		colon := topIndex(member, ':')
		if colon < 0 {
			return nil, fmt.Errorf("cannot read %q", member)
		}
		name := strings.TrimSpace(member[:colon])
		if strings.Contains(name, "(") { // a method: a callback
			n := name[:strings.Index(name, "(")]
			if !skip[n] {
				return nil, fmt.Errorf("%s is a callback: omit it", n)
			}
			continue
		}
		optional := strings.HasSuffix(name, "?")
		name = strings.TrimSuffix(name, "?")
		if skip[name] {
			continue
		}
		var ps *a2ui.Schema
		var err error
		if isChild[name] {
			ps = &a2ui.Schema{Ref: a2ui.ChildList, Description: "The IDs of its children."}
		} else if ps, err = p.typ(strings.TrimSpace(member[colon+1:])); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		s.Properties[name] = ps
		if !optional {
			s.Required = append(s.Required, name)
		}
	}
	return s, nil
}

// typ is the schema of a TypeScript type the catalog supports.
func (p *parser) typ(t string) (*a2ui.Schema, error) {
	t = strings.TrimSpace(t)
	switch {
	case t == "string":
		return &a2ui.Schema{Type: "string"}, nil
	case t == "number":
		return &a2ui.Schema{Type: "number"}, nil
	case t == "boolean":
		return &a2ui.Schema{Type: "boolean"}, nil
	case strings.HasSuffix(t, "[]") && !strings.Contains(t, "|"):
		items, err := p.typ(strings.TrimSuffix(t, "[]"))
		return &a2ui.Schema{Type: "array", Items: items}, err
	case strings.HasPrefix(t, "Array<") && strings.HasSuffix(t, ">"):
		items, err := p.typ(t[len("Array<") : len(t)-1])
		return &a2ui.Schema{Type: "array", Items: items}, err
	case strings.HasPrefix(t, "{") && strings.HasSuffix(t, "}"):
		return p.object(t[1:len(t)-1], nil, nil)
	}
	if body, ok := p.ifaces[t]; ok {
		return p.object(body, nil, nil)
	}
	if a, ok := p.aliases[t]; ok {
		return p.typ(a)
	}
	// A union of string literals and aliases of them.
	var enum []string
	for _, part := range splitTop(t, '|') {
		part = strings.TrimSpace(part)
		if m := stringLit.FindStringSubmatch(part); m != nil {
			enum = append(enum, m[1])
			continue
		}
		if a, ok := p.aliases[part]; ok {
			sub, err := p.typ(a)
			if err != nil || sub.Enum == nil {
				return nil, fmt.Errorf("type %q is not a union of strings", part)
			}
			enum = append(enum, sub.Enum...)
			continue
		}
		return nil, fmt.Errorf("type %q is not supported in the catalog", t)
	}
	return &a2ui.Schema{Type: "string", Enum: enum}, nil
}

// splitTop splits at sep outside braces, brackets, parentheses and angles.
func splitTop(s string, sep byte) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{', '[', '(', '<':
			depth++
		case '}', ']', ')', '>':
			depth--
		case sep:
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		case '\n':
			if sep == ';' && depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

// topIndex is the first c outside nesting.
func topIndex(s string, c byte) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{', '[', '(', '<':
			depth++
		case '}', ']', ')', '>':
			depth--
		case c:
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}
