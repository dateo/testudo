// Package identity turns a successful login into what the caller may do.
// Whatever proved who someone is (the local user store, the host's PAM
// stack, the OIDC provider, an API token), the answer to "what are they
// allowed" comes from one place: the users, groups and roles of the
// configuration model.
package identity

import (
	"errors"
	"github.com/dateo/testudo/internal/authz"
	"slices"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/perm"
)

// Where a login was proven.
const (
	SourceLocal  = "local"  // the built-in user store
	SourcePAM    = "pam"    // the host's PAM stack
	SourceOIDC   = "oidc"   // the identity provider
	SourceLDAP   = "ldap"   // an LDAP directory or Active Directory
	SourceRADIUS = "radius" // a RADIUS server
	SourceTACACS = "tacacs" // a TACACS+ server
	SourceSAML   = "saml"   // a SAML identity provider
	SourceToken  = "token"  // an API token
)

// BreakGlassGroup is the host group whose members are administrators no
// matter what the model says. It is how someone gets in when the identity
// provider is down or the model's users and roles are broken.
const BreakGlassGroup = "testudo-admin"

// The built-in roles. They exist as role objects in the model so they can
// be assigned like any other; the names are fixed.
const (
	RoleAdmin    = "admin"
	RoleOperator = "operator"
	RoleReadOnly = "read-only"
	RoleVPNUser  = "vpn-user"
	RoleApprover = "approver"
	// The roles of the permission catalogue (ADR P3).
	RoleFirewallEditor  = "firewall-editor"
	RoleNetworkEditor   = "network-editor"
	RoleSecurityAnalyst = "security-analyst"
	RoleNACOperator     = "nac-operator"
	RoleAuditor         = "auditor"
)

// BuiltinRoleNames lists the built-in roles in the order they are shown.
var BuiltinRoleNames = []string{RoleAdmin, RoleOperator, RoleFirewallEditor, RoleNetworkEditor, RoleSecurityAnalyst,
	RoleNACOperator, RoleAuditor, RoleApprover, RoleReadOnly, RoleVPNUser}

// IsBuiltinRole reports whether name is a built-in role: generated from
// the code, read-only in the model (copy it to change it).
func IsBuiltinRole(name string) bool {
	_, ok := BuiltinRoles[name]
	return ok
}

// BuiltinRoles maps the built-in role names to their permissions.
var BuiltinRoles = map[string][]string{
	RoleAdmin: {"*:write"},
	// Hosts, host groups, services and service groups are the operator's;
	// credentials (objects.credential) are not.
	RoleOperator: {"*:read", "firewall:write", "routing:write", "vpn:write", "loadbalancer:write",
		"interfaces:write", "access:write", "services:write", "discovery:write",
		"objects.host:*", "objects.host_group:*", "objects.service:*", "objects.service_group:*"},
	RoleReadOnly: {"*:read"},
	// An approver decides on access requests and reads the rest.
	RoleApprover: {"*:read", "access:write"},
	// A VPN user may use tunnels and published services, not the console.
	RoleVPNUser: {"self:read"},
	// Changes the firewall and the objects its rules use; like the
	// operator, not credentials (objects.credential).
	RoleFirewallEditor: {"*:read", "firewall:write",
		"objects.host:*", "objects.host_group:*", "objects.service:*", "objects.service_group:*"},
	// Changes interfaces, routing, VPN, services and load balancing.
	RoleNetworkEditor: {"*:read", "interfaces:write", "routing:write", "vpn:write", "services:write", "loadbalancer:write"},
	// Reads everything and investigates: captures, packet dumps, probes,
	// scans; changes nothing.
	RoleSecurityAnalyst: {"*:read", "firewall.*:capture.start", "firewall.*:tcpdump.start", "firewall.*:diagnose",
		"interfaces.*:diagnose", "discovery.*:scan.start"},
	// Runs network access: its policies and endpoints, re-authenticating
	// and quarantining devices.
	RoleNACOperator: {"*:read", "nac:write", "nac.*:nac.reauthenticate", "nac.*:nac.quarantine"},
	// Reads everything, personal data included, and changes nothing.
	RoleAuditor: {"*:read", "*:view.personal"},
}

func init() {
	// Exporting external data is part of reading it (ADR 0032, E9): every
	// built-in role that reads may; a role of one's own may leave it out.
	for name, perms := range BuiltinRoles {
		for _, p := range perms {
			if p == "*:read" || p == "*:write" {
				BuiltinRoles[name] = append(perms, "firewall.extdata:export")
				break
			}
		}
	}
}

var (
	// ErrDisabled: the model has the user, switched off.
	ErrDisabled = errors.New("the account is disabled")
	// ErrNoRole: the login is genuine but nothing gives it a role.
	ErrNoRole = errors.New("no role is assigned to this account")
)

// Principal is an authenticated caller.
type Principal struct {
	Name    string `json:"name"`
	Source  string `json:"source"`
	Subject string `json:"subject,omitempty"`
	// Groups holds the ids of the model groups the caller belongs to.
	Groups      []string `json:"groups,omitempty"`
	Permissions []string `json:"permissions"`
	// Roles names the roles the permissions come from, sorted, for people
	// to read (the console's header); they decide nothing.
	Roles []string `json:"roles,omitempty"`
	// BreakGlass is set when the permissions come from the host's
	// break-glass group and not from the model.
	BreakGlass bool `json:"break_glass,omitempty"`
	// NeedsMFA: the caller signs in with Testudo's one-time code, because
	// the sign-in settings or one of their roles require a second factor
	// and the settings let Testudo ask their source. Never for break-glass.
	NeedsMFA bool `json:"needs_mfa,omitempty"`
}

// Can reports whether the caller may read or write an area. Write implies
// read; the area "*" covers every area.
func (p Principal) Can(area, verb string) bool {
	a := "create"
	if verb == "read" {
		a = "view"
	}
	return authz.Decide(p.Permissions, authz.Request{Action: a, Resource: area + ".*"}, nil).Allow
}

// LegacyRole maps the permissions onto the four ranks the endpoints from
// before the model check: admin for everything, approver for someone who
// decides on access but does not manage the network, operator for anyone
// who may change something, viewer otherwise.
func (p Principal) LegacyRole() auth.Role {
	switch {
	case p.Can("*", "write"):
		return auth.RoleAdmin
	case p.Can("firewall", "write"):
		return auth.RoleOperator
	case p.Can("access", "write"):
		return auth.RoleApprover
	case len(p.Permissions) > 0 && anyWrite(p.Permissions):
		return auth.RoleOperator
	}
	return auth.RoleViewer
}

func anyWrite(perms []string) bool {
	for _, p := range perms {
		if strings.HasSuffix(p, ":write") {
			return true
		}
	}
	return false
}

// Login describes a login that was proven outside the model.
type Login struct {
	Source   string
	Username string
	// Subject is the provider's stable identifier (OIDC "sub").
	Subject string
	// Groups are the names the source reports: values of the provider's
	// groups claim, or the host groups of a PAM user.
	Groups []string
}

// UserFor is the user object a login is, or nil: found by subject for
// single sign-on once it is pinned, by name otherwise, and only among
// users of the same kind of source.
func UserFor(st *confstore.State, in Login) *model.User {
	if st == nil {
		return nil
	}
	want := UserSource(in.Source)
	var user *model.User
	for _, e := range st.List(model.KindUser) {
		u := e.(*model.User)
		if u.Source != want {
			continue
		}
		// Single sign-on (OIDC and SAML) matches by the provider's subject
		// once it is pinned (a remote user's name is made safe and may
		// differ from what the provider calls them, ADR I1).
		sso := in.Source == SourceOIDC || in.Source == SourceSAML
		bySubject := sso && u.Subject != "" && u.Subject == in.Subject
		// A user object without a subject is matched by name until the
		// first login; whoever maintains the object can pin the subject.
		byName := u.Username == in.Username && (!sso || u.Subject == "")
		if bySubject || byName {
			user = u
			if bySubject {
				break
			}
		}
	}
	return user
}

// Resolve decides what a proven login may do.
//
// The user object, if there is one, is found by subject for OIDC and by
// user name otherwise, and only among users of the same kind of source. Its
// roles and groups count, and so does every group whose claim value is one
// of the names the source reported. A login nothing gives a role to is
// refused: being known to the provider is not enough.
//
// With st == nil only the break-glass group can give access.
func Resolve(st *confstore.State, in Login) (Principal, error) {
	p := Principal{Name: in.Username, Source: in.Source, Subject: in.Subject}
	if in.Source == SourcePAM {
		for _, g := range in.Groups {
			if g == BreakGlassGroup {
				p.Permissions, p.BreakGlass, p.Roles = BuiltinRoles[RoleAdmin], true, []string{RoleAdmin}
				return p, nil
			}
		}
	}
	if st == nil {
		return p, ErrNoRole
	}
	user := UserFor(st, in)
	if user != nil && user.Disabled {
		return p, ErrDisabled
	}
	groups, roles := map[string]bool{}, map[string]bool{}
	if user != nil {
		for _, g := range user.Groups {
			groups[g.ID] = true
		}
		for _, r := range user.Roles {
			roles[r.ID] = true
		}
	}
	for _, id := range MappedGroups(st, in) {
		groups[id] = true
	}
	// Nested groups (ADR I2): a member of a group is a member of the
	// groups it is in.
	for _, id := range ExpandGroups(st, keys(groups)) {
		groups[id] = true
	}
	for _, e := range st.List(model.KindGroup) {
		g := e.(*model.Group)
		if groups[g.ID] {
			for _, r := range g.Roles {
				roles[r.ID] = true
			}
		}
	}
	perms := map[string]bool{}
	settings := SignInSettings(st)
	asked := settings.AsksAt(UserSource(in.Source))
	for id := range roles {
		if e, ok := st.Get(model.KindRole, id); ok {
			role := e.(*model.Role)
			p.Roles = append(p.Roles, role.Name)
			for _, perm := range role.Permissions {
				perms[perm] = true
			}
			p.NeedsMFA = p.NeedsMFA || (asked && role.RequireMFA)
		}
	}
	p.NeedsMFA = p.NeedsMFA || (asked && settings != nil && settings.RequireMFA)
	// The groups also without a role: the captive portal admits by group
	// people who may do nothing in the console.
	for g := range groups {
		p.Groups = append(p.Groups, g)
	}
	sort.Strings(p.Groups)
	sort.Strings(p.Roles)
	if len(perms) == 0 {
		return p, ErrNoRole
	}
	for perm := range perms {
		p.Permissions = append(p.Permissions, perm)
	}
	sort.Strings(p.Permissions)
	return p, nil
}

// SignInSettings returns the model's sign-in settings, or nil.
func SignInSettings(st *confstore.State) *model.SignInSettings {
	if st == nil {
		return nil
	}
	var out *model.SignInSettings
	for _, e := range st.List(model.KindSignInSettings) {
		if s := e.(*model.SignInSettings); out == nil || s.Name < out.Name {
			out = s
		}
	}
	return out
}

// UserSource names the identity source of a login as a user object (and
// the sign-in settings) name it: pam is host.
func UserSource(source string) string {
	switch source {
	case SourceOIDC, SourceLocal, SourceLDAP, SourceRADIUS, SourceTACACS, SourceSAML:
		return source
	}
	return "host"
}

// Cap returns the permissions of want that the holder of have also has, so
// nobody can hand out more than they hold.
func Cap(have Principal, want []string, siteOf perm.SiteOf) (granted []string, refused []string) {
	for _, w := range want {
		if authz.Within(have.Permissions, w, siteOf) {
			granted = append(granted, w)
		} else {
			refused = append(refused, w)
		}
	}
	return granted, refused
}

// MissingBuiltinRoles returns the built-in roles the model does not have
// yet, ready to be created.
func MissingBuiltinRoles(st *confstore.State) []*model.Role {
	have := map[string]bool{}
	for _, e := range st.List(model.KindRole) {
		have[e.GetMeta().Name] = true
	}
	var out []*model.Role
	for _, name := range BuiltinRoleNames {
		if !have[name] {
			out = append(out, &model.Role{Meta: model.Meta{Name: name, Description: "Built-in role"}, Permissions: BuiltinRoles[name]})
		}
	}
	return out
}

// OutdatedBuiltinRoles returns the built-in roles of the model whose
// permissions differ from the code's, set to the code's: the built-in roles
// are generated, and an update of Testudo brings their new permissions.
func OutdatedBuiltinRoles(st *confstore.State) []*model.Role {
	var out []*model.Role
	for _, e := range st.List(model.KindRole) {
		r := e.(*model.Role)
		want, ok := BuiltinRoles[r.Name]
		if !ok || slices.Equal(r.Permissions, want) {
			continue
		}
		c := *r
		c.Permissions = append([]string(nil), want...)
		out = append(out, &c)
	}
	return out
}

// sourceOf names the identity source of a login as group mappings name it.
func sourceOf(source string) string {
	switch source {
	case SourceOIDC:
		return "oidc"
	case SourceSAML:
		return "saml"
	case SourceLDAP:
		return "ldap"
	case SourceRADIUS:
		return "radius"
	case SourceTACACS:
		return "tacacs"
	}
	return source
}

// MappedGroups are the model's groups a login's reported groups map to
// (ADR I2: a group's mappings), by ID, sorted.
func MappedGroups(st *confstore.State, in Login) []string {
	if st == nil {
		return nil
	}
	var out []string
	for _, e := range st.List(model.KindGroup) {
		g := e.(*model.Group)
		for _, v := range in.Groups {
			if g.Maps(sourceOf(in.Source), v) {
				out = append(out, g.ID)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

// ExpandGroups adds to ids every group they are in, through member_of,
// however deep; a loop in the data is followed once (ADR I2).
func ExpandGroups(st *confstore.State, ids []string) []string {
	seen := map[string]bool{}
	var walk func(id string)
	walk = func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		if o, ok := st.Get(model.KindGroup, id); ok {
			for _, p := range o.(*model.Group).MemberOf {
				walk(p.ID)
			}
		}
	}
	for _, id := range ids {
		walk(id)
	}
	return keys(seen)
}

// UserGroups are all the groups a user is in: the model's, the ones its
// last sign-in mapped, and the groups those are in.
func UserGroups(st *confstore.State, u *model.User) []string {
	var ids []string
	for _, g := range u.Groups {
		ids = append(ids, g.ID)
	}
	for _, g := range u.MappedGroups {
		ids = append(ids, g.ID)
	}
	return ExpandGroups(st, ids)
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
