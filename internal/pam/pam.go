// Package pam is Testudo's privileged-access control plane: requests for
// access, their approval, and grants - the just-in-time, time-boxed
// permissions a request turns into, which end on time with their live
// connections cut.
//
// What can be reached and who may ask for it are the configuration model's
// access resources and policies (the Catalog). An active grant is an
// access_grant object of the model, which the packet filter renders for the
// user's WireGuard peers like any other rule (the Enforcer). Requests,
// decisions and the hash-chained access-event log stay in the node's
// database; the privileged helper's conntrack access kills sessions and
// tcpdump records them.
package pam

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/counters"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/storage"
)

// Resource kinds. l3 is a plain network reach; ssh / rdp / https additionally
// carry a broker reference used by the Guacamole / SSH-CA integrations.
const (
	KindL3    = "l3"
	KindSSH   = "ssh"
	KindRDP   = "rdp"
	KindHTTPS = "https"
)

// Grant states.
const (
	StatePending = "pending"
	StateActive  = "active"
	StateExpired = "expired"
	StateRevoked = "revoked"
	StateDenied  = "denied"
)

// Limits that are policy independent.
const (
	MaxBreakGlassTTL = 4 * time.Hour
	minJustification = 3
	breakGlassMinJus = 10
)

// Subject is the authenticated human making a request or decision.
type Subject struct {
	Name string
	Role auth.Role
	MFA  bool
	// Device is the paired phone the subject acts through, when the call
	// came with its signature (ADR 0042); the access log names it.
	Device string
}

// viaDevice is the access log's note of the phone a decision came from.
func (s Subject) viaDevice() string {
	if s.Device == "" {
		return ""
	}
	return " (device " + s.Device + ")"
}

// Store keeps requests and the access-event log.
type Store interface {
	UpsertPAMGrant(ctx context.Context, g storage.PAMGrant) error
	GetPAMGrant(ctx context.Context, id string) (storage.PAMGrant, error)
	ListPAMGrants(ctx context.Context, states []string, limit int) ([]storage.PAMGrant, error)
	AppendAccessEvent(ctx context.Context, e storage.AccessEvent) (storage.AccessEvent, error)
	ListAccessEvents(ctx context.Context, limit int) ([]storage.AccessEvent, error)
	VerifyAccessEvents(ctx context.Context) (checked int, broken int64, err error)
}

// ChainReporter is a store that keeps the access logs of several members
// and reports the check of each one's chain.
type ChainReporter interface {
	Chains(ctx context.Context) []storage.ChainStatus
}

// Catalog is what the configuration model says about access: the
// resources, the policies that let a subject ask, and the tunnel addresses
// of a user's WireGuard peers.
type Catalog interface {
	Resource(id string) (storage.PAMResource, bool)
	Resources() []storage.PAMResource
	// Policies returns the policies for the resource that let subj ask.
	Policies(subj Subject, resourceID string) []storage.PAMPolicy
	AllPolicies() []storage.PAMPolicy
	// PeerIPs are the addresses a user's grant under a policy is used
	// from: their WireGuard peers, or for a policy used from zones (ADR
	// 0041) the devices tied to them now, with fromZones set.
	PeerIPs(user, policyID string) (ips []string, fromZones bool)
	// PeerUsers maps the public keys of bound peers to their users.
	PeerUsers() map[string]string
}

// Enforcer makes a grant take effect and ends it: an access_grant object
// of the model, rendered by the packet filter on every member.
type Enforcer interface {
	Grant(ctx context.Context, g storage.PAMGrant) error
	Ungrant(ctx context.Context, grantID string) error
}

// Flows lets the manager kill live connections when a grant ends. The query
// is filtered on the privileged side (peer sources → resource), so only the
// grant's own flows cross the privsep socket.
type Flows interface {
	ListConntrackQuery(netops.ConntrackQuery) (netops.ConntrackResult, error)
	FlushConntrack(netops.ConntrackFlow) error
}

// Capturer records a grant's traffic (metadata-level session recording).
// nil is allowed: grants then run without a capture.
type Capturer interface {
	Start(name, iface, bpf string) (id string, err error)
	Stop(id string) error
}

// Broker turns an ssh / rdp grant into a brokered session (Guacamole): the
// user never holds the target credential. Activation failures are recorded
// but do not block the L3 grant; nil disables brokering.
type Broker interface {
	Activate(ctx context.Context, g storage.PAMGrant, res storage.PAMResource) (ref string, err error)
	Deactivate(ctx context.Context, ref string) error
	LaunchURL(ref string) string
}

// Options configures a Manager.
type Options struct {
	Device       string // wg device grants are scoped to (iifname), e.g. "wg0"
	CaptureIface string // interface to capture on; defaults to the device
	// DeviceOf names the device when it can change (the node's tunnels);
	// "" falls back to Device.
	DeviceOf func() string
	Now      func() time.Time
	Broker   Broker
	// OnEvent is called (outside the lock) after every access event is stored.
	OnEvent func(storage.AccessEvent)
	// Leads reports whether this manager does the chores every member
	// would otherwise do at once on shared requests: expiring them and
	// sampling their traffic. nil: always.
	Leads func() bool
}

// Errors callers can match on.
var (
	ErrNotFound      = storage.ErrPAMNotFound
	ErrForbidden     = errors.New("pam: forbidden")
	ErrNoPolicy      = errors.New("pam: no policy allows this request")
	ErrState         = errors.New("pam: grant is not in a state that allows this")
	ErrNoPeer        = errors.New("pam: user has no WireGuard peer - give one of the model's peers to the user first")
	ErrSelfApproval  = errors.New("pam: requesters cannot approve their own grant")
	ErrJustification = errors.New("pam: a justification is required")
)

// Manager owns the grant lifecycle.
type Manager struct {
	mu    sync.Mutex
	store Store
	cat   Catalog
	fw    Enforcer
	flows Flows
	cap   Capturer
	opts  Options
	// What a grant carried (ADR flow counters C4): each connection's growth
	// since the last look is added, and every connection counts once, so
	// a connection that ends takes nothing with it.
	deltas counters.Deltas
	conns  map[string]map[string]bool // grant -> connections seen
}

// New wires a manager. cap may be nil.
func New(store Store, cat Catalog, fw Enforcer, flows Flows, cap Capturer, opts Options) *Manager {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Device == "" {
		opts.Device = "wg0"
	}
	return &Manager{store: store, cat: cat, fw: fw, flows: flows, cap: cap, opts: opts}
}

// Requestable is a resource a subject may ask for, with the longest grant
// and whether a request needs an approver and a second factor.
type Requestable struct {
	Resource         storage.PAMResource `json:"resource"`
	MaxTTL           int64               `json:"max_ttl_sec"`
	RequiresApproval bool                `json:"requires_approval"`
	RequiresMFA      bool                `json:"requires_mfa"`
}

// Requestable lists what the subject may ask for (ADR 0042: the app's
// request screen): every resource a policy lets them ask, with the terms of
// the least ceremony a request of the longest grant meets.
func (m *Manager) Requestable(subj Subject) []Requestable {
	var out []Requestable
	for _, res := range m.cat.Resources() {
		pols := m.cat.Policies(subj, res.ID)
		if len(pols) == 0 {
			continue
		}
		r := Requestable{Resource: res, RequiresApproval: true, RequiresMFA: true}
		for _, p := range pols {
			r.MaxTTL = max(r.MaxTTL, p.MaxTTL)
			r.RequiresApproval = r.RequiresApproval && p.RequiresApproval
			r.RequiresMFA = r.RequiresMFA && p.RequiresMFA
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Resource.Name < out[j].Resource.Name })
	return out
}

// ---- grant lifecycle -------------------------------------------------

// Request asks for access. It picks the most generous policy that matches
// the subject and the resource; without approval the grant activates
// immediately, otherwise it waits for an approver.
func (m *Manager) Request(ctx context.Context, subj Subject, resourceID string, ttl time.Duration, justification, ticket string) (storage.PAMGrant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	justification = strings.TrimSpace(justification)
	if len(justification) < minJustification {
		return storage.PAMGrant{}, ErrJustification
	}
	res, ok := m.cat.Resource(resourceID)
	if !ok {
		return storage.PAMGrant{}, fmt.Errorf("resource: %w", ErrNotFound)
	}
	pols := m.cat.Policies(subj, res.ID)
	var best *storage.PAMPolicy
	var maxSeen time.Duration
	for i := range pols {
		p := pols[i]
		pmax := time.Duration(p.MaxTTL) * time.Second
		if pmax > maxSeen {
			maxSeen = pmax
		}
		if ttl > pmax {
			continue
		}
		// Prefer the policy that needs the least ceremony, then the longest TTL.
		if best == nil || (best.RequiresApproval && !p.RequiresApproval) ||
			(best.RequiresApproval == p.RequiresApproval && p.MaxTTL > best.MaxTTL) {
			best = &p
		}
	}
	if best == nil {
		if maxSeen > 0 {
			return storage.PAMGrant{}, fmt.Errorf("%w for %s (max TTL for you is %s)", ErrNoPolicy, ttl, maxSeen)
		}
		return storage.PAMGrant{}, fmt.Errorf("%w: %s may not request %s", ErrNoPolicy, subj.Name, res.Name)
	}
	if ttl <= 0 {
		return storage.PAMGrant{}, errors.New("ttl must be positive")
	}
	if best.RequiresMFA && !subj.MFA {
		return storage.PAMGrant{}, fmt.Errorf("%w: resource %s requires MFA - enroll an authenticator first", ErrForbidden, res.Name)
	}
	now := m.opts.Now()
	g := storage.PAMGrant{
		ID: newID("grant"), User: subj.Name, ResourceID: res.ID, PolicyID: best.ID,
		State: StatePending, Justification: justification, Ticket: strings.TrimSpace(ticket),
		TTL: int64(ttl.Seconds()), RequestedAt: now,
	}
	if err := m.store.UpsertPAMGrant(ctx, g); err != nil {
		return g, err
	}
	detail := fmt.Sprintf("%s for %s (%s): %s", res.Name, ttl, best.Name, justification)
	if best.Path != "" {
		detail += "; path: " + best.Path
	}
	m.event(ctx, subj.Name, "requested", g.ID, detail)
	if !best.RequiresApproval {
		g.ApprovedBy, g.DecidedAt = "policy:"+best.Name, now
		if err := m.activateLocked(ctx, &g, res); err != nil {
			return g, err
		}
	}
	return g, nil
}

// Approve activates a pending grant. Approvers and admins may approve; nobody
// may approve their own request (separation of duties).
func (m *Manager) Approve(ctx context.Context, approver Subject, grantID string) (storage.PAMGrant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !approver.Role.CanApprove() {
		return storage.PAMGrant{}, fmt.Errorf("%w: role %s cannot approve", ErrForbidden, approver.Role)
	}
	g, err := m.store.GetPAMGrant(ctx, grantID)
	if err != nil {
		return g, err
	}
	if g.State != StatePending {
		return g, fmt.Errorf("%w (%s)", ErrState, g.State)
	}
	if g.User == approver.Name {
		return g, ErrSelfApproval
	}
	res, ok := m.cat.Resource(g.ResourceID)
	if !ok {
		return g, fmt.Errorf("resource: %w", ErrNotFound)
	}
	g.ApprovedBy, g.DecidedAt = approver.Name, m.opts.Now()
	m.event(ctx, approver.Name, "approved", g.ID, fmt.Sprintf("%s for %s", g.User, res.Name)+approver.viaDevice())
	if err := m.activateLocked(ctx, &g, res); err != nil {
		return g, err
	}
	return g, nil
}

// Deny rejects a pending grant.
func (m *Manager) Deny(ctx context.Context, approver Subject, grantID, reason string) (storage.PAMGrant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !approver.Role.CanApprove() {
		return storage.PAMGrant{}, fmt.Errorf("%w: role %s cannot deny", ErrForbidden, approver.Role)
	}
	g, err := m.store.GetPAMGrant(ctx, grantID)
	if err != nil {
		return g, err
	}
	if g.State != StatePending {
		return g, fmt.Errorf("%w (%s)", ErrState, g.State)
	}
	now := m.opts.Now()
	g.State, g.ApprovedBy, g.DecidedAt, g.EndedAt, g.EndReason = StateDenied, approver.Name, now, now, strings.TrimSpace(reason)
	if err := m.store.UpsertPAMGrant(ctx, g); err != nil {
		return g, err
	}
	m.event(ctx, approver.Name, "denied", g.ID, strings.TrimSpace(reason+approver.viaDevice()))
	return g, nil
}

// Pending are the requests the subject may decide, oldest first: none for
// a role that cannot approve, and never the subject's own.
func (m *Manager) Pending(ctx context.Context, subj Subject) ([]storage.PAMGrant, error) {
	if !subj.Role.CanApprove() {
		return nil, nil
	}
	grants, err := m.store.ListPAMGrants(ctx, []string{StatePending}, 200)
	if err != nil {
		return nil, err
	}
	var out []storage.PAMGrant
	for _, g := range grants {
		if g.State == StatePending && g.User != subj.Name {
			out = append(out, g)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].RequestedAt.Before(out[j].RequestedAt) })
	return out, nil
}

// Revoke ends an active grant (or withdraws a pending one). The requester,
// approvers and admins may revoke.
func (m *Manager) Revoke(ctx context.Context, actor Subject, grantID, reason string) (storage.PAMGrant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, err := m.store.GetPAMGrant(ctx, grantID)
	if err != nil {
		return g, err
	}
	if actor.Name != g.User && !actor.Role.CanApprove() {
		return g, fmt.Errorf("%w: only the requester, approvers or admins may revoke", ErrForbidden)
	}
	switch g.State {
	case StateActive:
		return g, m.deactivateLocked(ctx, &g, StateRevoked, firstNonEmpty(strings.TrimSpace(reason), "revoked by "+actor.Name), actor.Name)
	case StatePending:
		now := m.opts.Now()
		g.State, g.EndedAt, g.EndReason = StateRevoked, now, firstNonEmpty(strings.TrimSpace(reason), "withdrawn")
		if err := m.store.UpsertPAMGrant(ctx, g); err != nil {
			return g, err
		}
		m.event(ctx, actor.Name, "withdrawn", g.ID, g.EndReason)
		return g, nil
	}
	return g, fmt.Errorf("%w (%s)", ErrState, g.State)
}

// BreakGlass is the admin's emergency bypass: immediate access without a
// policy or approval, capped at MaxBreakGlassTTL, loudly recorded.
func (m *Manager) BreakGlass(ctx context.Context, admin Subject, resourceID string, ttl time.Duration, justification string) (storage.PAMGrant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if admin.Role != auth.RoleAdmin {
		return storage.PAMGrant{}, fmt.Errorf("%w: break-glass is admin only", ErrForbidden)
	}
	justification = strings.TrimSpace(justification)
	if len(justification) < breakGlassMinJus {
		return storage.PAMGrant{}, fmt.Errorf("%w: break-glass needs a real justification (>= %d characters)", ErrJustification, breakGlassMinJus)
	}
	if ttl <= 0 || ttl > MaxBreakGlassTTL {
		return storage.PAMGrant{}, fmt.Errorf("break-glass TTL must be between 1s and %s", MaxBreakGlassTTL)
	}
	res, ok := m.cat.Resource(resourceID)
	if !ok {
		return storage.PAMGrant{}, fmt.Errorf("resource: %w", ErrNotFound)
	}
	now := m.opts.Now()
	g := storage.PAMGrant{
		ID: newID("grant"), User: admin.Name, ResourceID: res.ID, State: StatePending,
		Justification: justification, TTL: int64(ttl.Seconds()), RequestedAt: now,
		ApprovedBy: "break-glass", DecidedAt: now, BreakGlass: true,
	}
	if err := m.store.UpsertPAMGrant(ctx, g); err != nil {
		return g, err
	}
	m.event(ctx, admin.Name, "break_glass", g.ID, fmt.Sprintf("%s for %s: %s", res.Name, ttl, justification))
	if err := m.activateLocked(ctx, &g, res); err != nil {
		return g, err
	}
	return g, nil
}

// activateLocked makes the grant a grant of the model for the user's peers,
// starts the capture, and marks it active. When the grant cannot be made the
// request stays pending (the approval is not lost; the approver sees the
// error). Caller holds mu.
func (m *Manager) activateLocked(ctx context.Context, g *storage.PAMGrant, res storage.PAMResource) error {
	ips, fromZones := m.cat.PeerIPs(g.User, g.PolicyID)
	// An https resource is reached through the proxy, from a browser that
	// may have no tunnel (ADR 0036, DA4): the proxy checks the grant. Access
	// used from zones follows the user's devices as they sign in (ADR 0041).
	if len(ips) == 0 && res.Kind != KindHTTPS && !fromZones {
		m.event(ctx, g.User, "activation_failed", g.ID, "the user has no WireGuard peer in the model")
		return ErrNoPeer
	}
	sort.Strings(ips)
	now := m.opts.Now()
	// The user's newest grant is in force (one network at a time): a start
	// after each of theirs, even within the store's millisecond.
	for _, o := range m.activeOf(ctx, g.User) {
		if o.ID != g.ID && !now.After(o.StartsAt) {
			now = o.StartsAt.Add(time.Millisecond)
		}
	}
	g.PeerIPs = ips
	g.StartsAt = now
	g.EndsAt = now.Add(time.Duration(g.TTL) * time.Second)
	g.State = StateActive
	if err := m.fw.Grant(ctx, *g); err != nil {
		g.State = StatePending
		m.event(ctx, g.User, "activation_failed", g.ID, err.Error())
		return fmt.Errorf("grant: %w", err)
	}
	if bpf := captureFilter(ips, res.Targets()); m.cap != nil && bpf != "" {
		if id, err := m.cap.Start("pam-"+g.ID, firstOf(m.opts.CaptureIface, m.device()), bpf); err != nil {
			m.event(ctx, g.User, "capture_failed", g.ID, err.Error())
		} else {
			g.CaptureID = id
		}
	}
	brokered := ""
	if m.opts.Broker != nil && (res.Kind == KindSSH || res.Kind == KindRDP) {
		if ref, err := m.opts.Broker.Activate(ctx, *g, res); err != nil {
			m.event(ctx, g.User, "broker_failed", g.ID, err.Error())
		} else {
			g.BrokerRef = ref
			brokered = "; brokered session " + ref
		}
	}
	if err := m.store.UpsertPAMGrant(ctx, *g); err != nil {
		_ = m.fw.Ungrant(ctx, g.ID)
		if g.BrokerRef != "" {
			_ = m.opts.Broker.Deactivate(ctx, g.BrokerRef)
		}
		return err
	}
	m.event(ctx, g.User, "activated", g.ID, fmt.Sprintf("%s via %s until %s (peers %s)%s",
		res.Name, m.device(), g.EndsAt.UTC().Format(time.RFC3339), strings.Join(ips, ","), brokered))
	m.suspendOthersLocked(ctx, *g, res)
	return nil
}

// One network at a time: privileged access never combines networks, and
// every resource counts as one (model.GrantsInForce). A user's newest
// active grant is in force; activating one cuts the others (their rules
// stop rendering, their connections and brokered sessions end) until it
// ends, and then the one before it is back.

// activeOf is the user's active grants, the one in force last.
func (m *Manager) activeOf(ctx context.Context, user string) []storage.PAMGrant {
	all, err := m.store.ListPAMGrants(ctx, []string{StateActive}, 1000)
	if err != nil {
		log.Printf("pam: list active grants: %v", err)
		return nil
	}
	var out []storage.PAMGrant
	for _, g := range all {
		if g.User == user {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool { return startedBefore(out[i], out[j]) })
	return out
}

func startedBefore(a, b storage.PAMGrant) bool {
	if !a.StartsAt.Equal(b.StartsAt) {
		return a.StartsAt.Before(b.StartsAt)
	}
	return a.ID < b.ID
}

// InForce reports whether g is its user's grant in force; an active grant
// that is not waits behind a newer one.
func (m *Manager) InForce(ctx context.Context, g storage.PAMGrant) bool {
	act := m.activeOf(ctx, g.User)
	return len(act) > 0 && act[len(act)-1].ID == g.ID
}

// suspendOthersLocked cuts the user's other active grants now that g is in
// force. Caller holds mu.
func (m *Manager) suspendOthersLocked(ctx context.Context, g storage.PAMGrant, res storage.PAMResource) {
	for _, o := range m.activeOf(ctx, g.User) {
		if o.ID == g.ID {
			continue
		}
		killed := 0
		name := o.ResourceID
		if r, ok := m.cat.Resource(o.ResourceID); ok {
			killed, name = m.killFlows(o.PeerIPs, r.Targets()), r.Name
		}
		if m.opts.Broker != nil && o.BrokerRef != "" {
			if err := m.opts.Broker.Deactivate(ctx, o.BrokerRef); err != nil {
				m.event(ctx, "system", "broker_teardown_failed", o.ID, err.Error())
			}
			o.BrokerRef = ""
			if err := m.store.UpsertPAMGrant(ctx, o); err != nil {
				log.Printf("pam: suspend %s: %v", o.ID, err)
			}
		}
		m.event(ctx, "system", "suspended", o.ID, fmt.Sprintf("%s waits while %s is in use (one network at a time); %d live flow(s) killed", name, res.Name, killed))
	}
}

// resumeLocked brings the user's grant that is in force now back after the
// one before it ended: its brokered session is made again. Caller holds mu.
func (m *Manager) resumeLocked(ctx context.Context, user, ended string) {
	act := m.activeOf(ctx, user)
	if len(act) == 0 {
		return
	}
	g := act[len(act)-1]
	res, ok := m.cat.Resource(g.ResourceID)
	if !ok {
		return
	}
	brokered := ""
	if m.opts.Broker != nil && g.BrokerRef == "" && (res.Kind == KindSSH || res.Kind == KindRDP) {
		if ref, err := m.opts.Broker.Activate(ctx, g, res); err != nil {
			m.event(ctx, "system", "broker_failed", g.ID, err.Error())
		} else {
			g.BrokerRef = ref
			brokered = "; brokered session " + ref
			if err := m.store.UpsertPAMGrant(ctx, g); err != nil {
				log.Printf("pam: resume %s: %v", g.ID, err)
			}
		}
	}
	m.event(ctx, "system", "resumed", g.ID, fmt.Sprintf("%s is back in force: %s ended%s", res.Name, ended, brokered))
}

// LaunchURL returns the brokered session's deep link for an active grant, or
// "" when the grant is not brokered.
func (m *Manager) LaunchURL(g storage.PAMGrant) string {
	if m.opts.Broker == nil || g.BrokerRef == "" || g.State != StateActive {
		return ""
	}
	// A grant that waits behind a newer one of its user opens nothing.
	if !m.InForce(context.Background(), g) {
		return ""
	}
	return m.opts.Broker.LaunchURL(g.BrokerRef)
}

// deactivateLocked removes the grant from the model, kills live flows
// between the peers and the resource, stops the capture, and records the
// end. Caller holds mu.
func (m *Manager) deactivateLocked(ctx context.Context, g *storage.PAMGrant, state, reason, actor string) error {
	wasInForce := g.State == StateActive && m.InForce(ctx, *g)
	if err := m.fw.Ungrant(ctx, g.ID); err != nil {
		return fmt.Errorf("end the grant: %w", err)
	}
	killed := 0
	if res, ok := m.cat.Resource(g.ResourceID); ok {
		killed = m.killFlows(g.PeerIPs, res.Targets())
	}
	if m.cap != nil && g.CaptureID != "" {
		if err := m.cap.Stop(g.CaptureID); err != nil {
			log.Printf("pam: stop capture %s: %v", g.CaptureID, err)
		}
	}
	if m.opts.Broker != nil && g.BrokerRef != "" {
		if err := m.opts.Broker.Deactivate(ctx, g.BrokerRef); err != nil {
			// The L3 path is already closed; report, do not block the state change.
			m.event(ctx, actor, "broker_teardown_failed", g.ID, err.Error())
		}
	}
	g.State = state
	g.EndedAt = m.opts.Now()
	g.EndReason = reason
	if err := m.store.UpsertPAMGrant(ctx, *g); err != nil {
		return err
	}
	m.event(ctx, actor, state, g.ID, fmt.Sprintf("%s; grant removed, %d live flow(s) killed", reason, killed))
	if wasInForce {
		m.resumeLocked(ctx, g.User, g.ID)
	}
	return nil
}

// killFlows flushes every conntrack entry from one of the peer addresses to
// the resource's targets, so an established SSH/RDP session does not
// outlive the grant.
func (m *Manager) killFlows(peerIPs []string, targets []string) int {
	if m.flows == nil {
		return 0
	}
	peers := map[string]bool{}
	var srcs []string
	for _, ip := range peerIPs {
		if a, err := parseAddr(ip); err == nil {
			peers[a.String()] = true
			srcs = append(srcs, a.String())
		}
	}
	n := 0
	for _, t := range targets {
		dst, err := parsePrefix(t)
		if err != nil {
			continue
		}
		res, err := m.flows.ListConntrackQuery(netops.ConntrackQuery{SrcIPs: srcs, DstCIDR: dst.String()})
		if err != nil {
			log.Printf("pam: list conntrack: %v", err)
			continue
		}
		// Re-check locally too: a backend that ignores the filter must not
		// make us flush someone else's flows.
		for _, f := range res.Flows {
			src, err := parseAddr(f.OrigSrc)
			if err != nil || !peers[src.String()] {
				continue
			}
			d, err := parseAddr(f.OrigDst)
			if err != nil || !dst.Contains(d) {
				continue
			}
			if err := m.flows.FlushConntrack(f); err == nil {
				n++
			}
		}
	}
	return n
}

// Expire ends every active grant whose window has passed. Returns how many.
func (m *Manager) Expire(ctx context.Context) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	active, err := m.store.ListPAMGrants(ctx, []string{StateActive}, 1000)
	if err != nil {
		log.Printf("pam: list active grants: %v", err)
		return 0
	}
	now := m.opts.Now()
	n := 0
	for i := range active {
		g := active[i]
		if !g.EndsAt.IsZero() && !now.Before(g.EndsAt) {
			if err := m.deactivateLocked(ctx, &g, StateExpired, "ttl elapsed", "system"); err != nil {
				log.Printf("pam: expire %s: %v", g.ID, err)
				continue
			}
			n++
		}
	}
	return n
}

// Observe samples conntrack for every active grant and records how many
// flows / bytes were seen between its peers and its resource.
func (m *Manager) Observe(ctx context.Context) {
	if m.flows == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	active, err := m.store.ListPAMGrants(ctx, []string{StateActive}, 1000)
	if err != nil || len(active) == 0 {
		return
	}
	for i := range active {
		g := active[i]
		res, ok := m.cat.Resource(g.ResourceID)
		if !ok {
			continue
		}
		var dsts []netip.Prefix
		for _, t := range res.Targets() {
			if p, err := parsePrefix(t); err == nil {
				dsts = append(dsts, p)
			}
		}
		if len(dsts) == 0 {
			continue
		}
		peers := map[string]bool{}
		var srcs []string
		for _, ip := range g.PeerIPs {
			if a, err := parseAddr(ip); err == nil {
				peers[a.String()] = true
				srcs = append(srcs, a.String())
			}
		}
		var flows []netops.ConntrackFlow
		for _, dst := range dsts {
			ctr, err := m.flows.ListConntrackQuery(netops.ConntrackQuery{SrcIPs: srcs, DstCIDR: dst.String()})
			if err != nil {
				return
			}
			flows = append(flows, ctr.Flows...)
		}
		inTargets := func(d netip.Addr) bool {
			for _, p := range dsts {
				if p.Contains(d) {
					return true
				}
			}
			return false
		}
		if m.conns == nil {
			m.conns = map[string]map[string]bool{}
		}
		seen := m.conns[g.ID]
		if seen == nil {
			seen = map[string]bool{}
			m.conns[g.ID] = seen
		}
		var n, bytes uint64
		for _, f := range flows {
			src, err := parseAddr(f.OrigSrc)
			if err != nil || !peers[src.String()] {
				continue
			}
			d, err := parseAddr(f.OrigDst)
			if err != nil || !inTargets(d) {
				continue
			}
			conn := fmt.Sprintf("%s|%s:%d|%s:%d", f.Proto, f.OrigSrc, f.OrigSport, f.OrigDst, f.OrigDport)
			if !seen[conn] {
				seen[conn] = true
				n++
			}
			bytes += m.deltas.Delta(g.ID+"|"+conn, 0, f.Bytes)
		}
		if n > 0 || bytes > 0 {
			g.ObservedFlows += n
			g.ObservedBytes += bytes
			_ = m.store.UpsertPAMGrant(ctx, g)
		}
	}
	// Grants that ended take their connections with them.
	live := map[string]bool{}
	for _, g := range active {
		live[g.ID] = true
	}
	for id := range m.conns {
		if !live[id] {
			delete(m.conns, id)
		}
	}
	m.deltas.Sweep()
}

// Run expires overdue grants at boot (the ones still valid are in the model
// and the packet filter) and then ticks.
func (m *Manager) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 10 * time.Second
	}
	leads := func() bool { return m.opts.Leads == nil || m.opts.Leads() }
	if leads() {
		if n := m.Expire(ctx); n > 0 {
			log.Printf("pam: expired %d grant(s) at boot", n)
		}
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if leads() {
				m.Expire(ctx)
				m.Observe(ctx)
			}
		}
	}
}

// ---- views -----------------------------------------------------------

// Resources are the resources of the catalog.
func (m *Manager) Resources() []storage.PAMResource { return m.cat.Resources() }

// Overview is what the UIs render.
type Overview struct {
	Resources    []storage.PAMResource `json:"resources"`
	Policies     []storage.PAMPolicy   `json:"policies"`
	Grants       []storage.PAMGrant    `json:"grants"`
	Events       []storage.AccessEvent `json:"events"`
	ChainChecked int                   `json:"chain_checked"`
	ChainBroken  int64                 `json:"chain_broken_at"` // 0 = intact
	// Chains are the checks of every member's chain, where the store
	// keeps the logs of several.
	Chains    []storage.ChainStatus `json:"chains,omitempty"`
	Device    string                `json:"device"`
	PeerUsers map[string]string     `json:"peer_users"` // pubkey -> user
}

// Overview returns resources, policies, recent grants and events plus a chain
// verification.
func (m *Manager) Overview(ctx context.Context) (Overview, error) {
	var o Overview
	var err error
	o.Resources, o.Policies = m.cat.Resources(), m.cat.AllPolicies()
	if o.Grants, err = m.store.ListPAMGrants(ctx, nil, 200); err != nil {
		return o, err
	}
	if o.Events, err = m.store.ListAccessEvents(ctx, 200); err != nil {
		return o, err
	}
	o.ChainChecked, o.ChainBroken, _ = m.store.VerifyAccessEvents(ctx)
	if cr, ok := m.store.(ChainReporter); ok {
		o.Chains = cr.Chains(ctx)
	}
	o.PeerUsers = m.cat.PeerUsers()
	o.Device = m.device()
	return o, nil
}

// Activity is what notices are made of: the latest grants and access
// events and the resources' names. Unlike Overview it does not check the
// chain, so a phone may ask for it often.
type Activity struct {
	Grants    []storage.PAMGrant
	Events    []storage.AccessEvent
	Resources map[string]string // id -> name
}

// Activity returns the latest grants and events, up to limit of each.
func (m *Manager) Activity(ctx context.Context, limit int) (Activity, error) {
	var a Activity
	var err error
	if a.Grants, err = m.store.ListPAMGrants(ctx, nil, limit); err != nil {
		return a, err
	}
	if a.Events, err = m.store.ListAccessEvents(ctx, limit); err != nil {
		return a, err
	}
	a.Resources = map[string]string{}
	for _, r := range m.cat.Resources() {
		a.Resources[r.ID] = r.Name
	}
	return a, nil
}

// ---- helpers ---------------------------------------------------------

// RecordLookup writes a person's first lookup of a resource's name under a
// grant to the access log (docs/decisions/0036-access-by-name.md, DA7).
func (m *Manager) RecordLookup(ctx context.Context, actor, grantID, detail string) {
	m.event(ctx, actor, "resolved", grantID, detail)
}

// RecordPause writes to the access log that a grant's run-time steps (a
// device or a time step, ADR 0043) stopped or started letting its user
// through again: while paused the packet filter lets none of their
// devices through.
func (m *Manager) RecordPause(ctx context.Context, grantID string, paused bool, detail string) {
	action := "resumed"
	if paused {
		action = "paused"
	}
	m.event(ctx, "system", action, grantID, detail)
}

func (m *Manager) event(ctx context.Context, actor, action, grantID, detail string) {
	ev, err := m.store.AppendAccessEvent(ctx, storage.AccessEvent{
		TS: m.opts.Now(), Actor: actor, Action: action, GrantID: grantID, Detail: detail,
	})
	if err != nil {
		log.Printf("pam: record access event %s: %v", action, err)
		return
	}
	if m.opts.OnEvent != nil {
		go m.opts.OnEvent(ev)
	}
}

// captureFilter builds the BPF for a grant: traffic between any of the peer
// addresses and the resource's targets.
func captureFilter(peerIPs []string, targets []string) string {
	hosts := make([]string, 0, len(peerIPs))
	for _, ip := range peerIPs {
		if a, err := parseAddr(ip); err == nil {
			hosts = append(hosts, "host "+a.String())
		}
	}
	if len(hosts) == 0 {
		return ""
	}
	var to []string
	for _, t := range targets {
		p, err := parsePrefix(t)
		if err != nil {
			continue // a resource without an address yet (a target host): nothing to record
		}
		if p.IsSingleIP() {
			to = append(to, "host "+p.Addr().String())
		} else {
			to = append(to, "net "+p.String())
		}
	}
	switch len(to) {
	case 0:
		return ""
	case 1:
		return "(" + strings.Join(hosts, " or ") + ") and " + to[0]
	}
	return "(" + strings.Join(hosts, " or ") + ") and (" + strings.Join(to, " or ") + ")"
}

func parsePrefix(s string) (netip.Prefix, error) {
	s = strings.TrimSpace(s)
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Masked(), nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("not an address or CIDR: %q", s)
	}
	return netip.PrefixFrom(a, a.BitLen()), nil
}

func parseAddr(s string) (netip.Addr, error) {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '/'); i >= 0 {
		s = s[:i]
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}, err
	}
	return a.Unmap(), nil
}

func hostCIDR(s string) string {
	if strings.Contains(s, "/") {
		return s
	}
	if ip := net.ParseIP(s); ip != nil && ip.To4() == nil {
		return s + "/128"
	}
	return s + "/32"
}

func newID(prefix string) string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return prefix + "-" + hex.EncodeToString(b[:])
}

func shortKey(k string) string {
	if len(k) <= 10 {
		return k
	}
	return k[:10] + "…"
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// device is the tunnel device grants are reached through.
func (m *Manager) device() string {
	if m.opts.DeviceOf != nil {
		if d := m.opts.DeviceOf(); d != "" {
			return d
		}
	}
	return m.opts.Device
}

func firstOf(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Waiting are the active grants that wait behind a newer one of their user
// (one network at a time), by ID.
func Waiting(grants []storage.PAMGrant) map[string]bool {
	newest := map[string]storage.PAMGrant{}
	for _, g := range grants {
		if g.State != StateActive {
			continue
		}
		if cur, ok := newest[g.User]; !ok || startedBefore(cur, g) {
			newest[g.User] = g
		}
	}
	out := map[string]bool{}
	for _, g := range grants {
		if g.State == StateActive && newest[g.User].ID != g.ID {
			out[g.ID] = true
		}
	}
	return out
}
