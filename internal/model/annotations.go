package model

import (
	"reflect"
	"sort"
	"strings"
)

// The annotation standard (docs/decisions/0031-annotations-and-permissions.md, A1
// and A2): every kind carries a descriptor and every field of it the tags
// that say what it is, who may change it, how it is audited, what an AI
// feature may do with it and how it is shown. The UI form description,
// the OpenAPI document, the permission catalogue, the AI schema and the
// redaction of secrets are generated from these tags alone.

// KindDesc is the type of a kind's descriptor: a blank first field
//
//	_ model.KindDesc `kind:"name=filter_rule,label=Firewall rule,group=Policy,perm=firewall.rule,ai=read+propose,risk=high" doc:"..."`
//
// It takes no space and is never encoded.
type KindDesc struct{}

// Descriptor is a kind's descriptor, read from its KindDesc field.
type Descriptor struct {
	Name, Label, Group string
	// Perm is the resource of the permission catalogue ("firewall.rule").
	Perm string
	// Actions are the kind's operational actions besides view, create,
	// update and delete ("credential.use", "scan.start").
	Actions []string
	// AI is what an AI feature may do with objects of the kind: "none",
	// "read" or "read+propose"; Risk is "low", "medium" or "high" (a
	// proposal for a high-risk kind needs a person to apply it).
	AI, Risk string
	Doc      string
	// ReplacedBy marks a kind that takes no new or changed objects any
	// more (kind tag replaced_by=...): what to use instead. Reading and
	// deleting the objects the store still has keep working.
	ReplacedBy string
}

// descriptorOf reads the KindDesc field of an entity's struct type.
func descriptorOf(t reflect.Type) (Descriptor, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return Descriptor{}, false
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Type != reflect.TypeOf(KindDesc{}) {
			continue
		}
		d := Descriptor{Doc: f.Tag.Get("doc")}
		for k, v := range tagPairs(f.Tag.Get("kind")) {
			switch k {
			case "name":
				d.Name = v
			case "label":
				d.Label = v
			case "group":
				d.Group = v
			case "perm":
				d.Perm = v
			case "actions":
				d.Actions = splitPlus(v)
			case "ai":
				d.AI = v
			case "risk":
				d.Risk = v
			case "replaced_by":
				d.ReplacedBy = v
			}
		}
		return d, true
	}
	return Descriptor{}, false
}

// tagPairs splits "a=1,b=two words,c" into a map; a value may not hold a
// comma.
func tagPairs(tag string) map[string]string {
	out := map[string]string{}
	for _, p := range strings.Split(tag, ",") {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		k, v, _ := strings.Cut(p, "=")
		out[k] = v
	}
	return out
}

func splitPlus(v string) []string {
	var out []string
	for _, s := range strings.Split(v, "+") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// Note is what a field's tags say beyond its encoding and validation.
type Note struct {
	Doc string
	// RefRole is the role of a reference (ref:"role=...").
	RefRole string
	// Sensitive is "secret", "personal" or "none".
	Sensitive string
	// PermGroup is the field group of the permission catalogue
	// (perm:"field=...").
	PermGroup string
	// Audit is "diff", "redact" or "omit".
	Audit string
	// AI is "read", "read,propose" or "none".
	AI string
	// Unit and Format say what a value measures or how it is written.
	Unit, Format string
	// Readonly: no client sets it; Generated names who does; Deprecated
	// names what replaces it.
	Readonly   bool
	Generated  string
	Deprecated string
}

// NoteOf reads a field's annotation tags.
func NoteOf(tag reflect.StructTag) Note {
	n := Note{
		Doc: tag.Get("doc"), Sensitive: tag.Get("sensitive"), Audit: tag.Get("audit"), AI: tag.Get("ai"),
		Unit: tag.Get("unit"), Format: tag.Get("format"), Readonly: tag.Get("readonly") == "true",
		Generated: tag.Get("generated"),
	}
	n.RefRole = tagPairs(tag.Get("ref"))["role"]
	n.PermGroup = tagPairs(tag.Get("perm"))["field"]
	n.Deprecated = tagPairs(tag.Get("deprecated"))["replaced_by"]
	return n
}

// Annotated is one field of a kind with its annotations.
type Annotated struct {
	Kind Kind
	// Path is the field's JSON path in the kind ("match.ports", "meta.name"
	// for the fields every kind shares).
	Path   string
	Struct string // the Go struct type that declares it
	Field  string // the Go field name
	Type   reflect.Type
	Tag    reflect.StructTag
	Note   Note
	// Ref is set for a reference (Ref[T], ObjRef, or a list of them).
	Ref bool
}

var (
	kindDescType = reflect.TypeOf(KindDesc{})
	objRefType   = reflect.TypeOf(ObjRef{})
)

// IsRef reports whether t is a reference or a list of references.
func IsRef(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
		t = t.Elem()
	}
	if t == objRefType {
		return true
	}
	return t.Kind() == reflect.Struct && strings.HasPrefix(t.Name(), "Ref[")
}

// Annotations walks every registered kind and returns every exported field
// it holds, nested structs included, in a stable order.
func Annotations() []Annotated {
	var out []Annotated
	for _, k := range Kinds() {
		t := reflect.TypeOf(k.New()).Elem()
		walkFields(k.Kind, t, "", map[reflect.Type]bool{}, &out)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Path < out[j].Path
	})
	return out
}

func walkFields(kind Kind, t reflect.Type, prefix string, seen map[reflect.Type]bool, out *[]Annotated) {
	if seen[t] {
		return
	}
	seen[t] = true
	defer delete(seen, t)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() || f.Type == kindDescType {
			continue
		}
		if f.Anonymous && f.Type.Kind() == reflect.Struct {
			p := prefix
			if f.Type == reflect.TypeOf(Meta{}) {
				p = prefix + "meta."
			}
			walkFields(kind, f.Type, p, seen, out)
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = f.Name
		}
		a := Annotated{Kind: kind, Path: prefix + name, Struct: t.Name(), Field: f.Name, Type: f.Type, Tag: f.Tag, Note: NoteOf(f.Tag), Ref: IsRef(f.Type)}
		*out = append(*out, a)
		if a.Ref {
			continue
		}
		inner := f.Type
		for inner.Kind() == reflect.Pointer || inner.Kind() == reflect.Slice || inner.Kind() == reflect.Array || inner.Kind() == reflect.Map {
			inner = inner.Elem()
		}
		if inner.Kind() == reflect.Struct && inner.PkgPath() == kindDescType.PkgPath() && inner.Name() != "Time" {
			walkFields(kind, inner, prefix+name+".", seen, out)
		}
	}
}
