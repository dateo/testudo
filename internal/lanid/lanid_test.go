package lanid

import (
	"context"
	"net"
	"net/netip"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
	"layeh.com/radius/rfc2866"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{"Alice": "alice", `CORP\Alice`: "alice", "alice@corp.example": "alice", " bob ": "bob"} {
		if got := Normalize(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestMap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lanid.json")
	now := time.Unix(1000, 0)
	m := New(path)
	m.Now = func() time.Time { return now }
	m.Put(Entry{Address: "10.0.0.5", User: "alice", Source: SourceRADIUS, NAS: "sw1", Expires: now.Add(time.Minute)})
	select {
	case <-m.Changed():
	default:
		t.Error("a new entry is no change")
	}
	// A renewal moves only the times.
	m.Put(Entry{Address: "10.0.0.5", User: "alice", Source: SourceRADIUS, NAS: "sw1", Expires: now.Add(2 * time.Minute)})
	select {
	case <-m.Changed():
		t.Error("a renewal is a change")
	default:
	}
	// A stop for someone else changes nothing.
	m.Remove("10.0.0.5", "bob")
	if _, ok := m.Lookup(netip.MustParseAddr("10.0.0.5")); !ok {
		t.Error("bob's stop removed alice")
	}
	// The map survives a restart.
	if e, ok := New(path).Lookup(netip.MustParseAddr("10.0.0.5")); !ok || e.User != "alice" {
		t.Errorf("after a restart: %+v", e)
	}
	now = now.Add(3 * time.Minute)
	m.Expire()
	if len(m.List()) != 0 {
		t.Errorf("expired entries stayed: %v", m.List())
	}
	m.Put(Entry{Address: "10.0.0.6", User: "x", Source: SourceRADIUS, NAS: "sw2"})
	m.RemoveNAS(SourceRADIUS, "sw2")
	if len(m.List()) != 0 {
		t.Error("an Accounting-On left the reporter's sessions")
	}
}

func TestAccounting(t *testing.T) {
	m := New("")
	lookups := 0
	a := &Accounting{Addr: "127.0.0.1:0", Secret: []byte("acct-secret"), Clients: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")},
		GroupAttribute: "Filter-Id", Map: m,
		Groups: func(_ context.Context, user string) ([]string, error) {
			lookups++
			return []string{"cn=" + user + "-team"}, nil
		}}
	if err := a.Listen(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go a.Serve(ctx)
	send := func(secret string, status rfc2866.AcctStatusType, user, ip string, filter ...string) error {
		p := radius.New(radius.CodeAccountingRequest, []byte(secret))
		rfc2866.AcctStatusType_Set(p, status)
		rfc2865.UserName_SetString(p, user)
		rfc2865.NASIdentifier_SetString(p, "sw1")
		if ip != "" {
			rfc2865.FramedIPAddress_Set(p, net.ParseIP(ip))
		}
		for _, f := range filter {
			rfc2865.FilterID_AddString(p, f)
		}
		cctx, c := context.WithTimeout(ctx, 500*time.Millisecond)
		defer c()
		_, err := radius.Exchange(cctx, p, a.LocalAddr().String())
		return err
	}
	if err := send("acct-secret", rfc2866.AcctStatusType_Value_Start, `CORP\alice`, "10.0.0.5", "staff"); err != nil {
		t.Fatal(err)
	}
	e, ok := m.Lookup(netip.MustParseAddr("10.0.0.5"))
	if !ok || e.User != `CORP\alice` || !slices.Equal(e.Groups, []string{"staff"}) || e.NAS != "sw1" {
		t.Fatalf("after start: %+v", e)
	}
	// Without groups in the report, the directory is asked, once a while.
	send("acct-secret", rfc2866.AcctStatusType_Value_Start, "bob", "10.0.0.6")
	send("acct-secret", rfc2866.AcctStatusType_Value_InterimUpdate, "bob", "10.0.0.6")
	if e, _ := m.Lookup(netip.MustParseAddr("10.0.0.6")); !slices.Equal(e.Groups, []string{"cn=bob-team"}) || lookups != 1 {
		t.Errorf("bob: %+v after %d lookups", e, lookups)
	}
	// A report signed with another secret gets no answer and no entry.
	if err := send("wrong-secret", rfc2866.AcctStatusType_Value_Start, "mallory", "10.0.0.7"); err == nil {
		t.Error("a forged report was answered")
	}
	if _, ok := m.Lookup(netip.MustParseAddr("10.0.0.7")); ok {
		t.Error("a forged report was taken")
	}
	send("acct-secret", rfc2866.AcctStatusType_Value_Stop, "alice@corp", "10.0.0.5")
	if _, ok := m.Lookup(netip.MustParseAddr("10.0.0.5")); ok {
		t.Error("the stop did not end alice's session")
	}
	// A client outside the networks is not answered.
	b := &Accounting{Addr: "127.0.0.1:0", Secret: []byte("acct-secret"), Clients: []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}, Map: m}
	b.Listen()
	go b.Serve(ctx)
	p := radius.New(radius.CodeAccountingRequest, []byte("acct-secret"))
	rfc2866.AcctStatusType_Set(p, rfc2866.AcctStatusType_Value_Start)
	cctx, c := context.WithTimeout(ctx, 300*time.Millisecond)
	defer c()
	if _, err := radius.Exchange(cctx, p, b.LocalAddr().String()); err == nil {
		t.Error("a client outside the networks was answered")
	}
}

func TestElements(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	ops := &model.Group{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000001", Name: "ops"}, Mappings: []model.GroupMapping{{Value: "CN=FW-Ops,OU=Groups,DC=corp"}}}
	eng := &model.Group{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000002", Name: "eng"}}
	carol := &model.User{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000003", Name: "carol"}, Username: "carol", Source: "local",
		Groups: []model.Ref[model.Group]{{ID: eng.ID}}}
	a1 := &model.Alias{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000004", Name: "admins"}, Type: "identity",
		Entries: []string{"alice", "group:ops"}}
	a2 := &model.Alias{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000005", Name: "engineers"}, Type: "identity",
		Entries: []string{"group:eng", "group:nonexistent"}}
	for _, o := range []model.Entity{ops, eng, carol, a1, a2} {
		if _, err := s.Create(ctx, "test", o); err != nil {
			t.Fatal(err)
		}
	}
	got := Elements(s.Current(), []Entry{
		{Address: "10.0.0.1", User: `CORP\Alice`},
		{Address: "10.0.0.2", User: "bob", Groups: []string{"cn=fw-ops,ou=groups,dc=corp"}},
		{Address: "10.9.0.3", User: "carol", Source: "wireguard"},
		{Address: "10.0.0.4", User: "eve", Groups: []string{"staff"}},
	})
	if !slices.Equal(got[a1.ID], []string{"10.0.0.1", "10.0.0.2"}) || !slices.Equal(got[a2.ID], []string{"10.9.0.3"}) {
		t.Errorf("elements %v", got)
	}
}

// TestMergeFromThePartner: an HA partner's entries come in, replace what it
// said before, never overwrite what this node learned later itself, and
// are not handed back.
func TestMergeFromThePartner(t *testing.T) {
	now := time.Now()
	m := New("")
	m.Put(Entry{Address: "10.0.0.1", User: "alice", Source: "radius", Updated: now})
	m.Merge("fw2", []Entry{
		{Address: "10.0.0.1", User: "mallory", Source: "radius", Updated: now.Add(-time.Minute)}, // older than ours
		{Address: "10.0.0.2", User: "bob", Source: "radius", Updated: now},
		{Address: "10.0.0.3", User: "carol", Source: "radius", Updated: now, Via: "fw3"}, // not its own
	})
	if e, _ := m.Lookup(netip.MustParseAddr("10.0.0.1")); e.User != "alice" {
		t.Errorf("the partner's older entry won: %+v", e)
	}
	if e, ok := m.Lookup(netip.MustParseAddr("10.0.0.2")); !ok || e.User != "bob" || e.Via != "fw2" {
		t.Errorf("the partner's entry: %+v %v", e, ok)
	}
	if _, ok := m.Lookup(netip.MustParseAddr("10.0.0.3")); ok {
		t.Error("an entry the partner learned from a third took")
	}
	if l := m.Local(); len(l) != 1 || l[0].User != "alice" {
		t.Errorf("handed back: %+v", l)
	}
	select {
	case <-m.Changed():
	default:
		t.Error("no change signalled")
	}
	// The partner's next report no longer has bob: he goes.
	m.Merge("fw2", nil)
	if _, ok := m.Lookup(netip.MustParseAddr("10.0.0.2")); ok {
		t.Error("an entry the partner dropped stayed")
	}
	if len(m.List()) != 1 {
		t.Errorf("entries: %+v", m.List())
	}
}
