package confapi

import (
	"bytes"
	"encoding/json"
	"sort"
	"strings"
	"sync"

	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// Field groups (docs/decisions/0031-annotations-and-permissions.md, P1 and Z2): an
// update needs a permission for every group of fields it changes. A
// top-level field's group is its perm:"field=..." tag; what is nested in
// it goes with it.

var (
	groupsOnce sync.Once
	fieldGroup map[model.Kind]map[string]string // kind -> top-level JSON name -> group
	kindGroups map[model.Kind][]string
)

// The fields the server keeps up to date on every write; they change
// nothing a principal decides.
var bookkeeping = map[string]bool{"version": true, "created_at": true, "created_by": true, "updated_at": true, "updated_by": true}

func loadGroups() {
	fieldGroup, kindGroups = map[model.Kind]map[string]string{}, map[model.Kind][]string{}
	for _, a := range model.Annotations() {
		top := strings.TrimPrefix(a.Path, "meta.")
		if strings.Contains(top, ".") {
			continue
		}
		m := fieldGroup[a.Kind]
		if m == nil {
			m = map[string]string{}
			fieldGroup[a.Kind] = m
		}
		m[top] = a.Note.PermGroup
	}
	for k, m := range fieldGroup {
		set := map[string]bool{}
		for _, g := range m {
			set[g] = true
		}
		for g := range set {
			kindGroups[k] = append(kindGroups[k], g)
		}
		sort.Strings(kindGroups[k])
	}
}

// groupsOf lists a kind's field groups.
func groupsOf(k model.Kind) []string {
	groupsOnce.Do(loadGroups)
	return kindGroups[k]
}

// changedGroups lists the field groups an update from cur to next
// changes; an unreadable object counts as changing every group.
func changedGroups(k model.Kind, cur, next model.Entity) []string {
	groupsOnce.Do(loadGroups)
	if cur == nil || next == nil {
		return kindGroups[k]
	}
	var a, b map[string]json.RawMessage
	ja, _ := json.Marshal(cur)
	jb, _ := json.Marshal(next)
	if json.Unmarshal(ja, &a) != nil || json.Unmarshal(jb, &b) != nil {
		return kindGroups[k]
	}
	set := map[string]bool{}
	for name := range a {
		if _, ok := b[name]; !ok {
			b[name] = nil
		}
	}
	for name, vb := range b {
		if bookkeeping[name] || bytes.Equal(a[name], vb) {
			continue
		}
		g := fieldGroup[k][name]
		if g == "" {
			g = "general"
		}
		set[g] = true
	}
	var out []string
	for g := range set {
		out = append(out, g)
	}
	sort.Strings(out)
	if len(out) == 0 {
		// Nothing changes: the smallest change there is still needs one
		// group, the general one.
		out = []string{"general"}
	}
	return out
}

// mayView: may the identity see this object of the kind, by the kind's
// resource (a permission may name one kind: "iam.user:view").
func (i Identity) mayView(st *confstore.State, info model.KindInfo, scope model.Scope, obj ...model.Entity) bool {
	if scope == "" {
		scope = model.ScopeGlobal
	}
	r := authz.Request{Action: "view", Resource: info.Desc.Perm, Scope: scope, Principal: i.Name, MemberOf: memberOf(st)}
	if len(obj) > 0 {
		r.Object = obj[0]
	}
	return authz.Decide(i.Permissions, r, SiteOf(st)).Allow
}

// memberOf answers whether an object is in a host group, nested groups
// included, in st (the group scope of internal/authz).
func memberOf(st *confstore.State) func(string, model.Entity) bool {
	return func(groupID string, obj model.Entity) bool {
		if st == nil || obj == nil {
			return false
		}
		seen := map[string]bool{}
		var in func(id string) bool
		in = func(id string) bool {
			if seen[id] {
				return false
			}
			seen[id] = true
			e, ok := st.Get(model.KindHostGroup, id)
			if !ok {
				return false
			}
			for _, m := range e.(*model.HostGroup).Members {
				if m.ID == obj.GetMeta().ID || in(m.ID) {
					return true
				}
			}
			return false
		}
		return in(groupID)
	}
}

// visible: may the identity see the object a reference names, decided on
// the object itself (ADR Z1: references are filtered per object). A name
// of a kind the model does not have, or of an object that is gone, shows.
func (s *Server) visible(id Identity, st *confstore.State, kind model.Kind, objID string) bool {
	info, ok := model.Lookup(string(kind))
	if !ok {
		return true
	}
	e, ok := st.Get(kind, objID)
	if !ok {
		return id.mayKindAnywhere(info, "read")
	}
	return id.mayView(st, info, e.GetMeta().Scope, e)
}
