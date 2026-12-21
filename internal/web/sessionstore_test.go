package web

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confapi"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/secrets"
	"github.com/dateo/testudo/internal/signins"
)

// member is a web server on top of a secret store; two members on the same
// directory stand in for two cluster members whose stores are replicated.
func member(dir string) *Server {
	return &Server{sessions: map[string]*sessionRecord{}, shared: &shared{sec: secrets.Store{Dir: dir}}}
}

func TestSessionsAreSharedByMembers(t *testing.T) {
	dir := t.TempDir()
	a, b := member(dir), member(dir)
	// A login whose principal needs no model: the host's break-glass group.
	login := &identity.Login{Source: identity.SourcePAM, Username: "root", Groups: []string{identity.BreakGlassGroup}}
	rec := &sessionRecord{user: "root", login: login, expiresAt: time.Now().Add(time.Hour)}
	sid := newSessionID()
	if err := a.newSession(sid, rec); err != nil {
		t.Fatal(err)
	}
	got := b.loadSession(sid)
	if got == nil || !got.principal.BreakGlass || got.user != "root" {
		t.Fatalf("the other member: %+v", got)
	}
	// The store names the session by a hash of its token, never by it.
	for _, name := range a.shared.names("") {
		if strings.Contains(name, sid) {
			t.Fatalf("an entry is named by the token: %s", name)
		}
	}
	// Grants hang on the session and go with it.
	_ = a.shared.put(signins.Name(grantEntry, "", signins.Key(newSessionID())), accessPass{SID: rec.key, Host: "app.example.com", Expires: time.Now().Add(time.Hour)})
	_ = a.shared.put(signins.Name(grantEntry, "", signins.Key(newSessionID())), accessPass{SID: signins.Key(newSessionID()), Host: "app.example.com", Expires: time.Now().Add(time.Hour)})
	a.endSession(rec)
	if b.loadSession(sid) != nil {
		t.Error("a session ended on one member lives on on the other")
	}
	if n := len(b.shared.names(grantEntry)); n != 1 {
		t.Errorf("grants left: %d, want the other session's only", n)
	}
	// What a visitor sends cannot name another entry.
	for _, bad := range []string{"", "../../etc/passwd", "short", sid + "x", rec.key} {
		if b.loadSession(bad) != nil {
			t.Errorf("session %q", bad)
		}
	}
}

// in makes s a member of a cluster: named member, leading or not.
func in(s *Server, member string, leads *bool) *Server {
	s.clusterSelf = func() (string, bool) { return member, *leads }
	return s
}

// A sign-in only a member checked is that member's: the others do not
// see it, and the leader, asked about it, gives it that member's node
// only. A member writes no session of the cluster's (ADR 0055).
func TestAMembersSessionIsItsOwn(t *testing.T) {
	dir := t.TempDir()
	yes, no := true, false
	leader, fw1, fw2 := in(member(dir), "fw0", &yes), in(member(dir), "fw1", &no), in(member(dir), "fw2", &no)
	login := &identity.Login{Source: identity.SourcePAM, Username: "root", Groups: []string{identity.BreakGlassGroup}}

	sid := newSessionID()
	rec := &sessionRecord{user: "root", login: login, expiresAt: time.Now().Add(time.Hour)}
	if err := fw1.newSession(sid, rec); err != nil {
		t.Fatal(err)
	}
	if rec.member != "fw1" || !strings.HasPrefix(signins.Name(sessionEntry, rec.member, rec.key), "session-n"+signins.Tag("fw1")+"-") {
		t.Fatalf("fw1 recorded %+v", rec)
	}
	// fw1 again, as after a restart: from the store.
	if got := in(member(dir), "fw1", &no).loadSession(sid); got == nil || !slices.Contains(got.principal.Permissions, "*:write") {
		t.Fatalf("on its member the session has its rights: %+v", got)
	}
	if fw2.loadSession(sid) != nil || leader.loadSession(sid) != nil {
		t.Error("another member uses fw1's session")
	}
	got := leader.sessionAt("fw1", rec.key)
	if got == nil || !slices.Contains(got.principal.Permissions, "*:write@node:fw1") {
		t.Fatalf("the leader, asked by fw1: %+v", got)
	}
	for _, p := range got.principal.Permissions {
		if !strings.HasSuffix(p, "@node:fw1") {
			t.Errorf("fw1's session reaches beyond fw1 through the leader: %s", p)
		}
	}

	// The leader's sessions count everywhere; a member may not write one.
	st := carolModel(t)
	for _, m := range []*Server{leader, fw1, fw2} {
		m.clusterState = func() *confstore.State { return st }
	}
	sid2 := newSessionID()
	rec2 := &sessionRecord{user: "carol", login: carolLogin, expiresAt: time.Now().Add(time.Hour)}
	if err := leader.newSession(sid2, rec2); err != nil || rec2.member != "" {
		t.Fatal(err, rec2.member)
	}
	for _, m := range []*Server{fw1, fw2} {
		if got := m.loadSession(sid2); got == nil || !slices.Contains(got.principal.Permissions, "firewall:write") {
			t.Errorf("a cluster session on a member: %+v", got)
		}
	}
	got = fw1.loadSession(sid2)
	got.enroll = true
	if err := fw1.storeSession(got); !errors.Is(err, errNotOurs) {
		t.Errorf("a member wrote the cluster's session: %v", err)
	}
}

// A sign-in with one of a node's own accounts (its host's, break-glass)
// is that node's session on the leader too, and in the model it reaches
// that node only, whoever leads now (ADR 0055).
func TestANodesOwnAccountIsItsOwnOnTheLeaderToo(t *testing.T) {
	dir := t.TempDir()
	yes, no := true, false
	leader, fw1 := in(member(dir), "fw0", &yes), in(member(dir), "fw1", &no)
	root := &identity.Login{Source: identity.SourcePAM, Username: "root", Groups: []string{identity.BreakGlassGroup}}
	sid := newSessionID()
	rec := &sessionRecord{user: "root", login: root, expiresAt: time.Now().Add(time.Hour)}
	if err := leader.newSession(sid, rec); err != nil || rec.member != "fw0" {
		t.Fatalf("the leader's host account: %q %v", rec.member, err)
	}
	if fw1.loadSession(sid) != nil {
		t.Error("another member uses the leader's host account session")
	}
	got := in(member(dir), "fw0", &yes).loadSession(sid)
	if got == nil || !slices.Contains(got.principal.Permissions, "*:write") {
		t.Fatalf("on its own node: %+v", got)
	}
	scoped := func(s *Server, rec *sessionRecord, node string) bool {
		perms := s.modelIdentity(rec).Permissions
		for _, p := range perms {
			if !strings.HasSuffix(p, "@node:"+node) {
				return false
			}
		}
		return len(perms) > 0
	}
	if !scoped(leader, got, "fw0") {
		t.Errorf("the leader's host account reaches the model beyond its node: %v", leader.modelIdentity(got).Permissions)
	}
	// fw1's own session keeps its scope when fw1 comes to lead.
	sid1 := newSessionID()
	rec1 := &sessionRecord{user: "root", login: root, expiresAt: time.Now().Add(time.Hour)}
	if err := fw1.newSession(sid1, rec1); err != nil || rec1.member != "fw1" {
		t.Fatal(err, rec1.member)
	}
	no = true
	got = in(member(dir), "fw1", &no).loadSession(sid1)
	if got == nil || !scoped(fw1, got, "fw1") {
		t.Errorf("fw1's session, fw1 leading: %+v", got)
	}
}

// Only a sign-in the leader checked sets up a second factor or unpairs a
// phone: a member's own session, which any member could write, may not.
func TestAMembersSessionSetsUpNoFactor(t *testing.T) {
	no := false
	s := in(member(t.TempDir()), "fw1", &no)
	rec := &sessionRecord{user: "carol", login: carolLogin, member: "fw1", enroll: true, expiresAt: time.Now().Add(time.Hour)}
	call := func(h http.HandlerFunc, method, path, body string) int {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r = r.WithContext(context.WithValue(r.Context(), sessionCtxKey, rec))
		w := httptest.NewRecorder()
		h(w, r)
		return w.Code
	}
	if code := call(s.handleMeTOTPEnroll, "POST", "/api/me/totp/enroll", `{}`); code != http.StatusConflict || rec.pendingTOTP != "" {
		t.Errorf("enrol: %d", code)
	}
	rec.pendingTOTP = "JBSWY3DPEHPK3PXP"
	if code := call(s.handleMeTOTPConfirm, "POST", "/api/me/totp/confirm", `{"code":"123456"}`); code != http.StatusConflict {
		t.Errorf("confirm: %d", code)
	}
	if code := call(s.handleMyDeviceDelete, "DELETE", "/api/v1/me/devices/d1", ``); code != http.StatusConflict {
		t.Errorf("unpair: %d", code)
	}
}

// While a member still runs a build from before ADR 0055, every member
// keeps sessions the former way: by the token, cluster-wide, a login
// stated with a forward taken; once the last one is upgraded they move,
// and what was kept the former way is collected.
func TestAClusterWithAFormerMember(t *testing.T) {
	dir := t.TempDir()
	st := carolModel(t)
	yes, no, former := true, false, true
	leader, fw1 := in(member(dir), "fw0", &yes), in(member(dir), "fw1", &no)
	for _, m := range []*Server{leader, fw1} {
		m.clusterState = func() *confstore.State { return st }
		m.clusterFormer = func() bool { return former }
	}
	sid := newSessionID()
	rec := &sessionRecord{user: "carol", login: carolLogin, expiresAt: time.Now().Add(time.Hour)}
	if err := fw1.newSession(sid, rec); err != nil || rec.member != "" {
		t.Fatalf("a member's sign-in: %q %v", rec.member, err)
	}
	if !leader.shared.has(sessionEntry + sid) {
		t.Fatalf("not where the former builds look: %v", leader.shared.names(""))
	}
	if leader.loadSession(sid) == nil {
		t.Error("the leader does not see a member's session")
	}
	n := 0
	leader.eachSession(func(*sessionRecord) { n++ })
	if n != 1 {
		t.Errorf("sessions: %d", n)
	}
	stated := forwarded{Identity: confapi.Identity{Name: "carol"}, Login: carolLogin}
	if _, err := leader.verifyForwarded(st, stated, "fw1"); err != nil {
		t.Errorf("a former member's forward: %v", err)
	}
	if _, err := leader.verifyForwarded(st, forwarded{TokenOwner: "carol", TokenName: "ci", Identity: confapi.Identity{Name: "carol/ci"}}, "fw1"); err != nil {
		t.Errorf("a former member's token forward: %v", err)
	}
	leader.gcShared(true)
	if !leader.shared.has(sessionEntry + sid) {
		t.Error("collected while a former member needs it")
	}

	former = false
	if leader.loadSession(sid) != nil {
		t.Error("the former session after the move")
	}
	if _, err := leader.verifyForwarded(st, stated, "fw1"); err == nil {
		t.Error("a stated login after the move")
	}
	leader.gcShared(true)
	if leader.shared.has(sessionEntry + sid) {
		t.Error("the former session was not collected after the move")
	}
}

func TestExpiredEntriesAreCollected(t *testing.T) {
	dir := t.TempDir()
	a := member(dir)
	old, fresh := newSessionID(), newSessionID()
	login := &identity.Login{Source: identity.SourcePAM, Username: "root", Groups: []string{identity.BreakGlassGroup}}
	_ = a.newSession(old, &sessionRecord{user: "root", login: login, expiresAt: time.Now().Add(-time.Minute)})
	_ = a.newSession(fresh, &sessionRecord{user: "root", login: login, expiresAt: time.Now().Add(time.Hour)})
	_ = a.shared.put(signins.Name(ticketEntry, "", signins.Key(newSessionID())), accessPass{Expires: time.Now().Add(-time.Second)})
	// Named as before ADR 0055: by the token.
	_ = a.shared.put(sessionEntry+newSessionID(), sessionDoc{User: "root", Login: login, Expires: time.Now().Add(time.Hour)})
	a.gcShared(false)
	if len(a.shared.names(sessionEntry)) != 3 {
		t.Error("a member that does not lead removed shared entries")
	}
	a.gcShared(true)
	if names := a.shared.names(""); len(names) != 1 || names[0] != signins.Name(sessionEntry, "", signins.Key(fresh)) {
		t.Errorf("after collection: %v", names)
	}
}

// memKV is a kvStore in memory; with refuse set it takes no writes, as a
// member's replicated store does while the member is cut off.
type memKV struct {
	m      map[string][]byte
	refuse bool
}

func (k *memKV) Get(name string) ([]byte, error) {
	if b, ok := k.m[name]; ok {
		return b, nil
	}
	return nil, secrets.ErrNotFound
}

func (k *memKV) Put(name string, v []byte) error {
	if k.refuse {
		return errors.New("no quorum")
	}
	if k.m == nil {
		k.m = map[string][]byte{}
	}
	k.m[name] = v
	return nil
}

func (k *memKV) Delete(name string) error {
	if k.refuse {
		return errors.New("no quorum")
	}
	delete(k.m, name)
	return nil
}

func (k *memKV) Has(name string) bool { _, ok := k.m[name]; return ok }

func (k *memKV) List() ([]string, error) {
	var out []string
	for n := range k.m {
		out = append(out, n)
	}
	return out, nil
}

// TestSharedFallsBackToLocal: what the replicated store refused and the
// member kept locally is found, listed and removed like any other entry
// (#136).
func TestSharedFallsBackToLocal(t *testing.T) {
	sec, local := &memKV{refuse: true}, &memKV{}
	s := &shared{sec: sec, local: local}
	name := mobilePairEntry + "abc"
	if err := s.put(name, mobilePairDoc{User: "alice", Expires: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	var d mobilePairDoc
	if !s.has(name) || !s.get(name, &d) || d.User != "alice" {
		t.Fatalf("a locally kept entry: has %v, got %+v", s.has(name), d)
	}
	if n := s.names(mobilePairEntry); len(n) != 1 || n[0] != name {
		t.Fatalf("names: %v", n)
	}
	s.del(name)
	if s.has(name) || s.get(name, &d) {
		t.Fatal("deleted, and still there")
	}
	// One directory behind both (a node's store): listed once.
	both := &memKV{}
	s = &shared{sec: both, local: both}
	_ = s.put(name, mobilePairDoc{})
	if n := s.names(""); len(n) != 1 {
		t.Fatalf("one store twice: %v", n)
	}
}

// A sign-in whose session cannot be kept (a full disk) fails: no cookie,
// a 503 on the sign-in page that says why, and no session the console
// would take.
func TestASessionThatCannotBeKeptIsNoSignIn(t *testing.T) {
	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := assetsFS.ReadFile("assets/login.html")
	if err != nil {
		t.Fatal(err)
	}
	s := member(notADir)
	s.loginTmpl = template.Must(template.New("login").Parse(string(b)))
	login := &identity.Login{Source: identity.SourcePAM, Username: "root", Groups: []string{identity.BreakGlassGroup}}
	w := httptest.NewRecorder()
	if s.beginSession(w, &sessionRecord{user: "root", login: login, expiresAt: time.Now().Add(time.Hour)}) {
		t.Fatal("the session began without being kept")
	}
	if w.Code != http.StatusServiceUnavailable || len(w.Result().Cookies()) != 0 {
		t.Fatalf("status %d, cookies %v", w.Code, w.Result().Cookies())
	}
	if !strings.Contains(w.Body.String(), "could not keep your sign-in") {
		t.Fatal("the sign-in page does not say why")
	}
}
