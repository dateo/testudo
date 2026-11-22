package confstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/netip"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// How an object relates to another one.
const (
	// Direct: a reference field; it blocks deleting its target.
	Direct = "direct"
	// Generated: made with the other object (made_with).
	Generated = "generated"
	// Derived: computed from addresses; it warns on change, never blocks.
	Derived = "derived"
)

// Reference is one relation of an object, seen from it.
type Reference struct {
	Use
	// How: Direct, Generated or Derived.
	How string `json:"how"`
	// Via says what a derived relation comes from ("10.1.0.20 in
	// 10.1.0.0/24").
	Via string `json:"via,omitempty"`
	// Depth is how many steps away the object is (1: next to it); From is
	// the object it was reached through.
	Depth int    `json:"depth"`
	From  string `json:"from,omitempty"`
}

// reverse is the index of direct references by target id, built once per
// state (a state does not change once made).
func (s *State) reverse() map[string][]Use {
	if p := s.rev.Load(); p != nil {
		return *p
	}
	idx := map[string][]Use{}
	for _, info := range model.Kinds() {
		for _, e := range s.objects[info.Kind] {
			m := e.GetMeta()
			for _, r := range model.Refs(e) {
				idx[r.ID] = append(idx[r.ID], Use{Kind: e.Kind(), ID: m.ID, Name: m.Name, Field: r.Field, Role: r.Role})
			}
		}
	}
	for _, list := range idx {
		sort.Slice(list, func(i, j int) bool {
			return string(list[i].Kind)+list[i].Name+list[i].Field < string(list[j].Kind)+list[j].Name+list[j].Field
		})
	}
	s.rev.Store(&idx)
	return idx
}

// References lists what an object uses ("uses") or what uses it
// ("used_by"), up to depth steps away (1 to 3): direct references, objects
// made with it, and relations derived from addresses (what lies in an
// interface's or a zone's networks).
func (s *State) References(kind model.Kind, id, direction string, depth int) ([]Reference, error) {
	if s.peek(kind, id) == nil {
		return nil, fmt.Errorf("%s %s does not exist", kind, id)
	}
	if depth < 1 {
		depth = 1
	}
	if depth > 3 {
		depth = 3
	}
	seen := map[string]bool{id: true}
	var out []Reference
	frontier := []model.Entity{s.peek(kind, id)}
	for d := 1; d <= depth && len(frontier) > 0; d++ {
		var next []model.Entity
		for _, e := range frontier {
			for _, r := range s.neighbours(e, direction) {
				if seen[r.ID+"|"+r.Field] {
					continue
				}
				seen[r.ID+"|"+r.Field] = true
				r.Depth, r.From = d, e.GetMeta().ID
				out = append(out, r)
				if !seen[r.ID] {
					seen[r.ID] = true
					if o := s.peek(r.Kind, r.ID); o != nil {
						next = append(next, o)
					}
				}
			}
		}
		frontier = next
	}
	return out, nil
}

// neighbours are the relations one step from e.
func (s *State) neighbours(e model.Entity, direction string) []Reference {
	m := e.GetMeta()
	var out []Reference
	name := func(k model.Kind, id string) string {
		if o := s.peek(k, id); o != nil {
			return o.GetMeta().Name
		}
		return ""
	}
	if direction == "uses" {
		for _, r := range model.Refs(e) {
			k := s.Target(r)
			if k == "" {
				k = r.Target // dangling: still say what it should be
			}
			out = append(out, Reference{Use: Use{Kind: k, ID: r.ID, Name: name(k, r.ID), Field: r.Field, Role: r.Role}, How: Direct})
		}
		if w := m.MadeWith; w != nil {
			out = append(out, Reference{Use: Use{Kind: w.Kind, ID: w.ID, Name: name(w.Kind, w.ID), Field: "made_with"}, How: Generated})
		}
		// The interfaces and zones its addresses lie in.
		for _, a := range addressesOf(e) {
			for _, n := range s.networks() {
				if n.ID != m.ID && n.prefix.Contains(a.addr) {
					out = append(out, Reference{Use: Use{Kind: n.Kind, ID: n.ID, Name: n.Name, Field: a.field}, How: Derived,
						Via: fmt.Sprintf("%s in %s", a.addr, n.prefix)})
				}
			}
		}
		return out
	}
	for _, u := range s.reverse()[m.ID] {
		out = append(out, Reference{Use: u, How: Direct})
	}
	for _, info := range model.Kinds() {
		for _, o := range s.objects[info.Kind] {
			if w := o.GetMeta().MadeWith; w != nil && w.ID == m.ID {
				out = append(out, Reference{Use: Use{Kind: o.Kind(), ID: o.GetMeta().ID, Name: o.GetMeta().Name, Field: "made_with"}, How: Generated})
			}
		}
	}
	// What lies in its networks, when it has any.
	var mine []network
	for _, n := range s.networks() {
		if n.ID == m.ID {
			mine = append(mine, n)
		}
	}
	if len(mine) > 0 {
		for _, info := range model.Kinds() {
			for _, o := range s.objects[info.Kind] {
				if o.GetMeta().ID == m.ID || (o.Kind() == model.KindInterface && e.Kind() == model.KindZone) {
					continue
				}
				for _, a := range addressesOf(o) {
					for _, n := range mine {
						if n.prefix.Contains(a.addr) {
							out = append(out, Reference{Use: Use{Kind: o.Kind(), ID: o.GetMeta().ID, Name: o.GetMeta().Name, Field: a.field},
								How: Derived, Via: fmt.Sprintf("%s in %s", a.addr, n.prefix)})
							break
						}
					}
				}
			}
		}
	}
	return out
}

// network is a subnet an interface has, or a zone has through its
// interfaces.
type network struct {
	Kind     model.Kind
	ID, Name string
	prefix   netip.Prefix
}

func (s *State) networks() []network {
	var out []network
	for _, e := range s.objects[model.KindInterface] {
		i := e.(*model.Interface)
		for _, a := range i.Addresses {
			p, err := netip.ParsePrefix(a)
			if err != nil || p.Bits() == p.Addr().BitLen() {
				continue
			}
			out = append(out, network{Kind: model.KindInterface, ID: i.ID, Name: i.Name, prefix: p.Masked()})
			if z := i.Zone.ID; z != "" {
				out = append(out, network{Kind: model.KindZone, ID: z, Name: s.peekName(model.KindZone, z), prefix: p.Masked()})
			}
		}
	}
	return out
}

func (s *State) peekName(k model.Kind, id string) string {
	if o := s.peek(k, id); o != nil {
		return o.GetMeta().Name
	}
	return ""
}

type address struct {
	field string
	addr  netip.Addr
}

// addressesOf finds the addresses an object names: every string of a
// field validated as an address or a network (a network counts by its
// first address).
func addressesOf(e model.Entity) []address {
	var out []address
	var walk func(v reflect.Value, path string, isAddr bool)
	walk = func(v reflect.Value, path string, isAddr bool) {
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				walk(v.Elem(), path, isAddr)
			}
		case reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i), fmt.Sprintf("%s[%d]", path, i), isAddr)
			}
		case reflect.String:
			// A field validated as an address may hold a range or a port
			// too; any other counts when it is exactly an address or a
			// network (a DNS record's value).
			if isAddr {
				if a, ok := parseAddr(v.String()); ok {
					out = append(out, address{field: path, addr: a})
				}
			} else if a, ok := strictAddr(v.String()); ok {
				out = append(out, address{field: path, addr: a})
			}
		case reflect.Struct:
			t := v.Type()
			if t == reflect.TypeOf(model.Meta{}) {
				return
			}
			for i := 0; i < t.NumField(); i++ {
				f := t.Field(i)
				if !f.IsExported() {
					continue
				}
				p := path
				if !f.Anonymous {
					jn, _, _ := strings.Cut(f.Tag.Get("json"), ",")
					if p != "" {
						p += "."
					}
					p += jn
				}
				walk(v.Field(i), p, addrRule(f.Tag.Get("validate")))
			}
		}
	}
	walk(reflect.ValueOf(e).Elem(), "", false)
	return out
}

func addrRule(validate string) bool {
	for _, r := range []string{"cidr", "ip", "hostorip", "iprange", "hostport"} {
		for _, part := range strings.Split(validate, ",") {
			if part == r || strings.HasPrefix(part, r+"_") || strings.HasSuffix(part, "_"+r) {
				return true
			}
		}
	}
	return false
}

func parseAddr(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Addr().Unmap(), true
	}
	if a, err := netip.ParseAddr(s); err == nil {
		return a.Unmap(), true
	}
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}
	if lo, _, ok := strings.Cut(s, "-"); ok {
		if a, err := netip.ParseAddr(strings.TrimSpace(lo)); err == nil {
			return a.Unmap(), true
		}
	}
	return netip.Addr{}, false
}

func strictAddr(s string) (netip.Addr, bool) {
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Addr().Unmap(), true
	}
	if a, err := netip.ParseAddr(s); err == nil {
		return a.Unmap(), true
	}
	return netip.Addr{}, false
}

// Device is the device an interface reference names on one node: the
// device of the interface object as that node sees it (its overrides
// applied). A reference that still holds a device name, from before
// interfaces were referenced by id, is that name.
func (s *State) Device(id, siteID, nodeID string) string {
	e := s.peek(model.KindInterface, id)
	if e == nil {
		if isUUID(id) {
			return ""
		}
		return id
	}
	if eff, _, err := model.Effective(e, siteID, nodeID); err == nil {
		return eff.(*model.Interface).Device
	}
	return e.(*model.Interface).Device
}

// Devices resolves a list of interface references (Device).
func (s *State) Devices(refs []model.Ref[model.Interface], siteID, nodeID string) []string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		if d := s.Device(r.ID, siteID, nodeID); d != "" {
			out = append(out, d)
		}
	}
	return out
}

func isUUID(s string) bool {
	return len(s) == 36 && s[8] == '-' && s[13] == '-' && s[18] == '-' && s[23] == '-'
}

var ifaceRefType = reflect.TypeOf(model.Ref[model.Interface]{})

// ResolveDevices replaces, in a copy of an object a renderer works on,
// every interface reference by the device it names on the node, so a
// renderer reads ref.ID as a device name.
func (s *State) ResolveDevices(e model.Entity, siteID, nodeID string) {
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch {
		case v.Type() == ifaceRefType:
			if r := v.Addr().Interface().(*model.Ref[model.Interface]); r.ID != "" {
				r.ID = s.Device(r.ID, siteID, nodeID)
			}
		case v.Kind() == reflect.Pointer:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case v.Kind() == reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		case v.Kind() == reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		}
	}
	walk(reflect.ValueOf(e).Elem())
}

// typeInterfaceNames turns the interface references of e that still hold a
// device name (from a client or a configuration of before ADR 0008) into
// references to the interface object of that device in e's scope or the
// global one, and makes that object when there is none: one that only names
// the device, so nothing on it changes. It returns the objects it made.
// It is deterministic: a made object's id comes from its scope and device.
func (s *State) typeInterfaceNames(e model.Entity, index int64, actor string, now time.Time) ([]model.Entity, error) {
	scope := e.GetMeta().Scope
	if scope == "" {
		scope = model.ScopeGlobal
	}
	var made []model.Entity
	var err error
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch {
		case err != nil:
		case v.Type() == ifaceRefType:
			r := v.Addr().Interface().(*model.Ref[model.Interface])
			if r.ID == "" || isUUID(r.ID) || s.peek(model.KindInterface, r.ID) != nil {
				return
			}
			var i *model.Interface
			if i, err = s.interfaceFor(r.ID, scope, index, actor, now); err == nil {
				if i.Version == index && i.CreatedBy == actor && s.objects[model.KindInterface][i.ID] == nil {
					s.objects[model.KindInterface][i.ID] = i
					made = append(made, i)
				}
				r.ID = i.ID
			}
		case v.Kind() == reflect.Pointer:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case v.Kind() == reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		case v.Kind() == reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		}
	}
	walk(reflect.ValueOf(e).Elem())
	return made, err
}

// interfaceFor finds the interface object of a device for an object in
// scope (the same scope first, then the global one, then the only one of
// the device), or makes one.
func (s *State) interfaceFor(device string, scope model.Scope, index int64, actor string, now time.Time) (*model.Interface, error) {
	var global *model.Interface
	var all []*model.Interface
	for _, e := range s.objects[model.KindInterface] {
		i := e.(*model.Interface)
		if i.Device != device {
			continue
		}
		if i.Scope == scope {
			return i, nil
		}
		if i.Scope == model.ScopeGlobal || i.Scope == "" {
			global = i
		}
		all = append(all, i)
	}
	switch {
	case global != nil:
		return global, nil
	case len(all) == 1:
		// The one object of the device, wherever it is scoped.
		return all[0], nil
	}
	sum := sha256.Sum256([]byte("interface\x00" + string(scope) + "\x00" + device))
	sum[6] = sum[6]&0x0f | 0x40 // version 4
	sum[8] = sum[8]&0x3f | 0x80 // RFC 4122 variant
	h := hex.EncodeToString(sum[:16])
	id := h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
	name := device
	for _, e := range s.objects[model.KindInterface] {
		if e.GetMeta().Name == name {
			name = device + "-" + h[:6]
			break
		}
	}
	i := &model.Interface{Meta: model.Meta{ID: id, Name: name, Scope: scope, Version: index, CreatedAt: now, CreatedBy: actor, UpdatedAt: now, UpdatedBy: actor,
		Description: "Made when references to interfaces by name became typed; it only names the device."},
		Device: device, Enabled: true}
	return i, model.Validate(i)
}

// hasInterfaceNames reports an interface reference that still holds a
// device name.
func hasInterfaceNames(e model.Entity) bool {
	found := false
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch {
		case found:
		case v.Type() == ifaceRefType:
			id := v.Interface().(model.Ref[model.Interface]).ID
			found = id != "" && !isUUID(id)
		case v.Kind() == reflect.Pointer:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case v.Kind() == reflect.Slice:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		case v.Kind() == reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		}
	}
	walk(reflect.ValueOf(e).Elem())
	return found
}

// TypeInterfaceNames upgrades a model written before interfaces were
// referenced by id (ADR 0008): one change, by the actor "system", that
// touches every object still naming an interface by its device, which
// prepare turns into a reference to the interface object of that device
// (made when there is none). It returns how many objects it changed.
func (s *Store) TypeInterfaceNames(ctx context.Context) (int, error) {
	st := s.Current()
	var ops []Op
	for _, info := range model.Kinds() {
		for _, e := range st.objects[info.Kind] {
			if hasInterfaceNames(e) {
				ops = append(ops, Op{Type: OpUpdate, Kind: info.Kind, ID: e.GetMeta().ID, Object: mustJSON(e), IfMatch: e.GetMeta().Version})
			}
		}
	}
	if len(ops) == 0 {
		return 0, nil
	}
	sort.Slice(ops, func(i, j int) bool { return string(ops[i].Kind)+ops[i].ID < string(ops[j].Kind)+ops[j].ID })
	if _, err := s.Commit(ctx, "system", "interfaces named by their device become references to interface objects (ADR 0008)", ops); err != nil {
		return 0, err
	}
	return len(ops), nil
}

// Target is the kind of the object a reference points at: its own for a
// typed one, for an ObjRef the first of its kinds that has an object with
// its ID; empty when the object does not exist.
func (s *State) Target(r model.RefUse) model.Kind {
	if r.Target != "" {
		if s.peek(r.Target, r.ID) == nil {
			return ""
		}
		return r.Target
	}
	for _, k := range r.Kinds {
		if s.peek(k, r.ID) != nil {
			return k
		}
	}
	return ""
}
