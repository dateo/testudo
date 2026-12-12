package engine

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/sshca"
	"github.com/dateo/testudo/internal/storage"
)

// sessCatalog: one SSH resource anyone may ask for without an approver.
type sessCatalog struct{ res storage.PAMResource }

func (c sessCatalog) Resource(id string) (storage.PAMResource, bool) { return c.res, id == c.res.ID }
func (c sessCatalog) Resources() []storage.PAMResource               { return []storage.PAMResource{c.res} }
func (c sessCatalog) Policies(pam.Subject, string) []storage.PAMPolicy {
	return c.AllPolicies()
}
func (c sessCatalog) AllPolicies() []storage.PAMPolicy {
	return []storage.PAMPolicy{{ID: "p1", Name: "ops", ResourceID: c.res.ID, MaxTTL: 3600}}
}
func (sessCatalog) PeerIPs(string, string) ([]string, bool) { return []string{"10.99.0.2/32"}, false }
func (sessCatalog) PeerUsers() map[string]string            { return nil }

type nopFW struct{}

func (nopFW) Grant(context.Context, storage.PAMGrant) error { return nil }
func (nopFW) Ungrant(context.Context, string) error         { return nil }

// sessionEngine is an engine with privileged access, an SSH CA and a
// managed gateway that records, and an active grant of alice's.
func sessionEngine(t *testing.T, mode string) (*Engine, string) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	cs, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	gw := &model.RemoteGateway{Meta: model.Meta{ID: "11111111-1111-4111-8111-111111111111", Name: "gw", Scope: model.ScopeGlobal}, Enabled: true, Mode: mode}
	ops := []confstore.Op{}
	if mode == model.GatewayManaged {
		gw.Recording, gw.RetentionDays = true, 7
	} else {
		cred := &model.Credential{Meta: model.Meta{ID: "44444444-4444-4444-8444-444444444444", Name: "api", Scope: model.ScopeGlobal}, Type: "password"}
		b, _ := json.Marshal(cred)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindCredential, ID: cred.ID, Object: b})
		gw.URL, gw.APIUser, gw.APICredential = "https://guac.example", "api", model.Ref[model.Credential]{ID: cred.ID}
	}
	b, _ := json.Marshal(gw)
	ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindRemoteGateway, ID: gw.ID, Object: b})
	if _, err := cs.Commit(ctx, "t", "test", ops); err != nil {
		t.Fatal(err)
	}
	ca, err := sshca.OpenDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := &Engine{store: db, sshca: ca}
	e.cfg.NodeName = "fw-test"
	e.conf.store = cs
	cat := sessCatalog{res: storage.PAMResource{ID: "r1", Name: "jump", Kind: pam.KindSSH, CIDR: "10.0.0.5/32", Proto: "tcp", PortLo: 22, Login: "ops"}}
	e.pam = pam.New(db, cat, nopFW{}, nil, nil, pam.Options{Device: "wg0"})
	g, err := e.pam.Request(ctx, pam.Subject{Name: "alice", Role: auth.RoleOperator}, "r1", 10*time.Minute, "fix the disk", "")
	if err != nil || g.State != pam.StateActive {
		t.Fatalf("grant: %+v %v", g, err)
	}
	return e, g.ID
}

// TestRemoteSessionAuthorisation: only the grant's own user opens a
// session, only while the grant is in force, one at a time; the session
// gets a key and certificate of its own and is recorded under the grant.
func TestRemoteSessionAuthorisation(t *testing.T) {
	ctx := context.Background()
	e, grant := sessionEngine(t, model.GatewayManaged)

	if _, err := e.OpenRemoteSession(ctx, "bob", grant, nil); !errors.Is(err, pam.ErrForbidden) {
		t.Fatalf("bob opened alice's grant: %v", err)
	}
	if _, err := e.OpenRemoteSession(ctx, "alice", "grant-000000000000", nil); err == nil {
		t.Fatal("a grant that does not exist opened")
	}
	closed := make(chan string, 1)
	rs, err := e.OpenRemoteSession(ctx, "alice", grant, func(why string) { closed <- why })
	if err != nil {
		t.Fatal(err)
	}
	p := rs.Config.Params
	if rs.Guacd != model.DefaultGuacdListen || rs.Target != "10.0.0.5:22" || p["username"] != "ops" || rs.Config.Protocol != "ssh" {
		t.Fatalf("session: %+v", rs)
	}
	if !strings.Contains(p["private-key"], "OPENSSH PRIVATE KEY") || !strings.HasPrefix(p["public-key"], "ssh-ed25519-cert-v01@openssh.com ") {
		t.Fatalf("key %q cert %q", p["private-key"][:30], p["public-key"])
	}
	cert, err := sshca.Parse(p["public-key"])
	if err != nil || cert.ValidPrincipals[0] != "ops" || cert.Permissions.CriticalOptions["source-address"] != "" {
		t.Fatalf("cert: %+v %v", cert, err)
	}
	if rs.Recorded != grant+"-"+rs.ID || p["recording-name"] != rs.Recorded || p["recording-path"] == "" {
		t.Fatalf("recording: %q %v", rs.Recorded, p)
	}
	if _, err := e.OpenRemoteSession(ctx, "alice", grant, nil); !errors.Is(err, ErrSessionRefused) {
		t.Fatalf("a second session of the grant: %v", err)
	}
	if !e.GrantInForce(ctx, grant) {
		t.Fatal("the grant is not in force")
	}
	// The grant ends: its session is closed, and no new one opens.
	if _, err := e.pam.Revoke(ctx, pam.Subject{Name: "admin", Role: auth.RoleAdmin}, grant, "done"); err != nil {
		t.Fatal(err)
	}
	e.sessions.CloseGrant(grant, "the grant ended")
	select {
	case why := <-closed:
		if why != "the grant ended" {
			t.Fatalf("closed: %q", why)
		}
	case <-time.After(time.Second):
		t.Fatal("the session stayed open")
	}
	if e.GrantInForce(ctx, grant) {
		t.Fatal("a revoked grant is in force")
	}
	e.CloseRemoteSession(ctx, rs, "the grant ended")
	if _, err := e.OpenRemoteSession(ctx, "alice", grant, nil); !errors.Is(err, pam.ErrState) {
		t.Fatalf("a revoked grant opened: %v", err)
	}
	// The log has the refusals and the close, with the person.
	evs, err := e.store.ListAccessEvents(ctx, 50)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, ev := range evs {
		if ev.GrantID == grant || ev.Action == pam.ActionSessionRefused {
			seen[ev.Action+" "+ev.Actor]++
		}
	}
	if seen["session_refused bob"] != 1 || seen["session_refused alice"] < 2 || seen["session_close alice"] != 1 {
		t.Fatalf("access log: %v", seen)
	}
}

func TestRemoteSessionNeedsAManagedGateway(t *testing.T) {
	e, grant := sessionEngine(t, model.GatewayExternal)
	if _, err := e.OpenRemoteSession(context.Background(), "alice", grant, nil); !errors.Is(err, ErrSessionRefused) || !strings.Contains(err.Error(), "Guacamole") {
		t.Fatalf("external: %v", err)
	}
}
