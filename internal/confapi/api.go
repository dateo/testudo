// Package confapi is the HTTP API over the configuration model: the paths
// described by the generated OpenAPI document plus change sets, plan, apply,
// history and a live event stream.
//
// Authentication is the caller's business: the package only asks an
// Identify function who is calling and with which permissions, and enforces
// those permissions per object kind on every request.
package confapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/dateo/testudo/internal/lanid"
	"io"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/authz"
	"github.com/dateo/testudo/internal/cluster"
	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/diagnose"
	"github.com/dateo/testudo/internal/dnstap"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/intel"
	"github.com/dateo/testudo/internal/jobs"
	"github.com/dateo/testudo/internal/localauth"
	"github.com/dateo/testudo/internal/logstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/model/schema"
	"github.com/dateo/testudo/internal/perm"
	"github.com/dateo/testudo/internal/query"
)

// Identity is the authenticated caller. Permissions have the form
// "<area>:read" or "<area>:write", where area is the first segment of a
// kind's menu ("firewall", "routing", "vpn", …) or "*". Write implies read.
type Identity struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	// Token is set when the caller presented an API token, not a login.
	Token bool `json:"token,omitempty"`
	// BreakGlass is set for the built-in administrator and for host
	// accounts in the break-glass group: the ones who may act when the
	// cluster cannot.
	BreakGlass bool `json:"break_glass,omitempty"`
	// System is a member's own engine acting as the actor system through
	// the leader (access grants, device certificates), verified by the
	// leader; never taken from a request body.
	System bool `json:"-"`
}

// Can reports whether the identity may read or write the area everywhere,
// which is what anything that is not an object of the model needs.
// The checks go through internal/authz: a permission of either form.
func verbAction(verb string) string {
	if verb == "read" {
		return "view"
	}
	return "create"
}

func (i Identity) Can(area, verb string) bool {
	return authz.Decide(i.Permissions, authz.Request{Action: verbAction(verb), Resource: area + ".*"}, nil).Allow
}

// CanAnywhere reports whether the identity may read or write some objects
// of the area, perhaps only those of one site or node.
func (i Identity) CanAnywhere(area, verb string) bool {
	return authz.Decide(i.Permissions, authz.Request{Action: verbAction(verb), Resource: area + ".*", Anywhere: true}, nil).Allow
}

// CanObject reports whether the identity may read or write an object of
// the area with that scope.
func (i Identity) CanObject(st *confstore.State, area, verb string, scope model.Scope) bool {
	if scope == "" {
		scope = model.ScopeGlobal
	}
	return authz.Decide(i.Permissions, authz.Request{Action: verbAction(verb), Resource: area + ".*", Scope: scope}, SiteOf(st)).Allow
}

// SiteOf finds a node's site in the model.
func SiteOf(st *confstore.State) perm.SiteOf {
	return func(node string) string {
		if st == nil {
			return ""
		}
		if e, ok := st.Get(model.KindClusterNode, node); ok {
			return e.(*model.ClusterNode).Site.ID
		}
		return ""
	}
}

// Area returns the permission area of a kind.
func Area(info model.KindInfo) string {
	// The area of the permission catalogue (the descriptor's resource):
	// iam, pki, settings and logging were system's (QP1).
	if area, _, ok := strings.Cut(info.Desc.Perm, "."); ok {
		return area
	}
	area, _, _ := strings.Cut(info.Menu, "/")
	return area
}

// RolePermissions is a built-in role's permissions (one store of them:
// identity.BuiltinRoles); "viewer" is the read-only role.
func RolePermissions(role string) []string {
	if role == "viewer" {
		role = identity.RoleReadOnly
	}
	if p, ok := identity.BuiltinRoles[role]; ok {
		return append([]string(nil), p...)
	}
	return []string{"*:read"}
}

// SystemArea guards history revert, export and import.
const SystemArea = "system"

// Server implements http.Handler for everything below /api/v1/.
type Server struct {
	Store  *confstore.Store
	Engine *confapply.Engine
	// Identify returns the caller. A false result is answered with 401.
	Identify func(*http.Request) (Identity, bool)
	// Decided, when set, records every decision on a write, allowed or
	// denied, with the permission that decided it (ADR Z3).
	Decided func(actor string, req authz.Request, d authz.Decision)
	// Runtime, when set, reports what the model's objects are doing in the
	// running system (counters, alias refresh state). Served at /runtime.
	Runtime func() map[string]any
	// RuleBase, when set, reads this node's firewall as the kernel runs it.
	// Served at /rulebase.
	RuleBase func() (RuleBaseInput, error)
	// Enforcement, when set, says per kind, and per object of a kind or
	// with given ids, whether it is applied on this node (ADR 0013).
	// Served at /enforcement.
	Enforcement func(kind model.Kind, ids []string) any
	// Credentials keeps and tries the values of credentials; nil disables
	// the value and test endpoints.
	Credentials CredentialKeeper
	// ProtectedTCPPorts are the ports the node keeps open to itself
	// whatever its firewall defaults say; the policy lookup counts them.
	ProtectedTCPPorts func() []int
	// ClusterTCPPorts are those of them that are the cluster's own; the
	// lookup counts them from every zone.
	ClusterTCPPorts func() []int
	// Keys creates WireGuard key material on the node; nil disables the
	// key endpoints.
	Keys KeyMaker
	// Certs issues and imports certificates on the node; nil disables the
	// certificate endpoints.
	Certs CertMaker
	// Secrets stores secrets on the node; nil disables the endpoints that
	// take one.
	Secrets SecretKeeper
	// Cluster is this node's cluster membership; nil disables clustering.
	Cluster ClusterAdmin
	// Stonith powers this node's HA partner off when it does not answer
	// (keepalived asks when the node takes over); FenceStatus asks a fence
	// device for its node's power state. nil disables them.
	Stonith     func(ctx context.Context) (string, error)
	FenceStatus func(ctx context.Context, id string) (string, error)
	// VoucherCodes lists a voucher batch's codes, for printing.
	VoucherCodes func(id string) (any, error)
	// SiteFlows correlates the members' flows; nil disables it.
	SiteFlows func(ctx context.Context, all bool) any
	// LocalSecrets keeps local users' password hashes and second factors;
	// nil disables the credential endpoints. Issuer names the system in
	// authenticator apps.
	LocalSecrets localauth.Secrets
	Issuer       string
	// Prefs keeps users' console preferences; nil answers 503.
	Prefs PrefStore
	// Connections lists the connections the node tracks now, for the
	// impact of a change; nil answers 503.
	Connections func() []Conn
	// Identities is who is at which address now (ADR I1); nil hides it.
	Identities func() lanid.View
	// Locate tells an address's country and AS (the intelligence index)
	// for the policy lookup's location matches; nil leaves them conditions.
	Locate func(netip.Addr) (string, uint32)
	// RecentConnections are the flows of the last 24 hours as connections,
	// at most limit (a rule's impact line); nil falls back to Connections.
	RecentConnections func(limit int) []Conn
	// AuditWrite records an operation in the audit log.
	AuditWrite func(actor, op, args string, err error)
	// Consistency runs the consistency checks (ADR I5); nil: none.
	Consistency func(ctx context.Context) (any, error)
	// DevicePorts are the open ports discovery found on the device with an
	// address or MAC (step 3.6: services a new host offers); nil: none.
	DevicePorts func(addr, mac string) []uint16
	// DHCPLeases lists the node's DHCP leases; nil disables it.
	DHCPLeases func(ctx context.Context) (any, error)
	// IntelUpload takes a file for an upload source, IntelPreview reads
	// an unsaved one once; nil refuses.
	IntelUpload func(id string, r io.Reader) (any, error)
	// DDNS updates dynamic DNS entries now and lists the dyndns2 presets;
	// nil refuses.
	DDNS         DynamicDNS
	IntelPreview func(ctx context.Context, src *model.IntelSource, content io.Reader) (any, error)
	// IntelExport writes a source's records in a format; nil refuses.
	IntelExport func(w io.Writer, id, name, format string) error
	// Scanner runs discovery scans (ADR 0012); nil answers 503.
	Scanner Scanner
	// Infra is the infrastructure discovery (ADR 0018), or nil.
	Infra Infra
	// NAC is network access (FreeRADIUS and its decisions), or nil.
	NAC NAC
	// Topology builds the topology's graph (docs/development/design-system/topology); nil
	// answers 503.
	Topology Topology
	// Logs is the node's log store (ADR 0011); nil answers 503.
	Logs *logstore.Store
	// Jobs runs the node's long tasks; nil lists none.
	Jobs *jobs.Runner
	// Naming is the node's own name resolution and time in effect, and
	// NamingTest resolves a name and reads the clock (ADR 0015).
	Naming     func() any
	NamingTest func(r *http.Request, name string) any
	// Diagnose follows one connection through this node; nil disables it.
	Diagnose func(context.Context, diagnose.Query) (diagnose.Report, error)
	// Intel is the node's view of its intelligence records; nil disables
	// the lookup.
	Intel func() *intel.Index
	// ExtDataStatus is what the stores of external data say of their
	// sources (ADR 0032); nil lists the model's objects without it.
	ExtDataStatus ExtDataStatusFunc
	// ExtDataHistory is the history of external data; nil has none.
	ExtDataHistory ExtDataHistory
	// ExtDataStore reads the entries of external data; nil has none.
	ExtDataStore ExtDataStore
	// Enrichment is the enrichment index (countries, AS, network kind);
	// nil answers without it.
	Enrichment func() *intel.Enrichment
	// AddressNames is what the resolver's answers said of an address
	// (dnstap); nil answers without names.
	AddressNames func(netip.Addr) (dnstap.Seen, bool)
	// Audit reads the audit log; nil disables the endpoint.
	Audit AuditReader
	// Assistant answers questions (ADR 0034); nil has none.
	Assistant AssistantAPI
	// Heartbeat is the interval of keep-alive comments on the event stream.
	Heartbeat time.Duration
	// Done, when closed, ends every open event stream. Set it to the
	// server's shutdown signal: a graceful shutdown waits for open requests
	// and an event stream never finishes by itself.
	Done <-chan struct{}

	once     sync.Once
	mux      *http.ServeMux
	patterns []string

	mu      sync.Mutex
	notices map[chan confapply.Notice]struct{}

	previews previewCache
}

// Notice forwards an apply outcome to the event stream. Wire it to the
// engine's Notify option.
func (s *Server) Notice(n confapply.Notice) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.notices {
		select {
		case ch <- n:
		default:
		}
	}
}

type problem struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	// Details depend on Error; see the OpenAPI document.
	CurrentVersion int64                 `json:"current_version,omitempty"`
	Diff           []confstore.FieldDiff `json:"diff,omitempty"`
	Current        model.Entity          `json:"current,omitempty"`
	Fields         []model.FieldError    `json:"fields,omitempty"`
	Problems       []confstore.Problem   `json:"problems,omitempty"`
	UsedBy         []confstore.Use       `json:"used_by,omitempty"`
	Pending        *confapply.Pending    `json:"pending,omitempty"`
	Stage          string                `json:"stage,omitempty"`
	Phase          string                `json:"phase,omitempty"`
	RolledBack     bool                  `json:"rolled_back,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, problem{Error: code, Message: msg})
}

// writeErr maps every error the store and the engine return to a status and
// a machine-readable body.
func (s *Server) writeErr(w http.ResponseWriter, err error) {
	var (
		ve *model.ValidationError
		ce *confstore.ConflictError
		re *confstore.ReferencedError
		ie *confstore.IntegrityError
		se *confapply.StageError
	)
	switch {
	case errors.As(err, &ce):
		p := problem{Error: "conflict", Message: ce.Error(), CurrentVersion: ce.CurrentVersion, Diff: ce.Diff}
		if cur, ok := s.Store.Current().Get(ce.Kind, ce.ID); ok {
			p.Current = model.Mask(cur)
		}
		writeJSON(w, http.StatusConflict, p)
	case errors.As(err, &re):
		writeJSON(w, http.StatusConflict, problem{Error: "in_use", Message: re.Error(), UsedBy: re.UsedBy})
	case errors.As(err, &ve):
		writeJSON(w, http.StatusUnprocessableEntity, problem{Error: "invalid", Message: ve.Error(), Fields: ve.Fields})
	case errors.As(err, &ie):
		writeJSON(w, http.StatusUnprocessableEntity, problem{Error: "inconsistent", Message: ie.Error(), Problems: ie.Problems})
	case errors.As(err, &se):
		status := http.StatusUnprocessableEntity // render or dry run refused the change
		if se.Phase == "apply" || se.Phase == "health" || se.Phase == "rollback" {
			status = http.StatusBadGateway
		}
		writeJSON(w, status, problem{Error: "stage_failed", Message: err.Error(), Stage: se.Stage, Phase: se.Phase, RolledBack: se.RolledBack})
	case errors.Is(err, confapply.ErrPending):
		p := problem{Error: "pending", Message: "a change is waiting for confirmation; confirm it or roll it back first"}
		if pend, ok := s.Engine.Pending(); ok {
			p.Pending = &pend
		}
		writeJSON(w, http.StatusLocked, p)
	case errors.Is(err, cluster.ErrNoQuorum):
		fail(w, http.StatusServiceUnavailable, "no_quorum", "the cluster has no leader: this member is read-only until it can reach a majority")
	case errors.Is(err, confapply.ErrNotLeader), errors.Is(err, cluster.ErrNotLeader):
		fail(w, http.StatusServiceUnavailable, "not_leader", "this member does not lead the cluster; the change has to be made through the leader")
	case errors.Is(err, cluster.ErrGate):
		fail(w, http.StatusConflict, "upgrade_in_progress", err.Error())
	case errors.Is(err, cluster.ErrHalted):
		fail(w, http.StatusServiceUnavailable, "halted", err.Error())
	case errors.Is(err, confapply.ErrOverride):
		fail(w, http.StatusConflict, "override", "a local override is in force on this member; resolve it first")
	case errors.Is(err, confstore.ErrStale):
		fail(w, http.StatusConflict, "stale", "the model changed while the change was being agreed on; try again")
	case errors.Is(err, confapply.ErrOtherPending):
		p := problem{Error: "conflict", Message: "a different change is waiting for confirmation than the one If-Match names; nothing was done"}
		if pend, ok := s.Engine.Pending(); ok {
			p.Pending = &pend
		}
		writeJSON(w, http.StatusConflict, p)
	case errors.Is(err, confapply.ErrNothingPending):
		fail(w, http.StatusConflict, "nothing_pending", "no change is waiting for confirmation")
	case errors.Is(err, confstore.ErrIfMatchNeeded):
		fail(w, http.StatusPreconditionRequired, "precondition_required", "If-Match with the object version is required")
	case errors.Is(err, confstore.ErrNotFound):
		fail(w, http.StatusNotFound, "not_found", err.Error())
	case errors.As(err, new(*http.MaxBytesError)):
		fail(w, http.StatusRequestEntityTooLarge, "too_large", "request body too large")
	case errors.As(err, new(*badRequest)):
		fail(w, http.StatusBadRequest, "bad_request", err.Error())
	default:
		fail(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

type badRequest struct{ msg string }

func (b *badRequest) Error() string { return b.msg }
func bad(format string, a ...any) error {
	return &badRequest{fmt.Sprintf(format, a...)}
}

type ctxKey struct{}

func who(r *http.Request) Identity { return r.Context().Value(ctxKey{}).(Identity) }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.once.Do(s.routes)
	id, ok := s.Identify(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "unauthorized", "authentication required")
		return
	}
	s.mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
}

func (s *Server) routes() {
	if s.Heartbeat <= 0 {
		s.Heartbeat = 20 * time.Second
	}
	s.notices = map[chan confapply.Notice]struct{}{}
	m := &recordingMux{ServeMux: http.NewServeMux()}
	static := func(ctype string, body []byte) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", ctype)
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = w.Write(body)
		}
	}
	m.HandleFunc("GET /api/v1/schema/openapi.json", static("application/json", schema.OpenAPIJSON))
	m.HandleFunc("GET /api/v1/schema/ui.json", static("application/json", schema.UIJSON))
	m.HandleFunc("GET /api/v1/schema/perm.json", static("application/json", schema.PermJSON))
	m.HandleFunc("GET /api/v1/whoami", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, whoami(s.Store.Current(), who(r))) })
	s.prefRoutes(m)
	m.HandleFunc("GET /api/v1/events", s.events)
	m.HandleFunc("GET /api/v1/rulebase", s.ruleBase)
	m.HandleFunc("GET /api/v1/enforcement", s.enforcement)
	m.HandleFunc("POST /api/v1/diagnose", s.diagnoseConn)
	s.infraRoutes(m)
	s.nacRoutes(m)
	s.topologyRoutes(m)
	m.HandleFunc("GET /api/v1/scan-profiles", s.scanProfiles)
	m.HandleFunc("POST /api/v1/scans", s.scanStart)
	m.HandleFunc("GET /api/v1/scans", s.scanList)
	m.HandleFunc("GET /api/v1/scans/{id}", s.scanGet)
	m.HandleFunc("DELETE /api/v1/scans/{id}", s.scanStop)
	m.HandleFunc("GET /api/v1/logs", s.logsFind)
	m.HandleFunc("GET /api/v1/logs/histogram", s.logsHistogram)
	m.HandleFunc("GET /api/v1/logs/stats", s.logsStats)
	m.HandleFunc("GET /api/v1/logs/top", s.logsTop)
	m.HandleFunc("GET /api/v1/settings/effective", s.namingEffective)
	m.HandleFunc("POST /api/v1/settings/effective/test", s.namingTest)
	m.HandleFunc("GET /api/v1/jobs", s.jobsList)
	m.HandleFunc("GET /api/v1/jobs/{id}", s.jobGet)
	m.HandleFunc("DELETE /api/v1/jobs/{id}", s.jobCancel)
	m.HandleFunc("GET /api/v1/runtime", func(w http.ResponseWriter, r *http.Request) {
		out := map[string]any{}
		if s.Runtime != nil && who(r).Can("firewall", "read") {
			out = s.Runtime()
		}
		writeJSON(w, http.StatusOK, out)
	})

	m.HandleFunc("POST /api/v1/wg/tunnel-key", s.wgTunnelKey)
	m.HandleFunc("POST /api/v1/wg/preshared-key", s.wgPresharedKey)
	m.HandleFunc("POST /api/v1/wg/client-keypair", s.wgClientKeypair)
	m.HandleFunc("GET /api/v1/wg-peers/{id}/client-config", s.wgClientConfig)
	m.HandleFunc("GET /api/v1/wifi-networks/{id}/apple-profile", s.wifiAppleProfile)
	m.HandleFunc("POST /api/v1/pki/issue", s.pkiIssue)
	m.HandleFunc("POST /api/v1/pki/import", s.pkiImport)
	m.HandleFunc("GET /api/v1/pki/ca", s.pkiCA)
	m.HandleFunc("GET /api/v1/lb/firewall-hints", s.lbFirewallHints)
	m.HandleFunc("GET /api/v1/intel/catalog", s.intelCatalog)
	m.HandleFunc("GET /api/v1/intel/lookup", s.intelLookup)
	m.HandleFunc("GET /api/v1/extdata", s.extdataList)
	m.HandleFunc("GET /api/v1/extdata/lookup", s.extdataLookup)
	m.HandleFunc("GET /api/v1/extdata/attribution", s.extdataAttribution)
	m.HandleFunc("GET /api/v1/assistant", s.assistantStatus)
	m.HandleFunc("POST /api/v1/assistant/turns", s.assistantAsk)
	m.HandleFunc("GET /api/v1/assistant/health", s.assistantHealth)
	m.HandleFunc("POST /api/v1/assistant/health/probe", s.assistantHealth)
	m.HandleFunc("GET /api/v1/assistant-conversations", s.assistantConversations)
	m.HandleFunc("GET /api/v1/assistant-conversations/{id}", s.assistantConversation)
	m.HandleFunc("DELETE /api/v1/assistant-conversations/{id}", s.assistantDelete)
	m.HandleFunc("GET /api/v1/assistant-conversations/{id}/export", s.assistantExport)
	m.HandleFunc("GET /api/v1/assistant-proposals/{id}", s.assistantProposal)
	m.HandleFunc("POST /api/v1/assistant-proposals/{id}/{action}", s.assistantDecide)
	m.HandleFunc("GET /api/v1/extdata/{key}", s.extdataGet)
	m.HandleFunc("GET /api/v1/extdata/{key}/history", s.extdataHistory)
	m.HandleFunc("GET /api/v1/extdata/{key}/usage", s.extdataUsage)
	m.HandleFunc("GET /api/v1/extdata/{key}/matches", s.extdataMatches)
	m.HandleFunc("GET /api/v1/extdata/{key}/preview", s.extdataPreview)
	m.HandleFunc("GET /api/v1/extdata/{key}/entries", s.extdataEntries)
	m.HandleFunc("GET /api/v1/extdata/{key}/export", s.extdataExport)
	m.HandleFunc("GET /api/v1/extdata/{key}/history/{update}", s.extdataUpdate)
	m.HandleFunc("POST /api/v1/extdata/{key}/accept", s.extdataAccept)
	m.HandleFunc("POST /api/v1/intel-sources/{id}/upload", s.intelUpload)
	m.HandleFunc("POST /api/v1/intel/preview", s.intelPreview)
	m.HandleFunc("GET /api/v1/intel-sources/{id}/export", s.intelExport)
	m.HandleFunc("GET /api/v1/policy-lookup", s.policyLookup)
	m.HandleFunc("GET /api/v1/zone-matrix", s.zoneMatrix)
	m.HandleFunc("GET /api/v1/services/catalog", s.serviceCatalog)
	m.HandleFunc("POST /api/v1/oidc/client-secret", s.oidcClientSecret)
	m.HandleFunc("POST /api/v1/tokens", s.createToken)
	m.HandleFunc("GET /api/v1/audit", s.audit)
	m.HandleFunc("GET /api/v1/cluster", s.clusterStatus)
	m.HandleFunc("GET /api/v1/flows/sites", s.siteFlows)
	m.HandleFunc("GET /api/v1/dhcp/leases", s.dhcpLeases)
	m.HandleFunc("GET /api/v1/users/{id}/credentials", s.userCredentials)
	m.HandleFunc("GET /api/v1/users/{id}/rights", s.userRights)
	m.HandleFunc("POST /api/v1/users/{id}/password", s.setUserPassword)
	m.HandleFunc("POST /api/v1/users/{id}/totp", s.enrollUserTOTP)
	m.HandleFunc("DELETE /api/v1/users/{id}/totp", s.disableUserTOTP)
	m.HandleFunc("POST /api/v1/cluster/init", s.clusterInit)
	m.HandleFunc("POST /api/v1/cluster/join", s.clusterJoin)
	m.HandleFunc("POST /api/v1/cluster/token", s.clusterToken)
	m.HandleFunc("POST /api/v1/cluster/transfer", s.clusterTransfer)
	m.HandleFunc("POST /api/v1/cluster/sign-ins/move", s.clusterMoveSignIns)
	m.HandleFunc("POST /api/v1/cluster/snapshot", s.clusterSnapshot)
	m.HandleFunc("POST /api/v1/ha/stonith", s.stonith)
	m.HandleFunc("GET /api/v1/fence-devices/{id}/status", s.fenceStatus)
	m.HandleFunc("GET /api/v1/voucher-batches/{id}/codes", s.voucherCodes)
	m.HandleFunc("POST /api/v1/cluster/members/{id}/{action}", s.clusterMember)
	m.HandleFunc("DELETE /api/v1/cluster/members/{id}", s.clusterMember)
	m.HandleFunc("POST /api/v1/cluster/override", s.clusterOverride)
	m.HandleFunc("DELETE /api/v1/cluster/override", s.clusterResolveOverride)
	m.HandleFunc("POST /api/v1/hosts/related", s.hostRelated)
	m.HandleFunc("POST /api/v1/access-policies/try", s.accessTry)
	m.HandleFunc("GET /api/v1/hosts/{id}/release", s.hostRelease)
	m.HandleFunc("GET /api/v1/consistency", s.consistency)
	m.HandleFunc("GET /api/v1/changesets", s.listChangeSets)
	m.HandleFunc("POST /api/v1/changesets", s.createChangeSet)
	m.HandleFunc("GET /api/v1/changesets/{id}", s.getChangeSet)
	m.HandleFunc("DELETE /api/v1/changesets/{id}", s.deleteChangeSet)
	m.HandleFunc("POST /api/v1/plan", s.plan)
	m.HandleFunc("POST /api/v1/impact", s.impact)
	m.HandleFunc("POST /api/v1/rule-impact", s.ruleImpact)
	m.HandleFunc("GET /api/v1/identity-bindings", s.identityBindings)
	m.HandleFunc("GET /api/v1/apply", s.applyStatus)
	m.HandleFunc("POST /api/v1/apply", s.apply)
	m.HandleFunc("POST /api/v1/apply/confirm", s.confirm)
	m.HandleFunc("POST /api/v1/apply/rollback", s.rollback)
	m.HandleFunc("GET /api/v1/history", s.history)
	m.HandleFunc("GET /api/v1/history/verify", s.verifyHistory)
	m.HandleFunc("POST /api/v1/history/{index}/revert", s.revert)
	m.HandleFunc("GET /api/v1/export", s.export)
	m.HandleFunc("POST /api/v1/import", s.importSnapshot)

	m.HandleFunc("POST /api/v1/dynamic-dns/{id}/update", s.dynamicDNSUpdate)
	m.HandleFunc("GET /api/v1/dynamic-dns/presets", s.dynamicDNSPresets)
	m.HandleFunc("GET /api/v1/search", s.search)
	m.HandleFunc("GET /api/v1/{plural}", s.kind(s.list, "read"))
	m.HandleFunc("POST /api/v1/{plural}", s.kind(s.create, "write"))
	m.HandleFunc("GET /api/v1/{plural}/{id}", s.kind(s.get, "read"))
	m.HandleFunc("PUT /api/v1/{plural}/{id}", s.kind(s.update, "write"))
	m.HandleFunc("DELETE /api/v1/{plural}/{id}", s.kind(s.remove, "write"))
	m.HandleFunc("GET /api/v1/{plural}/{id}/used-by", s.kind(s.usedBy, "read"))
	m.HandleFunc("GET /api/v1/{plural}/{id}/uses", s.kind(s.uses, "read"))
	m.HandleFunc("GET /api/v1/{plural}/{id}/references", s.kind(s.references, "read"))
	m.HandleFunc("POST /api/v1/policy-sets/{id}/sync", func(w http.ResponseWriter, r *http.Request) {
		info, _ := model.Lookup(string(model.KindPolicySet))
		s.syncPolicySet(w, r, info)
	})
	m.HandleFunc("POST /api/v1/policy-set-instances/{id}/sync", func(w http.ResponseWriter, r *http.Request) {
		info, _ := model.Lookup(string(model.KindPolicySetInstance))
		s.syncPolicySet(w, r, info)
	})
	m.HandleFunc("POST /api/v1/policy-set-instances/{id}/detach", s.detachInstance)
	m.HandleFunc("PUT /api/v1/credentials/{id}/value", s.putCredentialValue)
	m.HandleFunc("POST /api/v1/credentials/{id}/test", s.testCredential)
	m.HandleFunc("GET /api/v1/credentials/status", s.credentialStatus)
	m.HandleFunc("GET /api/v1/{plural}/{id}/effective", s.kind(s.effective, "read"))
	s.mux, s.patterns = m.ServeMux, m.patterns
}

// recordingMux remembers what was registered so a test can hold the
// generated OpenAPI document against the routes that really exist.
type recordingMux struct {
	*http.ServeMux
	patterns []string
}

func (m *recordingMux) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	m.patterns = append(m.patterns, pattern)
	m.ServeMux.HandleFunc(pattern, h)
}

// kind resolves the URL segment and enforces the permission for its area.
func (s *Server) kind(h func(http.ResponseWriter, *http.Request, model.KindInfo), verb string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		info, ok := model.Lookup(r.PathValue("plural"))
		if !ok || info.Plural != r.PathValue("plural") {
			fail(w, http.StatusNotFound, "not_found", "unknown resource")
			return
		}
		if !who(r).mayKindAnywhere(info, verb) {
			msg := fmt.Sprintf("needs %s:%s", info.Desc.Perm, map[string]string{"read": "view", "write": "create"}[verb])
			if verb == "write" && s.Decided != nil {
				s.Decided(who(r).Name, authz.Request{Action: "create", Resource: info.Desc.Perm, Anywhere: true}, authz.Decision{Reason: msg})
			}
			fail(w, http.StatusForbidden, "forbidden", msg)
			return
		}
		h(w, r, info)
	}
}

// mayKindAnywhere: may the identity read objects of the kind (view), or
// change some (any of create, update, delete), perhaps only at one site?
func (i Identity) mayKindAnywhere(info model.KindInfo, verb string) bool {
	actions := []string{"view"}
	if verb == "write" {
		actions = []string{"create", "update", "delete"}
	}
	for _, a := range actions {
		r := authz.Request{Action: a, Resource: info.Desc.Perm, Anywhere: true}
		if a == "update" {
			r.Groups = groupsOf(info.Kind)
		}
		if authz.Decide(i.Permissions, r, nil).Allow {
			return true
		}
		// An update limited to some field groups is still a change.
		if a == "update" {
			for _, g := range groupsOf(info.Kind) {
				r.Groups = []string{g}
				if authz.Decide(i.Permissions, r, nil).Allow {
					return true
				}
			}
		}
	}
	return false
}

// authorize decides every object a set of ops touches, where it is now
// and where it will be (ADR Z1, Z2): create and delete need the kind's
// action, an update the field groups it changes.
func (s *Server) authorize(id Identity, st *confstore.State, ops []confstore.Op) error {
	for _, op := range ops {
		info, ok := model.Lookup(string(op.Kind))
		if !ok {
			return bad("unknown kind %q", op.Kind)
		}
		req := authz.Request{Resource: info.Desc.Perm, Principal: id.Name, MemberOf: memberOf(st)}
		var cur, next model.Entity
		if c, ok := st.Get(op.Kind, op.ID); ok {
			cur = c
		}
		if op.Type != confstore.OpDelete && len(op.Object) > 0 {
			if e, err := model.Decode(op.Kind, op.Object); err == nil {
				next = e
			}
		}
		// The object the scopes look at: the new one, or for a delete the
		// one that goes. An update must be allowed for the object as it is
		// and as it will be (it cannot move itself out of reach).
		req.Object = next
		if next == nil {
			req.Object = cur
		}
		switch {
		case op.Type == confstore.OpDelete:
			req.Action = "delete"
		case op.Type == confstore.OpCreate || cur == nil:
			req.Action = "create"
		default:
			req.Action = "update"
			req.Groups = changedGroups(op.Kind, cur, next)
		}
		var scopes []model.Scope
		if op.Type != confstore.OpCreate {
			if cur, ok := st.Get(op.Kind, op.ID); ok {
				scopes = append(scopes, cur.GetMeta().Scope)
			}
		}
		if op.Type != confstore.OpDelete && len(op.Object) > 0 {
			if e, err := model.Decode(op.Kind, op.Object); err == nil {
				scopes = append(scopes, e.GetMeta().Scope)
			}
		}
		if len(scopes) == 0 {
			scopes = []model.Scope{model.ScopeGlobal}
		}
		for _, sc := range scopes {
			if sc == "" {
				sc = model.ScopeGlobal
			}
			req.Scope = sc
			d := authz.Decide(id.Permissions, req, SiteOf(st))
			if d.Allow && req.Action == "update" && cur != nil && next != nil {
				before := req
				before.Object = cur
				if b := authz.Decide(id.Permissions, before, SiteOf(st)); !b.Allow {
					d = b
				}
			}
			if s.Decided != nil {
				s.Decided(id.Name, req, d)
			}
			if !d.Allow {
				return &forbidden{d.Reason}
			}
		}
		if err := checkServerOwned(id, st, op); err != nil {
			return err
		}
	}
	return nil
}

type forbidden struct{ msg string }

func (f *forbidden) Error() string { return f.msg }

func (s *Server) deny(w http.ResponseWriter, err error) bool {
	var f *forbidden
	if errors.As(err, &f) {
		fail(w, http.StatusForbidden, "forbidden", f.msg)
		return true
	}
	if err != nil {
		s.writeErr(w, err)
		return true
	}
	return false
}

func etag(v int64) string { return `"` + strconv.FormatInt(v, 10) + `"` }

// ifMatch parses the If-Match header into a version; 0 means absent.
func ifMatch(r *http.Request) (int64, error) {
	h := strings.TrimSpace(r.Header.Get("If-Match"))
	if h == "" {
		return 0, nil
	}
	h = strings.Trim(strings.TrimPrefix(h, "W/"), `"`)
	v, err := strconv.ParseInt(h, 10, 64)
	if err != nil || v <= 0 {
		return 0, bad("If-Match must be the object version from ETag")
	}
	return v, nil
}

func readBody(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, error) {
	return io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
}

func (s *Server) writeObject(w http.ResponseWriter, r *http.Request, status int, e model.Entity) {
	w.Header().Set("ETag", etag(e.GetMeta().Version))
	out, withheld := s.answer(who(r), e)
	if len(withheld) > 0 {
		// The fields left out for want of view.personal, so the console
		// can say why they are empty (ADR Z2).
		w.Header().Set("Testudo-Withheld", strings.Join(withheld, ","))
	}
	writeJSON(w, status, out)
}

// answer is an object as the caller may see it (ADR A4, Z2): secrets
// masked, personal data left out without view.personal on the kind at
// the object's scope. withheld names the personal fields left out.
func (s *Server) answer(id Identity, e model.Entity) (model.Entity, []string) {
	info, ok := model.Lookup(string(e.Kind()))
	personal := true
	if ok {
		sc := e.GetMeta().Scope
		if sc == "" {
			sc = model.ScopeGlobal
		}
		personal = authz.Decide(id.Permissions, authz.Request{Action: "view.personal", Resource: info.Desc.Perm, Scope: sc}, SiteOf(s.Store.Current())).Allow
	}
	out := model.Redact(e, model.ForAPI, personal)
	if personal {
		return out, nil
	}
	return out, personalFields(e.Kind())
}

// personalFields lists a kind's personal fields by JSON path.
func personalFields(k model.Kind) []string {
	var out []string
	for _, a := range model.Annotations() {
		if a.Kind == k && a.Note.Sensitive == "personal" {
			out = append(out, a.Path)
		}
	}
	return out
}

func (s *Server) list(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	st := s.Store.Current()
	id := who(r)
	objs := st.List(info.Kind)
	// ?with=used_by adds to every object how many others reference it, so a
	// list can show what is unused.
	var used map[string]int
	if r.URL.Query().Get("with") == "used_by" {
		used = st.UsedByCounts(info.Kind)
	}
	out := make([]json.RawMessage, 0, len(objs))
	for _, e := range objs {
		if !id.mayView(st, info, e.GetMeta().Scope, e) {
			continue
		}
		shown, _ := s.answer(id, e)
		b, err := json.Marshal(shown)
		if err != nil {
			fail(w, http.StatusInternalServerError, "internal", err.Error())
			return
		}
		if used != nil && len(b) > 1 && b[0] == '{' {
			b = append([]byte(fmt.Sprintf(`{"used_by":%d,`, used[e.GetMeta().ID])), b[1:]...)
		}
		out = append(out, b)
	}
	// ?q= (the console table's terms), ?sort=, ?offset= and ?limit= answer
	// lists too large for a browser to hold whole; Testudo-Total says how
	// many objects matched.
	qv := r.URL.Query()
	if qv.Has("q") || qv.Has("sort") || qv.Has("limit") || qv.Has("offset") {
		terms := query.Parse(qv.Get("q"))
		objs := make([]map[string]any, 0, len(out))
		for _, b := range out {
			var o map[string]any
			if json.Unmarshal(b, &o) == nil && query.Match(o, terms) {
				objs = append(objs, o)
			}
		}
		query.Sort(objs, query.ParseSort(qv.Get("sort")))
		total := len(objs)
		off, _ := strconv.Atoi(qv.Get("offset"))
		lim, err := strconv.Atoi(qv.Get("limit"))
		if err != nil || lim <= 0 || lim > 10000 {
			lim = 10000
		}
		off = min(max(off, 0), total)
		w.Header().Set("Testudo-Total", strconv.Itoa(total))
		writeJSON(w, http.StatusOK, objs[off:min(off+lim, total)])
		return
	}
	w.Header().Set("Testudo-Total", strconv.Itoa(len(out)))
	writeJSON(w, http.StatusOK, out)
}

// readable returns the object the path names when the caller may read it,
// answering for the caller when not.
func (s *Server) readable(w http.ResponseWriter, r *http.Request, info model.KindInfo) (model.Entity, bool) {
	st := s.Store.Current()
	e, ok := st.Get(info.Kind, r.PathValue("id"))
	if !ok || !who(r).mayView(st, info, e.GetMeta().Scope, e) {
		// Not found either way: an object one may not read is not there.
		fail(w, http.StatusNotFound, "not_found", "no such object")
		return nil, false
	}
	return e, true
}

func (s *Server) get(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	e, ok := s.readable(w, r, info)
	if !ok {
		return
	}
	s.writeObject(w, r, http.StatusOK, e)
}

func (s *Server) usedBy(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	if _, ok := s.readable(w, r, info); !ok {
		return
	}
	st := s.Store.Current()
	uses := []confstore.Use{}
	for _, u := range st.UsedBy(info.Kind, r.PathValue("id")) {
		if s.visible(who(r), st, u.Kind, u.ID) {
			uses = append(uses, u)
		}
	}
	writeJSON(w, http.StatusOK, uses)
}

// uses lists the objects this one references.
func (s *Server) uses(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	e, ok := s.readable(w, r, info)
	if !ok {
		return
	}
	st := s.Store.Current()
	out := []confstore.Use{}
	for _, ref := range model.Refs(e) {
		k := st.Target(ref)
		if k == "" {
			k = ref.Target
		}
		if !s.visible(who(r), st, k, ref.ID) {
			continue
		}
		u := confstore.Use{Kind: k, ID: ref.ID, Field: ref.Field, Role: ref.Role}
		if t, ok := st.Get(k, ref.ID); ok {
			u.Name = t.GetMeta().Name
		}
		out = append(out, u)
	}
	writeJSON(w, http.StatusOK, out)
}

// references lists what an object uses (direction=uses) or what uses it
// (direction=used_by, the default), up to depth steps (1 to 3): direct
// references with their role and its phrase, objects made with it, and
// relations derived from addresses. Objects the caller may not read are
// left out.
func (s *Server) references(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	if _, ok := s.readable(w, r, info); !ok {
		return
	}
	dir := r.URL.Query().Get("direction")
	if dir == "" {
		dir = "used_by"
	}
	if dir != "used_by" && dir != "uses" {
		fail(w, http.StatusBadRequest, "invalid", "direction is used_by or uses")
		return
	}
	depth, _ := strconv.Atoi(r.URL.Query().Get("depth"))
	refs, err := s.Store.Current().References(info.Kind, r.PathValue("id"), dir, depth)
	if err != nil {
		fail(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	type item struct {
		confstore.Reference
		Phrase string `json:"phrase,omitempty"`
	}
	out := []item{}
	id := who(r)
	for _, ref := range refs {
		if !s.visible(id, s.Store.Current(), ref.Kind, ref.ID) {
			continue
		}
		it := item{Reference: ref}
		if role, ok := model.RefRoles[ref.Role]; ok {
			it.Phrase = role.Uses
		}
		out = append(out, it)
	}
	writeJSON(w, http.StatusOK, map[string]any{"direction": dir, "items": out})
}

// effective returns the object as one node sees it and where each
// overridden field comes from.
func (s *Server) effective(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	e, ok := s.readable(w, r, info)
	if !ok {
		return
	}
	site, node := r.URL.Query().Get("site"), r.URL.Query().Get("node")
	eff, origins, err := model.Effective(e, site, node)
	if err != nil {
		s.writeErr(w, bad("%v", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"object": func() model.Entity { o, _ := s.answer(who(r), eff); return o }(), "origins": origins,
		"base_scope": e.GetMeta().Scope, "applies": model.AppliesTo(e, site, node),
	})
}

// legacyToken refuses a secret written inline: secrets are credentials
// now (ADR 0007; the store moved the old ones).
func legacyToken(e model.Entity) error {
	var fields []model.FieldError
	for _, m := range model.MovedSecretsOf(e.Kind()) {
		if v := m.Inline(e); v != nil && *v != "" && *v != model.SecretMask {
			fields = append(fields, model.FieldError{Field: m.Field, Rule: "moved",
				Message: "secrets are credentials now: make one under Credentials and pick it in " + m.Credential})
		}
	}
	if fields == nil {
		return nil
	}
	return &model.ValidationError{Kind: e.Kind(), ID: e.GetMeta().ID, Fields: fields}
}

// legacyAlias refuses a new alias of addresses or ports: those are hosts,
// host groups and services now (ADR 0009; the store moves the old ones).
func legacyAlias(e model.Entity) error {
	a, ok := e.(*model.Alias)
	if !ok {
		return nil
	}
	switch a.Type {
	case "host", "network":
		return &model.ValidationError{Kind: model.KindAlias, ID: a.ID, Fields: []model.FieldError{{Field: "type", Rule: "moved",
			Message: "addresses and networks are hosts and host groups now (Hosts); aliases are for content filled at run time"}}}
	case "port":
		return &model.ValidationError{Kind: model.KindAlias, ID: a.ID, Fields: []model.FieldError{{Field: "type", Rule: "moved",
			Message: "ports are services and service groups now (Services); aliases are for content filled at run time"}}}
	}
	return nil
}

func (s *Server) create(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	body, err := readBody(w, r, 1<<20)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	// A credential's value may come along; it is not part of the object.
	var value string
	if info.Kind == model.KindCredential {
		body, value = splitValue(body)
	}
	deprecatedFields(w, info.Kind, body)
	e, err := model.Decode(info.Kind, body)
	if err != nil {
		s.writeErr(w, bad("%v", err))
		return
	}
	if err := legacyAlias(e); err != nil {
		s.writeErr(w, err)
		return
	}
	if err := legacyToken(e); err != nil {
		s.writeErr(w, err)
		return
	}
	if e.GetMeta().ID == "" {
		e.GetMeta().ID = confstore.NewID()
	}
	undo := func() {}
	if c, ok := e.(*model.Credential); ok {
		if undo, err = s.credentialOnCreate(r, c, value); s.deny(w, err) {
			return
		}
	}
	obj, _ := json.Marshal(e)
	rec := &statusRecorder{ResponseWriter: w}
	s.write(rec, r, confstore.Op{Type: confstore.OpCreate, Kind: info.Kind, ID: e.GetMeta().ID, Object: obj}, http.StatusCreated)
	if rec.status >= 300 {
		undo()
	}
}

func (s *Server) update(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	v, err := ifMatch(r)
	if err == nil && v == 0 {
		err = confstore.ErrIfMatchNeeded
	}
	if err != nil {
		s.writeErr(w, err)
		return
	}
	body, err := readBody(w, r, 1<<20)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	deprecatedFields(w, info.Kind, body)
	e, err := model.Decode(info.Kind, body)
	if err != nil {
		s.writeErr(w, bad("%v", err))
		return
	}
	if err := legacyAlias(e); err != nil {
		s.writeErr(w, err)
		return
	}
	if err := legacyToken(e); err != nil {
		s.writeErr(w, err)
		return
	}
	id := r.PathValue("id")
	if e.GetMeta().ID != "" && e.GetMeta().ID != id {
		s.writeErr(w, bad("the id in the body does not match the URL"))
		return
	}
	e.GetMeta().ID = id
	// Restore masked secrets here so a draft never stores the mask.
	if cur, ok := s.Store.Current().Get(info.Kind, id); ok {
		model.KeepMaskedSecrets(e, cur)
		keepServerOwned(e, cur)
		// Whether a credential's value is set is the server's to say.
		if c, ok := e.(*model.Credential); ok {
			old := cur.(*model.Credential)
			c.ValueSet, c.SetAt, c.SetBy = old.ValueSet, old.SetAt, old.SetBy
		}
	} else if c, ok := e.(*model.Credential); ok {
		// Only in a change set so far: as it was created there.
		c.ValueSet, c.SetAt, c.SetBy = false, time.Time{}, ""
		if old := s.stagedCredential(r.URL.Query().Get("changeset"), id); old != nil {
			c.ValueSet, c.SetAt, c.SetBy = old.ValueSet, old.SetAt, old.SetBy
		}
	}
	obj, _ := json.Marshal(e)
	s.write(w, r, confstore.Op{Type: confstore.OpUpdate, Kind: info.Kind, ID: id, Object: obj, IfMatch: v}, http.StatusOK)
}

func (s *Server) remove(w http.ResponseWriter, r *http.Request, info model.KindInfo) {
	v, err := ifMatch(r)
	if err == nil && v == 0 {
		err = confstore.ErrIfMatchNeeded
	}
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.write(w, r, confstore.Op{Type: confstore.OpDelete, Kind: info.Kind, ID: r.PathValue("id"), IfMatch: v}, http.StatusNoContent)
}

// write either records the op in a change set (?changeset=) or applies it
// right away, which opens the confirmation window.
func (s *Server) write(w http.ResponseWriter, r *http.Request, op confstore.Op, okStatus int) {
	id := who(r)
	ops := append(dependents(s.Store.Current(), op), op)
	if err := s.authorize(id, s.Store.Current(), ops); s.deny(w, err) {
		return
	}
	if csID := r.URL.Query().Get("changeset"); csID != "" {
		var cs confstore.ChangeSet
		var err error
		for _, o := range ops {
			if cs, err = s.addToChangeSet(r.Context(), id, csID, o); err != nil {
				break
			}
		}
		if s.deny(w, err) {
			return
		}
		w.Header().Set("Testudo-Changeset", cs.ID)
		writeJSON(w, http.StatusAccepted, map[string]any{"changeset": cs.ID, "changeset_version": cs.Version, "ops": len(cs.Ops)})
		return
	}
	pend, err := s.Engine.Apply(r.Context(), id.Name, "", ops)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	setPending(w, pend)
	defer s.answered(pend)
	if op.Type == confstore.OpDelete {
		w.WriteHeader(okStatus)
		return
	}
	e, _ := s.Store.Current().Get(op.Kind, op.ID)
	s.writeObject(w, r, okStatus, e)
}

// setPending tells the client that the change is live but unconfirmed.
// answered tells the engine that the client was answered that change p
// waits for confirmation; deferred by a handler, after its answer is
// written. The rollback's log line names the time (#124).
func (s *Server) answered(p confapply.Pending) {
	if !p.Direct && p.Index > 0 {
		s.Engine.Answered(p.Index)
	}
}

func setPending(w http.ResponseWriter, p confapply.Pending) {
	if p.Direct {
		// Nothing running changed: no countdown (ADR 0017).
		w.Header().Set("Testudo-Applied-Directly", strconv.FormatInt(p.Index, 10))
		return
	}
	w.Header().Set("Testudo-Pending", strconv.FormatInt(p.Index, 10))
	w.Header().Set("Testudo-Confirm-By", p.Deadline.Format(time.RFC3339))
}

// mergeOp folds a new op into a draft so that each object appears once.
func mergeOp(ops []confstore.Op, op confstore.Op) ([]confstore.Op, error) {
	i := slices.IndexFunc(ops, func(o confstore.Op) bool { return o.Kind == op.Kind && o.ID == op.ID })
	if i < 0 {
		return append(ops, op), nil
	}
	old := ops[i]
	switch {
	case old.Type == confstore.OpDelete:
		return nil, bad("the change set already deletes this object")
	case op.Type == confstore.OpCreate:
		return nil, bad("the change set already contains this object")
	case old.Type == confstore.OpCreate && op.Type == confstore.OpDelete:
		return slices.Delete(ops, i, i+1), nil // created and removed inside the draft
	case old.Type == confstore.OpCreate:
		ops[i].Object = op.Object // still a create, with the edited content
	default:
		// Keep the version the draft was first based on, so a change made
		// outside the draft in the meantime still surfaces as a conflict.
		op.IfMatch = old.IfMatch
		ops[i] = op
	}
	return ops, nil
}

func (s *Server) addToChangeSet(ctx context.Context, id Identity, csID string, op confstore.Op) (confstore.ChangeSet, error) {
	if err := s.authorize(id, s.Store.Current(), []confstore.Op{op}); err != nil {
		return confstore.ChangeSet{}, err
	}
	for attempt := 0; ; attempt++ {
		cs, ok := s.Store.Current().ChangeSet(csID)
		if !ok {
			return cs, fmt.Errorf("%w: change set %s", confstore.ErrNotFound, csID)
		}
		if cs.Owner != id.Name && !id.Can(SystemArea, "write") {
			return cs, &forbidden{"only the owner may add to this change set"}
		}
		ops, err := mergeOp(slices.Clone(cs.Ops), op)
		if err != nil {
			return cs, err
		}
		// Reject what could never be applied, while the author is looking.
		if _, _, err := s.Store.Preview(id.Name, ops); err != nil {
			return cs, err
		}
		cs.Ops = ops
		out, err := s.Store.PutChangeSet(ctx, id.Name, cs, cs.Version)
		var ce *confstore.ConflictError
		if errors.As(err, &ce) && attempt < 3 {
			continue // someone else edited the draft; redo on the new version
		}
		return out, err
	}
}

// ServicesArea guards DHCP, DNS and NTP.
const ServicesArea = "services"

// dhcpLeases lists the addresses this node's DHCP servers handed out.
func (s *Server) dhcpLeases(w http.ResponseWriter, r *http.Request) {
	if s.DHCPLeases == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "DHCP is not available on this node")
		return
	}
	if !who(r).Can(ServicesArea, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs services:read")
		return
	}
	leases, err := s.DHCPLeases(r.Context())
	if err != nil {
		fail(w, http.StatusBadGateway, "unavailable", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, leases)
}

// deprecatedFields tells a client that wrote a rule in the schema-3 form
// (ADR P2: accepted for one release) which fields to use instead.
func deprecatedFields(w http.ResponseWriter, kind model.Kind, body []byte) {
	if kind != model.KindFilterRule && kind != model.KindPolicySetInstance {
		return
	}
	if old := model.DeprecatedRuleFields(body); len(old) > 0 {
		w.Header().Set("Deprecation", "true")
		w.Header().Add("Warning", `299 testudo "`+strings.Join(old, ", ")+` are deprecated: use from_zones, to_zones, from_addresses and to_addresses (This firewall is the zone this-firewall)"`)
	}
}

// KindRights is what a principal may do with a kind's objects somewhere
// (ADR Z4): the console shows actions it may not use disabled, with the
// permission that is missing.
type KindRights struct {
	View   bool `json:"view"`
	Create bool `json:"create"`
	Delete bool `json:"delete"`
	// Update lists the field groups it may change; empty is none.
	Update []string `json:"update,omitempty"`
	// Resource is the kind's resource, for the missing permission's name.
	Resource string `json:"resource"`
	// CreateAt lists the sites and nodes ("site:<id>", "node:<id>") where
	// a holder who may not create the kind everywhere may create it: the
	// scopes a new object's form offers. Empty when Create is everywhere
	// or nowhere.
	CreateAt []string `json:"create_at,omitempty"`
}

// whoami is the caller with what they may do per kind.
// ConsoleCan is what the console hides when the server would refuse it:
// the audit log, and tests that make the node reach out.
type ConsoleCan struct {
	Audit    bool `json:"audit"`
	Diagnose bool `json:"diagnose"`
}

// whoami is the caller with what they may do per kind. Places names the
// sites and nodes the caller's permissions are limited to, for a caller
// who may not read the sites themselves.
func whoami(st *confstore.State, id Identity) any {
	return struct {
		Identity
		May    map[string]KindRights `json:"may"`
		Can    ConsoleCan            `json:"can"`
		Places map[string]string     `json:"places,omitempty"`
	}{id, rightsFor(id.Permissions), ConsoleCan{Audit: mayReadAudit(id), Diagnose: mayDiagnose(id)}, placesOf(st, id.Permissions)}
}

// placesOf names the sites and nodes perms are limited to, by scope.
func placesOf(st *confstore.State, perms []string) map[string]string {
	out := map[string]string{}
	for _, sc := range limitedScopes(perms) {
		kind, id, _ := strings.Cut(string(sc), ":")
		k := model.KindSite
		if kind == "node" {
			k = model.KindClusterNode
		}
		if st == nil {
			continue
		}
		if e, ok := st.Get(k, id); ok {
			out[string(sc)] = e.GetMeta().Name
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// limitedScopes are the site and node scopes perms name, once each, in
// their order.
func limitedScopes(perms []string) []model.Scope {
	var out []model.Scope
	seen := map[model.Scope]bool{}
	for _, g := range authz.Expand(perms) {
		k, _, _ := strings.Cut(string(g.Scope), ":")
		if (k == "site" || k == "node") && !seen[g.Scope] {
			seen[g.Scope] = true
			out = append(out, g.Scope)
		}
	}
	return out
}

// rightsFor is per kind what the holder of perms may do somewhere.
func rightsFor(perms []string) map[string]KindRights {
	id := Identity{Permissions: perms}
	may := map[string]KindRights{}
	for _, k := range model.Kinds() {
		r := KindRights{Resource: k.Desc.Perm}
		ask := func(a string, groups ...string) bool {
			return authz.Decide(id.Permissions, authz.Request{Action: a, Resource: k.Desc.Perm, Groups: groups, Anywhere: true}, nil).Allow
		}
		r.View, r.Create, r.Delete = ask("view"), ask("create"), ask("delete")
		// Grants and device certificates only come from their flows.
		// Phones are paired by their own user (My account), not created.
		if systemMade[k.Kind] || k.Kind == model.KindMobileDevice {
			r.Create = false
		}
		if r.Create && !authz.Decide(id.Permissions, authz.Request{Action: "create", Resource: k.Desc.Perm, Scope: model.ScopeGlobal}, nil).Allow {
			for _, sc := range limitedScopes(id.Permissions) {
				if authz.Decide(id.Permissions, authz.Request{Action: "create", Resource: k.Desc.Perm, Scope: sc}, nil).Allow {
					r.CreateAt = append(r.CreateAt, string(sc))
				}
			}
		}
		for _, g := range groupsOf(k.Kind) {
			if ask("update", g) {
				r.Update = append(r.Update, g)
			}
		}
		may[string(k.Kind)] = r
	}
	return may
}

// dependents are the objects that go with op: a phone's own WireGuard peer
// goes with the phone (ADR 0042).
func dependents(st *confstore.State, op confstore.Op) []confstore.Op {
	if op.Type != confstore.OpDelete || op.Kind != model.KindMobileDevice {
		return nil
	}
	var out []confstore.Op
	for _, e := range st.List(model.KindWGPeer) {
		if p := e.(*model.WGPeer); p.Device.ID == op.ID {
			out = append(out, confstore.Op{Type: confstore.OpDelete, Kind: model.KindWGPeer, ID: p.ID, IfMatch: p.Version})
		}
	}
	return out
}
