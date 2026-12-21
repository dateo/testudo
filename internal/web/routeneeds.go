package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/dateo/testudo/internal/authz"
	"github.com/dateo/testudo/internal/identity"
)

// The console's route table (docs/decisions/0031-annotations-and-permissions.md,
// Z1): every route behind protect() says what it needs, decided by
// internal/authz; a route without an entry is refused, and a test fails
// when a registered route has none. This replaces the ranks derived from
// the permissions (identity.LegacyRole), under which any write made an
// operator of every console route.

// routeNeed is what a route needs.
type routeNeed struct {
	// session: a signed-in principal is enough (the route shows only what
	// is the caller's own, or filters what it shows itself).
	session bool
	// action on one of areas ("firewall" is "firewall.*"); "*" in areas is
	// everything, which only a permission for everything holds.
	action string
	areas  []string
	// approve: deciding on access requests, kept apart from managing the
	// network (separation of duties): admins and approvers only.
	approve bool
	// device: only a paired phone's token (ADR 0042); a console session or
	// an API token is refused, whatever it may do. The handler checks the
	// device key's signature of the call.
	device bool
	// overview: the area named in the path decides (overviewAreas).
	overview bool
	// readOnly: a GET is enough with the session; other methods need the
	// action.
	readOnly bool
}

var (
	session = routeNeed{session: true}
	admin   = routeNeed{action: "update", areas: []string{"*"}}
)

// routeNeeds is keyed by the pattern the route is registered with.
var routeNeeds = map[string]routeNeed{
	"/":                    session,
	"/config":              session,
	"/console/_gallery":    session,
	"/api/v1/":             session, // the configuration API decides for itself
	"/api/me":              session,
	"/api/me/passwd":       session,
	"/api/me/totp/enroll":  session,
	"/api/me/totp/disable": session,
	"/api/me/totp/confirm": session,

	// Privileged access: a request is checked against the access policies;
	// a grant's SSH certificate and the launchpad are the caller's own.
	"/api/pam":            {action: "view", areas: []string{"access"}},
	"/api/pam/request":    session,
	"/api/pam/approve":    {approve: true},
	"/api/pam/deny":       {approve: true},
	"/api/pam/revoke":     {action: "delete", areas: []string{"access"}},
	"/api/pam/breakglass": admin,
	"/api/pam/ssh/cert":   session,
	// The handler checks the grant is the caller's and in force.
	"GET /api/pam/sessions/{grant}/tunnel": session,
	// The page; the tunnel and the recordings decide.
	"GET /console/session": session,
	// Recordings are what auditors of access read.
	"GET /api/pam/sessions/{grant}/recordings": {action: "view", areas: []string{"access"}},
	// A host certificate makes clients trust a target by name: whoever may
	// change access resources may ask for one.
	"/api/pam/ssh/host-cert": {action: "update", areas: []string{"access"}},
	"/api/connect":           session,

	// Live data is filtered per area (liveFilter).
	"/api/snapshot":                session,
	"/api/live":                    session,
	"POST /api/test/live-push":     admin,
	"POST /api/test/observe":       admin,
	"GET /api/test/portal-preview": admin,

	"/api/settings":       admin,
	"/api/baseline/reset": {action: "diagnose", areas: []string{"interfaces", "firewall", "routing"}},
	"/api/probe":          {action: "diagnose", areas: []string{"interfaces", "firewall", "routing"}},
	"/api/series":         session,
	"GET /api/v1/metrics": session,

	"GET /api/v1/overviews":           session,
	"GET /api/v1/overviews/{area}":    {overview: true},
	"POST /api/v1/wall-displays/pair": {action: "create", areas: []string{"system"}},
	// Updates of this member (ADR 0047): system:read shows, system:write acts.
	"GET /api/v1/system/updates":           {action: "view", areas: []string{"system"}},
	"POST /api/v1/system/updates/check":    {action: "update", areas: []string{"system"}},
	"POST /api/v1/system/updates/install":  {action: "update", areas: []string{"system"}},
	"POST /api/v1/system/updates/reboot":   {action: "update", areas: []string{"system"}},
	"POST /api/v1/system/updates/rollback": {action: "update", areas: []string{"system"}},
	"GET /api/v1/summary":                  session,
	// The Testudo app (ADR 0042). Pairing and the caller's phones are the
	// caller's own; a request is checked against the access policies, a
	// revoke by the access manager (own grants, or an approver's).
	"POST /api/v1/me/devices/pair":              session,
	"GET /api/v1/me/devices":                    session,
	"DELETE /api/v1/me/devices/{id}":            session,
	"GET /api/v1/me":                            session,
	"GET /api/v1/me/access/requestable":         session,
	"GET /api/v1/me/access/grants":              session,
	"GET /api/v1/me/access/standing":            session,
	"POST /api/v1/me/access/requests":           session,
	"POST /api/v1/me/access/grants/{id}/revoke": session,
	// Pending requests and decisions: the access manager checks the role;
	// a decision also needs the device key's signature.
	"GET /api/v1/me/access/approvals":             session,
	"POST /api/v1/me/access/grants/{id}/decision": {approve: true, device: true},
	// Push registration is the calling phone's own.
	"PUT /api/v1/me/devices/current/push":        {session: true, device: true},
	"DELETE /api/v1/me/devices/current/push":     {session: true, device: true},
	"PUT /api/v1/me/devices/current/activity":    {session: true, device: true},
	"DELETE /api/v1/me/devices/current/activity": {session: true, device: true},
	// The calling phone's own VPN peer: the phone holds the private key.
	"GET /api/v1/me/devices/current/vpn":    {session: true, device: true},
	"PUT /api/v1/me/devices/current/vpn":    {session: true, device: true},
	"DELETE /api/v1/me/devices/current/vpn": {session: true, device: true},
	// The calling device's posture (ADR 0043): signed by its key.
	"POST /api/v1/me/devices/current/posture": {session: true, device: true},
	// The caller's notices, filtered for them by the handler.
	"GET /api/v1/me/notices": session,
	// The caller's status and its stream, filtered for them by the handler.
	"GET /api/v1/me/status":                session,
	"GET /api/v1/me/stream":                session,
	"POST /api/v1/summary/send":            {action: "diagnose", areas: []string{"interfaces", "firewall", "routing"}},
	"GET /api/v1/anomalies":                session,
	"GET /api/v1/anomalies/{id}":           session,
	"POST /api/v1/anomalies/{id}/{action}": {action: "diagnose", areas: []string{"interfaces", "firewall", "routing"}},
	"GET /api/v1/changes/since":            session,
	"POST /api/v1/changes/seen":            session,

	// Recorded access sessions.
	"/api/sessions":         {action: "view", areas: []string{"access"}},
	"/api/session/detail":   {action: "view", areas: []string{"access"}},
	"/api/session/snapshot": {action: "view", areas: []string{"access"}},

	"/api/capture/start":           {action: "capture.start", areas: []string{"firewall", "interfaces"}},
	"/api/capture/stop":            {action: "capture.start", areas: []string{"firewall", "interfaces"}},
	"/api/capture/clear":           {action: "capture.start", areas: []string{"firewall", "interfaces"}},
	"/api/tcpdump/start":           {action: "tcpdump.start", areas: []string{"firewall", "interfaces"}},
	"/api/tcpdump/stop":            {action: "tcpdump.start", areas: []string{"firewall", "interfaces"}},
	"/api/tcpdump/remove":          {action: "tcpdump.start", areas: []string{"firewall", "interfaces"}},
	"GET /api/tcpdump/download":    {action: "tcpdump.start", areas: []string{"firewall", "interfaces"}},
	"/api/device/scan":             {action: "scan.start", areas: []string{"discovery"}},
	"/api/device/nmap-scan":        {action: "scan.start", areas: []string{"discovery"}},
	"GET /api/devices/{id}":        {action: "view", areas: []string{"discovery"}},
	"GET /api/devices/suggestions": {action: "view", areas: []string{"discovery"}},
	"GET /api/flows/external":      {action: "view", areas: []string{"firewall", "interfaces"}},
	"GET /api/wifi/roaming":        {action: "view", areas: []string{"interfaces"}},
	"/api/conntrack/flush":         {action: "update", areas: []string{"firewall"}},
	"/api/firewall/reset-counter":  {action: "update", areas: []string{"firewall"}},
	"/api/firewall/view":           {action: "view", areas: []string{"firewall"}},
	"/api/firewall/rendered":       {action: "view", areas: []string{"firewall"}},
}

// overviewAreas says which area's view an overview needs; overviews not
// listed (home, sites, health) show the caller's own scope and need only
// the session.
var overviewAreas = map[string][]string{
	"firewall": {"firewall"}, "traffic": {"firewall", "interfaces"}, "threat": {"firewall"}, "nat": {"firewall"},
	"sessions": {"firewall"}, "vpn": {"vpn"}, "interfaces": {"interfaces"}, "routing": {"routing"},
	"devices": {"discovery"}, "netdev": {"discovery"}, "dhcp": {"services"}, "dns": {"services"},
	"hosts": {"objects"}, "services": {"objects"}, "lists": {"objects"}, "lb": {"loadbalancer"},
	"users": {"iam"}, "certs": {"pki"}, "integrations": {"settings"}, "logs": {"logging", "firewall"},
	"access": {"access"}, "guest": {"access"}, "nac": {"nac"},
}

// decideRoute answers whether the session may use the route; the reason
// says what is missing.
func (s *Server) decideRoute(r *http.Request, rec *sessionRecord) (bool, string) {
	need, ok := routeNeeds[r.Pattern]
	if !ok {
		return false, "this route has no permission declared"
	}
	read := r.Method == http.MethodGet || r.Method == http.MethodHead
	if need.device && rec.device == "" {
		if need.approve {
			return false, "only from a paired phone, with a signature of its key; decide in the console's Access tab"
		}
		return false, "only from a paired phone, for itself"
	}
	switch {
	case need.session:
		return true, ""
	case need.readOnly && read:
		return true, ""
	case need.approve:
		if rec.role.CanApprove() {
			return true, ""
		}
		return false, "deciding on access requests needs an approver's or an administrator's role"
	case need.overview:
		if s.mayOpenOverview(rec, r.PathValue("area")) {
			return true, ""
		}
		return false, fmt.Sprintf("needs view on %s", strings.Join(overviewAreas[r.PathValue("area")], " or "))
	}
	if len(need.areas) == 1 && need.areas[0] == "*" {
		if authz.Decide(rec.principal.Permissions, authz.Request{Action: need.action, Resource: "*", Groups: []string{"general"}}, nil).Allow {
			return true, ""
		}
		return false, "needs a permission for everything (an administrator)"
	}
	if s.mayHere(rec.principal, need.action, need.areas...) {
		return true, ""
	}
	return false, fmt.Sprintf("needs %s on %s on this node", need.action, strings.Join(need.areas, " or "))
}

// principalOf is the request's principal, for handlers that check more.
func principalOf(r *http.Request) identity.Principal {
	if rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord); rec != nil {
		return rec.principal
	}
	return identity.Principal{}
}

// auditDecision records a decision on a write or an operational action in
// the audit log (ADR Z3): who, what, and the permission that allowed it or
// what was missing.
func (s *Server) auditDecision(actor string, req authz.Request, d authz.Decision) {
	if s.Engine == nil {
		return
	}
	row := map[string]any{"action": req.Action, "resource": req.Resource, "allow": d.Allow}
	if req.Scope != "" {
		row["scope"] = req.Scope
	}
	if len(req.Groups) > 0 {
		row["groups"] = req.Groups
	}
	if d.Allow {
		row["permission"] = d.Permission
	} else {
		row["missing"] = d.Reason
	}
	b, _ := json.Marshal(row)
	var err error
	if !d.Allow {
		err = errors.New(d.Reason)
	}
	s.Engine.Audit(actor, "authz", string(b), err)
}

// RouteDoc is a console route and what it needs, for the documentation
// (internal/docgen): the routes outside the configuration API.
type RouteDoc struct{ Pattern, Needs string }

// Routes lists the console's route table.
func Routes() []RouteDoc {
	var out []RouteDoc
	for p, n := range routeNeeds {
		out = append(out, RouteDoc{Pattern: p, Needs: n.words()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Pattern < out[j].Pattern })
	return out
}

// words says what a route needs.
func (n routeNeed) words() string {
	switch {
	case n.device && n.approve:
		return "a paired phone of an approver or an administrator, with a signature of its key"
	case n.device:
		return "a paired phone (its own registration)"
	case n.session:
		return "a signed-in session"
	case n.approve:
		return "an approver's or an administrator's role"
	case n.overview:
		return "view on the area the overview shows"
	case len(n.areas) == 1 && n.areas[0] == "*":
		return "a permission for everything (an administrator)"
	}
	w := n.action + " on " + strings.Join(n.areas, " or ")
	if n.readOnly {
		w = "a session to read; " + w + " to change"
	}
	return w
}

// deviceRoutes are the routes a paired phone's token reaches (ADR 0042);
// every other route treats it as no session at all.
var deviceRoutes = map[string]bool{
	"GET /api/v1/me/devices":                      true,
	"DELETE /api/v1/me/devices/{id}":              true,
	"GET /api/v1/me":                              true,
	"GET /api/v1/me/access/requestable":           true,
	"GET /api/v1/me/access/grants":                true,
	"GET /api/v1/me/access/standing":              true,
	"POST /api/v1/me/access/requests":             true,
	"POST /api/v1/me/access/grants/{id}/revoke":   true,
	"GET /api/v1/me/access/approvals":             true,
	"POST /api/v1/me/access/grants/{id}/decision": true,
	"PUT /api/v1/me/devices/current/push":         true,
	"DELETE /api/v1/me/devices/current/push":      true,
	"PUT /api/v1/me/devices/current/activity":     true,
	"DELETE /api/v1/me/devices/current/activity":  true,
	"GET /api/v1/me/devices/current/vpn":          true,
	"PUT /api/v1/me/devices/current/vpn":          true,
	"DELETE /api/v1/me/devices/current/vpn":       true,
	"POST /api/v1/me/devices/current/posture":     true,
	"GET /api/v1/me/notices":                      true,
	// The overview (M4): the same need-to-know as the console's.
	"GET /api/v1/me/status":        true,
	"GET /api/v1/me/stream":        true,
	"GET /api/v1/overviews":        true,
	"GET /api/v1/overviews/{area}": true,
	"GET /api/v1/anomalies":        true,
	"GET /api/v1/anomalies/{id}":   true,
}
