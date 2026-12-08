package web

import (
	"errors"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/secrets"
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
	if err := a.saveSession(sid, rec); err != nil {
		t.Fatal(err)
	}
	got := b.loadSession(sid)
	if got == nil || !got.principal.BreakGlass || got.user != "root" {
		t.Fatalf("the other member: %+v", got)
	}
	// Grants hang on the session and go with it.
	_ = a.shared.put(grantEntry+newSessionID(), accessPass{SID: sid, Host: "app.example.com", Expires: time.Now().Add(time.Hour)})
	other := newSessionID()
	_ = a.shared.put(grantEntry+newSessionID(), accessPass{SID: other, Host: "app.example.com", Expires: time.Now().Add(time.Hour)})
	a.endSession(sid)
	if b.loadSession(sid) != nil {
		t.Error("a session ended on one member lives on on the other")
	}
	if n := len(b.shared.names(grantEntry)); n != 1 {
		t.Errorf("grants left: %d, want the other session's only", n)
	}
	// What a visitor sends cannot name another entry.
	for _, bad := range []string{"", "../../etc/passwd", "short", sid + "x"} {
		if b.loadSession(bad) != nil {
			t.Errorf("session %q", bad)
		}
	}
}

func TestExpiredEntriesAreCollected(t *testing.T) {
	dir := t.TempDir()
	a := member(dir)
	old, fresh := newSessionID(), newSessionID()
	login := &identity.Login{Source: identity.SourcePAM, Username: "root", Groups: []string{identity.BreakGlassGroup}}
	_ = a.saveSession(old, &sessionRecord{user: "root", login: login, expiresAt: time.Now().Add(-time.Minute)})
	_ = a.saveSession(fresh, &sessionRecord{user: "root", login: login, expiresAt: time.Now().Add(time.Hour)})
	_ = a.shared.put(ticketEntry+newSessionID(), accessPass{Expires: time.Now().Add(-time.Second)})
	a.gcShared(false)
	if len(a.shared.names(sessionEntry)) != 2 {
		t.Error("a member that does not lead removed shared entries")
	}
	a.gcShared(true)
	if names := a.shared.names(""); len(names) != 1 || names[0] != sessionEntry+fresh {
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
