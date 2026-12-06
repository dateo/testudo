// Package authz decides what a principal may do
// (docs/decisions/0031-annotations-and-permissions.md, P1 to P5 and Z1): one
// function, Decide, for every route, change, operational action and AI
// tool call.
//
// A permission is
//
//	<resource>:<action>[<field groups>]@<scope>
//
// for example "firewall.filter_rule:update[general,options]@site:<uuid>".
// The resource is a kind's descriptor perm ("firewall.filter_rule"), an
// area ("firewall.*") or everything ("*"); the action is view, create,
// update, delete, apply, confirm, rollback, view.personal, a kind's
// operational action (credential.use, scan.start, ...) or "*". Missing
// field groups mean all, a missing scope everywhere.
//
// The permissions of before, "<area>:read|write[@scope]", are a strict
// subset (P5): read is view of the area, write is view, create, update,
// delete, apply, confirm and rollback of the area; the operational actions
// an area's write brings are listed in legacyActions, and nothing else is.
package authz

import (
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/perm"
)

// Grant is one parsed permission.
type Grant struct {
	Resource string // "*", "firewall.*" or "firewall.filter_rule"
	Action   string // "*" or one action
	Groups   []string
	Scope    model.Scope // "" is everywhere
	// Raw is the permission the grant came from, for the audit and the
	// reasons the console shows.
	Raw string
}

// WriteActions are what an area's write permission of before allows on
// its objects.
var WriteActions = []string{"view", "create", "update", "delete", "apply", "confirm", "rollback"}

// legacyActions are the operational actions an area's write permission
// brings (P5): capture and packet dumps with firewall or interfaces,
// probes and diagnosis with those and routing, scans with discovery. A
// write of another area brings none.
var legacyActions = map[string][]string{
	"firewall":   {"capture.start", "tcpdump.start", "diagnose"},
	"interfaces": {"capture.start", "tcpdump.start", "diagnose"},
	"routing":    {"diagnose"},
	"discovery":  {"scan.start"},
	// Sending a dynamic DNS update now (ADR 0035).
	"services": {"dynamic_dns.update"},
}

var grantRe = regexp.MustCompile(`^(\*|[a-z][a-z_]*\.(\*|[a-z0-9_]+)):(\*|[a-z_]+(?:\.[a-z_]+)?)(\[([a-z0-9_]+(,[a-z0-9_]+)*)\])?(@((site|node):[0-9a-f-]{36}|tag:[a-z0-9_.-]+|owner|group:[0-9a-f-]{36}|section:[0-9a-f-]{36},[0-9a-f-]{36}))?$`)

// Valid reports whether s is a permission in either form.
func Valid(s string) bool {
	_, ok := parse(s)
	return ok
}

// parse turns one permission into grants (a permission of before can be
// several).
// SplitAreas are the areas the system area of before was split into
// (QP1): identity (users, groups, roles, tokens, identity providers),
// certificates, node settings and log export. "system:read|write" keeps
// reaching all of them; "iam:write" reaches identity only.
var SplitAreas = map[string][]string{"system": {"system", "iam", "pki", "settings", "logging"}}

func parse(s string) ([]Grant, bool) {
	if p, ok := perm.Parse(s); ok {
		if p.Area == "*" {
			if p.Verb == "read" {
				return []Grant{{Resource: "*", Action: "view", Scope: p.Scope, Raw: s}, {Resource: "*", Action: "view.personal", Scope: p.Scope, Raw: s}}, true
			}
			return []Grant{{Resource: "*", Action: "*", Scope: p.Scope, Raw: s}}, true
		}
		areas := SplitAreas[p.Area]
		if areas == nil {
			areas = []string{p.Area}
		}
		var out []Grant
		for _, area := range areas {
			res := area + ".*"
			if p.Verb == "read" {
				// A read of before showed personal data: it still does.
				out = append(out, Grant{Resource: res, Action: "view", Scope: p.Scope, Raw: s},
					Grant{Resource: res, Action: "view.personal", Scope: p.Scope, Raw: s})
				continue
			}
			// An area's write settles anyone's pending change of the area
			// (confirm.any, rollback.any), not of other areas.
			for _, a := range append(WriteActions, "view.personal", "confirm.any", "rollback.any") {
				out = append(out, Grant{Resource: res, Action: a, Scope: p.Scope, Raw: s})
			}
			for _, a := range legacyActions[area] {
				out = append(out, Grant{Resource: res, Action: a, Scope: p.Scope, Raw: s})
			}
		}
		return out, true
	}
	m := grantRe.FindStringSubmatch(s)
	if m == nil {
		return nil, false
	}
	g := Grant{Resource: m[1], Action: m[3], Raw: s}
	if m[5] != "" {
		g.Groups = strings.Split(m[5], ",")
	}
	if m[7] != "" {
		g.Scope = model.Scope(strings.TrimPrefix(m[7], "@"))
	}
	return []Grant{g}, true
}

// Expand parses a principal's permissions; malformed ones grant nothing.
func Expand(perms []string) []Grant {
	var out []Grant
	for _, s := range perms {
		if g, ok := parse(s); ok {
			out = append(out, g...)
		}
	}
	return out
}

// Request is what a principal wants to do.
type Request struct {
	Action   string
	Resource string // a kind's descriptor perm, or an area for routes that are not about objects ("system.*")
	// Groups are the field groups an update changes; empty for anything
	// else.
	Groups []string
	// Scope is the object's scope; "" for what is not an object of the
	// model, which needs a permission without a scope.
	Scope model.Scope
	// Anywhere asks whether the principal may do it to some objects,
	// perhaps only those of one site or node (a list that is filtered).
	Anywhere bool
	// Object is the object asked about (the new one for a create or an
	// update, the current one for a delete), for the scopes that look at
	// it: tag:<name>, owner, group:<host group>, section:<from>,<to>.
	Object model.Entity
	// Principal is the name of who asks, for the owner scope.
	Principal string
	// MemberOf reports whether the object is in a host group (nested
	// groups count), for the group scope; nil is never.
	MemberOf func(groupID string, obj model.Entity) bool
}

// Decision is the answer: allowed or not, the permission that decided it,
// and, when denied, what would allow it.
type Decision struct {
	Allow      bool   `json:"allow"`
	Permission string `json:"permission,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// Decide decides a request for a principal holding perms. siteOf finds a
// node's site (a site's permission reaches its nodes' objects).
func Decide(perms []string, r Request, siteOf perm.SiteOf) Decision {
	for _, g := range Expand(perms) {
		if !resourceMatches(g.Resource, r.Resource) || !(g.Action == "*" || g.Action == r.Action) {
			continue
		}
		if len(g.Groups) > 0 && !subset(r.Groups, g.Groups) {
			continue
		}
		if !scopeMatches(g.Scope, r, siteOf) {
			continue
		}
		return Decision{Allow: true, Permission: g.Raw}
	}
	need := r.Resource + ":" + r.Action
	if len(r.Groups) > 0 {
		need += "[" + strings.Join(r.Groups, ",") + "]"
	}
	if r.Scope != "" && r.Scope != model.ScopeGlobal && !r.Anywhere {
		need += "@" + string(r.Scope)
	}
	return Decision{Reason: "needs " + need}
}

func resourceMatches(grant, want string) bool {
	switch {
	case grant == "*" || grant == want:
		return true
	case strings.HasSuffix(grant, ".*"):
		area := strings.TrimSuffix(grant, ".*")
		return strings.HasPrefix(want, area+".")
	}
	return false
}

func subset(want, have []string) bool {
	if len(want) == 0 {
		// A request that names no groups (create, delete, an update that
		// changes nothing) needs a grant for every group.
		return false
	}
	for _, w := range want {
		if !slices.Contains(have, w) {
			return false
		}
	}
	return true
}

// scopeMatches applies perm's rules: a grant without a scope reaches
// everything; one for a site reaches the site's and its nodes' objects;
// a view also reaches what everyone shares and a node's own site.
func scopeMatches(scope model.Scope, r Request, siteOf perm.SiteOf) bool {
	if scope == "" || r.Anywhere {
		return true
	}
	if ok, object := objectScope(scope, r); object {
		return ok
	}
	obj := r.Scope
	if obj == "" {
		// Not an object of the model: only an unlimited grant.
		return false
	}
	verb := "write"
	if r.Action == "view" {
		verb = "read"
	}
	// perm.HasAt holds the scope rules; it is asked with one permission.
	return perm.HasAt([]string{"x:" + verb + "@" + string(scope)}, "x", verb, obj, siteOf)
}

// Within reports whether every grant of want is covered by have: a
// token or a role handed on is never wider than its maker (P4).
func Within(have []string, want string, siteOf perm.SiteOf) bool {
	gs, ok := parse(want)
	if !ok {
		return false
	}
	hs := Expand(have)
	for _, g := range gs {
		if !covers(hs, g, siteOf) {
			return false
		}
	}
	return true
}

// covers reports whether some grant of have is at least as wide as g.
func covers(have []Grant, g Grant, siteOf perm.SiteOf) bool {
	for _, h := range have {
		if !resourceCovers(h.Resource, g.Resource) || !(h.Action == "*" || h.Action == g.Action) {
			continue
		}
		if len(h.Groups) > 0 && (len(g.Groups) == 0 || !subset(g.Groups, h.Groups)) {
			continue
		}
		if h.Scope != "" {
			if g.Scope == "" {
				continue
			}
			if isObjectScope(h.Scope) || isObjectScope(g.Scope) {
				if h.Scope != g.Scope {
					continue
				}
				return true
			}
			verb := "write"
			if g.Action == "view" {
				verb = "read"
			}
			if h.Scope != g.Scope && !perm.HasAt([]string{"x:" + verb + "@" + string(h.Scope)}, "x", verb, g.Scope, siteOf) {
				continue
			}
		}
		return true
	}
	return false
}

func resourceCovers(have, want string) bool {
	switch {
	case have == "*" || have == want:
		return true
	case strings.HasSuffix(have, ".*"):
		area := strings.TrimSuffix(have, ".*")
		return strings.HasPrefix(want, area+".") || want == have
	}
	return false
}

// objectScope decides the scopes that look at the object (P2). object is
// false for the site and node scopes, which look at its scope.
func objectScope(scope model.Scope, r Request) (ok, object bool) {
	sc := string(scope)
	kind, arg, _ := strings.Cut(sc, ":")
	switch {
	case sc == "owner":
		if r.Object == nil {
			return false, true
		}
		// What is being made is the maker's own.
		if r.Action == "create" {
			return true, true
		}
		return r.Object.GetMeta().CreatedBy == r.Principal && r.Principal != "", true
	case kind == "tag":
		return r.Object != nil && hasTag(r.Object, arg), true
	case kind == "group":
		return r.Object != nil && r.MemberOf != nil && r.MemberOf(arg, r.Object), true
	case kind == "section":
		from, to, _ := strings.Cut(arg, ",")
		rule, isRule := r.Object.(*model.FilterRule)
		if !isRule {
			return false, true
		}
		return refIn(rule.FromZones, from) && refIn(rule.ToZones, to), true
	}
	return false, false
}

// hasTag reports whether an object carries a tag: in its tags field, or
// as a label key.
func hasTag(e model.Entity, tag string) bool {
	if _, ok := e.GetMeta().Labels[tag]; ok {
		return true
	}
	v := reflect.ValueOf(e)
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return false
	}
	f := v.FieldByName("Tags")
	if !f.IsValid() || f.Kind() != reflect.Slice || f.Type().Elem().Kind() != reflect.String {
		return false
	}
	for i := 0; i < f.Len(); i++ {
		if f.Index(i).String() == tag {
			return true
		}
	}
	return false
}

func refIn(refs []model.Ref[model.Zone], id string) bool {
	for _, z := range refs {
		if z.ID == id {
			return true
		}
	}
	return false
}

func isObjectScope(s model.Scope) bool {
	k, _, _ := strings.Cut(string(s), ":")
	return s == "owner" || k == "tag" || k == "group" || k == "section"
}

// ReadsAudit reports whether perms read the audit and identity logs: who
// signed in from where, who changed what. They name people, so an
// administrator or an auditor reads them, not every reader. A plain read
// (*:read, system:read) carries view.personal for the objects it shows;
// here that does not count: the right must be given as such
// (*:view.personal, system.*:view.personal, as the auditor role does) or
// come with write on the system.
func ReadsAudit(perms []string) bool {
	for _, p := range perms {
		if pp, ok := perm.Parse(p); ok && pp.Verb == "read" {
			continue
		}
		if Decide([]string{p}, Request{Action: "view.personal", Resource: "system.audit"}, nil).Allow {
			return true
		}
	}
	return false
}
