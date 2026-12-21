// Package schema derives the OpenAPI document and the UI form description
// from the structs in internal/model. Both are committed next to this file
// (openapi.json, ui.json) and embedded; a test fails when they are stale.
//
// Regenerate with: go generate ./internal/model
package schema

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/model"
)

//go:embed openapi.json
var OpenAPIJSON []byte

//go:embed ui.json
var UIJSON []byte

//go:embed fingerprints.json
var FingerprintsJSON []byte

// ReleasedJSON maps a released schema version to the fingerprints it shipped
// with. It is maintained by hand: copy fingerprints.json into it when a
// release is cut. From then on that version's wire format is frozen.
//
//go:embed released.json
var ReleasedJSON []byte

// Fingerprints renders fingerprints.json: one hash per kind over its JSON
// Schema. A changed hash means the wire format of that kind changed.
func Fingerprints() ([]byte, error) {
	kinds := map[string]string{}
	for _, info := range model.Kinds() {
		s, _, err := build(reflect.TypeOf(info.New()).Elem())
		if err != nil {
			return nil, err
		}
		// Presentation does not affect the wire format.
		raw, err := json.Marshal(stripPresentation(s))
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(raw)
		kinds[string(info.Kind)] = hex.EncodeToString(sum[:])
	}
	return marshal(map[string]any{"schema_version": model.SchemaVersion, "kinds": kinds})
}

func stripPresentation(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if k == "title" || k == "description" || k == "x-unit" || k == "x-sensitive" {
				continue
			}
			out[k] = stripPresentation(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i := range t {
			out[i] = stripPresentation(t[i])
		}
		return out
	}
	return v
}

var (
	anyRefType = reflect.TypeOf((*model.AnyRef)(nil)).Elem()
	timeType   = reflect.TypeOf(time.Time{})
	matchType  = reflect.TypeOf(model.Match{})
)

// UITag is the parsed form of a `ui:"..."` struct tag.
type UITag struct {
	Label, Widget, Ref, Role, Group, Help, Menu string
	Order                                       int
	// Fact (1..4) makes the field one of the facts that identify an
	// object in the SideSheet's header, in that order.
	Fact int
	// Literals names what may be typed into a match-picker beside the
	// objects: "address" or "port".
	Literals string
	// List is the value type of a widget=list field (ADR P1 in
	// docs/development/design-system/policy): how the console shows and normalises a value.
	List string
	// Ordered marks a list whose order the service uses.
	Ordered bool
}

// ListTypes are the value types a list field may name.
var ListTypes = map[string]bool{"port": true, "port-range": true, "address": true, "domain": true, "fqdn": true, "email": true,
	"asn": true, "text": true, "server": true, "indicator": true, "alias": true, "kv": true}

// ParseUITag parses "key=value,key=value". Values cannot contain commas.
func ParseUITag(tag string) (UITag, error) {
	var t UITag
	if tag == "" {
		return t, fmt.Errorf("empty ui tag")
	}
	for _, part := range strings.Split(tag, ",") {
		k, v, ok := strings.Cut(part, "=")
		if !ok || v == "" {
			return t, fmt.Errorf("ui tag entry %q is not key=value", part)
		}
		switch k {
		case "label":
			t.Label = v
		case "widget":
			t.Widget = v
		case "ref":
			t.Ref = v
		case "role":
			t.Role = v
		case "group":
			t.Group = v
		case "help":
			t.Help = v
		case "menu":
			t.Menu = v
		case "order":
			n, err := strconv.Atoi(v)
			if err != nil {
				return t, fmt.Errorf("ui tag order %q: %w", v, err)
			}
			t.Order = n
		case "literals":
			if v != "address" && v != "port" {
				return t, fmt.Errorf("ui tag literals %q: address or port", v)
			}
			t.Literals = v
		case "list":
			if !ListTypes[v] {
				return t, fmt.Errorf("ui tag list %q: not a list type", v)
			}
			t.List = v
		case "ordered":
			if v != "yes" {
				return t, fmt.Errorf("ui tag ordered %q: yes or absent", v)
			}
			t.Ordered = true
		case "fact":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > 4 {
				return t, fmt.Errorf("ui tag fact %q: 1 to 4", v)
			}
			t.Fact = n
		default:
			return t, fmt.Errorf("ui tag has unknown key %q", k)
		}
	}
	if t.Label == "" {
		return t, fmt.Errorf("ui tag has no label")
	}
	if t.Widget == "list" && t.List == "" {
		return t, fmt.Errorf("ui tag widget=list needs list=<type> (docs/development/design-system/list-fields.md)")
	}
	if t.List != "" && t.Widget != "list" {
		return t, fmt.Errorf("ui tag list=%s needs widget=list", t.List)
	}
	return t, nil
}

// Field is one form field in ui.json.
type Field struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Widget   string `json:"widget,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Role     string `json:"role,omitempty"`
	Group    string `json:"group,omitempty"`
	Order    int    `json:"order"`
	Fact     int    `json:"fact,omitempty"`
	Literals string `json:"literals,omitempty"`
	Help     string `json:"help,omitempty"`
	// Doc, Unit, Format, Sensitive and Readonly come from the annotation
	// tags (docs/decisions/0031-annotations-and-permissions.md).
	Doc       string `json:"doc,omitempty"`
	Unit      string `json:"unit,omitempty"`
	Format    string `json:"format,omitempty"`
	Sensitive string `json:"sensitive,omitempty"`
	Readonly  bool   `json:"readonly,omitempty"`
	// PermGroup is the field group an update of the field needs
	// (perm:"field=...").
	PermGroup string `json:"perm_group,omitempty"`
	Required  bool   `json:"required,omitempty"`
	Secret    bool   `json:"secret,omitempty"`
	List      bool   `json:"list,omitempty"`
	// ListType, Ordered, Item and ItemMax describe a list field's values:
	// its type, whether order counts, the server's rule for one value and
	// its length limit (ADR P1).
	ListType string   `json:"list_type,omitempty"`
	Ordered  bool     `json:"ordered,omitempty"`
	Item     string   `json:"item,omitempty"`
	ItemMax  int      `json:"item_max,omitempty"`
	Max      int      `json:"max,omitempty"`
	Enum     []string `json:"enum,omitempty"`
	Rules    []string `json:"rules,omitempty"`
	Fields   []Field  `json:"fields,omitempty"`
}

// Form is one entity in ui.json.
type Form struct {
	Kind   string   `json:"kind"`
	Plural string   `json:"plural"`
	Title  string   `json:"title"`
	Menu   string   `json:"menu"`
	Scopes []string `json:"scopes"`
	Fields []Field  `json:"fields"`
	// Actions are the kind's common next steps (model.Actions).
	Actions []model.Action `json:"actions,omitempty"`
}

// rule is one entry of a validate tag.
type rule struct{ name, param string }

// itemRules are the built-in validator rules a list value may name; the
// console mirrors them (components/list-input.js).
var itemRules = map[string]bool{"ip": true, "cidr": true, "email": true, "hostname_rfc1123": true}

// splitRules separates a validate tag into the rules for the value itself
// and the rules for its elements (after "dive"). Map key rules are dropped.
func splitRules(tag string) (self, elem []rule) {
	if tag == "" || tag == "-" {
		return nil, nil
	}
	cur := &self
	inKeys := false
	for _, part := range strings.Split(tag, ",") {
		name, param, _ := strings.Cut(part, "=")
		switch {
		case name == "dive":
			cur = &elem
		case name == "keys":
			inKeys = true
		case name == "endkeys":
			inKeys = false
		case !inKeys:
			*cur = append(*cur, rule{name, param})
		}
	}
	return self, elem
}

// applyRules translates validate rules into JSON Schema keywords on s and
// reports whether the value is required. An unknown rule is an error so the
// schema can never silently promise less than the server enforces.
func applyRules(s map[string]any, rules []rule, t reflect.Type) (required bool, err error) {
	kind := t.Kind()
	for _, r := range rules {
		switch r.name {
		case "required":
			required = true
			if kind == reflect.String {
				s["minLength"] = 1
			}
		case "omitempty":
		case "min", "max":
			n, perr := strconv.ParseFloat(r.param, 64)
			if perr != nil {
				return false, fmt.Errorf("rule %s=%s: %w", r.name, r.param, perr)
			}
			key := map[string]string{"min": "minimum", "max": "maximum"}[r.name]
			switch kind {
			case reflect.String:
				key = map[string]string{"min": "minLength", "max": "maxLength"}[r.name]
			case reflect.Slice:
				key = map[string]string{"min": "minItems", "max": "maxItems"}[r.name]
			case reflect.Map:
				key = map[string]string{"min": "minProperties", "max": "maxProperties"}[r.name]
			}
			s[key] = n
		case "oneof":
			s["enum"] = strings.Fields(r.param)
		case "ne":
			s["not"] = map[string]any{"const": r.param}
		case "startswith":
			s["pattern"] = "^" + r.param
		case "uuid4":
			s["format"] = "uuid"
		case "hexadecimal":
			s["pattern"] = "^[0-9a-fA-F]+$"
		case "cidr":
			s["format"] = "cidr"
		case "ip":
			s["format"] = "ip"
		case "url":
			s["format"] = "uri"
		case "email":
			s["format"] = "email"
		case "hostname_rfc1123":
			s["format"] = "hostname"
		case "hostname_port":
			s["format"] = "host-port"
		case "ipv4":
			s["format"] = "ipv4"
		case "datetime":
			if r.param == "2006-01-02" {
				s["format"] = "date"
			} else {
				s["x-datetime"] = r.param
			}
		case "required_if", "required_unless", "required_with", "required_without", "excluded_with":
			// Conditional requirements are enforced by the server; the
			// extension lets the UI mirror them.
			s["x-"+strings.ReplaceAll(r.name, "_", "-")] = r.param
		default:
			custom, ok := model.CustomRules[r.name]
			if !ok {
				return false, fmt.Errorf("validate rule %q has no schema translation", r.name)
			}
			s["x-rule"] = r.name
			if custom.Pattern != "" {
				s["pattern"] = custom.Pattern
			}
			if _, has := s["description"]; !has {
				s["description"] = custom.Description
			}
		}
	}
	return required, nil
}

// build returns the JSON Schema and the form fields for a struct type.
func build(t reflect.Type) (map[string]any, []Field, error) {
	props := map[string]any{}
	var required []string
	var fields []Field
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		if f.Anonymous {
			sub, subFields, err := build(f.Type)
			if err != nil {
				return nil, nil, err
			}
			for k, v := range sub["properties"].(map[string]any) {
				props[k] = v
			}
			if r, ok := sub["required"].([]string); ok {
				required = append(required, r...)
			}
			fields = append(fields, subFields...)
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		ui, err := ParseUITag(f.Tag.Get("ui"))
		if err != nil {
			return nil, nil, fmt.Errorf("%s.%s: %w", t.Name(), f.Name, err)
		}
		self, elem := splitRules(f.Tag.Get("validate"))
		s, fld, err := typeSchema(f.Type, self, elem)
		if err != nil {
			return nil, nil, fmt.Errorf("%s.%s: %w", t.Name(), f.Name, err)
		}
		s["title"] = ui.Label
		note := model.NoteOf(f.Tag)
		switch {
		case note.Doc != "":
			s["description"] = note.Doc
		case ui.Help != "":
			s["description"] = ui.Help
		}
		if note.Unit != "" && note.Unit != "none" {
			s["x-unit"] = note.Unit
		}
		if note.Sensitive != "" && note.Sensitive != "none" {
			s["x-sensitive"] = note.Sensitive
		}
		fld.Doc, fld.Unit, fld.Format, fld.Readonly, fld.PermGroup = note.Doc, note.Unit, note.Format, note.Readonly, note.PermGroup
		if note.Sensitive != "none" {
			fld.Sensitive = note.Sensitive
		}
		if ui.Widget == "readonly" {
			s["readOnly"] = true
		}
		// A reference to one of several kinds names them in its tag.
		if s["x-ref"] == "" {
			s["x-ref"] = ui.Ref
		}
		if it, ok := s["items"].(map[string]any); ok && it["x-ref"] == "" {
			it["x-ref"] = ui.Ref
		}
		// A rule's From and To zones take This firewall too (ADR P2).
		if it, ok := s["items"].(map[string]any); ok && it["x-ref"] == "zone" && (ui.Role == "matches_from" || ui.Role == "matches_to") {
			delete(it, "format")
			it["pattern"] = "^([0-9a-fA-F-]{36}|" + model.ThisFirewall + ")$"
			it["description"] = "a zone's ID, or " + model.ThisFirewall + " for the firewall itself"
		}
		fld.Name, fld.Label, fld.Widget, fld.Ref, fld.Role = name, ui.Label, ui.Widget, ui.Ref, ui.Role
		if ui.Role != "" {
			s["x-role"] = ui.Role
		}
		fld.Group, fld.Order, fld.Help, fld.Fact, fld.Literals = ui.Group, ui.Order, ui.Help, ui.Fact, ui.Literals
		if ui.List != "" {
			fld.ListType, fld.Ordered = ui.List, ui.Ordered
			for _, r := range elem {
				switch {
				case r.name == "max":
					fld.ItemMax, _ = strconv.Atoi(r.param)
				case itemRules[r.name] || model.CustomRules[r.name].Description != "":
					fld.Item = r.name
				}
			}
			for _, r := range self {
				if r.name == "max" {
					fld.Max, _ = strconv.Atoi(r.param)
				}
			}
		}
		if f.Tag.Get("secret") == "true" {
			fld.Secret = true
			s["format"] = "password"
			s["x-secret"] = true
		}
		for _, r := range append(self, elem...) {
			if _, ok := model.CustomRules[r.name]; ok {
				fld.Rules = append(fld.Rules, r.name)
			}
		}
		if fld.Required {
			required = append(required, name)
		}
		props[name] = s
		fields = append(fields, fld)
	}
	sort.Strings(required)
	sort.SliceStable(fields, func(i, j int) bool { return fields[i].Order < fields[j].Order })
	out := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		out["required"] = required
	}
	return out, fields, nil
}

func typeSchema(t reflect.Type, self, elem []rule) (map[string]any, Field, error) {
	s := map[string]any{}
	var fld Field
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch {
	case t == matchType:
		// A rule's term travels as an object (model.Match's JSON), not as
		// the UUID string its reference interface suggests; a plain string
		// is still read as a reference. x-ref (the kinds ref may name) is
		// filled in from the field's tag.
		s["type"] = "object"
		s["description"] = `A reference {"ref":"<uuid>"} or a value typed in {"literal":"10.20.0.0/24"}, optionally with "negate":true (address terms only). A plain UUID string is read as {"ref":…}; answers always use the object.`
		s["properties"] = map[string]any{
			"ref":     map[string]any{"type": "string", "format": "uuid", "description": "The object the term names; empty for a literal."},
			"literal": map[string]any{"type": "string", "description": "A value typed in instead of an object: an address or network, or a port or port range."},
			"negate":  map[string]any{"type": "boolean", "description": "Matches everything but this term."},
		}
		s["additionalProperties"] = false
		s["x-ref"] = ""
		fld.Type = "ref"
	case t.Implements(anyRefType):
		target := reflect.Zero(t).Interface().(model.AnyRef).TargetKind()
		s["type"], s["format"], s["x-ref"] = "string", "uuid", string(target)
		fld.Type = "ref"
	case t == timeType:
		s["type"], s["format"] = "string", "date-time"
		fld.Type = "datetime"
	case t.Kind() == reflect.String:
		s["type"] = "string"
		fld.Type = "string"
	case t.Kind() == reflect.Bool:
		s["type"] = "boolean"
		fld.Type = "boolean"
	case t.Kind() >= reflect.Int && t.Kind() <= reflect.Uint64:
		s["type"] = "integer"
		if t.Kind() >= reflect.Uint {
			s["minimum"] = 0.0
		}
		fld.Type = "integer"
	case t.Kind() == reflect.Float32 || t.Kind() == reflect.Float64:
		s["type"] = "number"
		fld.Type = "number"
	case t.Kind() == reflect.Slice:
		items, itemFld, err := typeSchema(t.Elem(), elem, nil)
		if err != nil {
			return nil, fld, err
		}
		s["type"], s["items"] = "array", items
		fld = itemFld
		fld.List, fld.Required = true, false
	case t.Kind() == reflect.Map:
		s["type"] = "object"
		if t.Elem().Kind() == reflect.String {
			s["additionalProperties"] = map[string]any{"type": "string"}
		}
		fld.Type = "map"
	case t.Kind() == reflect.Struct:
		sub, subFields, err := build(t)
		if err != nil {
			return nil, fld, err
		}
		s = sub
		fld.Type, fld.Fields = "object", subFields
	default:
		return nil, fld, fmt.Errorf("unsupported field type %s", t)
	}
	req, err := applyRules(s, self, t)
	if err != nil {
		return nil, fld, err
	}
	fld.Required = req
	if e, ok := s["enum"].([]string); ok {
		fld.Enum = e
	}
	return s, fld, nil
}

func typeName(info model.KindInfo) string {
	return reflect.TypeOf(info.New()).Elem().Name()
}

// UI renders ui.json.
func UI() ([]byte, error) {
	var forms []Form
	for _, info := range model.Kinds() {
		_, fields, err := build(reflect.TypeOf(info.New()).Elem())
		if err != nil {
			return nil, err
		}
		forms = append(forms, Form{Kind: string(info.Kind), Plural: info.Plural, Title: info.Title,
			Menu: info.Menu, Scopes: info.Scopes, Fields: fields, Actions: model.Actions(info.Kind)})
	}
	return marshal(map[string]any{"secret_mask": model.SecretMask, "forms": forms})
}

// OpenAPI renders openapi.json.
func OpenAPI() ([]byte, error) {
	schemas := map[string]any{
		"Problem": obj(map[string]any{
			"error":   map[string]any{"type": "string"},
			"message": map[string]any{"type": "string"},
		}, "error", "message"),
		"FieldError": obj(map[string]any{
			"field":   map[string]any{"type": "string"},
			"rule":    map[string]any{"type": "string"},
			"message": map[string]any{"type": "string"},
		}, "field", "rule", "message"),
		"FieldDiff": obj(map[string]any{
			"field":   map[string]any{"type": "string"},
			"yours":   map[string]any{},
			"current": map[string]any{},
		}, "field"),
		"UsedBy": obj(map[string]any{
			"kind":  map[string]any{"type": "string"},
			"id":    map[string]any{"type": "string", "format": "uuid"},
			"name":  map[string]any{"type": "string"},
			"field": map[string]any{"type": "string"},
		}, "kind", "id", "name", "field"),
	}
	ref := func(name string) map[string]any { return map[string]any{"$ref": "#/components/schemas/" + name} }
	jsonBody := func(s map[string]any) map[string]any {
		return map[string]any{"content": map[string]any{"application/json": map[string]any{"schema": s}}}
	}
	resp := func(desc string, s map[string]any) map[string]any {
		r := map[string]any{"description": desc}
		if s != nil {
			r["content"] = jsonBody(s)["content"]
		}
		return r
	}
	problem := func(desc string, extra map[string]any) map[string]any {
		s := ref("Problem")
		if extra != nil {
			s = map[string]any{"allOf": []any{ref("Problem"), map[string]any{"type": "object", "properties": extra}}}
		}
		return resp(desc, s)
	}
	conflict := problem("The object changed since the version in If-Match.", map[string]any{
		"current_version": map[string]any{"type": "integer"},
		"diff":            map[string]any{"type": "array", "items": ref("FieldDiff")},
	})
	invalid := problem("Validation failed.", map[string]any{
		"fields": map[string]any{"type": "array", "items": ref("FieldError")},
	})
	inUse := problem("The object is referenced by others.", map[string]any{
		"used_by": map[string]any{"type": "array", "items": ref("UsedBy")},
	})
	responses := map[string]any{
		"NotFound":             problem("Not found.", nil),
		"PreconditionRequired": problem("If-Match is missing.", nil),
		"Conflict":             conflict,
		"Invalid":              invalid,
		"ConflictOrInUse": map[string]any{"description": "Version conflict, or the object is still referenced.",
			"content": jsonBody(map[string]any{"oneOf": []any{
				conflict["content"].(map[string]any)["application/json"].(map[string]any)["schema"],
				inUse["content"].(map[string]any)["application/json"].(map[string]any)["schema"]}})["content"]},
		"UsedBy": resp("Referrers", map[string]any{"type": "array", "items": ref("UsedBy")}),
	}
	parameters := map[string]any{
		"id": map[string]any{"name": "id", "in": "path", "required": true,
			"schema": map[string]any{"type": "string", "format": "uuid"}},
		"ifMatch": map[string]any{"name": "If-Match", "in": "header", "required": true,
			"description": "The object version this change is based on, as returned in ETag.",
			"schema":      map[string]any{"type": "string"}},
		"changeset": map[string]any{"name": "changeset", "in": "query", "required": false,
			"description": "Record the change in this change set instead of applying it immediately.",
			"schema":      map[string]any{"type": "string", "format": "uuid"}},
		"key": map[string]any{"name": "key", "in": "path", "required": true,
			"description": "A preference's name: 1 to 64 lower-case letters, digits and . _ : -",
			"schema":      map[string]any{"type": "string", "pattern": "^[a-z0-9][a-z0-9._:-]{0,63}$"}},
	}
	rr := func(name string) map[string]any { return map[string]any{"$ref": "#/components/responses/" + name} }
	pr := func(name string) map[string]any { return map[string]any{"$ref": "#/components/parameters/" + name} }
	etag := map[string]any{"ETag": map[string]any{"schema": map[string]any{"type": "string"}}}

	paths := map[string]any{}
	for _, info := range model.Kinds() {
		name := typeName(info)
		s, _, err := build(reflect.TypeOf(info.New()).Elem())
		if err != nil {
			return nil, err
		}
		s["x-kind"], s["x-menu"], s["x-scopes"] = string(info.Kind), info.Menu, info.Scopes
		if rb := info.Desc.ReplacedBy; rb != "" {
			s["deprecated"], s["x-replaced-by"] = true, rb
		}
		schemas[name] = s
		tag := []string{info.Menu[:strings.Index(info.Menu, "/")]}
		one := resp(info.Title, ref(name))
		one["headers"] = etag
		paths["/api/v1/"+info.Plural] = map[string]any{
			"get": map[string]any{"operationId": "list_" + string(info.Kind), "tags": tag,
				"summary": "List " + info.Title + " objects",
				"parameters": []any{map[string]any{"name": "with", "in": "query", "required": false,
					"description": "used_by: add to every object how many other objects reference it",
					"schema":      map[string]any{"type": "string", "enum": []any{"used_by"}}},
					map[string]any{"name": "q", "in": "query", "required": false, "schema": map[string]any{"type": "string"},
						"description": "Terms as in the console table: text, field:value, -field:value, a,b; addresses by containment, numbers by comparison (>, <, a-b)"},
					map[string]any{"name": "sort", "in": "query", "required": false, "schema": map[string]any{"type": "string"},
						"description": "Fields to sort by, - for descending: -hits,name"},
					map[string]any{"name": "offset", "in": "query", "required": false, "schema": map[string]any{"type": "integer", "minimum": 0}},
					map[string]any{"name": "limit", "in": "query", "required": false, "schema": map[string]any{"type": "integer", "minimum": 1, "maximum": 10000}}},
				"responses": map[string]any{"200": resp("List",
					map[string]any{"type": "array", "items": ref(name)})}},
			"post": map[string]any{"operationId": "create_" + string(info.Kind), "tags": tag,
				"summary": "Create a " + info.Title, "parameters": []any{pr("changeset")},
				"requestBody": jsonBody(ref(name)),
				"responses":   map[string]any{"201": one, "422": rr("Invalid")}},
		}
		paths["/api/v1/"+info.Plural+"/{id}"] = map[string]any{
			"parameters": []any{pr("id")},
			"get": map[string]any{"operationId": "get_" + string(info.Kind), "tags": tag,
				"summary":   "Read a " + info.Title,
				"responses": map[string]any{"200": one, "404": rr("NotFound")}},
			"put": map[string]any{"operationId": "update_" + string(info.Kind), "tags": tag,
				"summary": "Replace a " + info.Title, "parameters": []any{pr("ifMatch"), pr("changeset")},
				"requestBody": jsonBody(ref(name)),
				"responses": map[string]any{"200": one, "404": rr("NotFound"),
					"409": rr("Conflict"), "422": rr("Invalid"), "428": rr("PreconditionRequired")}},
			"delete": map[string]any{"operationId": "delete_" + string(info.Kind), "tags": tag,
				"summary": "Delete a " + info.Title, "parameters": []any{pr("ifMatch"), pr("changeset")},
				"responses": map[string]any{"204": resp("Deleted", nil), "404": rr("NotFound"),
					"409": rr("ConflictOrInUse"), "428": rr("PreconditionRequired")}},
		}
		// A replaced kind refuses every create and update (422, rule
		// "moved"); list, read and delete clean up what is left.
		if rb := info.Desc.ReplacedBy; rb != "" {
			note := " (deprecated: every new or changed object is refused; use " + rb + ")"
			for _, w := range []map[string]any{paths["/api/v1/"+info.Plural].(map[string]any)["post"].(map[string]any), paths["/api/v1/"+info.Plural+"/{id}"].(map[string]any)["put"].(map[string]any)} {
				w["deprecated"] = true
				w["summary"] = w["summary"].(string) + note
			}
		}
		paths["/api/v1/"+info.Plural+"/{id}/effective"] = map[string]any{
			"parameters": []any{pr("id"),
				map[string]any{"name": "site", "in": "query", "schema": map[string]any{"type": "string", "format": "uuid"}},
				map[string]any{"name": "node", "in": "query", "schema": map[string]any{"type": "string", "format": "uuid"}}},
			"get": map[string]any{"operationId": "effective_" + string(info.Kind), "tags": tag,
				"summary": "The " + info.Title + " as one site or node sees it, with the origin of every overridden field",
				"responses": map[string]any{"200": resp("Effective object", obj(map[string]any{
					"object":     ref(name),
					"origins":    map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}},
					"base_scope": map[string]any{"type": "string"},
					"applies":    map[string]any{"type": "boolean"},
				}, "object", "origins")), "404": rr("NotFound")}},
		}
		paths["/api/v1/"+info.Plural+"/{id}/used-by"] = map[string]any{
			"parameters": []any{pr("id")},
			"get": map[string]any{"operationId": "used_by_" + string(info.Kind), "tags": tag,
				"summary":   "List the objects that reference this " + info.Title,
				"responses": map[string]any{"200": rr("UsedBy")}},
		}
		paths["/api/v1/"+info.Plural+"/{id}/uses"] = map[string]any{
			"parameters": []any{pr("id")},
			"get": map[string]any{"operationId": "uses_" + string(info.Kind), "tags": tag,
				"summary":   "List the objects this " + info.Title + " references",
				"responses": map[string]any{"200": rr("UsedBy")}},
		}
		paths["/api/v1/"+info.Plural+"/{id}/references"] = map[string]any{
			"parameters": []any{pr("id"), refDirection, refDepth},
			"get": map[string]any{"operationId": "references_" + string(info.Kind), "tags": tag,
				"summary":   "What this " + info.Title + " uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses",
				"responses": map[string]any{"200": refResponse}},
		}
	}
	// Operations that are not about one kind.
	schemas["Change"] = obj(map[string]any{
		"type": map[string]any{"enum": []string{"create", "update", "delete"}}, "kind": map[string]any{"type": "string"},
		"id": map[string]any{"type": "string"}, "name": map[string]any{"type": "string"},
		"before": map[string]any{"type": "object"}, "after": map[string]any{"type": "object"},
	}, "type", "kind", "id", "name")
	schemas["Pending"] = obj(map[string]any{
		"index": map[string]any{"type": "integer"}, "actor": map[string]any{"type": "string"},
		"note": map[string]any{"type": "string"}, "deadline": map[string]any{"type": "string", "format": "date-time"},
	}, "index", "actor", "deadline")
	changes := map[string]any{"type": "array", "items": ref("Change")}
	pending := resp("The change is live and waits for confirmation until the deadline.",
		obj(map[string]any{"pending": ref("Pending")}, "pending"))
	responses["Pending"] = problem("Another change is waiting for confirmation.", map[string]any{"pending": ref("Pending")})
	responses["StageFailed"] = problem("A stage refused the change (422) or failed while applying it (502).", map[string]any{
		"stage": map[string]any{"type": "string"}, "phase": map[string]any{"type": "string"}, "rolled_back": map[string]any{"type": "boolean"}})
	sets := jsonBody(obj(map[string]any{
		"changesets": map[string]any{"type": "array", "items": map[string]any{"type": "string", "format": "uuid"}},
		"note":       map[string]any{"type": "string"}}, "changesets"))
	op := func(id, summary string, responses map[string]any, extra ...map[string]any) map[string]any {
		o := map[string]any{"operationId": id, "tags": []string{"changes"}, "summary": summary, "responses": responses}
		for _, e := range extra {
			for k, v := range e {
				o[k] = v
			}
		}
		return o
	}
	ok := func(desc string, s map[string]any) map[string]any { return map[string]any{"200": resp(desc, s)} }
	none := map[string]any{"204": resp("Done", nil), "400": problem("If-Match is not a change's index.", nil),
		"409": problem("Nothing is waiting for confirmation (error nothing_pending), or another change than the one If-Match names (error conflict, with the change that is waiting in pending).",
			map[string]any{"pending": ref("Pending")})}
	// The change a confirm or rollback means: refused when another one is
	// waiting (Testudo-Pending of the write that made it).
	pendingIfMatch := map[string]any{"parameters": []any{map[string]any{"name": "If-Match", "in": "header", "required": false,
		"description": `The index of the change meant, as Testudo-Pending returned it ("41" or 41); without it, whatever change is waiting`,
		"schema":      map[string]any{"type": "string"}}}}
	applied := map[string]any{"200": pending, "409": rr("Conflict"), "422": rr("Invalid"), "423": rr("Pending"), "502": rr("StageFailed")}
	paths["/api/v1/whoami"] = map[string]any{"get": op("whoami", "The caller and their permissions", ok("Identity", obj(map[string]any{
		"name": map[string]any{"type": "string"}, "permissions": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "name", "permissions")))}
	paths["/api/v1/preferences"] = map[string]any{"get": op("list_preferences", "The caller's console preferences (table columns, filters, dashboard layout), by key",
		ok("Preferences", map[string]any{"type": "object"}))}
	paths["/api/v1/preferences/{key}"] = map[string]any{"parameters": []any{pr("key")},
		"get": op("get_preference", "One of the caller's console preferences", map[string]any{"200": resp("Value", map[string]any{}), "404": rr("NotFound")}),
		"put": op("put_preference", "Store one of the caller's console preferences (any JSON value, at most 16 KiB); it is not part of the model",
			map[string]any{"204": resp("Stored", nil), "400": rr("Invalid"), "413": problem("The value is larger than 16 KiB.", nil)},
			map[string]any{"requestBody": jsonBody(map[string]any{})}),
		"delete": op("delete_preference", "Remove one of the caller's console preferences", map[string]any{"204": resp("Removed", nil)}),
	}
	paths["/api/v1/schema/openapi.json"] = map[string]any{"get": op("schema_openapi", "This document", ok("OpenAPI document", map[string]any{"type": "object"}))}
	paths["/api/v1/schema/ui.json"] = map[string]any{"get": op("schema_ui", "Form descriptions for every kind", ok("UI schema", map[string]any{"type": "object"}))}
	paths["/api/v1/users/{id}/rights"] = map[string]any{"get": op("user_rights", "What a user may do: permissions, rights per kind and, with resource and action, one decision", ok("Rights", map[string]any{"type": "object"}))}
	paths["/api/v1/schema/perm.json"] = map[string]any{"get": op("schema_perm", "The permission catalogue: resources, actions, field groups, scopes", ok("Permission catalogue", map[string]any{"type": "object"}))}
	paths["/api/v1/events"] = map[string]any{"get": op("events", "Server-sent events: 'change' per committed record, 'apply' per apply outcome",
		map[string]any{"200": map[string]any{"description": "Event stream", "content": map[string]any{"text/event-stream": map[string]any{"schema": map[string]any{"type": "string"}}}}})}
	paths["/api/v1/enforcement"] = map[string]any{"get": op("enforcement", "Whether each kind, and the objects of ?kind= or with ?ids= (comma-separated), is applied, pending, failed, n/a here or stored only on this node", ok("Enforcement", map[string]any{"type": "object"}))}
	paths["/api/v1/intel-sources/{id}/upload"] = map[string]any{"parameters": []any{pr("id")},
		"post": op("upload_intel_source", "Send the file of an upload source: its records replace the source's as its format says; the last five files are kept",
			map[string]any{"200": resp("Status", map[string]any{"type": "object"}), "403": rr("Forbidden"), "422": problem("The file is not of the source's format, or the source is not an upload source.", nil)},
			map[string]any{"requestBody": map[string]any{"required": true, "content": map[string]any{"application/octet-stream": map[string]any{"schema": map[string]any{"type": "string", "format": "binary"}}}}})}
	paths["/api/v1/intel-sources/{id}/export"] = map[string]any{"parameters": []any{pr("id")},
		"get": op("export_intel_source", "A source's records for other systems: ?format=list (one value per line), csv, json or stix21 (a bundle of indicators with stable IDs)",
			map[string]any{"200": map[string]any{"description": "The records", "content": map[string]any{"text/plain": map[string]any{"schema": map[string]any{"type": "string"}}}},
				"400": rr("Invalid"), "403": rr("Forbidden"), "404": rr("NotFound"), "409": problem("The source has no records on this node yet.", nil)})}
	paths["/api/v1/intel/preview"] = map[string]any{"post": op("preview_intel_source", "Read an unsaved intelligence source once, from the content sent or from where it says: records by type, samples, rejects with the reason, overlap with the sources here; nothing is kept",
		map[string]any{"200": resp("Preview", map[string]any{"type": "object"}), "400": rr("Invalid"), "403": rr("Forbidden")},
		map[string]any{"requestBody": jsonBody(map[string]any{"type": "object", "required": []any{"source"}, "properties": map[string]any{
			"source": map[string]any{"type": "object"}, "content": map[string]any{"type": "string"}}})})}
	paths["/api/v1/settings/effective"] = map[string]any{"get": op("settings_effective", "The DNS servers, search domains, time sources, time zone and DHCP defaults in effect on this node, each with where it comes from",
		map[string]any{"200": resp("Effective", map[string]any{"type": "object"}), "403": rr("Forbidden")})}
	paths["/api/v1/settings/effective/test"] = map[string]any{"post": op("settings_effective_test", "Resolve a name through this node's resolver and read its clock's offset against the first time source",
		map[string]any{"200": resp("Test", map[string]any{"type": "object"}), "400": rr("Invalid"), "403": rr("Forbidden")},
		map[string]any{"requestBody": jsonBody(map[string]any{"type": "object", "properties": map[string]any{"name": map[string]any{"type": "string"}}})})}
	logParams := []any{
		map[string]any{"name": "category", "in": "query", "schema": map[string]any{"type": "string", "enum": []any{"traffic", "threat", "alert", "system", "audit", "netdev"}}},
		map[string]any{"name": "q", "in": "query", "description": "The table's terms: field:value, -field:value, a,b, networks, port ranges, free text", "schema": map[string]any{"type": "string"}},
		map[string]any{"name": "from", "in": "query", "description": "Unix milliseconds", "schema": map[string]any{"type": "integer"}},
		map[string]any{"name": "to", "in": "query", "description": "Unix milliseconds", "schema": map[string]any{"type": "integer"}},
		map[string]any{"name": "range", "in": "query", "description": "A duration back from now, such as 24h", "schema": map[string]any{"type": "string"}},
	}
	paths["/api/v1/logs"] = map[string]any{"get": op("find_logs", "Log records of one category, newest first: ?limit= (200) and ?cursor= from the answer's next for the page after",
		map[string]any{"200": resp("Records", map[string]any{"type": "object"}), "400": rr("Invalid"), "403": rr("Forbidden")}, map[string]any{"parameters": logParams})}
	paths["/api/v1/logs/histogram"] = map[string]any{"get": op("log_histogram", "Counts of the records per ?step= (such as 10m), grouped ?by= action, proto, severity or source",
		map[string]any{"200": resp("Buckets", map[string]any{"type": "array", "items": map[string]any{"type": "object"}}), "400": rr("Invalid"), "403": rr("Forbidden")}, map[string]any{"parameters": logParams})}
	paths["/api/v1/logs/top"] = map[string]any{"get": op("log_top", "The most frequent values of ?field= (src, dst, dport, sport, rule, action, proto, source, severity, in, out) among the records, ?n= of them (10)",
		map[string]any{"200": resp("Counts", map[string]any{"type": "array", "items": map[string]any{"type": "object"}}), "400": rr("Invalid"), "403": rr("Forbidden")}, map[string]any{"parameters": logParams})}
	paths["/api/v1/logs/stats"] = map[string]any{"get": op("log_stats", "What each category of the log store holds on this node: days, bytes, records written, dropped and waiting", ok("Stats", map[string]any{"type": "array", "items": map[string]any{"type": "object"}}))}
	paths["/api/v1/scan-profiles"] = map[string]any{"get": op("scan_profiles", "The scan profiles (fixed nmap arguments) and whether nmap is installed on this node", ok("Profiles", map[string]any{"type": "object"}))}
	paths["/api/v1/scans"] = map[string]any{
		"get": op("list_scans", "The scans of the last 30 days on this node, newest first; with ?address= the scans that found that address and what each saw there", ok("Scans", map[string]any{"type": "array", "items": map[string]any{"type": "object"}})),
		"post": op("start_scan", "Start a scan of an address or a network (at most a /16; IPv6 a /112) with a profile; it runs as a job",
			map[string]any{"202": resp("The scan", map[string]any{"type": "object"}), "400": rr("Invalid"), "403": rr("Forbidden"),
				"409": problem("A scan already runs on this node.", nil), "429": problem("Ten scans an hour per user; Retry-After says when.", nil),
				"503": problem("nmap is not installed on this node (missing: nmap).", nil)},
			map[string]any{"requestBody": jsonBody(map[string]any{"type": "object", "required": []any{"target"}, "properties": map[string]any{
				"target": map[string]any{"type": "string"}, "profile": map[string]any{"type": "string", "enum": []any{"ping", "quick", "services", "os", "ports"}},
				"ports": map[string]any{"type": "string"}}})}),
	}
	paths["/api/v1/scans/{id}"] = map[string]any{"parameters": []any{pr("id")},
		"get": op("get_scan", "A scan and its hosts: new, changed or the same against the scan before of the same target (or the scan ?against= names), the hosts gone, and the model's host of each address",
			map[string]any{"200": resp("Result", map[string]any{"type": "object"}), "404": rr("NotFound"),
				"422": problem("The scan named by against is this scan or has not finished.", nil)},
			map[string]any{"parameters": []any{map[string]any{"name": "against", "in": "query", "required": false, "schema": map[string]any{"type": "string"},
				"description": "A finished scan to compare with instead of the scan before"}}}),
		"delete": op("stop_scan", "Stop a running scan", map[string]any{"204": resp("Stopped", nil), "404": rr("NotFound"), "409": problem("The scan is not running.", nil)}),
	}
	paths["/api/v1/infra"] = map[string]any{"get": op("infra_map", "The infrastructure map (ADR 0018): the devices polled over SNMP and their neighbours, the links LLDP and CDP report, and the hosts on their switch ports; running names the poll in progress",
		ok("Map", map[string]any{"type": "object"}))}
	paths["/api/v1/infra-devices/{id}"] = map[string]any{"parameters": []any{pr("id")},
		"get": op("infra_device", "One device's newest record: identity, chassis, ports with state, counters, VLANs, spanning tree, PoE and LAG, neighbours, MAC and ARP tables, when each section was read, and how reading it goes (health)",
			map[string]any{"200": resp("Device", map[string]any{"type": "object"}), "404": rr("NotFound")})}
	qp := func(name, desc string) map[string]any {
		return map[string]any{"name": name, "in": "query", "required": false, "schema": map[string]any{"type": "string"}, "description": desc}
	}
	for what, doc := range map[string][2]string{
		"snapshots": {"infra_device_snapshots", "When the device's configuration snapshots were taken (on every change and daily, kept 90 days), oldest first"},
		"config":    {"infra_device_config", "A configuration snapshot as the device reported it: ?at= (Unix seconds) or the newest"},
		"diff":      {"infra_device_diff", "What changed between two snapshots: ?from= and ?to= (Unix seconds of snapshots; to empty is the newest), rows of setting, before and after"},
		"macs":      {"infra_device_macs", "The MACs the device learned: MAC, VLAN, port, first and last seen (30 days)"},
		"traffic":   {"infra_device_traffic", "Per-port traffic in and out (bit/s): ?port= (ifIndex), ?from= and ?to= (Unix seconds; the last 24 hours)"},
	} {
		params := []any{}
		switch what {
		case "config":
			params = append(params, qp("at", "Unix seconds of a snapshot"))
		case "diff":
			params = append(params, qp("from", "Unix seconds of a snapshot"), qp("to", "Unix seconds of a snapshot"))
		case "traffic":
			params = append(params, qp("port", "ifIndex"), qp("from", "Unix seconds"), qp("to", "Unix seconds"))
		}
		paths["/api/v1/infra-devices/{id}/"+what] = map[string]any{"parameters": []any{pr("id")},
			"get": op(doc[0], doc[1], map[string]any{"200": resp("Data", map[string]any{"type": "object"}), "400": rr("Invalid"), "404": rr("NotFound")},
				map[string]any{"parameters": params})}
	}
	paths["/api/v1/wlc"] = map[string]any{"get": op("wireless_controllers", "The wireless controllers' newest reads: each access point with its radios (channel, width, power, utilisation, clients), the wireless networks it sends with their VLAN, and its uplink; read only",
		ok("Controllers", map[string]any{"type": "array", "items": map[string]any{"type": "object"}}))}
	// Network access (docs/decisions/0026-nac.md).
	nacObj := map[string]any{"type": "object"}
	macParam := map[string]any{"name": "mac", "in": "path", "required": true, "schema": map[string]any{"type": "string"}, "description": "The endpoint's MAC in any common form"}
	paths["/api/v1/nac/sessions"] = map[string]any{"get": op("nac_sessions", "The network access sessions in force on this node, each with its request and its decision: role, VLAN, mode, scope, the policy that matched and every policy evaluated with its conditions (Why this role)",
		ok("Sessions", map[string]any{"type": "array", "items": nacObj}))}
	paths["/api/v1/nac/impact"] = map[string]any{"get": op("nac_impact", "The sessions the model now in force answers differently from when they started (another role, or refused): what confirming the waiting change re-authenticates or disconnects; each with its MAC, the role it has and the one it would get",
		ok("Impact", map[string]any{"type": "array", "items": nacObj}))}
	paths["/api/v1/nac/certificates"] = map[string]any{"post": op("nac_certificate_issue", "Signs a client certificate request (PEM; the key stays on the device) with Testudo's network access authority for a year: the name is the request's CN unless cn is given; with endpoint the endpoint is bound to the certificate. Audited",
		map[string]any{"201": resp("Issued", nacObj), "422": rr("Invalid")})}
	paths["/api/v1/nac/certificates/{serial}/revoke"] = map[string]any{"parameters": []any{map[string]any{"name": "serial", "in": "path", "required": true, "schema": map[string]any{"type": "string"}, "description": "Hexadecimal"}},
		"post": op("nac_certificate_revoke", "Revokes a certificate of Testudo's network access authority: refused at once during the handshake, and in the authority's CRL. Audited",
			map[string]any{"204": map[string]any{"description": "Revoked"}, "422": rr("Invalid")})}
	paths["/api/v1/nac/enrolment-codes"] = map[string]any{"post": op("nac_enrolment_code", "Makes a one-time code with which a device enrols a client certificate for an endpoint over EST (POST /.well-known/est/simpleenroll, the code as the HTTP Basic password); shown once, valid valid_days (default 7, at most 30); with authority, an external authority's EST service signs. Audited",
		map[string]any{"201": resp("Code", nacObj), "400": rr("Invalid"), "422": rr("Invalid")})}
	paths["/api/v1/nac/engine"] = map[string]any{"get": op("nac_engine", "FreeRADIUS on this node: whether it is the build shipped with Testudo (and why not), its version, whether it runs, the HA role it follows, the fail mode, and the findings of the network access plan",
		ok("Engine", nacObj))}
	for _, a := range []struct{ path, id, what string }{
		{"reauthenticate", "nac_reauthenticate", "Asks the switch or access point to authenticate the endpoint's session again (a change of authorization, sent from the active node), audited; the answer is the switch's (acknowledged or refused)"},
		{"disconnect", "nac_disconnect", "Asks the switch or access point to end the endpoint's session, audited; the answer is the switch's"},
	} {
		paths["/api/v1/nac/sessions/{mac}/"+a.path] = map[string]any{"parameters": []any{macParam},
			"post": op(a.id, a.what, map[string]any{"200": resp("Result", nacObj), "404": rr("NotFound"), "409": rr("Conflict")})}
	}
	paths["/api/v1/infra-findings"] = map[string]any{"get": op("infra_findings", "Where the network devices and this firewall disagree, and what on a device needs a look: each finding with its severity, both sides, the consequence and its actions (a fix of Testudo's side, a command to copy for the device, Mark as intended); worst first; ?device= narrows them",
		ok("Findings", map[string]any{"type": "array", "items": map[string]any{"type": "object"}}),
		map[string]any{"parameters": []any{map[string]any{"name": "device", "in": "query", "required": false, "schema": map[string]any{"type": "string"}}}})}
	paths["/api/v1/infra-locate"] = map[string]any{"get": op("infra_locate", "Where is it plugged in: a MAC, an address, a host or a device name resolved to its edge port (not an uplink, a blocked or aggregated link), the path to this firewall and the interface and zone its VLAN arrives in",
		map[string]any{"200": resp("Location", map[string]any{"type": "object"}), "400": rr("Invalid"), "404": rr("NotFound")},
		map[string]any{"parameters": []any{map[string]any{"name": "q", "in": "query", "required": true, "schema": map[string]any{"type": "string"}, "description": "A MAC, an address, a host or a device name"}}})}
	topoObj := func(props map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": props}
	}
	str, num := map[string]any{"type": "string"}, map[string]any{"type": "number"}
	arr := func(it map[string]any) map[string]any { return map[string]any{"type": "array", "items": it} }
	topoState := map[string]any{"type": "string", "enum": []any{"ok", "degraded", "down", "partial", "blocked", "backup"}}
	paths["/api/v1/topology"] = map[string]any{"get": op("topology", "The topology's graph of a view, built from the model and what this node observes: nodes with their semantic rank (Logical: WAN, firewalls, zones; Physical: firewall, core, distribution, access, edge; Sites), their group (HA pair, zone, building, floor, site), state with why and counts; edges with both ends and ports, state, throughput and speed; the problems; laid out by the browser",
		map[string]any{"200": resp("Graph", topoObj(map[string]any{
			"view": str, "ranks": arr(str), "fixture": str, "updated_at": str, "stale": map[string]any{"type": "boolean"},
			"nodes": arr(topoObj(map[string]any{"id": str, "kind": str, "label": str, "sub": str, "rank": map[string]any{"type": "integer"}, "group": str, "state": topoState, "why": str,
				"object": topoObj(map[string]any{"kind": str, "id": str}), "counts": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "integer"}},
				"detail": map[string]any{"type": "object", "additionalProperties": str}, "match": arr(str)})),
			"groups": arr(topoObj(map[string]any{"id": str, "kind": str, "label": str, "sub": str, "parent": str, "color": str, "rank": map[string]any{"type": "integer"}, "problems": map[string]any{"type": "integer"},
				"counts": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "integer"}}, "collapsible": map[string]any{"type": "boolean"}})),
			"edges":    arr(topoObj(map[string]any{"id": str, "from": str, "to": str, "from_port": str, "to_port": str, "kind": str, "state": topoState, "mbps": num, "speed_mbps": num, "since": str, "why": str})),
			"problems": arr(topoObj(map[string]any{"severity": str, "text": str, "node": str, "icon": str})),
			"path":     topoObj(map[string]any{"query": str, "node": str, "nodes": arr(str), "edges": arr(str), "mac": str, "ip": str, "name": str, "device": str, "port": str, "vlan": map[string]any{"type": "integer"}}),
		})), "400": rr("Invalid"), "403": rr("Forbidden"), "404": rr("NotFound")},
		map[string]any{"parameters": []any{
			map[string]any{"name": "view", "in": "query", "required": false, "schema": map[string]any{"type": "string", "enum": []any{"logical", "physical", "sites"}, "default": "logical"}},
			map[string]any{"name": "fixture", "in": "query", "required": false, "schema": map[string]any{"type": "string", "enum": []any{"logical", "physical", "scale"}}, "description": "Answer from a scenario built into the binary; only a console started with --topology-fixtures serves it (404 otherwise)"},
			map[string]any{"name": "q", "in": "query", "required": false, "schema": map[string]any{"type": "string"}, "description": "Search: a name, an address or a MAC; the answer's path is the node it is at and the way up to the firewall, empty when nothing has it"}}})}
	paths["/api/v1/infra-devices/{id}/read"] = map[string]any{"parameters": []any{pr("id")},
		"post": op("infra_device_read", "Read every section of a device this node reads now (state, addresses, configuration, inventory)",
			map[string]any{"202": resp("Reading", map[string]any{"type": "object"}), "403": rr("Forbidden"), "404": rr("NotFound")})}
	paths["/api/v1/infra-changes"] = map[string]any{"get": op("infra_changes", "What changed between polls (ports, VLANs, neighbours, MACs), newest first; ?days= (7, at most 30) and ?device=",
		ok("Changes", map[string]any{"type": "array", "items": map[string]any{"type": "object"}}))}
	paths["/api/v1/infra-poll"] = map[string]any{"post": op("infra_poll", "Poll every infrastructure discovery that applies to this node now, as a job",
		map[string]any{"202": resp("The job", map[string]any{"type": "object"}), "403": rr("Forbidden"),
			"409": problem("A poll runs already, or no discovery is enabled.", nil)})}
	paths["/api/v1/diagnose"] = map[string]any{"post": op("diagnose", "Follow one connection through this node: the kernel's route, zones, destination NAT, the deciding rule, source NAT, IPS inspection, intelligence on both ends, logged packets and tracked connections; changes nothing",
		map[string]any{"200": resp("Report", map[string]any{"type": "object"}), "400": rr("Invalid"), "403": rr("Forbidden")},
		map[string]any{"requestBody": jsonBody(map[string]any{"type": "object", "required": []any{"src", "dst"}, "properties": map[string]any{
			"src": map[string]any{"type": "string"}, "dst": map[string]any{"type": "string"}, "proto": map[string]any{"type": "string"},
			"port": map[string]any{"type": "integer"}, "iif": map[string]any{"type": "string"}}})})}
	paths["/api/v1/jobs"] = map[string]any{"get": op("list_jobs", "The node's long tasks the caller may see (their own, and those of areas they read), newest first; ?kind=, ?state=, ?mine=1, ?since=24h",
		ok("Jobs", map[string]any{"type": "array", "items": map[string]any{"type": "object"}}))}
	paths["/api/v1/jobs/{id}"] = map[string]any{"parameters": []any{pr("id")},
		"get": op("get_job", "One job: state, progress, result or error", map[string]any{"200": resp("Job", map[string]any{"type": "object"}), "404": rr("NotFound")}),
		"delete": op("cancel_job", "Stop a running job; the one who started it, or a writer of its area",
			map[string]any{"200": resp("The stopped job", map[string]any{"type": "object"}), "403": rr("Forbidden"), "404": rr("NotFound"),
				"409": problem("The job has ended, or cannot be stopped halfway.", nil)}),
	}
	paths["/api/v1/runtime"] = map[string]any{"get": op("runtime", "What the model's objects do in the running system: packet-filter path, per-object counters, state of run-time aliases", ok("Runtime state", map[string]any{"type": "object"}))}
	strs := func(names ...string) map[string]any {
		props := map[string]any{}
		for _, n := range names {
			props[n] = map[string]any{"type": "string"}
		}
		return obj(props, names...)
	}
	vpn := func(id, summary string, body map[string]any) map[string]any {
		o := op(id, summary, map[string]any{"201": resp("Created", body)})
		o["tags"] = []string{"vpn"}
		return map[string]any{"post": o}
	}
	paths["/api/v1/wg/tunnel-key"] = vpn("wg_tunnel_key", "Create a tunnel's private key in the node's secret store; returns the entry name and the public key", strs("key_ref", "public_key"))
	paths["/api/v1/wg/preshared-key"] = vpn("wg_preshared_key", "Create a preshared key in the node's secret store; the key is returned this one time", strs("preshared_ref", "preshared_key"))
	paths["/api/v1/wg/client-keypair"] = vpn("wg_client_keypair", "Create a key pair for a client device; nothing is stored", strs("private_key", "public_key"))
	paths["/api/v1/wg-peers/{id}/client-config"] = map[string]any{"parameters": []any{pr("id")},
		"get": op("wg_client_config", "A peer's client configuration, with placeholders where its two secrets go",
			map[string]any{"200": resp("Configuration", strs("config", "private_key_placeholder", "preshared_key_placeholder")), "404": rr("NotFound")})}
	tagged := func(o map[string]any, tag string) map[string]any { o["tags"] = []string{tag}; return o }
	paths["/api/v1/wifi-networks/{id}/apple-profile"] = map[string]any{"parameters": []any{pr("id")},
		"get": tagged(op("wifi_apple_profile", "An Enterprise Wi-Fi network's configuration profile for Apple devices: EAP-TTLS with PAP inside and the RADIUS server's names and authority; it holds no secret",
			map[string]any{"200": map[string]any{"description": "Configuration profile", "content": map[string]any{"application/x-apple-aspen-config": map[string]any{"schema": map[string]any{"type": "string"}}}},
				"404": rr("NotFound"), "409": rr("The network has a passphrase"), "422": rr("Network access cannot sign accounts in here")}), "interfaces")}
	certFields := obj(map[string]any{"source": map[string]any{"type": "string"}, "chain_pem": map[string]any{"type": "string"},
		"key_ref": map[string]any{"type": "string"}, "not_after": map[string]any{"type": "string", "format": "date-time"},
		"domains": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "source", "chain_pem", "key_ref", "not_after")
	paths["/api/v1/pki/issue"] = map[string]any{"post": tagged(op("pki_issue", "Issue a certificate from the internal authority; the key stays in the node's secret store and the answer holds the fields of a certificate object",
		map[string]any{"201": resp("Certificate fields", certFields), "422": rr("Invalid")},
		map[string]any{"requestBody": jsonBody(obj(map[string]any{"domains": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "domains"))}), "certificates")}
	paths["/api/v1/pki/import"] = map[string]any{"post": tagged(op("pki_import", "Store the private key of a certificate issued elsewhere, after checking that it belongs to the certificate; the key is never returned",
		map[string]any{"201": resp("Certificate fields", certFields), "422": rr("Invalid")},
		map[string]any{"requestBody": jsonBody(strs("chain_pem", "key_pem"))}), "certificates")}
	paths["/api/v1/pki/ca"] = map[string]any{"get": tagged(op("pki_ca", "The internal authority's certificate in PEM, for clients to trust",
		map[string]any{"200": map[string]any{"description": "PEM certificate", "content": map[string]any{"application/x-pem-file": map[string]any{"schema": map[string]any{"type": "string"}}}}}), "certificates")}
	// The Testudo app (ADR 0042): pairing, device tokens, the caller and
	// their privileged access. A device token is sent as
	// "Authorization: Bearer tmd_…" and reaches these routes only.
	strArr := map[string]any{"type": "array", "items": str}
	// Served by the console (internal/web), not by the configuration API:
	// x-served-by says so, and each side's test checks its own.
	// A route of the app takes a device token (deviceToken) and answers
	// 401 without a good one; one that needs no token or a console session
	// says so in its own security.
	app := func(o map[string]any) map[string]any {
		o["x-served-by"] = "console"
		if _, own := o["security"]; !own {
			o["security"] = []any{map[string]any{"deviceToken": []any{}}}
			o["responses"].(map[string]any)["401"] = problem("No device token, or it ran out or its device was disabled or unpaired.", nil)
		}
		return tagged(o, "mobile")
	}
	device := obj(map[string]any{"id": str, "name": str, "platform": str, "disabled": map[string]any{"type": "boolean"},
		"current": map[string]any{"type": "boolean", "description": "The device the token belongs to"}}, "id", "name", "platform")
	grant := map[string]any{"type": "object", "description": "A grant of the caller (as /api/pam lists it) with resource_name, waiting (a policy makes it one at a time with a grant in force, ADR 0045: wait_reason says why, waits_for and waits_for_resource for what; it has no starts_at or ends_at until it comes into force) and launch_url for an active brokered session",
		"properties": map[string]any{"id": str, "resource_id": str, "resource_name": str, "state": str, "waiting": map[string]any{"type": "boolean"},
			"wait_reason": str, "waits_for": str, "waits_for_resource": str, "ttl_sec": map[string]any{"type": "integer"},
			"starts_at":    map[string]any{"type": "string", "format": "date-time"},
			"requested_at": map[string]any{"type": "string", "format": "date-time"}, "ends_at": map[string]any{"type": "string", "format": "date-time"}, "launch_url": str,
			"end_reason":  map[string]any{"type": "string", "description": "Why the grant ended or was denied: the decider's reason, or what ended it (expired, withdrawn, …)"},
			"approved_by": map[string]any{"type": "string", "description": "Who decided the request (approved or denied it): a user name, or policy:<name> for a grant no approver had to decide"},
			"decided_at":  map[string]any{"type": "string", "format": "date-time", "description": "When the request was decided; absent while it waits"},
			"ended_at":    map[string]any{"type": "string", "format": "date-time", "description": "When the grant ended; absent while it has not"}}}
	paths["/api/v1/me"] = map[string]any{"get": app(op("me", "The caller: name, source, permissions, whether they may request and approve access, their paired phones, the device of the token and their own grants",
		ok("The caller", obj(map[string]any{"name": str, "user_id": str, "source": str, "permissions": strArr,
			"can_request": map[string]any{"type": "boolean"}, "can_approve": map[string]any{"type": "boolean"}, "device": str,
			"devices": map[string]any{"type": "array", "items": device}, "grants": map[string]any{"type": "array", "items": grant},
			"expires_at":      map[string]any{"type": "string", "format": "date-time"},
			"push_available":  map[string]any{"type": "boolean", "description": "Whether this node lets phones register for push notices"},
			"push_registered": map[string]any{"type": "boolean", "description": "Whether the token's phone is registered for push"},
			"vpn_available":   map[string]any{"type": "boolean", "description": "Whether this node lets phones register their own VPN peer"},
			"vpn_registered":  map[string]any{"type": "boolean", "description": "Whether the token's phone has its own VPN peer"}}, "name", "permissions", "devices"))))}
	paths["/api/v1/me/devices"] = map[string]any{"get": app(op("my_devices", "The caller's paired phones", ok("Devices", map[string]any{"type": "array", "items": device})))}
	paths["/api/v1/me/devices/{id}"] = map[string]any{"parameters": []any{pr("id")},
		"delete": app(op("unpair_device", "Unpair one of the caller's phones: the device object goes and its tokens end", map[string]any{"204": resp("Unpaired", nil), "404": rr("NotFound")}))}
	paths["/api/v1/me/devices/current/push"] = map[string]any{
		"put": app(op("register_push", "Register the calling phone for push notices with its APNs device token (hex); the token is kept in the node's secret store, never in the model, logs or SQLite. A notice says only that something is new",
			map[string]any{"204": resp("Registered", nil), "400": problem("Not a hex token, or environment is not sandbox or production.", nil),
				"403": problem("Not a device token.", nil), "409": problem("Push is off on this node; the app polls instead.", nil)},
			map[string]any{"requestBody": jsonBody(obj(map[string]any{"apns_token": str,
				"environment": map[string]any{"type": "string", "enum": []any{"sandbox", "production"}}}, "apns_token", "environment"))})),
		"delete": app(op("unregister_push", "End the calling phone's push registration; works with push off too",
			map[string]any{"204": resp("Not registered", nil), "403": problem("Not a device token.", nil)}))}
	paths["/api/v1/me/devices/current/activity"] = map[string]any{
		"put": app(op("register_activity", "Register the calling phone's Live Activity for one of its user's grants, with the activity's own APNs push token (hex). The node pushes when the grant comes into force, waits or ends; a push carries the state and the end time only. The token is kept in the node's secret store",
			map[string]any{"204": resp("Registered", nil), "400": problem("Not a hex token, or environment is not sandbox or production.", nil),
				"403": problem("Not a device token.", nil), "404": problem("No such grant of the caller's.", nil), "409": problem("Push is off on this node; the activity counts down on its own.", nil)},
			map[string]any{"requestBody": jsonBody(obj(map[string]any{"push_token": str, "grant_id": str,
				"environment": map[string]any{"type": "string", "enum": []any{"sandbox", "production"}}}, "push_token", "environment", "grant_id"))})),
		"delete": app(op("unregister_activity", "End the calling phone's Live Activity registration; works with push off too",
			map[string]any{"204": resp("Not registered", nil), "403": problem("Not a device token.", nil)}))}
	// Device posture (docs/decisions/0043-access-workflows-and-device-posture.md, decision 2).
	paths["/api/v1/me/devices/current/posture"] = map[string]any{
		"post": app(op("report_posture", "Report the calling device's posture: its OS and version, screen lock, encrypted storage and management, signed by the device key over testudo-mobile-posture, the device id, the unix time, os, os_version, screen_lock, disk_encrypted, managed (true or false) and app_version (empty when not sent), one per line, then mdm_serial on a line of its own when sent. The node keeps the newest report per device, stamped with its own clock; access policies with a device step open only to devices whose report meets them. A report with mdm_serial (the serial number an MDM pushed to the app as testudo.mdm_serial) lets the node look the device up in its MDM connections (ADR 0044)",
			map[string]any{"200": resp("The report as kept", obj(map[string]any{"device": str, "os": str, "os_version": str, "screen_lock": map[string]any{"type": "boolean"},
				"disk_encrypted": map[string]any{"type": "boolean"}, "managed": map[string]any{"type": "boolean"}, "app_version": str, "mdm_serial": str,
				"reported_at": map[string]any{"type": "string", "format": "date-time"}}, "device", "os", "os_version", "reported_at")),
				"400": problem("Not a report.", nil), "403": problem("Not a device token, a bad or reused signature, or a clock off by more than two minutes.", nil)},
			map[string]any{"requestBody": jsonBody(obj(map[string]any{
				"report": obj(map[string]any{"os": map[string]any{"type": "string", "enum": []any{"ios", "android", "macos", "windows", "linux"}}, "os_version": str,
					"screen_lock": map[string]any{"type": "boolean"}, "disk_encrypted": map[string]any{"type": "boolean"}, "managed": map[string]any{"type": "boolean"}, "app_version": str,
					"mdm_serial": map[string]any{"type": "string", "pattern": "^[A-Za-z0-9]{4,32}$", "description": "The serial number the MDM pushed to the app (ADR 0044)"}}, "os", "os_version", "screen_lock", "disk_encrypted", "managed"),
				"time":      map[string]any{"type": "integer", "description": "Unix seconds, within two minutes of the node's clock"},
				"signature": map[string]any{"type": "string", "description": "Base64 of the ASN.1 ECDSA P-256 signature"}}, "report", "time", "signature"))}))}
	integer := map[string]any{"type": "integer"}
	vpnConf := obj(map[string]any{"peer_id": str, "enabled": map[string]any{"type": "boolean"}, "public_key": map[string]any{"type": "string", "description": "The phone's own public key, as it registered it"},
		"name": str, "addresses": map[string]any{"type": "array", "items": str, "description": "The phone's own addresses (host routes) on the tunnel"},
		"dns": strArr, "mtu": integer, "server_name": str, "server_public_key": str, "endpoint": map[string]any{"type": "string", "description": "host:port of the tunnel"},
		"allowed_ips": map[string]any{"type": "array", "items": str, "description": "What the phone routes into the tunnel"},
		"keepalive":   integer, "preshared": map[string]any{"type": "boolean", "description": "The peer uses a preshared key (not served here)"}},
		"peer_id", "public_key", "addresses", "server_public_key", "endpoint", "allowed_ips")
	paths["/api/v1/me/devices/current/vpn"] = map[string]any{
		"get": app(op("my_vpn", "The calling phone's tunnel configuration: its own WireGuard peer, without any private key",
			map[string]any{"200": resp("Tunnel configuration", vpnConf), "403": problem("Not a device token.", nil), "404": problem("The phone has no VPN peer.", nil),
				"409": problem("The tunnel has no public endpoint.", nil)})),
		"put": app(op("register_vpn", "Register the calling phone's WireGuard public key: creates the phone's own peer (the phone's user's, removed when the phone is unpaired) on the tunnel for phones with a free address, or changes the key of the one it has. The private key stays on the phone; a body with private_key is refused. What the peer reaches is up to access grants and the filter rules",
			map[string]any{"200": resp("Updated or unchanged", vpnConf), "201": resp("Created", vpnConf), "400": problem("Not a WireGuard public key, or a private key was sent.", nil),
				"403": problem("Not a device token.", nil), "409": problem("VPN for phones is off, no tunnel for phones, no free address, or the key belongs to another peer.", nil)},
			map[string]any{"requestBody": jsonBody(obj(map[string]any{"public_key": map[string]any{"type": "string", "description": "WireGuard public key, base64 of 32 bytes"}}, "public_key"))})),
		"delete": app(op("unregister_vpn", "Remove the calling phone's own VPN peer; works with VPN for phones off too",
			map[string]any{"204": resp("No peer", nil), "403": problem("Not a device token.", nil)}))}
	notice := obj(map[string]any{"id": map[string]any{"type": "string", "description": "Orders notices; pass the newest one seen as since"},
		"kind":  map[string]any{"type": "string", "description": "request, granted, denied, waiting, paused, resumed, ending, ended or alert; more may come"},
		"title": str, "body": str, "grant_id": str, "at": map[string]any{"type": "string", "format": "date-time"}}, "id", "kind", "title", "body", "at")
	paths["/api/v1/me/notices"] = map[string]any{"get": app(op("my_notices", "What is new for the caller, newest first, from the last seven days: pending requests of others for an approver; granted, denied, waiting, paused (a device step no longer met), resumed, ending in ten minutes and ended for the caller's own grants; WARN and worse alerts of the node whose area the caller may view. A push says only that something is new; the app fetches this",
		map[string]any{"200": resp("Notices", map[string]any{"type": "array", "items": notice}), "400": problem("since is not a notice id.", nil)},
		map[string]any{"parameters": []any{map[string]any{"name": "since", "in": "query", "schema": str, "description": "Only notices newer than this notice id"}}}))}
	// The overview (M4): the same need-to-know as the console.
	dt := map[string]any{"type": "string", "format": "date-time"}
	free := map[string]any{"type": "object", "additionalProperties": true}
	link := obj(map[string]any{"label": str, "href": str})
	item := obj(map[string]any{"severity": map[string]any{"type": "string", "description": "ok, info, warn or bad"}, "text": str, "context": str,
		"href": str, "icon": str, "since": str, "action": link}, "severity", "text")
	kpi := obj(map[string]any{"id": str, "label": str, "value": str, "unit": str, "foot": str,
		"tone": map[string]any{"type": "string", "description": "up (good), down (bad) or empty"}}, "id", "value")
	ovDef := obj(map[string]any{"area": str, "title": str, "group": str, "question": str, "href": str}, "area", "title")
	panel := map[string]any{"type": "object", "additionalProperties": true, "description": "A panel with its answer: id, kind (timeseries, bars, table, list, status, …), title, unit, state (ok, empty, collecting, error), note and its kind's data",
		"properties": map[string]any{"id": str, "kind": str, "title": str, "unit": str, "state": str, "note": str}}
	paths["/api/v1/overviews"] = map[string]any{"get": app(op("overview_list", "The overviews the caller may open (the same check as each overview's own route)",
		map[string]any{"200": resp("Overviews", map[string]any{"type": "array", "items": ovDef})}))}
	paths["/api/v1/overviews/{area}"] = map[string]any{"get": app(op("overview", "One area's overview: its attention line, figures and panels, for the caller's view of the area",
		map[string]any{"200": resp("Overview", obj(map[string]any{"def": ovDef, "scope": str, "range": str, "generated": dt, "quiet": map[string]any{"type": "boolean"},
			"attention": map[string]any{"type": "array", "items": item}, "kpis": map[string]any{"type": "array", "items": kpi},
			"rows": map[string]any{"type": "array", "items": map[string]any{"type": "array", "items": panel}}}, "def", "attention", "kpis", "rows")),
			"403": problem("The caller may not view the area.", nil), "404": problem("No such overview.", nil)},
		map[string]any{"parameters": []any{
			map[string]any{"name": "area", "in": "path", "required": true, "schema": str},
			map[string]any{"name": "range", "in": "query", "schema": str, "description": "1h, 24h (default), 7d or 30d"},
			map[string]any{"name": "scope", "in": "query", "schema": str, "description": "A site's ID; empty is this node's view"}}}))}
	anomalyObj := obj(map[string]any{"id": str, "kind": map[string]any{"type": "string", "description": "deviation or alerts"}, "area": str, "href": str, "title": str,
		"state":    map[string]any{"type": "string", "description": "open, seen, expected or closed"},
		"severity": map[string]any{"type": "string", "description": "warn, error or critical"},
		"start":    dt, "last": dt, "end": dt, "count": map[string]any{"type": "integer"}, "value": map[string]any{"type": "number"},
		"usual": map[string]any{"type": "number"}, "unit": str}, "id", "title", "state", "severity", "start", "last")
	paths["/api/v1/anomalies"] = map[string]any{"get": app(op("alerts", "Open and recent alerts and anomalies of the areas the caller may view, newest first",
		map[string]any{"200": resp("Alerts", map[string]any{"type": "array", "items": anomalyObj})},
		map[string]any{"parameters": []any{map[string]any{"name": "state", "in": "query", "schema": str, "description": "open, seen, expected, closed or all; empty is all but closed"}}}))}
	paths["/api/v1/anomalies/{id}"] = map[string]any{"get": app(op("alert", "One alert or anomaly with its chart, if the caller may view its area",
		map[string]any{"200": resp("Alert", obj(map[string]any{"anomaly": anomalyObj, "threshold": free, "chart": free}, "anomaly")),
			"404": problem("No such alert, or not one the caller may see.", nil)},
		map[string]any{"parameters": []any{map[string]any{"name": "id", "in": "path", "required": true, "schema": str}}}))}
	status := obj(map[string]any{
		"alerts": obj(map[string]any{"open": map[string]any{"type": "integer"}, "seen": map[string]any{"type": "integer"},
			"worst": map[string]any{"type": "string", "description": "warn, error or critical; absent without an open or seen alert"}}, "open", "seen"),
		"grant_in_force":    obj(map[string]any{"id": str, "resource": str, "ends_at": dt}, "id", "resource"),
		"grants_in_force":   map[string]any{"type": "array", "description": "The caller's grants in force, the one that ends first first; grant_in_force is that one (ADR 0045)", "items": obj(map[string]any{"id": str, "resource": str, "ends_at": dt}, "id", "resource")},
		"waiting_grants":    map[string]any{"type": "integer", "description": "The caller's active grants that wait for another one under a policy's one at a time (ADR 0045)"},
		"approvals_waiting": map[string]any{"type": "integer", "description": "Requests waiting for the caller's decision; only for approvers"}},
		"alerts", "waiting_grants")
	paths["/api/v1/me/status"] = map[string]any{"get": app(op("my_status", "The caller's status for the app's overview and widget: open and seen alerts of the areas they may view with the worst severity, their grants in force and the waiting ones, and requests for an approver",
		map[string]any{"200": resp("Status", status)}))}
	paths["/api/v1/me/stream"] = map[string]any{"get": app(op("my_stream", "Server-sent events while the app is open: \"status\" (a my_status object) first and whenever it changes, \"alert\" (an alerts item) for each new alert the caller may see, and \"end\" when the session or device token ends; the app reconnects with a new token",
		map[string]any{"200": map[string]any{"description": "An event stream", "content": map[string]any{"text/event-stream": map[string]any{"schema": str}}}}))}
	paths["/api/v1/me/devices/pair"] = map[string]any{"post": app(op("pair_code", "A pairing code for a phone, good once for five minutes, from a signed-in console session; uri is what the console shows as a QR code (server, code, and the SHA-256 pins of the console's certificate chain)",
		map[string]any{"201": resp("Pairing code", obj(map[string]any{"code": str, "server": str, "pins": strArr, "uri": str,
			"expires_at": map[string]any{"type": "string", "format": "date-time"}}, "code", "server", "pins", "uri", "expires_at")),
			"401": resp("No console session (text/plain).", nil),
			"409": resp("No user object for the caller, not a person's session, or the console does not serve HTTPS (text/plain: a route of the console, not of the app).", nil)},
		map[string]any{"security": []any{map[string]any{"consoleSession": []any{}}}}))}
	paths["/api/v1/mobile/pair"] = map[string]any{"post": app(op("mobile_pair", "A phone claims a pairing code with the public half of its device key (EC P-256, base64 of the SubjectPublicKeyInfo); no session needed, attempts are rate-limited. The code is the first key's: a retry with the same key within the code's five minutes gets the same device (and counts as no failed attempt), another key gets 404. A code from signing in in the app needs the verifier of its PKCE challenge; a failed apply leaves the code usable",
		map[string]any{"201": resp("Paired, or paired before with this key", strs("device_id", "user")), "400": problem("Not a P-256 public key.", nil),
			"404": problem("No such code, it ran out, or another key claimed it.", nil),
			"409": problem("This key claimed the code and its device is still being applied; try again.", nil),
			"422": problem("The device could not be added to the model; the code stays usable.", nil),
			"429": problem("Too many attempts from this address.", nil), "503": problem("The configuration model is not running.", nil)},
		map[string]any{"security": []any{}, "requestBody": jsonBody(obj(map[string]any{"code": str, "name": str,
			"platform": map[string]any{"type": "string", "enum": []any{"ios", "android"}}, "public_key": str,
			"code_verifier": map[string]any{"type": "string", "description": "The PKCE verifier, for a code from signing in in the app (GET /api/v1/mobile/signin)"}},
			"code", "platform", "public_key"))}))}
	paths["/api/v1/mobile/token"] = map[string]any{"post": app(op("mobile_token", `A device token for fifteen minutes: signature is base64 of the ASN.1 ECDSA signature (SHA-256) with the device key over "testudo-mobile-token\n<device_id>\n<time>", time in Unix seconds within two minutes of the server's clock; each signature is taken once`,
		map[string]any{"200": resp("Token", obj(map[string]any{"token": str, "user": str, "permissions": strArr,
			"expires_at": map[string]any{"type": "string", "format": "date-time"}}, "token", "expires_at")),
			"401": problem("Unknown or disabled device, bad or used signature, clock off, or the user may no longer sign in.", nil),
			"429": problem("Too many attempts from this address.", nil)},
		map[string]any{"security": []any{}, "requestBody": jsonBody(obj(map[string]any{"device_id": str, "time": map[string]any{"type": "integer", "format": "int64"}, "signature": str}, "device_id", "time", "signature"))}))}
	requestable := obj(map[string]any{"resource": map[string]any{"type": "object", "description": "The resource: id, name, kind, address, protocol, ports"},
		"max_ttl_sec": map[string]any{"type": "integer"}, "requires_approval": map[string]any{"type": "boolean"}, "requires_mfa": map[string]any{"type": "boolean"}},
		"resource", "max_ttl_sec", "requires_approval", "requires_mfa")
	paths["/api/v1/me/access/requestable"] = map[string]any{"get": app(op("access_requestable", "The resources an access policy lets the caller request, with the longest duration and whether approval and a second factor are needed",
		map[string]any{"200": resp("Resources", map[string]any{"type": "array", "items": requestable}), "503": problem("Privileged access is not running on this node.", nil)}))}
	standingItem := obj(map[string]any{"policy_id": str, "policy": str, "resource_id": str, "resource": str, "type": str,
		"targets": map[string]any{"type": "array", "items": str, "description": "The addresses the client reaches it at"}, "names": strArr,
		"protocol": str, "ports": str,
		"device": obj(map[string]any{"os": str, "min_os_version": str, "screen_lock": map[string]any{"type": "boolean"}, "disk_encrypted": map[string]any{"type": "boolean"},
			"managed": map[string]any{"type": "boolean"}, "require_mdm": map[string]any{"type": "boolean"}, "compliant": map[string]any{"type": "boolean"},
			"not_jailbroken": map[string]any{"type": "boolean"}}),
		"schedule":   map[string]any{"type": "string", "description": "The time step's window, such as mon, tue 08:00-18:00 Europe/Berlin; absent without one"},
		"open_now":   map[string]any{"type": "boolean", "description": "Whether the time step lets it be used now"},
		"from_zones": map[string]any{"type": "array", "items": str, "description": "Used from the caller's devices in these zones, not through the VPN"}},
		"policy_id", "policy", "resource_id", "resource", "type", "targets", "protocol", "open_now")
	paths["/api/v1/me/access/standing"] = map[string]any{"get": app(op("access_my_standing", "The caller's standing access (ADR 0043): the resources policies let them reach without asking, with target, ports, policy and device or time conditions, and the grant in force that pauses it, if any (ADR 0045)",
		map[string]any{"200": resp("Standing access", obj(map[string]any{"standing": map[string]any{"type": "array", "items": standingItem},
			"paused_by": obj(map[string]any{"grant_id": str, "resource": str}, "grant_id", "resource")}, "standing"))}))}
	paths["/api/v1/me/access/grants"] = map[string]any{"get": app(op("access_my_grants", "The caller's own grants, newest first",
		map[string]any{"200": resp("Grants", map[string]any{"type": "array", "items": grant}), "503": problem("Privileged access is not running on this node.", nil)}))}
	paths["/api/v1/me/access/requests"] = map[string]any{"post": app(op("access_request", "Request access to a resource; without approval the grant is active at once, otherwise it waits for an approver",
		map[string]any{"200": resp("The grant", grant), "400": problem("The body is not the JSON object expected.", nil),
			"403": problem("The caller may not request access, or a second factor is needed.", nil), "404": problem("No such resource.", nil),
			"422": problem("No policy allows it, no justification, the caller has no WireGuard peer, or another refusal of the access manager.", nil), "503": problem("Privileged access is not running on this node.", nil)},
		map[string]any{"requestBody": jsonBody(obj(map[string]any{"resource_id": str, "ttl_sec": map[string]any{"type": "integer"}, "justification": str, "ticket": str}, "resource_id", "ttl_sec", "justification"))}))}
	paths["/api/v1/me/access/grants/{id}/revoke"] = map[string]any{"parameters": []any{pr("id")},
		"post": app(op("access_revoke", "End a grant now: the caller's own, or any as an approver; its flows are cut",
			map[string]any{"200": resp("The grant", grant), "400": problem("The body is not the JSON object expected.", nil),
				"403": problem("Not the caller's grant.", nil), "404": rr("NotFound"), "409": problem("The grant is not active or pending any more (it ended already).", nil),
				"422": problem("The access manager refused it for another reason.", nil), "503": problem("Privileged access is not running on this node.", nil)},
			map[string]any{"requestBody": jsonBody(obj(map[string]any{"reason": str}))}))}
	approval := obj(map[string]any{"id": str, "user": str, "resource_id": str, "resource_name": str, "justification": str, "ticket": str,
		"ttl_sec": map[string]any{"type": "integer"}, "requested_at": map[string]any{"type": "string", "format": "date-time"}}, "id", "user", "resource_id")
	paths["/api/v1/me/access/approvals"] = map[string]any{"get": app(op("access_approvals", "The pending requests the caller may decide, oldest first; never the caller's own, and none for a role that cannot approve",
		map[string]any{"200": resp("Pending requests", map[string]any{"type": "array", "items": approval}), "422": problem("The pending requests could not be read.", nil),
			"503": problem("Privileged access is not running on this node.", nil)}))}
	paths["/api/v1/me/access/grants/{id}/decision"] = map[string]any{"parameters": []any{pr("id")},
		"post": app(op("access_decide", `Approve or deny a pending grant from a paired phone: signature is base64 of the ASN.1 ECDSA signature (SHA-256) with the device key over "testudo-mobile-decision\n<device_id>\n<grant_id>\n<decision>\n<time>", time in Unix seconds within two minutes of the server's clock; each signature is taken once. The access log names the device`,
			map[string]any{"200": resp("The grant", grant), "400": problem("Decision is not approve or deny.", nil),
				"403": problem("Not a device token, not an approver, the caller's own request, the clock is off, or a bad or used signature.", nil),
				"404": rr("NotFound"), "409": problem("The request is no longer pending.", nil), "422": problem("The access manager refused it for another reason.", nil), "503": problem("Privileged access is not running on this node.", nil)},
			map[string]any{"requestBody": jsonBody(obj(map[string]any{"decision": map[string]any{"type": "string", "enum": []any{"approve", "deny"}},
				"reason": str, "time": map[string]any{"type": "integer", "format": "int64"}, "signature": str}, "decision", "time", "signature"))}))}
	paths["/api/v1/lb/firewall-hints"] = map[string]any{"get": tagged(op("lb_firewall_hints", "Per load-balancer service: whether a filter rule lets clients in, and the rule that would; nothing is created",
		ok("Hints", map[string]any{"type": "array", "items": obj(map[string]any{"service": map[string]any{"type": "string"}, "name": map[string]any{"type": "string"},
			"covered": map[string]any{"type": "boolean"}, "rule": map[string]any{"type": "object"}}, "service", "name", "covered")})), "loadbalancer")}
	paths["/api/v1/intel/catalog"] = map[string]any{"get": tagged(op("intel_catalog", "The formats intelligence sources can have and well-known sources to add; nothing is fetched",
		ok("Catalog", obj(map[string]any{"importers": map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"sources":    map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"categories": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "importers", "sources", "categories"))), "firewall")}
	paths["/api/v1/intel/lookup"] = map[string]any{"get": tagged(op("intel_lookup", "What the node's intelligence records say about an address or a DNS name (country and AS and services and threats); answered from the local store",
		map[string]any{"200": resp("What is known", map[string]any{"type": "object"}), "400": rr("Not an address or a name")},
		map[string]any{"parameters": []any{map[string]any{"name": "q", "in": "query", "required": true, "schema": map[string]any{"type": "string"}}}}), "firewall")}
	extEntry := map[string]any{"type": "object", "description": "A data object of the catalogue (ADR 0032, E1): key, name, kind, publisher, link, licence, attribution, description and its origin, false-positive note, entries per type, interval, last good update, last attempt and its result, confidence, the source's fields"}
	paths["/api/v1/extdata"] = map[string]any{"get": tagged(op("extdata_list", "The catalogue of external data: every threat list, service range, reference source, operator list, IPS rule source, region and category, with what its store says of it",
		map[string]any{"200": resp("Catalogue", obj(map[string]any{"entries": map[string]any{"type": "array", "items": extEntry}, "kinds": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "entries", "kinds")),
			"400": rr("Not a kind")},
		map[string]any{"parameters": []any{map[string]any{"name": "kind", "in": "query", "schema": map[string]any{"type": "string"}}}}), "firewall")}
	paths["/api/v1/extdata/{key}"] = map[string]any{"get": tagged(op("extdata_get", "One data object by its key: source:<id>, list:<id>, ips:<id>, region:<id>, country:DE, as:3320 or category:c2",
		map[string]any{"200": resp("The entry", extEntry), "400": rr("Not a key"), "404": rr("No such data object")},
		map[string]any{"parameters": []any{map[string]any{"name": "key", "in": "path", "required": true, "schema": map[string]any{"type": "string"}}}}), "firewall")}
	paths["/api/v1/extdata/lookup"] = map[string]any{"get": tagged(op("extdata_lookup", "What the external data says of an address, a network, a domain or an AS (AS3320): the matched range and its size, country and AS with the source and update time of each, the network kind and why, services, every threat list checked (listed or not), an AS's totals, and the attribution of every source shown; answered from the node's stores only",
		map[string]any{"200": resp("The answer", map[string]any{"type": "object"}), "400": rr("Not an address, network, domain or AS")},
		map[string]any{"parameters": []any{map[string]any{"name": "q", "in": "query", "required": true, "schema": map[string]any{"type": "string"}}}}), "firewall")}
	paths["/api/v1/extdata/attribution"] = map[string]any{"get": tagged(op("extdata_attribution", "What to show next to enriched values: the reference sources that answer countries and networks, every enabled source with its publisher, licence and attribution, and the registries built in (OUI, IANA)",
		ok("Attribution", obj(map[string]any{"reference": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}, "sources": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}, "builtin": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "reference", "sources", "builtin"))), "firewall")}
	keyParam := map[string]any{"name": "key", "in": "path", "required": true, "schema": map[string]any{"type": "string"}}
	paths["/api/v1/extdata/{key}/history"] = map[string]any{"get": tagged(op("extdata_history", "A source's updates, newest first, each with its result (applied, unchanged, held back, failed), counts and summary; and the version held back, if any. Kept 90 days",
		map[string]any{"200": resp("History", obj(map[string]any{"updates": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}, "held": map[string]any{"type": "object"}}, "updates")),
			"400": rr("Not a key"), "404": rr("No such data object")},
		map[string]any{"parameters": []any{keyParam, map[string]any{"name": "limit", "in": "query", "schema": map[string]any{"type": "integer"}}}}), "firewall")}
	paths["/api/v1/extdata/{key}/history/{update}"] = map[string]any{"get": tagged(op("extdata_update", "One update of a source with the entries it added and removed (lists, up to 20,000) or its per-country and per-AS summary and moves (reference sources)",
		map[string]any{"200": resp("The update", map[string]any{"type": "object"}), "400": rr("Not a key"), "404": rr("No such update of this source")},
		map[string]any{"parameters": []any{keyParam, map[string]any{"name": "update", "in": "path", "required": true, "schema": map[string]any{"type": "integer"}}}}), "firewall")}
	paths["/api/v1/extdata/{key}/usage"] = map[string]any{"get": tagged(op("extdata_usage", "The objects of the model that use a data object: intel aliases' selectors, rule locations, regions, DNS filtering and IPS categories, and for a source whatever uses its category; derived, never stored",
		map[string]any{"200": resp("Used by", obj(map[string]any{"used_by": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "used_by")),
			"400": rr("Not a key"), "404": rr("No such data object")},
		map[string]any{"parameters": []any{keyParam}}), "firewall")}
	paths["/api/v1/extdata/{key}/matches"] = map[string]any{"get": tagged(op("extdata_matches", "Per day how often traffic of a data object was blocked, allowed, refused by DNS filtering or dropped early, by who counted it (flows, the firewall log, DNS); and the rules whose only external data object it is, with their hits since applied. Kept 90 days",
		map[string]any{"200": resp("Matches", obj(map[string]any{"days": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}, "rules": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}, "range_days": map[string]any{"type": "integer"}}, "days", "rules", "range_days")),
			"400": rr("Not a key or a range"), "404": rr("No such data object")},
		map[string]any{"parameters": []any{keyParam, map[string]any{"name": "range", "in": "query", "schema": map[string]any{"type": "string", "enum": []any{"7d", "30d", "90d"}}}}}), "firewall")}
	paths["/api/v1/extdata/{key}/preview"] = map[string]any{"get": tagged(op("extdata_preview", "What the PreviewCard shows of a data object: contents, freshness, today's matches, what uses it (what the caller may read) and the one warning that matters; cached for a minute",
		map[string]any{"200": resp("The card", map[string]any{"type": "object"}), "400": rr("Not a key"), "404": rr("No such data object")},
		map[string]any{"parameters": []any{keyParam}}), "firewall")}
	paths["/api/v1/extdata/{key}/entries"] = map[string]any{"get": tagged(op("extdata_entries", "A data object's entries, searched and paged: a source's records with the fields it keeps, a list's networks, a country's or an AS's ranges, a region's countries, a category's sources",
		map[string]any{"200": resp("A page", obj(map[string]any{"entries": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}, "total": map[string]any{"type": "integer"}, "next": map[string]any{"type": "integer"}}, "entries", "total", "next")),
			"400": rr("Not a key"), "404": rr("No such data object")},
		map[string]any{"parameters": []any{keyParam, map[string]any{"name": "q", "in": "query", "schema": map[string]any{"type": "string"}},
			map[string]any{"name": "type", "in": "query", "schema": map[string]any{"type": "string"}},
			map[string]any{"name": "cursor", "in": "query", "schema": map[string]any{"type": "integer"}},
			map[string]any{"name": "limit", "in": "query", "schema": map[string]any{"type": "integer"}}}}), "firewall")}
	paths["/api/v1/extdata/{key}/export"] = map[string]any{"get": tagged(op("extdata_export", "A data object's entries as a file: a source as plain, csv, json or stix21; a list, a country or an AS as plain or csv. The attribution and licence are in X-Attribution and X-Licence, and in a first comment line of plain and csv; needs firewall.extdata:export",
		map[string]any{"200": map[string]any{"description": "The file"}, "400": rr("Not a key or format"), "403": rr("Not allowed"), "404": rr("No such data object"), "409": problem("No records yet", nil)},
		map[string]any{"parameters": []any{keyParam, map[string]any{"name": "format", "in": "query", "schema": map[string]any{"type": "string", "enum": []any{"plain", "csv", "json", "stix21"}}}}}), "firewall")}
	paths["/api/v1/extdata/{key}/accept"] = map[string]any{"post": tagged(op("extdata_accept", "Make the version held back the source's records; needs update on the source and is audited",
		map[string]any{"204": map[string]any{"description": "Accepted"}, "403": rr("Not allowed"), "404": rr("No such data object"), "409": problem("Nothing is held back", nil)},
		map[string]any{"parameters": []any{keyParam}}), "firewall")}
	// The assistant (docs/decisions/0034-ai-assistant.md): asked by people
	// with settings.assistant:view, never by API tokens; a conversation is
	// read by its owner only.
	convParam := map[string]any{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "string"}}
	paths["/api/v1/assistant"] = map[string]any{"get": tagged(op("assistant_status", "Whether the assistant can be asked here, why not, its model's name, location and size, and whether the caller may ask",
		ok("Status", obj(map[string]any{"enabled": map[string]any{"type": "boolean"}, "off": map[string]any{"type": "string"}, "may": map[string]any{"type": "boolean"}}))), "assistant")}
	paths["/api/v1/assistant/turns"] = map[string]any{"post": tagged(op("assistant_ask", "Ask a question: the answer streams as server-sent events (step, a2ui, done, turn; error). The A2UI messages are built and checked by the server",
		map[string]any{"200": map[string]any{"description": "An event stream"}, "400": rr("Not a question"), "403": rr("Not allowed"), "404": rr("No such conversation of yours"), "429": rr("A limit is reached"), "503": rr("The assistant is off")},
		map[string]any{"requestBody": jsonBody(strs("conversation", "text", "page", "selection"))}), "assistant")}
	paths["/api/v1/assistant/health"] = map[string]any{"get": tagged(op("assistant_health", "The assistant's chain on this node (node settings, model, address, reachability, use, last failure) for whoever may read the model endpoints",
		map[string]any{"200": resp("Health", map[string]any{"type": "object"}), "403": rr("Not allowed")}), "assistant")}
	paths["/api/v1/assistant/health/probe"] = map[string]any{"post": tagged(op("assistant_health_probe", "As GET /api/v1/assistant/health, and ask the model one test question with one tool",
		map[string]any{"200": resp("Health", map[string]any{"type": "object"}), "403": rr("Not allowed")}), "assistant")}
	paths["/api/v1/assistant-conversations"] = map[string]any{"get": tagged(op("assistant_conversations", "The caller's own conversations, newest first",
		ok("Conversations", map[string]any{"type": "array", "items": map[string]any{"type": "object"}})), "assistant")}
	paths["/api/v1/assistant-conversations/{id}"] = map[string]any{
		"get": tagged(op("assistant_conversation", "One of the caller's conversations with its turns",
			map[string]any{"200": resp("Conversation", map[string]any{"type": "object"}), "404": rr("No such conversation of yours")}, map[string]any{"parameters": []any{convParam}}), "assistant"),
		"delete": tagged(op("assistant_conversation_delete", "Delete one of the caller's conversations",
			map[string]any{"204": map[string]any{"description": "Deleted"}, "404": rr("No such conversation of yours")}, map[string]any{"parameters": []any{convParam}}), "assistant")}
	paths["/api/v1/assistant-conversations/{id}/export"] = map[string]any{"get": tagged(op("assistant_conversation_export", "One of the caller's conversations as Markdown",
		map[string]any{"200": map[string]any{"description": "Markdown"}, "404": rr("No such conversation of yours")}, map[string]any{"parameters": []any{convParam}}), "assistant")}
	// Proposals (slice 4): drafted by the assistant, read and decided by
	// their owner; accepting puts the ops into the owner's change set after
	// the same authorisation as any write, bound to the hash shown.
	paths["/api/v1/assistant-proposals/{id}"] = map[string]any{"get": tagged(op("assistant_proposal", "One of the caller's proposals with its ops, for Edit first",
		map[string]any{"200": resp("Proposal", map[string]any{"type": "object"}), "404": rr("No such proposal of yours")}, map[string]any{"parameters": []any{convParam}}), "assistant")}
	paths["/api/v1/assistant-proposals/{id}/{action}"] = map[string]any{"post": tagged(op("assistant_proposal_decide", "Accept (into a new change set of the caller, or the one named) or dismiss one of the caller's proposals, with the hash shown; nothing is applied",
		map[string]any{"200": resp("Decided", strs("status", "changeset")), "400": rr("Not a decision"), "403": rr("Not allowed"), "404": rr("No such proposal of yours"), "409": rr("Decided already, or not the one shown")},
		map[string]any{"parameters": []any{convParam, map[string]any{"name": "action", "in": "path", "required": true, "schema": map[string]any{"type": "string", "enum": []any{"accept", "dismiss"}}}},
			"requestBody": jsonBody(strs("hash", "changeset"))}), "assistant")}
	paths["/api/v1/oidc/client-secret"] = map[string]any{"post": tagged(op("oidc_client_secret", "Store the identity provider's client secret on the node; returns the entry name for the provider object",
		map[string]any{"201": resp("Entry name", strs("client_secret_ref"))}, map[string]any{"requestBody": jsonBody(strs("secret"))}), "identity")}
	clusterStatus := map[string]any{"type": "object", "description": "Members with role and last apply report, leader, quorum, pending change, rollout, consensus numbers, local override"}
	cl := func(id, summary string, extra ...map[string]any) map[string]any {
		return tagged(op(id, summary, map[string]any{"200": resp("Cluster status", clusterStatus), "409": problem("Refused; the message says why.", nil)}, extra...), "cluster")
	}
	paths["/api/v1/cluster"] = map[string]any{"get": tagged(op("cluster_status", "The cluster as this member sees it", ok("Cluster status", clusterStatus)), "cluster")}
	paths["/api/v1/cluster/snapshot"] = map[string]any{"post": cl("cluster_snapshot", "Write the consensus state to a snapshot now, so that a backup made next holds it")}
	paths["/api/v1/ha/stonith"] = map[string]any{"post": tagged(op("ha_stonith", "Power this node's HA partner off through its fence device when it does not answer; keepalived asks when the node takes over",
		map[string]any{"200": resp("What was done", strs("result")), "502": problem("The fence device failed; the message says why.", nil)}), "cluster")}
	paths["/api/v1/search"] = map[string]any{"get": op("search", "Objects for the console's picker and palette: names, descriptions and identifying values; an address finds the networks around it, a network the objects in it; a typed literal comes back in canonical form",
		map[string]any{"200": resp("One group per readable source with its best matches and how many matched", map[string]any{"type": "object"})},
		map[string]any{"parameters": []any{
			map[string]any{"name": "q", "in": "query", "schema": map[string]any{"type": "string"}},
			map[string]any{"name": "sources", "in": "query", "required": true, "schema": map[string]any{"type": "string"}, "description": "Kinds or plurals, comma-separated"},
			map[string]any{"name": "limit", "in": "query", "schema": map[string]any{"type": "integer"}},
		}})}
	paths["/api/v1/policy-lookup"] = map[string]any{"get": tagged(op("policy_lookup", "Which filter rule a new connection meets first, from the model, with the rules before it that may match and a destination NAT it meets",
		map[string]any{"200": resp("The answer", map[string]any{"type": "object"}), "400": rr("Not addresses")},
		map[string]any{"parameters": []any{
			map[string]any{"name": "src", "in": "query", "required": true, "schema": map[string]any{"type": "string"}},
			map[string]any{"name": "dst", "in": "query", "required": true, "schema": map[string]any{"type": "string"}},
			map[string]any{"name": "port", "in": "query", "schema": map[string]any{"type": "integer"}},
			map[string]any{"name": "proto", "in": "query", "schema": map[string]any{"type": "string", "enum": []string{"tcp", "udp", "icmp", "icmpv6", "any"}}},
			map[string]any{"name": "direction", "in": "query", "schema": map[string]any{"type": "string", "enum": []string{"forward", "in", "out"}}},
			map[string]any{"name": "src_zone", "in": "query", "schema": map[string]any{"type": "string"}},
			map[string]any{"name": "dst_zone", "in": "query", "schema": map[string]any{"type": "string"}},
		}}), "firewall")}
	paths["/api/v1/services/catalog"] = map[string]any{"get": tagged(op("service_catalog", "The built-in service names by protocol and port, read-only",
		ok("Services", map[string]any{"type": "array", "items": obj(map[string]any{"proto": map[string]any{"type": "string"},
			"port": map[string]any{"type": "integer"}, "name": map[string]any{"type": "string"}, "encrypted": map[string]any{"type": "boolean"}}, "proto", "port", "name")})), "firewall")}
	paths["/api/v1/voucher-batches/{id}/codes"] = map[string]any{"get": tagged(op("voucher_codes", "A voucher batch's codes with their first use, for printing; needs access:write",
		map[string]any{"200": resp("Codes", map[string]any{"type": "array", "items": obj(map[string]any{"code": map[string]any{"type": "string"}, "first_use": map[string]any{"type": "string", "format": "date-time"}}, "code")}),
			"409": problem("Not available; the message says why.", nil)},
		map[string]any{"parameters": []any{map[string]any{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "string"}}}}), "access")}
	paths["/api/v1/fence-devices/{id}/status"] = map[string]any{"get": tagged(op("fence_device_status", "Ask a fence device for its node's power state, which checks its address and credentials",
		map[string]any{"200": resp("Power state", strs("power")), "502": problem("The device did not answer; the message says why.", nil)},
		map[string]any{"parameters": []any{map[string]any{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "string"}}}}), "cluster")}
	paths["/api/v1/flows/sites"] = map[string]any{"get": tagged(op("site_flows", "Connections seen at more than one member, with where, over which tunnel and path; query all=1 adds the rest",
		ok("Correlated connections", map[string]any{"type": "object"})), "cluster")}
	paths["/api/v1/users/{id}/credentials"] = map[string]any{"get": tagged(op("user_credentials", "Whether a local user has a password and a second factor",
		ok("Credentials", obj(map[string]any{"password": map[string]any{"type": "boolean"}, "mfa": map[string]any{"type": "boolean"}}, "password", "mfa"))), "identity")}
	paths["/api/v1/users/{id}/password"] = map[string]any{"post": tagged(op("user_password", "Set a local user's password (at least 10 characters); kept as a bcrypt hash in the replicated secret store",
		map[string]any{"204": map[string]any{"description": "Set"}, "422": problem("Refused; the message says why.", nil)},
		map[string]any{"requestBody": jsonBody(strs("password"))}), "identity")}
	paths["/api/v1/users/{id}/totp"] = map[string]any{
		"post": tagged(op("user_totp_enroll", "Give a local user a new second factor; the otpauth URI is returned once",
			map[string]any{"201": resp("Enrolled", obj(map[string]any{"otpauth": map[string]any{"type": "string"}}, "otpauth"))}), "identity"),
		"delete": tagged(op("user_totp_disable", "Remove a local user's second factor",
			map[string]any{"204": map[string]any{"description": "Removed"}}), "identity")}
	paths["/api/v1/dhcp/leases"] = map[string]any{"get": tagged(op("dhcp_leases", "The addresses this node's DHCP servers handed out, newest expiry first",
		ok("Leases", map[string]any{"type": "array", "items": map[string]any{"type": "object"}})), "services")}
	paths["/api/v1/cluster/init"] = map[string]any{"post": cl("cluster_init", "Make this node the first member of a new cluster; its model becomes the cluster's")}
	paths["/api/v1/cluster/join"] = map[string]any{"post": cl("cluster_join", "Make this node a member of the cluster a join token is for; the node has to be empty",
		map[string]any{"requestBody": jsonBody(strs("token"))})}
	paths["/api/v1/cluster/token"] = map[string]any{"post": tagged(op("cluster_token", "Issue a join token: good once, for a limited time",
		map[string]any{"201": resp("Token", obj(map[string]any{"token": map[string]any{"type": "string"}, "voter": map[string]any{"type": "boolean"},
			"expires_in_minutes": map[string]any{"type": "integer"}}, "token", "voter", "expires_in_minutes")), "409": problem("Refused.", nil)},
		map[string]any{"requestBody": jsonBody(obj(map[string]any{"ttl_minutes": map[string]any{"type": "integer"}, "voter": map[string]any{"type": "boolean"}}))}), "cluster")}
	paths["/api/v1/cluster/transfer"] = map[string]any{"post": cl("cluster_transfer", "Hand leadership to another voter")}
	paths["/api/v1/cluster/sign-ins/move"] = map[string]any{"post": cl("cluster_move_sign_ins", "Move the cluster's sign-ins to the leader without waiting for every member to run a build that keeps them so; audited")}
	paths["/api/v1/cluster/members/{id}"] = map[string]any{"parameters": []any{pr("id")},
		"delete": cl("cluster_remove_member", "Remove a member and revoke its certificate")}
	paths["/api/v1/cluster/members/{id}/{action}"] = map[string]any{"parameters": []any{pr("id"), pr("action")},
		"post": cl("cluster_member_action", "promote a member to voter or demote it")}
	paths["/api/v1/cluster/override"] = map[string]any{
		"post": tagged(op("cluster_override", "Change what runs on this member only while it is cut off; break-glass administrators only; the model is not touched",
			map[string]any{"200": resp("The override in force", map[string]any{"type": "object"}), "403": problem("Not a break-glass administrator.", nil)},
			map[string]any{"requestBody": jsonBody(obj(map[string]any{"reason": map[string]any{"type": "string"}, "ops": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "reason", "ops"))}), "cluster"),
		"delete": tagged(op("cluster_resolve_override", "End the local override; returns its changes for review",
			map[string]any{"200": resp("The override that was in force", map[string]any{"type": "object"}), "409": problem("No override is in force.", nil)}), "cluster"),
	}
	paths["/api/v1/audit"] = map[string]any{"get": tagged(op("audit", "The newest audit rows: logins, configuration changes, applies, rollbacks and privileged operations. Query: limit, op (prefix)",
		ok("Rows", map[string]any{"type": "array", "items": obj(map[string]any{"time": map[string]any{"type": "string", "format": "date-time"},
			"actor": map[string]any{"type": "string"}, "op": map[string]any{"type": "string"}, "detail": map[string]any{"type": "string"},
			"result": map[string]any{"type": "string"}, "peer_uid": map[string]any{"type": "integer"}}, "time", "actor", "op", "detail", "result")})), "identity")}
	paths["/api/v1/tokens"] = map[string]any{"post": tagged(op("create_token", "Create an API token for the caller with some of the caller's own permissions; the token is returned this one time",
		map[string]any{"201": resp("Token", obj(map[string]any{"id": map[string]any{"type": "string"}, "name": map[string]any{"type": "string"}, "token": map[string]any{"type": "string"},
			"permissions": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "expires_at": map[string]any{"type": "string", "format": "date-time"}}, "id", "name", "token", "permissions")),
			"403": problem("The token would carry a permission the caller does not hold.", nil)},
		map[string]any{"requestBody": jsonBody(obj(map[string]any{"name": map[string]any{"type": "string"}, "ttl_hours": map[string]any{"type": "integer"},
			"permissions": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "name", "permissions"))}), "identity")}
	// What a host brings with it (docs/decisions/0033-journeys.md, I4).
	paths["/api/v1/hosts/related"] = map[string]any{"post": op("host_related", "The objects a host brings with it: DNS records, reverse entries, a DHCP reservation, bound services, groups and a NAC endpoint, each with its consequence, defaults, conflicts and fixes; changes nothing",
		ok("Proposals", obj(map[string]any{"proposals": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "proposals")),
		map[string]any{"requestBody": jsonBody(obj(map[string]any{"id": map[string]any{"type": "string", "format": "uuid"}, "name": map[string]any{"type": "string"},
			"addresses": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "fqdns": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"mac": map[string]any{"type": "string"}}, "id", "name"))})}
	// The workflow editor's Try it (docs/decisions/0043-access-workflows-and-device-posture.md).
	paths["/api/v1/access-policies/try"] = map[string]any{"post": op("access_policy_try", "Runs an access policy's workflow, saved or not, for one person against the live model: which step passes, is skipped by its guard, is left for the person or an approver, or fails; changes nothing and makes no grant",
		ok("Evaluation", obj(map[string]any{"user": map[string]any{"type": "string"}, "source": map[string]any{"type": "string"}, "named": map[string]any{"type": "boolean"},
			"standing": map[string]any{"type": "boolean"}, "path": map[string]any{"type": "string"}, "evaluation": map[string]any{"type": "object"}}, "user", "source", "named", "standing", "path", "evaluation")),
		map[string]any{"requestBody": jsonBody(obj(map[string]any{"steps": map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"user": map[string]any{"type": "string", "format": "uuid"}, "mfa": map[string]any{"type": "boolean"}}, "steps", "user"))})}
	paths["/api/v1/hosts/{id}/release"] = map[string]any{"parameters": []any{pr("id")}, "get": op("host_release", "What deleting a host concerns: the objects derived from it, each with detach or delete as writes, and the references that block the delete",
		ok("Dependents", obj(map[string]any{"dependents": map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"blocking": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "dependents", "blocking")))}
	paths["/api/v1/consistency"] = map[string]any{"get": op("consistency", "Where the model disagrees with itself or with the network (records to nothing, copies of hosts, leases elsewhere, hosts unseen, shared addresses, NAC MACs, interfaces by name), as findings with fixes",
		ok("Findings", obj(map[string]any{"findings": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "findings")))}
	paths["/api/v1/changesets"] = map[string]any{
		"get": op("list_changesets", "List change sets", ok("Change sets", map[string]any{"type": "array", "items": map[string]any{"type": "object"}})),
		"post": op("create_changeset", "Create an empty change set", map[string]any{"201": resp("Change set", map[string]any{"type": "object"})},
			map[string]any{"requestBody": jsonBody(obj(map[string]any{"name": map[string]any{"type": "string"}}, "name"))}),
	}
	paths["/api/v1/changesets/{id}"] = map[string]any{"parameters": []any{pr("id")},
		"get":    op("get_changeset", "A change set with the diff it would produce now", map[string]any{"200": resp("Change set", obj(map[string]any{"changes": changes, "problem": map[string]any{"type": "string"}}, "changes")), "404": rr("NotFound")}),
		"delete": op("delete_changeset", "Discard a change set", map[string]any{"204": resp("Discarded", nil), "404": rr("NotFound")}),
	}
	paths["/api/v1/identity-bindings"] = map[string]any{"get": op("identity_bindings", "Who is at which address now: each binding's user, groups, device, source and confidence, the conflicting claims, and the WireGuard peers bound to nobody; ?address=, ?user=, ?group= and ?source= narrow it",
		ok("Identity bindings", obj(map[string]any{"bindings": map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"conflicts":     map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"unbound_peers": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "bindings", "conflicts", "unbound_peers")))}
	paths["/api/v1/rule-impact"] = map[string]any{"post": op("rule_impact", "A filter rule as an editor holds it against the connections of the last 24 hours: how many it meets as saved, would still meet, would newly meet, and where the others would go; nothing is committed",
		ok("Rule impact", obj(map[string]any{"source": map[string]any{"type": "string", "enum": []any{"flows_24h", "tracked_now"}},
			"checked": map[string]any{"type": "integer"}, "matched": map[string]any{"type": "integer"}, "still": map[string]any{"type": "integer"},
			"newly": map[string]any{"type": "integer"}, "falls": map[string]any{"type": "integer"},
			"falls_to": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "source", "checked", "matched", "still", "newly", "falls")),
		map[string]any{"requestBody": jsonBody(ref("FilterRule"))})}
	paths["/api/v1/impact"] = map[string]any{"post": op("impact", "Of the connections the node tracks now, those the change sets would stop and those they would let through; nothing is committed",
		ok("Impact", obj(map[string]any{"checked": map[string]any{"type": "integer"}, "stopped_total": map[string]any{"type": "integer"},
			"opened_total": map[string]any{"type": "integer"}, "stopped": map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"opened": map[string]any{"type": "array", "items": map[string]any{"type": "object"}}}, "checked", "stopped", "opened")),
		map[string]any{"requestBody": jsonBody(obj(map[string]any{"changesets": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "changesets"))})}
	syncAnswer := ok("Change set to review", obj(map[string]any{"changeset": map[string]any{"type": "string"},
		"instances": map[string]any{"type": "array", "items": obj(map[string]any{"id": map[string]any{"type": "string"}, "name": map[string]any{"type": "string"},
			"created": map[string]any{"type": "integer"}, "updated": map[string]any{"type": "integer"}, "deleted": map[string]any{"type": "integer"}}, "id", "name")}}, "changeset"))
	paths["/api/v1/policy-sets/{id}/sync"] = map[string]any{"parameters": []any{pr("id")},
		"post": op("sync_policy_set", "The changes that make the rules of every placement of a policy set what the set says, as a change set to review and apply; nothing is applied", syncAnswer, nil)}
	paths["/api/v1/policy-set-instances/{id}/sync"] = map[string]any{"parameters": []any{pr("id")},
		"post": op("sync_policy_set_instance", "The changes that make the rules of one placement what its set says, as a change set to review and apply", syncAnswer, nil)}
	paths["/api/v1/policy-set-instances/{id}/detach"] = map[string]any{"parameters": []any{pr("id")},
		"post": op("detach_policy_set_instance", "A change set that keeps a placement's rules as ordinary rules and removes the placement", syncAnswer, nil)}
	paths["/api/v1/zone-matrix"] = map[string]any{"get": op("zone_matrix", "For every pair of zones, and from every zone to the firewall, how much new traffic passes (all, some, none) and which rules decide it; the policy lookup's answer for any connection between them",
		ok("Zone matrix", obj(map[string]any{"cells": map[string]any{"type": "array", "items": obj(map[string]any{"from": map[string]any{"type": "string"}, "to": map[string]any{"type": "string"},
			"reach": map[string]any{"type": "string", "enum": []string{"all", "some", "none"}}, "verdict": map[string]any{"type": "string"}}, "from", "to", "reach", "verdict")}}, "cells")),
		map[string]any{"parameters": []any{map[string]any{"name": "site", "in": "query", "schema": map[string]any{"type": "string"}}, map[string]any{"name": "node", "in": "query", "schema": map[string]any{"type": "string"}}}})}
	paths["/api/v1/credentials/{id}/value"] = map[string]any{"parameters": []any{pr("id")},
		"put": op("set_credential_value", "Write a credential's value to the node's secret store; the credential records that it is set, when and by whom. The value is never sent back by any interface",
			map[string]any{"200": resp("The credential", map[string]any{"type": "object"}), "404": rr("NotFound"), "422": rr("Invalid")},
			map[string]any{"requestBody": jsonBody(obj(map[string]any{"value": map[string]any{"type": "string", "writeOnly": true}}, "value"))})}
	credTest := obj(map[string]any{"kind": map[string]any{"type": "string"}, "id": map[string]any{"type": "string"}, "name": map[string]any{"type": "string"},
		"ok": map[string]any{"type": "boolean"}, "error": map[string]any{"type": "string"}, "at": map[string]any{"type": "string", "format": "date-time"}}, "kind", "id", "name", "ok", "at")
	paths["/api/v1/credentials/{id}/test"] = map[string]any{"parameters": []any{pr("id")},
		"post": op("test_credential", "Try a credential for every object that uses it, the way that object does; needs the right to change credentials",
			map[string]any{"200": resp("Results", obj(map[string]any{"results": map[string]any{"type": "array", "items": credTest}}, "results")), "404": rr("NotFound")}, nil)}
	ddStr := map[string]any{"type": "string"}
	when := map[string]any{"type": "string", "format": "date-time"}
	ddnsStatus := obj(map[string]any{
		"role":    map[string]any{"type": "string", "enum": []string{"updates", "partner", "disabled", "no address"}},
		"current": str, "published": str, "answer": str,
		"class":      map[string]any{"type": "string", "enum": []string{"good", "nochg", "error", "stopped"}},
		"updated_at": when, "attempt_at": when, "next_try": when, "next_refresh": when, "differ_since": when,
		"failures": map[string]any{"type": "integer"}, "stopped": map[string]any{"type": "boolean"},
		"fingerprint": str, "warning": str, "error": str,
	}, "role", "fingerprint")
	paths["/api/v1/dynamic-dns/{id}/update"] = map[string]any{"parameters": []any{pr("id")},
		"post": op("dynamic_dns_update", "Update a dynamic DNS entry's names now, on this node, whatever is due; needs the action dynamic_dns.update on the entry and is audited. On an HA pair only the node that holds the addresses updates",
			map[string]any{"200": resp("The entry's state after the update; a refused update is an answer too", ddnsStatus), "404": rr("NotFound"),
				"409": rr("Conflict"), "422": rr("Invalid")}, nil)}
	paths["/api/v1/dynamic-dns/presets"] = map[string]any{"get": op("dynamic_dns_presets", "The providers that speak dyndns2 this node knows, with their update URLs (data: <storage>/dynamic-dns-presets.json replaces the shipped list)",
		ok("Presets", map[string]any{"type": "array", "items": obj(map[string]any{"id": ddStr, "label": ddStr, "server": ddStr, "note": ddStr}, "id", "label", "server")}), nil)}
	paths["/api/v1/credentials/status"] = map[string]any{"get": op("credential_status", "The last test of each credential, by credential id",
		ok("Last tests", map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "array", "items": credTest}}), nil)}
	paths["/api/v1/rulebase"] = map[string]any{"get": op("rulebase", "Every rule that decides traffic on this node, in the order the kernel evaluates it: the firewall defaults, the filter rules and what other objects add, each with its owner, its place around the filter rules and, when the kernel holds exactly this table, its counter",
		ok("Rule base", obj(map[string]any{"current": map[string]any{"type": "boolean"}, "policies": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}},
			"rows": map[string]any{"type": "array", "items": obj(map[string]any{"chain": map[string]any{"type": "string"}, "pos": map[string]any{"type": "integer"},
				"text": map[string]any{"type": "string"}, "comment": map[string]any{"type": "string"}, "action": map[string]any{"type": "string"},
				"place":   map[string]any{"type": "string", "enum": []string{"before", "rule", "after", "nat"}},
				"owner":   obj(map[string]any{"kind": map[string]any{"type": "string"}, "id": map[string]any{"type": "string"}, "name": map[string]any{"type": "string"}, "part": map[string]any{"type": "string"}}, "kind"),
				"packets": map[string]any{"type": "integer"}, "bytes": map[string]any{"type": "integer"}}, "chain", "pos", "text", "owner", "place")}}, "current", "policies", "rows")), nil)}
	paths["/api/v1/plan"] = map[string]any{"post": op("plan", "Combined diff and rendered output of several change sets, without committing",
		map[string]any{"200": resp("Plan", obj(map[string]any{"changes": changes, "rendered": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}}}, "changes", "rendered")),
			"409": rr("Conflict"), "422": rr("Invalid")}, map[string]any{"requestBody": sets})}
	paths["/api/v1/apply"] = map[string]any{
		"get":  op("apply_status", "The change waiting for confirmation, if any", ok("Status", obj(map[string]any{"pending": map[string]any{"oneOf": []any{ref("Pending"), map[string]any{"type": "null"}}}, "index": map[string]any{"type": "integer"}}, "index", "pending"))),
		"post": op("apply", "Commit and apply several change sets as one transaction", applied, map[string]any{"requestBody": sets}),
	}
	paths["/api/v1/apply/confirm"] = map[string]any{"post": op("confirm", "Keep the pending change", none, pendingIfMatch)}
	paths["/api/v1/apply/rollback"] = map[string]any{"post": op("rollback", "Take the pending change back now", none, pendingIfMatch,
		map[string]any{"requestBody": jsonBody(obj(map[string]any{"reason": map[string]any{"type": "string"}}))})}
	paths["/api/v1/history/verify"] = map[string]any{"get": op("verifyHistory", "Checks the hash chain of the configuration log",
		ok("The result", obj(map[string]any{"checked": map[string]any{"type": "integer"}, "broken_at": map[string]any{"type": "integer"},
			"intact": map[string]any{"type": "boolean"}}, "checked", "broken_at", "intact")), nil)}
	paths["/api/v1/history"] = map[string]any{"get": op("history", "Committed records, newest first, with before and after per object",
		ok("Records", map[string]any{"type": "array", "items": map[string]any{"type": "object"}}), map[string]any{"parameters": []any{
			map[string]any{"name": "before", "in": "query", "schema": map[string]any{"type": "integer"}},
			map[string]any{"name": "limit", "in": "query", "schema": map[string]any{"type": "integer"}}}})}
	paths["/api/v1/history/{index}/revert"] = map[string]any{
		"parameters": []any{map[string]any{"name": "index", "in": "path", "required": true, "schema": map[string]any{"type": "integer"}}},
		"post":       op("revert", "Undo one record through the normal apply path", applied)}
	paths["/api/v1/export"] = map[string]any{"get": op("export", "The whole model including secrets (backup); needs system:write", ok("Snapshot", map[string]any{"type": "object"}))}
	paths["/api/v1/import"] = map[string]any{"post": op("import", "Replace the model with a snapshot as one transaction; dry_run=1 only reports the diff", applied,
		map[string]any{"requestBody": jsonBody(map[string]any{"type": "object"}),
			"parameters": []any{map[string]any{"name": "dry_run", "in": "query", "schema": map[string]any{"type": "string"}}}})}

	return marshal(map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{"title": "Testudo configuration API", "version": "1",
			"description": "Derived from the structs in internal/model. Do not edit by hand."},
		"paths": paths,
		"components": map[string]any{"schemas": schemas, "responses": responses, "parameters": parameters,
			"securitySchemes": map[string]any{
				"deviceToken": map[string]any{"type": "http", "scheme": "bearer", "bearerFormat": "tmd_…",
					"description": "A paired phone's device token from /api/v1/mobile/token, good for fifteen minutes"},
				"consoleSession": map[string]any{"type": "apiKey", "in": "cookie", "name": "testudo_sid",
					"description": "A signed-in console session"}}},
	})
}

func obj(props map[string]any, required ...string) map[string]any {
	o := map[string]any{"type": "object", "properties": props}
	// No required list at all rather than null, which OpenAPI tools refuse.
	if len(required) > 0 {
		slices.Sort(required)
		o["required"] = required
	}
	return o
}

func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// The references endpoint's parameters and answer.
var (
	refDirection = map[string]any{"name": "direction", "in": "query", "schema": map[string]any{"type": "string", "enum": []string{"used_by", "uses"}}}
	refDepth     = map[string]any{"name": "depth", "in": "query", "schema": map[string]any{"type": "integer", "minimum": 1, "maximum": 3}}
	refItem      = obj(map[string]any{
		"kind": map[string]any{"type": "string"}, "id": map[string]any{"type": "string"}, "name": map[string]any{"type": "string"},
		"field": map[string]any{"type": "string"}, "role": map[string]any{"type": "string"}, "phrase": map[string]any{"type": "string"},
		"how": map[string]any{"type": "string", "enum": []string{"direct", "generated", "derived"}}, "via": map[string]any{"type": "string"},
		"depth": map[string]any{"type": "integer"}, "from": map[string]any{"type": "string"},
	}, "kind", "id", "how", "depth")
	refResponse = map[string]any{"description": "References", "content": map[string]any{"application/json": map[string]any{
		"schema": obj(map[string]any{"direction": map[string]any{"type": "string"}, "items": map[string]any{"type": "array", "items": refItem}}, "direction", "items")}}}
)
