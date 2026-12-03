package schema

import (
	_ "embed"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/model"
)

// Files generated from the annotation tags alone
// (docs/decisions/0031-annotations-and-permissions.md, A3): the permission
// catalogue, what an AI feature may see and propose, and what is redacted
// where.

//go:embed perm.json
var PermJSON []byte

//go:embed ai.json
var AIJSON []byte

//go:embed redaction.json
var RedactionJSON []byte

// Resource is one resource of the permission catalogue (P1).
type Resource struct {
	Resource string `json:"resource"`
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	Area     string `json:"area"`
	// Actions are view, create, update, delete, apply, confirm, rollback,
	// view.personal where the kind holds personal data, and the kind's own
	// operational actions.
	Actions []string `json:"actions"`
	// FieldGroups are the groups update may be limited to.
	FieldGroups []string `json:"field_groups"`
	// Scopes are the scopes an object of the kind may have.
	Scopes []string `json:"scopes"`
	Risk   string   `json:"risk"`
}

// Extra are the resources that are no kind of the model.
var Extra = []Resource{
	// External data (ADR 0032, E9): its catalogue, pages and lookup, and
	// exports of it. Accepting a held-back version is an update of the
	// source, firewall.intel_source.
	{Resource: "firewall.extdata", Label: "External data", Area: "firewall", Actions: []string{"view", "export"}, Risk: "low"},
	// The assistant (ADR 0034): view is asking it. What it may look up and
	// propose is the person's own permissions, narrowed by the annotations.
	{Resource: "settings.assistant", Label: "Assistant", Area: "settings", Actions: []string{"view"}, Risk: "low"},
}

// Perm is the permission catalogue.
func Perm() ([]byte, error) {
	notes := byKind()
	var out []Resource
	for _, k := range model.Kinds() {
		area, _, _ := strings.Cut(k.Menu, "/")
		r := Resource{Resource: k.Desc.Perm, Kind: string(k.Kind), Label: k.Title, Area: area, Scopes: k.Scopes, Risk: k.Desc.Risk,
			Actions: []string{"view", "create", "update", "delete", "apply", "confirm", "rollback"}}
		groups := map[string]bool{}
		personal := false
		for _, a := range notes[k.Kind] {
			groups[a.Note.PermGroup] = true
			personal = personal || a.Note.Sensitive == "personal"
		}
		if personal {
			r.Actions = append(r.Actions, "view.personal")
		}
		r.Actions = append(r.Actions, k.Desc.Actions...)
		for g := range groups {
			r.FieldGroups = append(r.FieldGroups, g)
		}
		sort.Strings(r.FieldGroups)
		out = append(out, r)
	}
	out = append(out, Extra...)
	sort.Slice(out, func(i, j int) bool { return out[i].Resource < out[j].Resource })
	return marshal(map[string]any{"resources": out})
}

// AIField is a field an AI feature may read (and propose a value for).
type AIField struct {
	Path     string `json:"path"`
	Doc      string `json:"doc,omitempty"`
	Unit     string `json:"unit,omitempty"`
	Format   string `json:"format,omitempty"`
	Propose  bool   `json:"propose,omitempty"`
	Personal bool   `json:"personal,omitempty"`
}

// AIKind is a kind an AI feature may see.
type AIKind struct {
	Kind    string    `json:"kind"`
	Label   string    `json:"label"`
	Doc     string    `json:"doc"`
	Risk    string    `json:"risk"`
	Propose bool      `json:"propose"`
	Fields  []AIField `json:"fields"`
}

// AI is the schema an AI feature works from: the kinds and fields it may
// read or propose, never a secret (P4).
func AI() ([]byte, error) {
	notes := byKind()
	var out []AIKind
	for _, k := range model.Kinds() {
		if k.Desc.AI == "none" {
			continue
		}
		ak := AIKind{Kind: string(k.Kind), Label: k.Title, Doc: k.Desc.Doc, Risk: k.Desc.Risk, Propose: k.Desc.AI == "read+propose"}
		for _, a := range notes[k.Kind] {
			n := a.Note
			if n.AI == "none" || n.Sensitive == "secret" {
				continue
			}
			ak.Fields = append(ak.Fields, AIField{Path: a.Path, Doc: n.Doc, Unit: n.Unit, Format: n.Format,
				Propose: ak.Propose && strings.Contains(n.AI, "propose") && !n.Readonly, Personal: n.Sensitive == "personal"})
		}
		out = append(out, ak)
	}
	return marshal(map[string]any{"kinds": out})
}

// Redaction is one field the masking encoders treat specially (A4).
type Redaction struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
	// Sensitive is secret or personal; Audit is redact or omit.
	Sensitive string `json:"sensitive"`
	Audit     string `json:"audit"`
}

// Redactions lists the fields that are secret or personal, or that the
// audit log does not keep as they are.
func Redactions() []Redaction {
	var out []Redaction
	for _, a := range model.Annotations() {
		n := a.Note
		if n.Sensitive == "none" && n.Audit == "diff" {
			continue
		}
		out = append(out, Redaction{Kind: string(a.Kind), Path: a.Path, Sensitive: n.Sensitive, Audit: n.Audit})
	}
	return out
}

// RedactionTable is Redactions as committed JSON.
func RedactionTable() ([]byte, error) { return marshal(map[string]any{"fields": Redactions()}) }

func byKind() map[model.Kind][]model.Annotated {
	out := map[model.Kind][]model.Annotated{}
	for _, a := range model.Annotations() {
		out[a.Kind] = append(out[a.Kind], a)
	}
	return out
}

// Report is docs/model/annotation-report.md: how much of the standard
// the model meets, per concern, over the unique field declarations. at is
// the time written into its frontmatter (ISO 8601 with offset).
func Report(at string) ([]byte, error) {
	seen := map[string]model.Annotated{}
	for _, a := range model.Annotations() {
		w := a.Struct + "." + a.Field
		if _, ok := seen[w]; !ok {
			seen[w] = a
		}
	}
	total := len(seen)
	count := func(ok func(model.Annotated) bool) (int, int) {
		n, of := 0, 0
		for _, a := range seen {
			of++
			if ok(a) {
				n++
			}
		}
		return n, of
	}
	applicable := func(app, ok func(model.Annotated) bool) (int, int) {
		n, of := 0, 0
		for _, a := range seen {
			if !app(a) {
				continue
			}
			of++
			if ok(a) {
				n++
			}
		}
		return n, of
	}
	has := func(k string) func(model.Annotated) bool {
		return func(a model.Annotated) bool { _, ok := a.Tag.Lookup(k); return ok }
	}
	numeric := func(a model.Annotated) bool {
		t := a.Type
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
			t = t.Elem()
		}
		switch t.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16,
			reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
			return true
		}
		return false
	}
	rows := []struct {
		name string
		n    int
		of   int
	}{}
	add := func(name string, n, of int) {
		rows = append(rows, struct {
			name string
			n    int
			of   int
		}{name, n, of})
	}
	n, of := count(func(a model.Annotated) bool { return a.Note.Doc != "" })
	add("doc", n, of)
	for _, k := range []string{"sensitive", "perm", "audit", "ai"} {
		n, of = count(has(k))
		add(k, n, of)
	}
	n, of = applicable(func(a model.Annotated) bool { return a.Ref }, func(a model.Annotated) bool { return a.Note.RefRole != "" })
	add("ref (references)", n, of)
	n, of = applicable(numeric, func(a model.Annotated) bool { return a.Note.Unit != "" })
	add("unit (numbers)", n, of)
	n, of = applicable(func(a model.Annotated) bool { return strings.Contains(a.Tag.Get("ui"), "widget=readonly") },
		func(a model.Annotated) bool { return a.Note.Readonly })
	add("readonly (read-only fields)", n, of)
	kinds := model.Kinds()
	withDesc := 0
	for _, k := range kinds {
		if k.Desc.Perm != "" && k.Desc.Doc != "" {
			withDesc++
		}
	}
	var b strings.Builder
	// A concept of the documentation bundle (docs/okf-types.md): written by
	// the generator, so its frontmatter names it.
	b.WriteString("---\ntype: Reference\ntitle: \"Model annotation report\"\n" +
		"description: \"How much of the annotation standard the model meets, per concern; generated by go generate ./internal/model.\"\n" +
		"tags: [model, annotations, generated]\nstatus: stable\n" +
		fmt.Sprintf("timestamp: %q\ngenerated: { by: process:go-generate, at: %s }\n---\n\n", at, at))
	b.WriteString("# Model annotation report\n\nGenerated by `go generate ./internal/model` from the annotation tags\n" +
		"(docs/decisions/0031-annotations-and-permissions.md); do not edit. The gate is\n" +
		"`internal/model/annotations_test.go`: every rule but the doc holds for every field; the fields\n" +
		"without a doc are listed in `docs/model/doc-missing.txt`, which may only shrink.\n\n")
	fmt.Fprintf(&b, "Kinds: %d, with a descriptor: %d. Unique field declarations: %d.\n\n", len(kinds), withDesc, total)
	b.WriteString("| Concern | applicable | annotated | share |\n|---|---|---|---|\n")
	for _, r := range rows {
		share := 100.0
		if r.of > 0 {
			share = 100 * float64(r.n) / float64(r.of)
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %.0f %% |\n", r.name, r.of, r.n, share)
	}
	sens := map[string]int{}
	for _, a := range seen {
		sens[a.Note.Sensitive]++
	}
	fmt.Fprintf(&b, "\nSensitivity: %d secret, %d personal, %d none.\n", sens["secret"], sens["personal"], sens["none"])
	return []byte(b.String()), nil
}
