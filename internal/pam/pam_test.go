package pam

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/storage"
)

// fakeGrants stands in for the model: the grants that exist.
type fakeGrants struct {
	mu      sync.Mutex
	granted map[string]storage.PAMGrant
	started map[string]bool
	fail    error
}

func (f *fakeGrants) Start(_ context.Context, g storage.PAMGrant) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.started == nil {
		f.started = map[string]bool{}
	}
	f.started[g.ID] = true
	return nil
}

func (f *fakeGrants) Grant(_ context.Context, g storage.PAMGrant) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return f.fail
	}
	if f.granted == nil {
		f.granted = map[string]storage.PAMGrant{}
	}
	f.granted[g.ID] = g
	return nil
}

func (f *fakeGrants) Ungrant(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.granted, id)
	return nil
}

func (f *fakeGrants) has(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.granted[id]
	return ok
}

// fakeCatalog stands in for the model's resources, policies and peers.
// Policy subjects are "user:<name>" or "role:<role>" here.
type fakeCatalog struct {
	resources map[string]storage.PAMResource
	policies  []storage.PAMPolicy
	peers     map[string][]string
	exclusive model.Exclusivity
}

func (c *fakeCatalog) Exclusivity() model.Exclusivity { return c.exclusive }

func (c *fakeCatalog) Resource(id string) (storage.PAMResource, bool) {
	r, ok := c.resources[id]
	return r, ok
}
func (c *fakeCatalog) Resources() (out []storage.PAMResource) {
	for _, r := range c.resources {
		out = append(out, r)
	}
	return out
}
func (c *fakeCatalog) Policies(subj Subject, resourceID string) (out []storage.PAMPolicy) {
	for _, p := range c.policies {
		kind, value, _ := strings.Cut(p.Subject, ":")
		if p.ResourceID == resourceID && ((kind == "user" && value == subj.Name) || (kind == "role" && subj.Role.AtLeast(auth.Role(value)))) {
			out = append(out, p)
		}
	}
	return out
}
func (c *fakeCatalog) AllPolicies() []storage.PAMPolicy        { return c.policies }
func (c *fakeCatalog) PeerIPs(user, _ string) ([]string, bool) { return c.peers[user], false }
func (c *fakeCatalog) PeerUsers() map[string]string            { return nil }

type fakeFlows struct {
	flows   []netops.ConntrackFlow
	flushed []netops.ConntrackFlow
	queries []netops.ConntrackQuery
}

// ListConntrackQuery records the filter and returns everything unfiltered, so
// the tests prove the manager's own matching is correct even when a backend
// ignores the server-side filter.
func (f *fakeFlows) ListConntrackQuery(q netops.ConntrackQuery) (netops.ConntrackResult, error) {
	f.queries = append(f.queries, q)
	return netops.ConntrackResult{Flows: f.flows, Total: len(f.flows)}, nil
}
func (f *fakeFlows) FlushConntrack(fl netops.ConntrackFlow) error {
	f.flushed = append(f.flushed, fl)
	return nil
}

type fakeCap struct {
	started []string // bpf filters
	stopped []string
}

func (c *fakeCap) Start(name, iface, bpf string) (string, error) {
	c.started = append(c.started, bpf)
	return "cap-" + name, nil
}
func (c *fakeCap) Stop(id string) error { c.stopped = append(c.stopped, id); return nil }

type harness struct {
	m     *Manager
	st    *storage.Store
	fw    *fakeGrants
	cat   *fakeCatalog
	flows *fakeFlows
	cap   *fakeCap
	now   time.Time
	ctx   context.Context
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	st, err := storage.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	h := &harness{st: st, fw: &fakeGrants{}, flows: &fakeFlows{}, cap: &fakeCap{}, now: time.Unix(1700000000, 0), ctx: context.Background(),
		cat: &fakeCatalog{resources: map[string]storage.PAMResource{}, peers: map[string][]string{
			"alice": {"10.8.0.2/32"},
			"bob":   {"10.8.0.3/32", "10.8.0.4/32"},
		}}}
	h.m = New(st, h.cat, h.fw, h.flows, h.cap, Options{Device: "wg0", Now: func() time.Time { return h.now }})
	return h
}

var (
	admin    = Subject{Name: "root", Role: auth.RoleAdmin, MFA: true}
	alice    = Subject{Name: "alice", Role: auth.RoleOperator}
	aliceMFA = Subject{Name: "alice", Role: auth.RoleOperator, MFA: true}
	bob      = Subject{Name: "bob", Role: auth.RoleOperator}
	carol    = Subject{Name: "carol", Role: auth.RoleApprover}
	vera     = Subject{Name: "vera", Role: auth.RoleViewer}
)

func (h *harness) resource(t *testing.T, name, cidr string, kind string) storage.PAMResource {
	t.Helper()
	if !strings.Contains(cidr, "/") {
		cidr += "/32"
	}
	r := storage.PAMResource{ID: "res-" + name, Name: name, Kind: kind, CIDR: cidr}
	switch kind {
	case KindSSH:
		r.Proto, r.PortLo = "tcp", 22
	case KindRDP:
		r.Proto, r.PortLo = "tcp", 3389
	}
	h.cat.resources[r.ID] = r
	return r
}

func (h *harness) policy(t *testing.T, subject, resID string, maxTTL time.Duration, approval, mfa bool) storage.PAMPolicy {
	t.Helper()
	p := storage.PAMPolicy{ID: "pol-" + subject + "-" + resID, Name: subject + "->" + resID, Subject: subject, ResourceID: resID,
		MaxTTL: int64(maxTTL.Seconds()), RequiresApproval: approval, RequiresMFA: mfa}
	h.cat.policies = append(h.cat.policies, p)
	return p
}

func TestAutoApprovedGrantIsGrantedAndCaptured(t *testing.T) {
	h := newHarness(t)
	lan := h.resource(t, "lan", "192.168.1.0/24", KindL3)
	h.policy(t, "role:operator", lan.ID, time.Hour, false, false)

	if _, err := h.m.Request(h.ctx, alice, lan.ID, 30*time.Minute, "", ""); !errors.Is(err, ErrJustification) {
		t.Fatalf("empty justification: %v", err)
	}
	if _, err := h.m.Request(h.ctx, alice, lan.ID, 2*time.Hour, "maintenance", ""); !errors.Is(err, ErrNoPolicy) {
		t.Fatalf("ttl over max: %v", err)
	}
	if _, err := h.m.Request(h.ctx, vera, lan.ID, time.Minute, "maintenance", ""); !errors.Is(err, ErrNoPolicy) {
		t.Fatalf("viewer below role:operator: %v", err)
	}
	g, err := h.m.Request(h.ctx, alice, lan.ID, 30*time.Minute, "patch window", "CHG-42")
	if err != nil {
		t.Fatal(err)
	}
	if g.State != StateActive || g.ApprovedBy == "" || !g.EndsAt.Equal(h.now.Add(30*time.Minute)) {
		t.Fatalf("auto-approved grant: %+v", g)
	}
	if gr, ok := h.fw.granted[g.ID]; !ok || gr.User != "alice" || gr.ResourceID != lan.ID || !gr.EndsAt.Equal(g.EndsAt) {
		t.Fatalf("grant in the model: %+v", h.fw.granted)
	}
	if len(h.cap.started) != 1 || h.cap.started[0] != "(host 10.8.0.2) and net 192.168.1.0/24" {
		t.Fatalf("capture filter = %v", h.cap.started)
	}
	if g.CaptureID == "" {
		t.Fatal("capture id not recorded")
	}
	o, err := h.m.Overview(h.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if o.ChainBroken != 0 || o.ChainChecked < 2 {
		t.Fatalf("chain: %+v", o)
	}
	actions := eventActions(o.Events)
	if !strings.Contains(actions, "requested") || !strings.Contains(actions, "activated") {
		t.Fatalf("events = %s", actions)
	}
}

func TestApprovalFlowAndSeparationOfDuties(t *testing.T) {
	h := newHarness(t)
	db := h.resource(t, "db", "10.1.0.5", KindL3)
	h.policy(t, "user:alice", db.ID, time.Hour, true, false)

	g, err := h.m.Request(h.ctx, alice, db.ID, time.Hour, "debug incident 123", "")
	if err != nil {
		t.Fatal(err)
	}
	if g.State != StatePending || h.fw.has(g.ID) {
		t.Fatalf("pending grant must install nothing: %+v", g)
	}
	if _, err := h.m.Approve(h.ctx, bob, g.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("operator approved: %v", err)
	}
	aliceApprover := Subject{Name: "alice", Role: auth.RoleApprover}
	if _, err := h.m.Approve(h.ctx, aliceApprover, g.ID); !errors.Is(err, ErrSelfApproval) {
		t.Fatalf("self approval: %v", err)
	}
	g, err = h.m.Approve(h.ctx, carol, g.ID)
	if err != nil {
		t.Fatal(err)
	}
	if g.State != StateActive || g.ApprovedBy != "carol" {
		t.Fatalf("approved grant: %+v", g)
	}
	if _, err := h.m.Approve(h.ctx, carol, g.ID); !errors.Is(err, ErrState) {
		t.Fatalf("double approve: %v", err)
	}
	// Deny path on a fresh request.
	g2, _ := h.m.Request(h.ctx, alice, db.ID, time.Hour, "another look", "")
	if _, err := h.m.Deny(h.ctx, admin, g2.ID, "not now"); err != nil {
		t.Fatal(err)
	}
	got, _ := h.st.GetPAMGrant(h.ctx, g2.ID)
	if got.State != StateDenied || got.EndReason != "not now" {
		t.Fatalf("denied grant: %+v", got)
	}
}

// TestPendingAndDecisionsFromAPhone: an approver sees the requests they
// may decide, never their own; a decision made on a phone names the device
// in the access log (ADR 0042).
func TestPendingAndDecisionsFromAPhone(t *testing.T) {
	h := newHarness(t)
	db := h.resource(t, "db", "10.1.0.5", KindL3)
	h.policy(t, "user:alice", db.ID, time.Hour, true, false)
	h.policy(t, "user:carol", db.ID, time.Hour, true, false)
	first, err := h.m.Request(h.ctx, alice, db.ID, time.Hour, "first", "")
	if err != nil {
		t.Fatal(err)
	}
	second, _ := h.m.Request(h.ctx, alice, db.ID, time.Hour, "second", "")
	own, err := h.m.Request(h.ctx, Subject{Name: "carol", Role: auth.RoleApprover}, db.ID, time.Hour, "mine", "")
	if err != nil {
		t.Fatal(err)
	}

	if got, _ := h.m.Pending(h.ctx, bob); len(got) != 0 {
		t.Fatalf("an operator sees requests to decide: %+v", got)
	}
	got, err := h.m.Pending(h.ctx, carol)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != first.ID || got[1].ID != second.ID {
		t.Fatalf("pending for carol = %+v, want %s then %s, without %s", got, first.ID, second.ID, own.ID)
	}

	phone := carol
	phone.Device = "dev_1"
	if _, err := h.m.Approve(h.ctx, phone, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.m.Deny(h.ctx, phone, second.ID, "not now"); err != nil {
		t.Fatal(err)
	}
	o, _ := h.m.Overview(h.ctx)
	var approved, denied string
	for _, e := range o.Events {
		switch {
		case e.Action == "approved" && e.GrantID == first.ID:
			approved = e.Detail
		case e.Action == "denied" && e.GrantID == second.ID:
			denied = e.Detail
		}
	}
	if approved != "alice for db (device dev_1)" || denied != "not now (device dev_1)" {
		t.Fatalf("access log: approved %q, denied %q", approved, denied)
	}
	if got, _ := h.m.Pending(h.ctx, carol); len(got) != 0 {
		t.Fatalf("decided requests still pending: %+v", got)
	}
}

func TestRevokeKillsFlowsAndStopsCapture(t *testing.T) {
	h := newHarness(t)
	db := h.resource(t, "db", "10.1.0.5", KindL3)
	h.policy(t, "role:operator", db.ID, time.Hour, false, false)
	g, err := h.m.Request(h.ctx, bob, db.ID, time.Hour, "backup restore", "")
	if err != nil {
		t.Fatal(err)
	}
	if gr := h.fw.granted[g.ID]; len(gr.PeerIPs) != 2 {
		t.Fatalf("bob has two peers: %+v", gr)
	}
	h.flows.flows = []netops.ConntrackFlow{
		{Proto: "tcp", OrigSrc: "10.8.0.3", OrigDst: "10.1.0.5", OrigSport: 50000, OrigDport: 5432, Bytes: 100},
		{Proto: "tcp", OrigSrc: "10.8.0.4", OrigDst: "10.1.0.5", OrigSport: 50001, OrigDport: 5432, Bytes: 200},
		{Proto: "tcp", OrigSrc: "10.8.0.3", OrigDst: "10.1.0.9", OrigSport: 50002, OrigDport: 22},   // other target
		{Proto: "tcp", OrigSrc: "10.8.0.2", OrigDst: "10.1.0.5", OrigSport: 50003, OrigDport: 5432}, // alice's peer
	}
	h.m.Observe(h.ctx)
	got, _ := h.st.GetPAMGrant(h.ctx, g.ID)
	if got.ObservedFlows != 2 || got.ObservedBytes != 300 {
		t.Fatalf("observed: %+v", got)
	}
	// A viewer who is not the requester cannot revoke; the requester can.
	if _, err := h.m.Revoke(h.ctx, vera, g.ID, "x"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer revoked: %v", err)
	}
	g, err = h.m.Revoke(h.ctx, bob, g.ID, "done early")
	if err != nil {
		t.Fatal(err)
	}
	if g.State != StateRevoked || g.EndReason != "done early" {
		t.Fatalf("revoked: %+v", g)
	}
	if h.fw.has(g.ID) {
		t.Fatal("the grant is still in the model after the revoke")
	}
	if len(h.flows.flushed) != 2 {
		t.Fatalf("flushed %d flows, want exactly bob's two to the resource: %+v", len(h.flows.flushed), h.flows.flushed)
	}
	// The privileged side was asked only for bob's peers towards the resource.
	last := h.flows.queries[len(h.flows.queries)-1]
	if len(last.SrcIPs) != 2 || last.DstCIDR != "10.1.0.5/32" {
		t.Fatalf("conntrack query not scoped to the grant: %+v", last)
	}
	if len(h.cap.stopped) != 1 || h.cap.stopped[0] != g.CaptureID {
		t.Fatalf("capture not stopped: %v", h.cap.stopped)
	}
	if _, err := h.m.Revoke(h.ctx, bob, g.ID, "again"); !errors.Is(err, ErrState) {
		t.Fatalf("double revoke: %v", err)
	}
}

func TestExpiryAndBootReconcile(t *testing.T) {
	h := newHarness(t)
	db := h.resource(t, "db", "10.1.0.5", KindL3)
	h.policy(t, "role:operator", db.ID, time.Hour, false, false)
	g, err := h.m.Request(h.ctx, alice, db.ID, 10*time.Minute, "quick check", "")
	if err != nil {
		t.Fatal(err)
	}
	if n := h.m.Expire(h.ctx); n != 0 {
		t.Fatalf("expired early: %d", n)
	}
	h.now = h.now.Add(11 * time.Minute)
	if n := h.m.Expire(h.ctx); n != 1 {
		t.Fatalf("expire = %d", n)
	}
	got, _ := h.st.GetPAMGrant(h.ctx, g.ID)
	if got.State != StateExpired || h.fw.has(g.ID) {
		t.Fatalf("expired grant: %+v in model=%v", got, h.fw.has(g.ID))
	}
	// A second manager over the same store (a restart) expires an overdue
	// active grant at Run start without needing the firewall state.
	g2, _ := h.m.Request(h.ctx, alice, db.ID, time.Minute, "restart test", "")
	h.now = h.now.Add(2 * time.Minute)
	m2 := New(h.st, h.cat, h.fw, h.flows, h.cap, Options{Device: "wg0", Now: func() time.Time { return h.now }})
	ctx, cancel := context.WithCancel(h.ctx)
	done := make(chan struct{})
	go func() { m2.Run(ctx, time.Hour); close(done) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done
	got, _ = h.st.GetPAMGrant(h.ctx, g2.ID)
	if got.State != StateExpired {
		t.Fatalf("boot reconcile did not expire: %+v", got)
	}
}

func TestMFARequirementAndBreakGlass(t *testing.T) {
	h := newHarness(t)
	vault := h.resource(t, "vault", "10.1.0.7", KindSSH)
	h.policy(t, "user:alice", vault.ID, time.Hour, false, true)
	if _, err := h.m.Request(h.ctx, alice, vault.ID, time.Minute, "rotate keys", ""); !errors.Is(err, ErrForbidden) {
		t.Fatalf("no-MFA request accepted: %v", err)
	}
	if g, err := h.m.Request(h.ctx, aliceMFA, vault.ID, time.Minute, "rotate keys", ""); err != nil || g.State != StateActive {
		t.Fatalf("MFA request: %+v %v", g, err)
	}
	// Break-glass: admin only, long justification, capped TTL, no policy needed.
	other := h.resource(t, "nopolicy", "10.9.9.9", KindL3)
	if _, err := h.m.Request(h.ctx, admin, other.ID, time.Minute, "no policy here", ""); !errors.Is(err, ErrNoPolicy) {
		t.Fatalf("admin bypassed policies via Request: %v", err)
	}
	if _, err := h.m.BreakGlass(h.ctx, alice, other.ID, time.Minute, "incident 77 - db down"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("operator break-glass: %v", err)
	}
	if _, err := h.m.BreakGlass(h.ctx, admin, other.ID, time.Minute, "short"); !errors.Is(err, ErrJustification) {
		t.Fatalf("short justification: %v", err)
	}
	if _, err := h.m.BreakGlass(h.ctx, admin, other.ID, 5*time.Hour, "incident 77 - db down"); err == nil {
		t.Fatal("ttl over cap accepted")
	}
	// root has no peer bound -> activation fails loudly, nothing installed.
	if _, err := h.m.BreakGlass(h.ctx, admin, other.ID, time.Hour, "incident 77 - db down"); !errors.Is(err, ErrNoPeer) {
		t.Fatalf("break-glass without peer: %v", err)
	}
	h.cat.peers["root"] = []string{"10.8.0.9/32"}
	g, err := h.m.BreakGlass(h.ctx, admin, other.ID, time.Hour, "incident 77 - db down")
	if err != nil {
		t.Fatal(err)
	}
	if g.State != StateActive || !g.BreakGlass || g.ApprovedBy != "break-glass" {
		t.Fatalf("break-glass grant: %+v", g)
	}
	o, _ := h.m.Overview(h.ctx)
	if !strings.Contains(eventActions(o.Events), "break_glass") || o.ChainBroken != 0 {
		t.Fatalf("events: %s broken=%d", eventActions(o.Events), o.ChainBroken)
	}
}

func TestGrantFailureKeepsThePendingRequest(t *testing.T) {
	h := newHarness(t)
	db := h.resource(t, "db", "10.1.0.5", KindL3)
	h.policy(t, "role:operator", db.ID, time.Hour, true, false)
	g, _ := h.m.Request(h.ctx, bob, db.ID, time.Hour, "needs approval", "")
	h.fw.fail = errors.New("no quorum")
	if _, err := h.m.Approve(h.ctx, carol, g.ID); err == nil {
		t.Fatal("approval succeeded despite rule failure")
	}
	got, _ := h.st.GetPAMGrant(h.ctx, g.ID)
	if got.State != StatePending {
		t.Fatalf("state after failed activation = %s, want pending", got.State)
	}
	if h.fw.has(g.ID) {
		t.Fatal("a grant was left in the model")
	}
	h.fw.fail = nil
	if g2, err := h.m.Approve(h.ctx, carol, g.ID); err != nil || g2.State != StateActive {
		t.Fatalf("retry after fix: %+v %v", g2, err)
	}
}

type fakeBroker struct {
	activated   []string
	deactivated []string
	fail        error
}

func (b *fakeBroker) Activate(_ context.Context, g storage.PAMGrant, res storage.PAMResource) (string, error) {
	if b.fail != nil {
		return "", b.fail
	}
	ref := "conn-" + g.ID + "-" + res.Kind
	b.activated = append(b.activated, ref)
	return ref, nil
}
func (b *fakeBroker) Deactivate(_ context.Context, ref string) error {
	b.deactivated = append(b.deactivated, ref)
	return nil
}
func (b *fakeBroker) LaunchURL(ref string) string { return "https://guac/#/client/" + ref }

func TestBrokeredSSHGrant(t *testing.T) {
	h := newHarness(t)
	br := &fakeBroker{}
	h.m.opts.Broker = br
	bastion := h.resource(t, "bastion", "10.1.0.9", KindSSH)
	lan := h.resource(t, "lan", "10.2.0.0/24", KindL3)
	h.policy(t, "role:operator", bastion.ID, time.Hour, false, false)
	h.policy(t, "role:operator", lan.ID, time.Hour, false, false)

	g, err := h.m.Request(h.ctx, alice, bastion.ID, time.Hour, "deploy release", "")
	if err != nil {
		t.Fatal(err)
	}
	if g.BrokerRef == "" || len(br.activated) != 1 {
		t.Fatalf("ssh grant not brokered: %+v %v", g, br.activated)
	}
	if u := h.m.LaunchURL(g); !strings.HasSuffix(u, g.BrokerRef) {
		t.Fatalf("launch url = %q", u)
	}
	// L3 grants are not brokered.
	g2, err := h.m.Request(h.ctx, alice, lan.ID, time.Hour, "backup", "")
	if err != nil || g2.BrokerRef != "" || len(br.activated) != 1 {
		t.Fatalf("l3 grant brokered: %+v %v %v", g2, br.activated, err)
	}
	if _, err := h.m.Revoke(h.ctx, alice, g.ID, "done"); err != nil {
		t.Fatal(err)
	}
	if len(br.deactivated) != 1 || br.deactivated[0] != g.BrokerRef {
		t.Fatalf("broker not torn down: %v", br.deactivated)
	}
	// A broker failure is recorded but does not block the L3 grant.
	br.fail = errors.New("guacamole down")
	g3, err := h.m.Request(h.ctx, bob, bastion.ID, time.Hour, "hotfix", "")
	if err != nil || g3.State != StateActive || g3.BrokerRef != "" {
		t.Fatalf("broker failure blocked grant: %+v %v", g3, err)
	}
	o, _ := h.m.Overview(h.ctx)
	if !strings.Contains(eventActions(o.Events), "broker_failed") {
		t.Fatalf("broker_failed event missing: %s", eventActions(o.Events))
	}
}

func eventActions(evs []storage.AccessEvent) string {
	var parts []string
	for i := len(evs) - 1; i >= 0; i-- {
		parts = append(parts, evs[i].Action)
	}
	return strings.Join(parts, ",")
}

// TestCaptureFilterWithoutAddress: a resource without an address yet (a
// target host) records nothing rather than everything.
func TestCaptureFilterWithoutAddress(t *testing.T) {
	if f := captureFilter([]string{"10.8.0.2"}, nil); f != "" {
		t.Fatalf("filter %q", f)
	}
	if f := captureFilter([]string{"10.8.0.2"}, []string{"100.70.0.1/32"}); f != "(host 10.8.0.2) and host 100.70.0.1" {
		t.Fatalf("filter %q", f)
	}
	if f := captureFilter([]string{"10.8.0.2"}, []string{"10.20.0.0/24", "192.168.5.7/32"}); f != "(host 10.8.0.2) and (net 10.20.0.0/24 or host 192.168.5.7)" {
		t.Errorf("several targets: %q", f)
	}
}

// TestHTTPSGrantWithoutPeer: an https resource is reached through the
// proxy, from a browser without a tunnel (ADR 0036, DA4): its grant needs
// no WireGuard peer and records no capture; other kinds still do.
func TestHTTPSGrantWithoutPeer(t *testing.T) {
	h := newHarness(t)
	wiki := storage.PAMResource{ID: "res-wiki", Name: "wiki", Kind: KindHTTPS}
	h.cat.resources[wiki.ID] = wiki
	h.policy(t, "role:operator", wiki.ID, time.Hour, false, false)
	dave := Subject{Name: "dave", Role: auth.RoleOperator}
	g, err := h.m.Request(h.ctx, dave, wiki.ID, 30*time.Minute, "edit the runbook", "")
	if err != nil {
		t.Fatal(err)
	}
	if g.State != StateActive || !h.fw.has(g.ID) || len(h.cap.started) != 0 {
		t.Fatalf("https grant: %+v, captures %v", g, h.cap.started)
	}
	lan := h.resource(t, "lan", "192.168.1.0/24", KindL3)
	h.policy(t, "role:operator", lan.ID, time.Hour, false, false)
	if g, _ := h.m.Request(h.ctx, dave, lan.ID, 30*time.Minute, "patch window", ""); g.State == StateActive {
		t.Fatal("a network grant activated without a peer")
	}
}

// TestGrantsCombine (ADR 0045): a user's grants to different resources
// are all in force, each with its own end and its own brokered session.
func TestGrantsCombine(t *testing.T) {
	h := newHarness(t)
	br := &fakeBroker{}
	h.m.opts.Broker = br
	bastion := h.resource(t, "bastion", "10.1.0.9", KindSSH)
	lan := h.resource(t, "lan", "10.2.0.0/24", KindL3)
	h.policy(t, "role:operator", bastion.ID, time.Hour, false, false)
	h.policy(t, "role:operator", lan.ID, time.Hour, false, false)
	ssh, err := h.m.Request(h.ctx, alice, bastion.ID, time.Hour, "deploy release", "")
	if err != nil {
		t.Fatal(err)
	}
	net, err := h.m.Request(h.ctx, alice, lan.ID, 30*time.Minute, "backup run", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []storage.PAMGrant{ssh, net} {
		if !h.m.InForce(h.ctx, g) || g.EndsAt.IsZero() || !h.fw.has(g.ID) {
			t.Fatalf("%s is not in force: %+v", g.ID, g)
		}
	}
	if h.m.LaunchURL(ssh) == "" || len(h.m.Waiting([]storage.PAMGrant{ssh, net})) != 0 {
		t.Fatal("the ssh session went away beside the network grant")
	}
}

// TestOneAtATimeWaits (ADR 0045): under a policy that makes two resources
// one at a time, a later grant waits for the one in force: no end, no
// session, a waiting event with why. When the one in force ends, it comes
// into force, and its time starts then. Another user is not touched.
func TestOneAtATimeWaits(t *testing.T) {
	h := newHarness(t)
	br := &fakeBroker{}
	h.m.opts.Broker = br
	bastion := h.resource(t, "bastion", "10.1.0.9", KindSSH)
	lan := h.resource(t, "lan", "10.2.0.0/24", KindL3)
	h.policy(t, "role:operator", bastion.ID, time.Hour, false, false)
	h.policy(t, "role:operator", lan.ID, time.Hour, false, false)
	h.cat.exclusive = model.ExclusivityOf([]*model.AccessPolicy{{Meta: model.Meta{Name: "lan-alone"}, Resource: model.Ref[model.AccessResource]{ID: lan.ID},
		Steps: []model.AccessStep{{Type: model.StepWho, Everyone: true}, {Type: model.StepGrant, MaxDuration: "1h", ExclusiveWith: []model.Ref[model.AccessResource]{{ID: bastion.ID}}}}}})

	net, err := h.m.Request(h.ctx, alice, lan.ID, 30*time.Minute, "backup run", "")
	if err != nil || net.EndsAt.IsZero() {
		t.Fatalf("network grant: %+v %v", net, err)
	}
	bobs, _ := h.m.Request(h.ctx, bob, bastion.ID, time.Hour, "hotfix on bastion", "")
	h.now = h.now.Add(10 * time.Minute)
	ssh, err := h.m.Request(h.ctx, alice, bastion.ID, time.Hour, "deploy release", "")
	if err != nil {
		t.Fatal(err)
	}
	if ssh.State != StateActive || !ssh.EndsAt.IsZero() || ssh.BrokerRef != "" || h.m.InForce(h.ctx, ssh) || !h.fw.has(ssh.ID) {
		t.Fatalf("the later grant does not wait: %+v", ssh)
	}
	all, _ := h.st.ListPAMGrants(h.ctx, []string{StateActive}, 100)
	if w := h.m.Waiting(all)[ssh.ID]; w.For != net.ID || w.Policy != "lan-alone" {
		t.Fatalf("waits %+v, want for the network grant under lan-alone", w)
	}
	if !h.m.InForce(h.ctx, bobs) || h.m.LaunchURL(bobs) == "" {
		t.Fatal("bob's grant waits for alice's")
	}
	o, _ := h.m.Overview(h.ctx)
	if !strings.Contains(eventActions(o.Events), "waiting") {
		t.Fatalf("no waiting event: %s", eventActions(o.Events))
	}
	// Past the end the ssh grant would have had from its approval: a
	// waiting grant does not expire.
	h.now = h.now.Add(15 * time.Minute)
	if n := h.m.Expire(h.ctx); n != 0 {
		t.Fatalf("%d grant(s) expired while one waits and the other has 5 min left", n)
	}
	if _, err := h.m.Revoke(h.ctx, alice, net.ID, "done"); err != nil {
		t.Fatal(err)
	}
	back, _ := h.st.GetPAMGrant(h.ctx, ssh.ID)
	if !back.StartsAt.Equal(h.now) || !back.EndsAt.Equal(h.now.Add(time.Hour)) || back.BrokerRef == "" || h.m.LaunchURL(back) == "" {
		t.Fatalf("the waiting grant did not come into force now for its hour: %+v", back)
	}
	if !h.fw.started[ssh.ID] {
		t.Fatal("the model grant was not given its start")
	}
	o, _ = h.m.Overview(h.ctx)
	if !strings.Contains(eventActions(o.Events), "started") {
		t.Fatalf("no started event: %s", eventActions(o.Events))
	}
}

// TestRequestable: a subject sees the resources a policy lets them ask
// for, and no others; the most generous policy decides the duration, the
// approval and the second factor (what Request picks).
func TestRequestable(t *testing.T) {
	h := newHarness(t)
	lan := h.resource(t, "lan", "192.168.1.0/24", KindL3)
	db := h.resource(t, "db", "10.0.0.5", KindSSH)
	h.resource(t, "vault", "10.0.0.9", KindSSH) // nobody's
	h.policy(t, "role:operator", lan.ID, time.Hour, true, true)
	h.policy(t, "user:alice", lan.ID, 2*time.Hour, false, true)
	h.policy(t, "user:alice", db.ID, 30*time.Minute, true, false)

	got := h.m.Requestable(alice)
	if len(got) != 2 || got[0].Resource.Name != "db" || got[1].Resource.Name != "lan" {
		t.Fatalf("alice: %+v", got)
	}
	if l := got[1]; l.MaxTTL != 7200 || l.RequiresApproval || !l.RequiresMFA {
		t.Fatalf("lan for alice: %+v", l)
	}
	if d := got[0]; d.MaxTTL != 1800 || !d.RequiresApproval || d.RequiresMFA {
		t.Fatalf("db for alice: %+v", d)
	}
	if b := h.m.Requestable(bob); len(b) != 1 || b[0].Resource.Name != "lan" || !b[0].RequiresApproval {
		t.Fatalf("bob: %+v", b)
	}
	if v := h.m.Requestable(vera); len(v) != 0 {
		t.Fatalf("vera: %+v", v)
	}
}
