// Package personas loads the QA personas of
// docs/development/testing/personas.md into a model store: the fixture
// world's sites, the built-in roles, the personas' own roles and one user
// object per persona that signs in. Tests and manual QA use these accounts,
// never an ad-hoc admin.
package personas

import (
	"context"
	"testing"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
)

// The fixture world's sites.
const (
	SiteBerlin  = "berlin-hq"
	SiteHamburg = "hamburg-branch"
	SiteAcme    = "customer-acme"
)

// Group says how a persona meets Testudo.
type Group string

const (
	Console Group = "console" // signs in to the Web UI, TUI or API
	Network Group = "network" // never signs in; uses the network
	Edge    Group = "edge"    // tests a boundary
)

// Persona is one fixed test identity.
type Persona struct {
	ID       string // P01..P21, as in personas.md
	Name     string
	JobTitle string
	Group    Group
	// Source is the user object's identity source; empty when the persona
	// has no user object.
	Source string
	Roles  []string // role names, built-in or of the fixture
	// Disabled marks the leaver's account.
	Disabled bool
	// Login is how the persona signs in; a zero Source means never.
	Login identity.Login
}

// Username is the persona's account name, or "" without one.
func (p Persona) Username() string { return p.Login.Username }

// All are the personas in the order of personas.md.
var All = []Persona{
	{ID: "P01", Name: "Ada Brandt", JobTitle: "Head of IT Infrastructure", Group: Console,
		Source: "local", Roles: []string{identity.RoleAdmin}, Login: identity.Login{Source: identity.SourceLocal, Username: "ada"}},
	{ID: "P02", Name: "Olivia Kaya", JobTitle: "Senior Network Engineer (on call)", Group: Console,
		Source: "oidc", Roles: []string{identity.RoleOperator}, Login: identity.Login{Source: identity.SourceOIDC, Username: "olivia", Subject: "sub-olivia"}},
	{ID: "P03", Name: "Felix Neumann", JobTitle: "Firewall Administrator", Group: Console,
		Source: "oidc", Roles: []string{identity.RoleFirewallEditor}, Login: identity.Login{Source: identity.SourceOIDC, Username: "felix", Subject: "sub-felix"}},
	{ID: "P04", Name: "Nora Petrov", JobTitle: "Network Engineer, WAN and VPN", Group: Console,
		Source: "oidc", Roles: []string{identity.RoleNetworkEditor}, Login: identity.Login{Source: identity.SourceOIDC, Username: "nora", Subject: "sub-nora"}},
	{ID: "P05", Name: "Sam Ortiz", JobTitle: "Branch IT Technician", Group: Console,
		Source: "local", Roles: []string{RoleOperatorHamburg}, Login: identity.Login{Source: identity.SourceLocal, Username: "sam"}},
	{ID: "P06", Name: "Marco Silva", JobTitle: "MSP Service Engineer", Group: Console,
		Source: "local", Roles: []string{RoleMSPEngineer}, Login: identity.Login{Source: identity.SourceLocal, Username: "marco"}},
	{ID: "P07", Name: "Priya Nair", JobTitle: "Information Security Officer", Group: Console,
		Source: "oidc", Roles: []string{identity.RoleApprover}, Login: identity.Login{Source: identity.SourceOIDC, Username: "priya", Subject: "sub-priya"}},
	{ID: "P08", Name: "Jonas Weber", JobTitle: "SOC Security Analyst", Group: Console,
		Source: "oidc", Roles: []string{identity.RoleSecurityAnalyst}, Login: identity.Login{Source: identity.SourceOIDC, Username: "jonas", Subject: "sub-jonas"}},
	{ID: "P09", Name: "Lena Hoffmann", JobTitle: "IT Service Desk Agent", Group: Console,
		Source: "host", Roles: []string{identity.RoleNACOperator}, Login: identity.Login{Source: identity.SourcePAM, Username: "lena", Groups: []string{"users"}}},
	{ID: "P10", Name: "Rita Lange", JobTitle: "NOC Analyst", Group: Console,
		Source: "oidc", Roles: []string{identity.RoleReadOnly}, Login: identity.Login{Source: identity.SourceOIDC, Username: "rita", Subject: "sub-rita"}},
	{ID: "P11", Name: "Aaron Klein", JobTitle: "External Compliance Auditor", Group: Console,
		Source: "local", Roles: []string{identity.RoleAuditor}, Login: identity.Login{Source: identity.SourceLocal, Username: "aaron"}},
	{ID: "P12", Name: "Hannah Vogel", JobTitle: "Receptionist", Group: Console,
		Source: "local", Roles: []string{RoleFrontDesk}, Login: identity.Login{Source: identity.SourceLocal, Username: "hannah"}},
	{ID: "P13", Name: "Emma Schulz", JobTitle: "Accountant (office user)", Group: Network,
		Login: identity.Login{Source: identity.SourceLDAP, Username: "emma", Groups: []string{"accounting"}}},
	{ID: "P14", Name: "Victor Hahn", JobTitle: "Field Sales Manager (remote)", Group: Network,
		Source: "oidc", Roles: []string{identity.RoleVPNUser}, Login: identity.Login{Source: identity.SourceOIDC, Username: "victor", Subject: "sub-victor"}},
	{ID: "P15", Name: "Dana Fischer", JobTitle: "External Database Contractor", Group: Network,
		Source: "local", Roles: []string{identity.RoleVPNUser}, Login: identity.Login{Source: identity.SourceLocal, Username: "dana"}},
	{ID: "P16", Name: "Gina Morales", JobTitle: "Visitor", Group: Network},
	{ID: "P17", Name: "Tom Richter", JobTitle: "Facility Manager (IoT devices)", Group: Network},
	{ID: "P18", Name: "Kai Brenner", JobTitle: "Linux System Administrator", Group: Edge,
		Login: identity.Login{Source: identity.SourcePAM, Username: "kai", Groups: []string{"adm", identity.BreakGlassGroup}}},
	{ID: "P19", Name: "ci-deploy", JobTitle: "CI pipeline (machine)", Group: Edge},
	{ID: "P20", Name: "Ben Krüger", JobTitle: "Former employee (leaver)", Group: Edge,
		Source: "oidc", Roles: []string{identity.RoleOperator}, Disabled: true, Login: identity.Login{Source: identity.SourceOIDC, Username: "ben", Subject: "sub-ben"}},
	{ID: "P21", Name: "Mallory", JobTitle: "Attacker", Group: Edge,
		Login: identity.Login{Source: identity.SourceOIDC, Username: "mallory", Subject: "sub-mallory", Groups: []string{"admins"}}},
}

// The fixture's own roles.
const (
	RoleOperatorHamburg = "operator-hamburg"
	RoleMSPEngineer     = "msp-engineer"
	RoleFrontDesk       = "front-desk"
)

// OwnRoles are the fixture's roles, given the sites' IDs by name.
func OwnRoles(site map[string]string) []*model.Role {
	at := func(name string) string { return "@site:" + site[name] }
	var hamburg []string
	for _, p := range identity.BuiltinRoles[identity.RoleOperator] {
		hamburg = append(hamburg, p+at(SiteHamburg))
	}
	return []*model.Role{
		{Meta: model.Meta{Name: RoleOperatorHamburg, Description: "QA persona P05: operator of the Hamburg branch"},
			Permissions: hamburg, RequireMFA: true},
		{Meta: model.Meta{Name: RoleMSPEngineer, Description: "QA persona P06: the MSP's engineer for customer-acme"},
			Permissions: []string{
				"*:read" + at(SiteAcme),
				"firewall:write" + at(SiteAcme),
				"vpn:write" + at(SiteAcme),
				"access.voucher_batch:create" + at(SiteAcme),
			}, RequireMFA: true},
		{Meta: model.Meta{Name: RoleFrontDesk, Description: "QA persona P12: guest vouchers at headquarters"},
			Permissions: []string{
				// The portal a batch is for: picked, not changed.
				"access.captive_portal:view" + at(SiteBerlin),
				"access.voucher_batch:view" + at(SiteBerlin),
				"access.voucher_batch:create" + at(SiteBerlin),
				"access.voucher_batch:export" + at(SiteBerlin),
			}},
	}
}

// World is a model store with the personas loaded.
type World struct {
	Store *confstore.Store
	// Sites maps a site's name to its ID.
	Sites map[string]string
	// Roles maps a role's name to its ID.
	Roles map[string]string
	// Users maps a persona's ID to its user object's ID.
	Users map[string]string
}

// Load opens a new store in a temporary directory and loads the personas.
func Load(t testing.TB) *World {
	t.Helper()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	w := &World{Store: s, Sites: map[string]string{}, Roles: map[string]string{}, Users: map[string]string{}}
	add := func(e model.Entity) string {
		t.Helper()
		out, err := s.Create(context.Background(), "qa-fixture", e)
		if err != nil {
			t.Fatalf("personas: create %s %q: %v", e.Kind(), e.GetMeta().Name, err)
		}
		return out.GetMeta().ID
	}
	for _, name := range []string{SiteBerlin, SiteHamburg, SiteAcme} {
		w.Sites[name] = add(&model.Site{Meta: model.Meta{Name: name}})
	}
	for _, r := range identity.MissingBuiltinRoles(s.Current()) {
		w.Roles[r.Name] = add(r)
	}
	for _, r := range OwnRoles(w.Sites) {
		w.Roles[r.Name] = add(r)
	}
	for _, p := range All {
		if p.Source == "" {
			continue
		}
		u := &model.User{
			Meta:     model.Meta{Name: p.Username(), Description: "QA persona " + p.ID + ": " + p.JobTitle},
			Username: p.Username(),
			Email:    p.Username() + "@example.com",
			Source:   p.Source,
			Disabled: p.Disabled,
		}
		for _, r := range p.Roles {
			id, ok := w.Roles[r]
			if !ok {
				t.Fatalf("personas: %s names the role %q, which the fixture does not have", p.ID, r)
			}
			u.Roles = append(u.Roles, model.Ref[model.Role]{ID: id})
		}
		w.Users[p.ID] = add(u)
	}
	return w
}

// ByID returns the persona with the ID, or fails the test.
func ByID(t testing.TB, id string) Persona {
	t.Helper()
	for _, p := range All {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("personas: no persona %s", id)
	return Persona{}
}

// SignIn resolves the persona's login against the world's model, as the
// server does at sign-in.
func (w *World) SignIn(t testing.TB, id string) (identity.Principal, error) {
	t.Helper()
	return identity.Resolve(w.Store.Current(), ByID(t, id).Login)
}
