package confapi

import (
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/testutil/golden"
)

// The contract of the configuration API (docs/decisions/0027-test-architecture.md T1
// layer 4): per route, which of today's built-in roles may call it. A
// role that may is never answered 403; one that may not always is. The
// roles become those of the permission catalogue with prompt 15.

var contractRoles = []string{"admin", "operator", "approver", "read-only"}

type contractCase struct {
	method, path string // a concrete request for the route
	allowed      []string
}

// contract maps a registered route to a request for it and the roles
// allowed. Every route has an entry or is listed in
// docs/development/testing/api-routes-missing.txt, which may only shrink.
var contract = map[string]contractCase{
	"GET /api/v1/{plural}":                            {"GET", "/api/v1/hosts", contractRoles},
	"GET /api/v1/{plural}/{id}":                       {"GET", "/api/v1/hosts/00000000-0000-4000-8000-000000000001", contractRoles},
	"POST /api/v1/{plural}":                           {"POST", "/api/v1/hosts", []string{"admin"}},
	"PUT /api/v1/{plural}/{id}":                       {"PUT", "/api/v1/hosts/00000000-0000-4000-8000-000000000001", []string{"admin"}},
	"DELETE /api/v1/{plural}/{id}":                    {"DELETE", "/api/v1/hosts/00000000-0000-4000-8000-000000000001", []string{"admin"}},
	"GET /api/v1/{plural}/{id}/used-by":               {"GET", "/api/v1/hosts/00000000-0000-4000-8000-000000000001/used-by", contractRoles},
	"POST /api/v1/import":                             {"POST", "/api/v1/import", []string{"admin"}},
	"GET /api/v1/schema/perm.json":                    {"GET", "/api/v1/schema/perm.json", contractRoles},
	"GET /api/v1/users/{id}/rights":                   {"GET", "/api/v1/users/x/rights", contractRoles},
	"POST /api/v1/hosts/related":                      {"POST", "/api/v1/hosts/related", contractRoles},
	"GET /api/v1/wifi-networks/{id}/apple-profile":    {"GET", "/api/v1/wifi-networks/00000000-0000-4000-8000-000000000001/apple-profile", contractRoles},
	"GET /api/v1/hosts/{id}/release":                  {"GET", "/api/v1/hosts/00000000-0000-4000-8000-000000000001/release", contractRoles},
	"GET /api/v1/consistency":                         {"GET", "/api/v1/consistency", contractRoles},
	"GET /api/v1/extdata":                             {"GET", "/api/v1/extdata", contractRoles},
	"GET /api/v1/extdata/lookup":                      {"GET", "/api/v1/extdata/lookup?q=192.0.2.1", contractRoles},
	"GET /api/v1/extdata/attribution":                 {"GET", "/api/v1/extdata/attribution", contractRoles},
	"GET /api/v1/extdata/{key}":                       {"GET", "/api/v1/extdata/country:DE", contractRoles},
	"GET /api/v1/extdata/{key}/history":               {"GET", "/api/v1/extdata/country:DE/history", contractRoles},
	"GET /api/v1/extdata/{key}/usage":                 {"GET", "/api/v1/extdata/country:DE/usage", contractRoles},
	"GET /api/v1/extdata/{key}/matches":               {"GET", "/api/v1/extdata/country:DE/matches", contractRoles},
	"GET /api/v1/extdata/{key}/preview":               {"GET", "/api/v1/extdata/country:DE/preview", contractRoles},
	"GET /api/v1/extdata/{key}/entries":               {"GET", "/api/v1/extdata/country:DE/entries", contractRoles},
	"GET /api/v1/extdata/{key}/export":                {"GET", "/api/v1/extdata/country:DE/export", contractRoles},
	"GET /api/v1/extdata/{key}/history/{update}":      {"GET", "/api/v1/extdata/country:DE/history/1", contractRoles},
	"POST /api/v1/extdata/{key}/accept":               {"POST", "/api/v1/extdata/country:DE/accept", []string{"admin", "operator"}},
	"GET /api/v1/assistant":                           {"GET", "/api/v1/assistant", contractRoles},
	"POST /api/v1/assistant/turns":                    {"POST", "/api/v1/assistant/turns", contractRoles},
	"GET /api/v1/assistant-conversations":             {"GET", "/api/v1/assistant-conversations", contractRoles},
	"GET /api/v1/assistant-conversations/{id}":        {"GET", "/api/v1/assistant-conversations/x", contractRoles},
	"DELETE /api/v1/assistant-conversations/{id}":     {"DELETE", "/api/v1/assistant-conversations/x", contractRoles},
	"GET /api/v1/assistant-conversations/{id}/export": {"GET", "/api/v1/assistant-conversations/x/export", contractRoles},
	"GET /api/v1/assistant/health":                    {"GET", "/api/v1/assistant/health", contractRoles},
	"POST /api/v1/assistant/health/probe":             {"POST", "/api/v1/assistant/health/probe", contractRoles},
	"GET /api/v1/assistant-proposals/{id}":            {"GET", "/api/v1/assistant-proposals/proposal:x", contractRoles},
	"POST /api/v1/assistant-proposals/{id}/{action}":  {"POST", "/api/v1/assistant-proposals/proposal:x/accept", contractRoles},
	// Dynamic DNS (ADR 0035): "Update now" is services' operational action.
	"POST /api/v1/dynamic-dns/{id}/update": {"POST", "/api/v1/dynamic-dns/00000000-0000-4000-8000-000000000001/update", []string{"admin", "operator"}},
	"GET /api/v1/dynamic-dns/presets":      {"GET", "/api/v1/dynamic-dns/presets", contractRoles},
}

func contractUsers() map[string]Identity {
	out := map[string]Identity{}
	for _, r := range contractRoles {
		role := r
		if r == "read-only" {
			role = "viewer"
		}
		out["role:"+r] = Identity{Name: "role-" + r, Permissions: RolePermissions(role)}
	}
	return out
}

func TestContractRoleMatrix(t *testing.T) {
	r := newRig(t)
	for name, id := range contractUsers() {
		users[name] = id
	}
	t.Cleanup(func() {
		for name := range contractUsers() {
			delete(users, name)
		}
	})
	routes := make([]string, 0, len(contract))
	for k := range contract {
		routes = append(routes, k)
	}
	sort.Strings(routes)
	for _, route := range routes {
		c := contract[route]
		for _, role := range contractRoles {
			may := false
			for _, a := range c.allowed {
				may = may || a == role
			}
			res := r.do("role:"+role, c.method, c.path, "{}", "If-Match: \"1\"")
			if may && res.status == 403 {
				t.Errorf("%s as %s: 403, but the role may (%s)", route, role, res.body)
			}
			if !may && res.status != 403 {
				t.Errorf("%s as %s: %d, but the role may not", route, role, res.status)
			}
		}
	}
}

func TestEveryAPIRouteHasAContractEntry(t *testing.T) {
	r := newRig(t)
	r.do("admin", "GET", "/api/v1/hosts", nil) // the routes are registered on the first request
	const file = "../../docs/development/testing/api-routes-missing.txt"
	known := map[string]bool{}
	var missing []string
	for _, p := range r.api.patterns {
		known[p] = true
		if _, ok := contract[p]; !ok {
			missing = append(missing, p)
		}
	}
	sort.Strings(missing)
	if golden.Updating() {
		head := "# Configuration API routes without a contract entry (internal/confapi/contract_test.go).\n# This list may only shrink.\n"
		if err := os.WriteFile(file, []byte(head+strings.Join(missing, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			listed[l] = true
			if !known[l] {
				t.Errorf("api-routes-missing.txt lists %q, which is not registered", l)
			}
			if _, ok := contract[l]; ok {
				t.Errorf("%q has a contract entry now: remove it from api-routes-missing.txt", l)
			}
		}
	}
	for _, p := range missing {
		if !listed[p] {
			t.Errorf("route %q has no contract entry: add one to contract (internal/confapi/contract_test.go)", p)
		}
	}
	for p := range contract {
		if !known[p] {
			t.Errorf("contract names %q, which is not registered", p)
		}
	}
	t.Logf("%d of %d routes have a contract entry", len(r.api.patterns)-len(missing), len(r.api.patterns))
}
