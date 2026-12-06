package web

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// accessFakes stand in for the model and netops under a real access
// manager: one resource, grants taken without a packet filter.
type accessFakes struct{ res storage.PAMResource }

func (f accessFakes) Resource(id string) (storage.PAMResource, bool) { return f.res, id == f.res.ID }
func (f accessFakes) Resources() []storage.PAMResource               { return []storage.PAMResource{f.res} }
func (f accessFakes) Policies(pam.Subject, string) []storage.PAMPolicy {
	return nil
}
func (f accessFakes) AllPolicies() []storage.PAMPolicy              { return nil }
func (f accessFakes) PeerIPs(string, string) ([]string, bool)       { return []string{"10.8.0.9/32"}, false }
func (f accessFakes) PeerUsers() map[string]string                  { return nil }
func (f accessFakes) Grant(context.Context, storage.PAMGrant) error { return nil }
func (f accessFakes) Ungrant(context.Context, string) error         { return nil }
func (f accessFakes) FlushConntrack(netops.ConntrackFlow) error     { return nil }
func (f accessFakes) ListConntrackQuery(netops.ConntrackQuery) (netops.ConntrackResult, error) {
	return netops.ConntrackResult{}, nil
}

// pairedPhone pairs a phone for alice and gets it a token.
func pairedPhone(t *testing.T, s *Server, name string) (*phone, string) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ph := &phone{key: key}
	var code struct{ Code string }
	do(t, s, aliceSession(t, s, "POST", "/api/v1/me/devices/pair", map[string]any{}), &code)
	var paired struct {
		DeviceID string `json:"device_id"`
	}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": code.Code, "name": name, "platform": "ios", "public_key": ph.pub(t)}), &paired); c != 201 {
		t.Fatalf("pair: %d", c)
	}
	ph.id = paired.DeviceID
	var tok struct{ Token string }
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/token", ph.sign(t, time.Now())), &tok); c != 200 {
		t.Fatalf("token: %d", c)
	}
	return ph, tok.Token
}

func (p *phone) decide(t *testing.T, grantID, decision, reason string, at time.Time) map[string]any {
	t.Helper()
	sum := sha256.Sum256(MobileDecisionMessage(p.id, grantID, decision, at.Unix()))
	sig, err := ecdsa.SignASN1(rand.Reader, p.key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{"decision": decision, "reason": reason, "time": at.Unix(), "signature": base64.StdEncoding.EncodeToString(sig)}
}

func bearerJSON(method, path, tok string, body any) *http.Request {
	r := jsonReq(method, path, body)
	r.Header.Set("Authorization", "Bearer "+tok)
	return r
}

// TestMobileApprovals: an approver's phone lists the pending requests of
// others (not their own) and decides them with a signature of its key over
// the grant and the decision, once; a cookie session, a token without a
// good signature and a viewer's phone decide nothing; the access log names
// the device (ADR 0042, M2).
func TestMobileApprovals(t *testing.T) {
	s, _ := mobileServer(t)
	ctx := context.Background()
	st := s.Engine.ConfigStore()

	// Alice may read only: her phone sees no requests and decides none.
	ph, tok := pairedPhone(t, s, "alice-old")
	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := accessFakes{res: storage.PAMResource{ID: "db1", Name: "prod-db", Kind: "host", CIDR: "10.0.0.5/32", Proto: "tcp"}}
	s.testPAM = pam.New(db, f, f, f, nil, pam.Options{Device: "wg0"})
	now := time.Now()
	for i, g := range []storage.PAMGrant{
		{ID: "g-bob", User: "bob", ResourceID: "db1", Justification: "deploy", Ticket: "OPS-1", TTL: 3600},
		{ID: "g-carol", User: "carol", ResourceID: "db1", Justification: "debug", TTL: 600},
		{ID: "g-alice", User: "alice", ResourceID: "db1", Justification: "mine", TTL: 600},
	} {
		g.State, g.RequestedAt = pam.StatePending, now.Add(time.Duration(i-10)*time.Minute)
		if err := db.UpsertPAMGrant(ctx, g); err != nil {
			t.Fatal(err)
		}
	}
	var list []approvalView
	if c := do(t, s, bearer("GET", "/api/v1/me/access/approvals", tok), &list); c != 200 || list == nil || len(list) != 0 {
		t.Fatalf("a viewer's approvals: %d %+v", c, list)
	}
	if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/grants/g-bob/decision", tok, ph.decide(t, "g-bob", "approve", "", now)), nil); c != 403 {
		t.Fatalf("a viewer approving: %d", c)
	}

	// Now she approves.
	obj, _ := s.modelState().Get(model.KindRole, roleID(t, s, "readers"))
	role := obj.(*model.Role)
	role.Permissions = []string{"access:write"}
	if _, err := st.Update(ctx, "test", role, role.Version); err != nil {
		t.Fatal(err)
	}
	ph, tok = pairedPhone(t, s, "alice-new") // a token of her new role

	if c := do(t, s, bearer("GET", "/api/v1/me/access/approvals", tok), &list); c != 200 || len(list) != 2 ||
		list[0].ID != "g-bob" || list[1].ID != "g-carol" || list[0].Resource != "prod-db" || list[0].Ticket != "OPS-1" || list[0].TTL != 3600 {
		t.Fatalf("approvals: %d %+v", c, list)
	}

	// A cookie session decides nothing here, even an approver's.
	if c := do(t, s, aliceSession(t, s, "POST", "/api/v1/me/access/grants/g-bob/decision", ph.decide(t, "g-bob", "approve", "", now)), nil); c != 403 {
		t.Fatalf("a cookie session deciding: %d", c)
	}
	// A signature for another grant, another decision, another key or an
	// old time is refused.
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tampered := ph.decide(t, "g-bob", "approve", "", now)
	tampered["decision"] = "deny"
	for name, body := range map[string]map[string]any{
		"another grant":    ph.decide(t, "g-carol", "approve", "", now),
		"another decision": tampered,
		"another key":      (&phone{key: other, id: ph.id}).decide(t, "g-bob", "approve", "", now),
		"an old time":      ph.decide(t, "g-bob", "approve", "", now.Add(-5*time.Minute)),
	} {
		if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/grants/g-bob/decision", tok, body), nil); c != 403 {
			t.Errorf("%s: %d, want 403", name, c)
		}
	}
	bad := ph.decide(t, "g-bob", "maybe", "", now)
	if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/grants/g-bob/decision", tok, bad), nil); c != 400 {
		t.Fatalf("decision maybe: %d", c)
	}
	// Her own request: signed, and still refused.
	if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/grants/g-alice/decision", tok, ph.decide(t, "g-alice", "approve", "", now)), nil); c != 403 {
		t.Fatalf("approving her own request: %d", c)
	}

	// Approve bob's, once.
	signed := ph.decide(t, "g-bob", "approve", "", now)
	var g grantView
	if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/grants/g-bob/decision", tok, signed), &g); c != 200 || g.State != pam.StateActive || g.ApprovedBy != "alice" {
		t.Fatalf("approve: %d %+v", c, g)
	}
	if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/grants/g-bob/decision", tok, signed), nil); c != 403 {
		t.Fatalf("the same signature again: %d", c)
	}
	if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/grants/g-bob/decision", tok, ph.decide(t, "g-bob", "approve", "", now.Add(time.Second))), nil); c != 409 {
		t.Fatalf("deciding a decided request: %d", c)
	}
	// Deny carol's with a reason.
	if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/grants/g-carol/decision", tok, ph.decide(t, "g-carol", "deny", "not now", now)), &g); c != 200 || g.State != pam.StateDenied || g.EndReason != "not now" {
		t.Fatalf("deny: %d %+v", c, g)
	}
	if c := do(t, s, bearer("GET", "/api/v1/me/access/approvals", tok), &list); c != 200 || len(list) != 0 {
		t.Fatalf("approvals after deciding: %d %+v", c, list)
	}

	// The access log names the phone.
	events, err := db.ListAccessEvents(ctx, 50)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, e := range events {
		if (e.Action == "approved" || e.Action == "denied") && e.Actor == "alice" && strings.Contains(e.Detail, "(device "+ph.id+")") {
			seen[e.GrantID] = true
		}
	}
	if !seen["g-bob"] || !seen["g-carol"] {
		t.Fatalf("the access log does not name the device: %+v", events)
	}
}

func roleID(t *testing.T, s *Server, name string) string {
	t.Helper()
	for _, o := range s.modelState().List(model.KindRole) {
		if o.GetMeta().Name == name {
			return o.GetMeta().ID
		}
	}
	t.Fatalf("no role %s", name)
	return ""
}
