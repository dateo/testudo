// Package model is the single source of truth for everything the appliance
// can be configured to do. Every entity is a struct whose tags drive the wire
// format (json/yaml), validation (validate), the generated UI forms and
// OpenAPI schema (ui) and masking of secrets (secret).
//
// Nothing here talks to the kernel or to a daemon. Renderers elsewhere turn a
// consistent set of these objects into nftables, FRR, WireGuard and proxy
// configuration.
package model

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"
)

//go:generate go run ./gen

// SchemaVersion is the version of the wire format of the entities. Bump it
// together with a migration registered in internal/confstore whenever a
// change is not purely additive (a field renamed, removed or reinterpreted).
// Version 2: a firewall rule's sides are lists of matches (D6).
// Version 4: a firewall rule matches From and To blocks (ADR P2).
// Version 5: a group's claim becomes its mappings (ADR I2).
// Version 6: an SNMP profile's version is snmp_version (#46).
// Version 7: an access policy is a workflow of steps; resources are exclusive unless combinable (ADR 0043).
// Version 8: grants combine; a resource pauses standing access instead of being exclusive, a grant may wait without an end (ADR 0045).
// Version 9: the Guacamole fields of node settings become a remote gateway; a resource's broker_ref is its template (ADR 0046).
// Version 10: node settings lose their APNs key, team, topic and credential: nodes push through the relay (ADR 0042).
const SchemaVersion = 10

// Kind names an entity type on the wire, in URLs and in references.
type Kind string

// Scope says where an object applies: everywhere, at one site or on one node.
// The wire form is "global", "site:<uuid>" or "node:<uuid>".
type Scope string

const ScopeGlobal Scope = "global"

// SiteScope returns the scope of one site.
func SiteScope(id string) Scope { return Scope("site:" + id) }

// NodeScope returns the scope of one node.
func NodeScope(id string) Scope { return Scope("node:" + id) }

// Level is "global", "site" or "node"; Target is the site or node UUID (empty
// for global).
func (s Scope) Level() string {
	if s == "" || s == ScopeGlobal {
		return "global"
	}
	level, _, _ := strings.Cut(string(s), ":")
	return level
}

func (s Scope) Target() string {
	_, id, _ := strings.Cut(string(s), ":")
	return id
}

// Override replaces top-level fields of an object for one site or node.
type Override struct {
	Scope  Scope          `json:"scope" yaml:"scope" validate:"required,scope,ne=global" ui:"label=Applies to,widget=scope-picker,order=1" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The site or node where the values apply."`
	Values map[string]any `json:"values" yaml:"values" validate:"required,min=1" ui:"label=Values,widget=override-editor,order=2" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The fields replaced there and their values, by JSON name."`
}

// Meta is embedded in every entity.
type Meta struct {
	ID          string            `json:"id" yaml:"id" validate:"required,uuid4" ui:"label=ID,widget=readonly,group=Meta,order=900" sensitive:"none" perm:"field=meta" audit:"diff" ai:"read" format:"uuid" readonly:"true" generated:"server" doc:"The object's identifier (a UUID), stable for its whole life; references and kernel rules name it."`
	Name        string            `json:"name" yaml:"name" validate:"required,objname" ui:"label=Name,order=1,help=Unique per type; letters digits dot dash underscore" doc:"Unique per type; letters digits dot dash underscore." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Description string            `json:"description,omitempty" yaml:"description,omitempty" validate:"max=512" ui:"label=Description,widget=textarea,order=2" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Free text for people: what the object is for. Empty says nothing."`
	Version     int64             `json:"version" yaml:"version" validate:"min=0" ui:"label=Version,widget=readonly,group=Meta,order=901" sensitive:"none" perm:"field=meta" audit:"diff" ai:"read" unit:"none" readonly:"true" generated:"server" doc:"Counts the object's changes; a write must name the version it read (If-Match)."`
	CreatedAt   time.Time         `json:"created_at" yaml:"created_at" validate:"-" ui:"label=Created,widget=readonly,group=Meta,order=902" sensitive:"none" perm:"field=meta" audit:"diff" ai:"read" format:"datetime" readonly:"true" generated:"server" doc:"When the object was created; set by the server."`
	CreatedBy   string            `json:"created_by,omitempty" yaml:"created_by,omitempty" validate:"-" ui:"label=Created by,widget=readonly,group=Meta,order=903" sensitive:"none" perm:"field=meta" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"The person or process that created the object; set by the server."`
	UpdatedAt   time.Time         `json:"updated_at" yaml:"updated_at" validate:"-" ui:"label=Updated,widget=readonly,group=Meta,order=904" sensitive:"none" perm:"field=meta" audit:"diff" ai:"read" format:"datetime" readonly:"true" generated:"server" doc:"When the object last changed; set by the server."`
	UpdatedBy   string            `json:"updated_by,omitempty" yaml:"updated_by,omitempty" validate:"-" ui:"label=Updated by,widget=readonly,group=Meta,order=905" sensitive:"none" perm:"field=meta" audit:"diff" ai:"read" readonly:"true" generated:"server" doc:"The person or process that last changed the object; set by the server."`
	Labels      map[string]string `json:"labels,omitempty" yaml:"labels,omitempty" validate:"max=32,dive,keys,objname,endkeys,max=128" ui:"label=Labels,widget=key-value,group=Meta,order=906" sensitive:"none" perm:"field=meta" audit:"diff" ai:"read" doc:"Key and value pairs for grouping and filtering objects; Testudo itself reads none of them."`
	Scope       Scope             `json:"scope" yaml:"scope" validate:"required,scope" ui:"label=Scope,widget=scope-picker,group=Scope,order=800,help=global or one site or one node" doc:"Global or one site or one node." sensitive:"none" perm:"field=scope" audit:"diff" ai:"read"`
	Overrides   []Override        `json:"overrides,omitempty" yaml:"overrides,omitempty" validate:"dive" ui:"label=Overrides,widget=override-list,group=Scope,order=801" sensitive:"none" perm:"field=scope" audit:"diff" ai:"read" doc:"Values that replace the object's own fields at one site or node; empty means the same everywhere."`
	// MadeWith is the object this one was made with: the main object of a
	// wizard's result (its NAT rule owns the filter rule that lets the
	// traffic in), or what generated it. Empty for what people made.
	MadeWith *OwnerRef `json:"made_with,omitempty" yaml:"made_with,omitempty" validate:"omitempty" ui:"label=Made with,widget=readonly,group=Meta,order=907" doc:"MadeWith is the object this one was made with: the main object of a wizard's result (its NAT rule owns the filter rule that lets the traffic in), or what generated it. Empty for what people made." sensitive:"none" perm:"field=meta" audit:"diff" ai:"read" readonly:"true" generated:"server"`
}

// OwnerRef names an object of any kind.
type OwnerRef struct {
	Kind Kind   `json:"kind" yaml:"kind" validate:"required,max=64" ui:"label=Kind,order=1" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The kind of the object named, such as nat_rule."`
	ID   string `json:"id" yaml:"id" validate:"required,uuid4" ui:"label=ID,order=2" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"uuid" doc:"The identifier of the object named."`
}

// GetMeta gives generic code access to the embedded Meta.
func (m *Meta) GetMeta() *Meta { return m }

// Entity is implemented by a pointer to every model struct.
type Entity interface {
	Kind() Kind
	GetMeta() *Meta
}

// kinded is the constraint for reference targets: the struct type itself.
type kinded interface{ Kind() Kind }

// Ref is a typed reference to another object. It is stored by UUID, never by
// name, so renaming the target never breaks the referrer.
type Ref[T kinded] struct{ ID string }

// AnyRef is the non-generic view of a Ref, used by the reference index.
type AnyRef interface {
	TargetKind() Kind
	TargetID() string
}

func (r Ref[T]) TargetKind() Kind { var z T; return z.Kind() }
func (r Ref[T]) TargetID() string { return r.ID }
func (r Ref[T]) IsZero() bool     { return r.ID == "" }

// ObjRef refers to an object of one of several kinds by its UUID, which is
// unique across kinds; the field's ui tag lists the kinds it accepts
// (ref=host|host_group|alias). Stored like Ref, as the bare UUID, so a
// field that took one kind can take more without a migration.
type ObjRef struct{ ID string }

func (r ObjRef) TargetKind() Kind             { return "" }
func (r ObjRef) TargetID() string             { return r.ID }
func (r ObjRef) IsZero() bool                 { return r.ID == "" }
func (r ObjRef) MarshalJSON() ([]byte, error) { return json.Marshal(r.ID) }
func (r *ObjRef) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		r.ID = ""
		return nil
	}
	return json.Unmarshal(b, &r.ID)
}
func (r ObjRef) MarshalYAML() (any, error) { return r.ID, nil }
func (r *ObjRef) UnmarshalYAML(unmarshal func(any) error) error {
	return unmarshal(&r.ID)
}

// AliasObjs turns alias references into references of several kinds.
func AliasObjs(refs []Ref[Alias]) []ObjRef {
	out := make([]ObjRef, 0, len(refs))
	for _, r := range refs {
		out = append(out, ObjRef{ID: r.ID})
	}
	return out
}

// ObjIDs lists the IDs of references.
func ObjIDs(refs []ObjRef) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, r.ID)
	}
	return out
}

// IfaceNames are interface references that hold device names, as
// configurations written before interfaces were referenced by id hold
// them (confstore.State.Device reads them as the device).
func IfaceNames(names ...string) []Ref[Interface] {
	out := make([]Ref[Interface], 0, len(names))
	for _, n := range names {
		out = append(out, Ref[Interface]{ID: n})
	}
	return out
}

// IDs lists the IDs of references.
func IDs[T kinded](refs []Ref[T]) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, r.ID)
	}
	return out
}

func (r Ref[T]) MarshalJSON() ([]byte, error) { return json.Marshal(r.ID) }
func (r *Ref[T]) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		r.ID = ""
		return nil
	}
	return json.Unmarshal(b, &r.ID)
}
func (r Ref[T]) MarshalYAML() (any, error) { return r.ID, nil }
func (r *Ref[T]) UnmarshalYAML(unmarshal func(any) error) error {
	return unmarshal(&r.ID)
}

// KindInfo describes an entity type to the generators and the API.
type KindInfo struct {
	Kind   Kind
	Plural string // URL segment, e.g. "filter-rules"
	Title  string
	Menu   string // UI location, e.g. "firewall/rules"
	// Scopes lists the levels an object of this kind may have.
	Scopes []string
	New    func() Entity
	// Desc is the kind's descriptor (its KindDesc field, annotations.go).
	Desc Descriptor
}

var (
	allLevels = []string{"global", "site", "node"}
	nodeOnly  = []string{"node"}
	globalOny = []string{"global"}
	// globalOrSite: kinds a site may own but no single node.
	globalOrSite = []string{"global", "site"}
)

var registry []KindInfo

func register(plural, title, menu string, scopes []string, mk func() Entity) {
	d, _ := descriptorOf(reflect.TypeOf(mk()))
	registry = append(registry, KindInfo{
		Kind: mk().Kind(), Plural: plural, Title: title, Menu: menu, Scopes: scopes, New: mk, Desc: d,
	})
}

// Kinds returns every registered entity type in registration order.
func Kinds() []KindInfo { return append([]KindInfo(nil), registry...) }

// Lookup finds a kind by its name or its plural URL segment.
func Lookup(name string) (KindInfo, bool) {
	for _, k := range registry {
		if string(k.Kind) == name || k.Plural == name {
			return k, true
		}
	}
	return KindInfo{}, false
}

// Decode parses the JSON form of one object of the given kind. Unknown
// fields are rejected so a typo never silently drops configuration.
func Decode(kind Kind, data []byte) (Entity, error) {
	info, ok := Lookup(string(kind))
	if !ok {
		return nil, fmt.Errorf("model: unknown kind %q", kind)
	}
	e := info.New()
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(e); err != nil {
		return nil, fmt.Errorf("model: decode %s: %w", kind, err)
	}
	return e, nil
}

// Clone returns a deep copy.
func Clone(e Entity) Entity {
	b, err := json.Marshal(e)
	if err != nil {
		panic(fmt.Sprintf("model: clone %s: %v", e.Kind(), err))
	}
	c, err := Decode(e.Kind(), b)
	if err != nil {
		panic(fmt.Sprintf("model: clone %s: %v", e.Kind(), err))
	}
	return c
}
