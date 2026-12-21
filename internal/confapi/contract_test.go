package confapi

import (
	"context"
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
	"POST /api/v1/{plural}":                           {"POST", "/api/v1/hosts", []string{"admin", "operator"}},
	"PUT /api/v1/{plural}/{id}":                       {"PUT", "/api/v1/hosts/00000000-0000-4000-8000-000000000001", []string{"admin", "operator"}},
	"DELETE /api/v1/{plural}/{id}":                    {"DELETE", "/api/v1/hosts/00000000-0000-4000-8000-000000000001", []string{"admin", "operator"}},
	"GET /api/v1/{plural}/{id}/used-by":               {"GET", "/api/v1/hosts/00000000-0000-4000-8000-000000000001/used-by", contractRoles},
	"POST /api/v1/import":                             {"POST", "/api/v1/import", []string{"admin"}},
	"GET /api/v1/schema/perm.json":                    {"GET", "/api/v1/schema/perm.json", contractRoles},
	"GET /api/v1/users/{id}/rights":                   {"GET", "/api/v1/users/x/rights", contractRoles},
	"POST /api/v1/hosts/related":                      {"POST", "/api/v1/hosts/related", contractRoles},
	"POST /api/v1/access-policies/try":                {"POST", "/api/v1/access-policies/try", contractRoles},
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
	// Vouchers let devices on (access:write); fencing powers a node off
	// (cluster:write); a fence device's power state is a read (#70, #74).
	"GET /api/v1/voucher-batches/{id}/codes": {"GET", "/api/v1/voucher-batches/00000000-0000-4000-8000-000000000001/codes", []string{"admin", "operator", "approver"}},
	"POST /api/v1/ha/stonith":                {"POST", "/api/v1/ha/stonith", []string{"admin"}},
	"GET /api/v1/fence-devices/{id}/status":  {"GET", "/api/v1/fence-devices/00000000-0000-4000-8000-000000000001/status", contractRoles},

	// The caller's own: preferences, who they are, the schemas every
	// console needs to draw itself.
	"GET /api/v1/preferences":          {"GET", "/api/v1/preferences", contractRoles},
	"GET /api/v1/preferences/{key}":    {"GET", "/api/v1/preferences/theme", contractRoles},
	"PUT /api/v1/preferences/{key}":    {"PUT", "/api/v1/preferences/theme", contractRoles},
	"DELETE /api/v1/preferences/{key}": {"DELETE", "/api/v1/preferences/theme", contractRoles},
	"GET /api/v1/whoami":               {"GET", "/api/v1/whoami", contractRoles},
	"GET /api/v1/schema/openapi.json":  {"GET", "/api/v1/schema/openapi.json", contractRoles},
	"GET /api/v1/schema/ui.json":       {"GET", "/api/v1/schema/ui.json", contractRoles},
	// A token carries only permissions its maker holds (authz.Within), so
	// every role may make one for itself.
	"POST /api/v1/tokens": {"POST", "/api/v1/tokens", contractRoles},

	// Change sets, plan, apply and history. Reading the list, a set and
	// the history is filtered by what the caller may read; plan, apply,
	// impact and revert are decided on every op they carry (a firewall
	// alias here: firewall writers). Discarding someone else's set takes
	// system:write; settling someone else's pending change confirm.any or
	// rollback.any on what it touched.
	"GET /api/v1/changesets":         {"GET", "/api/v1/changesets", contractRoles},
	"GET /api/v1/changesets/{id}":    {"GET", "/api/v1/changesets/x", contractRoles},
	"DELETE /api/v1/changesets/{id}": {"DELETE", "/api/v1/changesets/x", []string{"admin"}},
	// Making a set takes the right to change something (a reader has no
	// use for one).
	"POST /api/v1/changesets": {"POST", "/api/v1/changesets", []string{"admin", "operator", "approver"}},
	// The last test of each credential names objects and what upstream
	// systems answered: readers of credentials.
	"GET /api/v1/credentials/status":      {"GET", "/api/v1/credentials/status", contractRoles},
	"POST /api/v1/plan":                   {"POST", "/api/v1/plan", []string{"admin", "operator"}},
	"POST /api/v1/impact":                 {"POST", "/api/v1/impact", []string{"admin", "operator"}},
	"POST /api/v1/apply":                  {"POST", "/api/v1/apply", []string{"admin", "operator"}},
	"GET /api/v1/apply":                   {"GET", "/api/v1/apply", contractRoles},
	"POST /api/v1/apply/confirm":          {"POST", "/api/v1/apply/confirm", []string{"admin", "operator"}},
	"POST /api/v1/apply/rollback":         {"POST", "/api/v1/apply/rollback", []string{"admin", "operator"}},
	"GET /api/v1/history":                 {"GET", "/api/v1/history", contractRoles},
	"GET /api/v1/history/verify":          {"GET", "/api/v1/history/verify", contractRoles},
	"POST /api/v1/history/{index}/revert": {"POST", "/api/v1/history/1/revert", []string{"admin", "operator"}},
	// The backup carries every secret: system:write only.
	"GET /api/v1/export": {"GET", "/api/v1/export", []string{"admin"}},
	// The stream names only changes to what the caller may read.
	"GET /api/v1/events": {"GET", "/api/v1/events", contractRoles},
	// Objects as they are read: what one uses, what refers to it, its
	// values in effect at a site or node.
	"GET /api/v1/{plural}/{id}/effective":  {"GET", "/api/v1/hosts/x/effective", contractRoles},
	"GET /api/v1/{plural}/{id}/references": {"GET", "/api/v1/hosts/x/references", contractRoles},
	"GET /api/v1/{plural}/{id}/uses":       {"GET", "/api/v1/hosts/x/uses", contractRoles},
	"GET /api/v1/search":                   {"GET", "/api/v1/search?q=web&sources=hosts", contractRoles},

	// Cluster: reading is cluster:read; everything that changes the
	// membership or hands out a join token is cluster:write (admin). A
	// local override needs a break-glass account on top, which no role
	// gives: every role is refused.
	"GET /api/v1/cluster":                        {"GET", "/api/v1/cluster", contractRoles},
	"GET /api/v1/flows/sites":                    {"GET", "/api/v1/flows/sites", contractRoles},
	"POST /api/v1/cluster/init":                  {"POST", "/api/v1/cluster/init", []string{"admin"}},
	"POST /api/v1/cluster/join":                  {"POST", "/api/v1/cluster/join", []string{"admin"}},
	"POST /api/v1/cluster/token":                 {"POST", "/api/v1/cluster/token", []string{"admin"}},
	"POST /api/v1/cluster/transfer":              {"POST", "/api/v1/cluster/transfer", []string{"admin"}},
	"POST /api/v1/cluster/sign-ins/move":         {"POST", "/api/v1/cluster/sign-ins/move", []string{"admin"}},
	"POST /api/v1/cluster/snapshot":              {"POST", "/api/v1/cluster/snapshot", []string{"admin"}},
	"POST /api/v1/cluster/members/{id}/{action}": {"POST", "/api/v1/cluster/members/x/drain", []string{"admin"}},
	"DELETE /api/v1/cluster/members/{id}":        {"DELETE", "/api/v1/cluster/members/x", []string{"admin"}},
	"POST /api/v1/cluster/override":              {"POST", "/api/v1/cluster/override", nil},
	"DELETE /api/v1/cluster/override":            {"DELETE", "/api/v1/cluster/override", []string{"admin"}},

	// Identity (iam): whether a user has a password and a second factor
	// is a read; setting a password or a second factor is iam:write. The
	// identity provider's client secret is system:write.
	"GET /api/v1/users/{id}/credentials": {"GET", "/api/v1/users/x/credentials", contractRoles},
	"POST /api/v1/users/{id}/password":   {"POST", "/api/v1/users/x/password", []string{"admin"}},
	"POST /api/v1/users/{id}/totp":       {"POST", "/api/v1/users/x/totp", []string{"admin"}},
	"DELETE /api/v1/users/{id}/totp":     {"DELETE", "/api/v1/users/x/totp", []string{"admin"}},
	"POST /api/v1/oidc/client-secret":    {"POST", "/api/v1/oidc/client-secret", []string{"admin"}},
	// Who is signed in at which address: a read of the users.
	"GET /api/v1/identity-bindings": {"GET", "/api/v1/identity-bindings", contractRoles},

	// Credentials are objects: setting a value is an update of the
	// credential, and trying one reaches out with the secret; both take
	// objects:write, which the operator does not have.
	"PUT /api/v1/credentials/{id}/value": {"PUT", "/api/v1/credentials/x/value", []string{"admin"}},
	"POST /api/v1/credentials/{id}/test": {"POST", "/api/v1/credentials/00000000-0000-4000-8000-000000000001/test", []string{"admin"}},

	// WireGuard: new key material is vpn:write; a peer's client config
	// has placeholders where its secrets go, so readers may have it.
	"POST /api/v1/wg/tunnel-key":              {"POST", "/api/v1/wg/tunnel-key", []string{"admin", "operator"}},
	"POST /api/v1/wg/preshared-key":           {"POST", "/api/v1/wg/preshared-key", []string{"admin", "operator"}},
	"POST /api/v1/wg/client-keypair":          {"POST", "/api/v1/wg/client-keypair", []string{"admin", "operator"}},
	"GET /api/v1/wg-peers/{id}/client-config": {"GET", "/api/v1/wg-peers/00000000-0000-4000-8000-000000000001/client-config", contractRoles},

	// Certificates: issuing and importing a key is pki:write (admin); the
	// authority's certificate is public.
	"POST /api/v1/pki/issue":  {"POST", "/api/v1/pki/issue", []string{"admin"}},
	"POST /api/v1/pki/import": {"POST", "/api/v1/pki/import", []string{"admin"}},
	"GET /api/v1/pki/ca":      {"GET", "/api/v1/pki/ca", contractRoles},

	// Firewall and node reads: the rule base, the policy lookup, the zone
	// matrix, following a connection (it reads, it sends nothing), the
	// impact of a rule being edited, what is enforced, the load
	// balancer's hints, the topology, the leases, the settings in effect.
	"GET /api/v1/rulebase":           {"GET", "/api/v1/rulebase", contractRoles},
	"GET /api/v1/policy-lookup":      {"GET", "/api/v1/policy-lookup", contractRoles},
	"GET /api/v1/zone-matrix":        {"GET", "/api/v1/zone-matrix", contractRoles},
	"GET /api/v1/services/catalog":   {"GET", "/api/v1/services/catalog", contractRoles},
	"POST /api/v1/diagnose":          {"POST", "/api/v1/diagnose", contractRoles},
	"POST /api/v1/rule-impact":       {"POST", "/api/v1/rule-impact", contractRoles},
	"GET /api/v1/enforcement":        {"GET", "/api/v1/enforcement?kind=filter-rules", contractRoles},
	"GET /api/v1/runtime":            {"GET", "/api/v1/runtime", contractRoles},
	"GET /api/v1/lb/firewall-hints":  {"GET", "/api/v1/lb/firewall-hints", contractRoles},
	"GET /api/v1/topology":           {"GET", "/api/v1/topology", contractRoles},
	"GET /api/v1/settings/effective": {"GET", "/api/v1/settings/effective", contractRoles},
	"GET /api/v1/dhcp/leases":        {"GET", "/api/v1/dhcp/leases", contractRoles},
	// Policy sets: syncing and detaching stage firewall rules in a change
	// set of the caller, firewall:write.
	"POST /api/v1/policy-sets/{id}/sync":            {"POST", "/api/v1/policy-sets/00000000-0000-4000-8000-000000000001/sync", []string{"admin", "operator"}},
	"POST /api/v1/policy-set-instances/{id}/sync":   {"POST", "/api/v1/policy-set-instances/00000000-0000-4000-8000-000000000001/sync", []string{"admin", "operator"}},
	"POST /api/v1/policy-set-instances/{id}/detach": {"POST", "/api/v1/policy-set-instances/00000000-0000-4000-8000-000000000001/detach", []string{"admin", "operator"}},
	// Intelligence: readers look up and export what the sources hold;
	// feeding a source a file or making the node fetch one for a preview
	// is firewall:write.
	"GET /api/v1/intel/catalog":              {"GET", "/api/v1/intel/catalog", contractRoles},
	"GET /api/v1/intel/lookup":               {"GET", "/api/v1/intel/lookup?q=192.0.2.1", contractRoles},
	"GET /api/v1/intel-sources/{id}/export":  {"GET", "/api/v1/intel-sources/00000000-0000-4000-8000-000000000001/export", contractRoles},
	"POST /api/v1/intel-sources/{id}/upload": {"POST", "/api/v1/intel-sources/00000000-0000-4000-8000-000000000001/upload", []string{"admin", "operator"}},
	"POST /api/v1/intel/preview":             {"POST", "/api/v1/intel/preview", []string{"admin", "operator"}},

	// The audit log names people: administrators and auditors (the
	// auditor role is not one of these four), not every reader.
	"GET /api/v1/audit": {"GET", "/api/v1/audit", []string{"admin"}},
	// Testing a name makes the node resolve it: the diagnose action.
	"POST /api/v1/settings/effective/test": {"POST", "/api/v1/settings/effective/test", []string{"admin", "operator"}},

	// Logs: traffic records are the firewall's to read.
	"GET /api/v1/logs":           {"GET", "/api/v1/logs?category=traffic", contractRoles},
	"GET /api/v1/logs/histogram": {"GET", "/api/v1/logs/histogram?category=traffic", contractRoles},
	"GET /api/v1/logs/top":       {"GET", "/api/v1/logs/top?category=traffic&field=src", contractRoles},
	"GET /api/v1/logs/stats":     {"GET", "/api/v1/logs/stats", contractRoles},

	// Discovery: readers see the scans, the infrastructure map and what
	// it found; starting and stopping scans, polling the infrastructure
	// and reading a device now is discovery:write. A job is seen by
	// readers of its area and stopped by its writers (a discovery job of
	// someone else here).
	"GET /api/v1/scan-profiles":                {"GET", "/api/v1/scan-profiles", contractRoles},
	"GET /api/v1/scans":                        {"GET", "/api/v1/scans", contractRoles},
	"GET /api/v1/scans/{id}":                   {"GET", "/api/v1/scans/x", contractRoles},
	"POST /api/v1/scans":                       {"POST", "/api/v1/scans", []string{"admin", "operator"}},
	"DELETE /api/v1/scans/{id}":                {"DELETE", "/api/v1/scans/x", []string{"admin", "operator"}},
	"GET /api/v1/infra":                        {"GET", "/api/v1/infra", contractRoles},
	"GET /api/v1/infra-changes":                {"GET", "/api/v1/infra-changes", contractRoles},
	"GET /api/v1/infra-devices/{id}":           {"GET", "/api/v1/infra-devices/x", contractRoles},
	"GET /api/v1/infra-devices/{id}/config":    {"GET", "/api/v1/infra-devices/x/config", contractRoles},
	"GET /api/v1/infra-devices/{id}/diff":      {"GET", "/api/v1/infra-devices/x/diff", contractRoles},
	"GET /api/v1/infra-devices/{id}/macs":      {"GET", "/api/v1/infra-devices/x/macs", contractRoles},
	"GET /api/v1/infra-devices/{id}/snapshots": {"GET", "/api/v1/infra-devices/x/snapshots", contractRoles},
	"GET /api/v1/infra-devices/{id}/traffic":   {"GET", "/api/v1/infra-devices/x/traffic", contractRoles},
	"GET /api/v1/infra-findings":               {"GET", "/api/v1/infra-findings", contractRoles},
	"GET /api/v1/infra-locate":                 {"GET", "/api/v1/infra-locate?q=192.0.2.1", contractRoles},
	"GET /api/v1/wlc":                          {"GET", "/api/v1/wlc", contractRoles},
	"POST /api/v1/infra-devices/{id}/read":     {"POST", "/api/v1/infra-devices/x/read", []string{"admin", "operator"}},
	"POST /api/v1/infra-poll":                  {"POST", "/api/v1/infra-poll", []string{"admin", "operator"}},
	"GET /api/v1/jobs":                         {"GET", "/api/v1/jobs", contractRoles},
	"GET /api/v1/jobs/{id}":                    {"GET", "/api/v1/jobs/x", contractRoles},
	"DELETE /api/v1/jobs/{id}":                 {"DELETE", "/api/v1/jobs/x", []string{"admin", "operator"}},

	// Network access: readers see sessions, the impact of a change and
	// the engine; issuing and revoking certificates, enrolment codes and
	// acting on a session is nac:write, which only the administrator of
	// these roles has.
	"GET /api/v1/nac/sessions":                       {"GET", "/api/v1/nac/sessions", contractRoles},
	"GET /api/v1/nac/impact":                         {"GET", "/api/v1/nac/impact", contractRoles},
	"GET /api/v1/nac/engine":                         {"GET", "/api/v1/nac/engine", contractRoles},
	"POST /api/v1/nac/certificates":                  {"POST", "/api/v1/nac/certificates", []string{"admin"}},
	"POST /api/v1/nac/certificates/{serial}/revoke":  {"POST", "/api/v1/nac/certificates/01/revoke", []string{"admin"}},
	"POST /api/v1/nac/enrolment-codes":               {"POST", "/api/v1/nac/enrolment-codes", []string{"admin"}},
	"POST /api/v1/nac/sessions/{mac}/disconnect":     {"POST", "/api/v1/nac/sessions/aa:bb:cc:dd:ee:ff/disconnect", []string{"admin"}},
	"POST /api/v1/nac/sessions/{mac}/reauthenticate": {"POST", "/api/v1/nac/sessions/aa:bb:cc:dd:ee:ff/reauthenticate", []string{"admin"}},
}

// contractPrep is what a contract entry needs beyond method and path.
type contractPrep struct {
	body string // the request's body; "{}" when empty
	// setup runs on the route's own rig before every role's request and
	// answers the path and body to send ("" keeps the entry's).
	setup func(t *testing.T, r *rig) (path, body string)
}

var contractPreps = map[string]contractPrep{
	"POST /api/v1/tokens":                  {setup: tokenBody},
	"POST /api/v1/changesets":              {body: `{"name": "contract"}`},
	"POST /api/v1/settings/effective/test": {body: `{"name": "example.org"}`},
	"GET /api/v1/changesets/{id}":          {setup: changeSetPath},
	"DELETE /api/v1/changesets/{id}":       {setup: changeSetPath},
	"POST /api/v1/plan":                    {setup: changeSetBody},
	"POST /api/v1/impact":                  {setup: changeSetBody},
	"POST /api/v1/apply":                   {setup: changeSetBody},
	"POST /api/v1/apply/confirm":           {setup: pendingAliasChange},
	"POST /api/v1/apply/rollback":          {setup: pendingAliasChange},
	"POST /api/v1/history/{index}/revert":  {setup: aliasRecord},
	"GET /api/v1/{plural}/{id}/effective":  {setup: hostPath("/effective")},
	"GET /api/v1/{plural}/{id}/references": {setup: hostPath("/references")},
	"GET /api/v1/{plural}/{id}/uses":       {setup: hostPath("/uses")},
	"GET /api/v1/jobs/{id}":                {setup: discoveryJob},
	"DELETE /api/v1/jobs/{id}":             {setup: discoveryJob},
	"PUT /api/v1/credentials/{id}/value":   {setup: contractCredential, body: `{"value": "s3cret"}`},
	"POST /api/v1/cluster/join":            {body: `{"token": "join-token"}`},
	"POST /api/v1/cluster/override":        {body: `{"reason": "cut off", "ops": [{"type": "delete", "kind": "alias", "id": "x"}]}`},
	"POST /api/v1/users/{id}/password":     {body: `{"password": "a long password"}`},
	"POST /api/v1/oidc/client-secret":      {body: `{"secret": "s3cret"}`},
	"POST /api/v1/pki/issue":               {body: `{"domains": ["example.org"]}`},
	"POST /api/v1/pki/import":              {body: `{"chain_pem": "x", "key_pem": "y"}`},
	"POST /api/v1/scans":                   {body: `{"target": "192.0.2.0/24", "profile": "quick"}`},
	"POST /api/v1/nac/enrolment-codes":     {body: `{"endpoint": "x"}`},
	"POST /api/v1/diagnose":                {body: `{"src": "192.0.2.1", "dst": "192.0.2.2"}`},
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
		c, prep := contract[route], contractPreps[route]
		// Every route gets its own rig, with the hooks set so that the
		// permission check is reached (contract_rig_test.go).
		r := newContractRig(t)
		for _, role := range contractRoles {
			may := false
			for _, a := range c.allowed {
				may = may || a == role
			}
			path, body := c.path, "{}"
			if prep.body != "" {
				body = prep.body
			}
			if prep.setup != nil {
				p, b := prep.setup(t, r)
				if p != "" {
					path = p
				}
				if b != "" {
					body = b
				}
			}
			res := r.doTimed("role:"+role, c.method, path, body, "If-Match: \"1\"")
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

// Looking at voucher codes and asking for fencing are in the audit log
// with the human, and the codes themselves are not (#70, #74).
func TestVoucherCodesAndFencingAreAudited(t *testing.T) {
	r := newRig(t)
	var rows []string
	r.api.AuditWrite = func(actor, op, args string, err error) { rows = append(rows, actor+" "+op+" "+args) }
	r.api.VoucherCodes = func(id string) (any, error) { return []map[string]string{{"code": "SECRET-CODE"}}, nil }
	r.api.Stonith = func(ctx context.Context) (string, error) { return "the partner b answers; not fenced", nil }
	id := "00000000-0000-4000-8000-000000000001"
	if res := r.do("admin", "GET", "/api/v1/voucher-batches/"+id+"/codes", nil); res.status != 200 || !strings.Contains(string(res.body), "SECRET-CODE") {
		t.Fatalf("codes: %d %s", res.status, res.body)
	}
	if res := r.do("admin", "POST", "/api/v1/ha/stonith", nil); res.status != 200 {
		t.Fatalf("stonith: %d %s", res.status, res.body)
	}
	got := strings.Join(rows, "\n")
	if !strings.Contains(got, "admin voucher_batch.codes") || !strings.Contains(got, id) || strings.Contains(got, "SECRET-CODE") {
		t.Errorf("voucher audit: %s", got)
	}
	if !strings.Contains(got, "admin ha.stonith_request") {
		t.Errorf("stonith audit: %s", got)
	}
}
