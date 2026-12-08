package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/overview"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// approvalFakes: every request for the resource needs an approver.
type approvalFakes struct{ accessFakes }

func (approvalFakes) Policies(pam.Subject, string) []storage.PAMPolicy {
	return []storage.PAMPolicy{{ID: "p1", Name: "everyone-db", ResourceID: "db1", MaxTTL: 3600, RequiresApproval: true}}
}

// sessionOf is a cookie session of a local user of the model.
func sessionOf(t *testing.T, s *Server, user, method, path string, body any) *http.Request {
	t.Helper()
	login := identity.Login{Source: "local", Username: user}
	p, err := identity.Resolve(s.modelState(), login)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.beginSession(w, &sessionRecord{user: p.Name, role: p.LegacyRole(), principal: p, login: &login, expiresAt: time.Now().Add(time.Hour)})
	r := jsonReq(method, path, body)
	for _, c := range w.Result().Cookies() {
		r.AddCookie(c)
	}
	r.Header.Set("Origin", "http://"+r.Host)
	return r
}

func addUser(t *testing.T, s *Server, name string, perms ...string) {
	t.Helper()
	ctx := context.Background()
	st := s.Engine.ConfigStore()
	role, err := st.Create(ctx, "test", &model.Role{Meta: model.Meta{Name: name + "-role"}, Permissions: perms})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Create(ctx, "test", &model.User{Meta: model.Meta{Name: name}, Username: name, Source: "local",
		Roles: []model.Ref[model.Role]{{ID: role.GetMeta().ID}}}); err != nil {
		t.Fatal(err)
	}
}

// TestAccessTabDecidesAppRequests (#142): a request made in the app waits
// for an approver in the console too: the Access tab offers bob (an
// approver) to decide it, its overview counts and lists it, and
// /api/pam/approve takes it. Alice never decides her own request, and an
// access reader sees nothing to decide.
func TestAccessTabDecidesAppRequests(t *testing.T) {
	s, _ := mobileServer(t)
	ctx := context.Background()
	// Alice may approve too: her own request is still not hers to decide.
	obj, _ := s.modelState().Get(model.KindRole, roleID(t, s, "readers"))
	role := obj.(*model.Role)
	role.Permissions = []string{"access:write"}
	if _, err := s.Engine.ConfigStore().Update(ctx, "test", role, role.Version); err != nil {
		t.Fatal(err)
	}
	addUser(t, s, "bob", "access:write")
	addUser(t, s, "carol", "access:read")
	_, tok := pairedPhone(t, s, "alice-phone")
	db, err := storage.Open(t.TempDir() + "/pam.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := approvalFakes{accessFakes{res: storage.PAMResource{ID: "db1", Name: "prod-db", Kind: "host", CIDR: "10.0.0.5/32", Proto: "tcp"}}}
	s.testPAM = pam.New(db, f, f, f, nil, pam.Options{Device: "wg0"})

	var g grantView
	if c := do(t, s, bearerJSON("POST", "/api/v1/me/access/requests", tok, map[string]any{"resource_id": "db1", "ttl_sec": 600, "justification": "deploy the fix"}), &g); c != 200 || g.State != pam.StatePending {
		t.Fatalf("the app's request: %d %+v", c, g)
	}

	type pamView struct {
		Decidable map[string]bool `json:"decidable"`
		Overview  struct {
			Grants []storage.PAMGrant `json:"grants"`
		} `json:"overview"`
	}
	access := func(user string) (pamView, overview.Answer) {
		t.Helper()
		var v pamView
		if c := do(t, s, sessionOf(t, s, user, "GET", "/api/pam", nil), &v); c != 200 {
			t.Fatalf("%s: /api/pam: %d", user, c)
		}
		var a overview.Answer
		if c := do(t, s, sessionOf(t, s, user, "GET", "/api/v1/overviews/access", nil), &a); c != 200 {
			t.Fatalf("%s: the access overview: %d", user, c)
		}
		return v, a
	}
	pendingKPI := func(a overview.Answer) string {
		for _, k := range a.KPIs {
			if k.ID == "pending" {
				return k.Value
			}
		}
		t.Fatalf("no pending KPI: %+v", a.KPIs)
		return ""
	}
	queue := func(a overview.Answer) overview.PanelAnswer {
		for _, row := range a.Rows {
			for _, p := range row {
				if p.ID == "p-queue" {
					return p
				}
			}
		}
		t.Fatalf("no request queue: %+v", a.Rows)
		return overview.PanelAnswer{}
	}

	v, a := access("bob")
	if !v.Decidable[g.ID] || len(v.Decidable) != 1 {
		t.Fatalf("bob may not decide the app's request in the Access tab: %+v", v.Decidable)
	}
	if pendingKPI(a) != "1" || queue(a).State == "empty" || len(a.Attention) == 0 {
		t.Fatalf("bob's access overview misses the request: kpi %s, queue %+v, attention %+v", pendingKPI(a), queue(a), a.Attention)
	}
	for _, user := range []string{"alice", "carol"} {
		v, a := access(user)
		if len(v.Decidable) != 0 || pendingKPI(a) != "0" || queue(a).State != "empty" {
			t.Fatalf("%s may decide %+v (kpi %s)", user, v.Decidable, pendingKPI(a))
		}
	}
	if c := do(t, s, sessionOf(t, s, "alice", "POST", "/api/pam/approve", map[string]any{"grant_id": g.ID}), nil); c != 403 {
		t.Fatalf("alice approving her own request: %d", c)
	}

	if c := do(t, s, sessionOf(t, s, "bob", "POST", "/api/pam/approve", map[string]any{"grant_id": g.ID}), &g); c != 200 || g.State != pam.StateActive || g.ApprovedBy != "bob" {
		t.Fatalf("bob approving in the Access tab: %d %+v", c, g)
	}
	if v, a := access("bob"); len(v.Decidable) != 0 || pendingKPI(a) != "0" {
		t.Fatalf("decided, still to decide: %+v", v.Decidable)
	}
}
