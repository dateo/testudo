package lanid

import (
	"context"
	"net/netip"
	"path/filepath"
	"slices"
	"testing"
	"time"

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

// TestAccounting: reports as the decision API hands them over from
// FreeRADIUS (which checks the client and its secret before).
func TestAccounting(t *testing.T) {
	m := New("")
	lookups := 0
	lookup := func(_ context.Context, user string) ([]string, error) {
		lookups++
		return []string{"cn=" + user + "-team"}, nil
	}
	a := &Accounting{Map: m}
	ctx := context.Background()
	a.Apply(ctx, Report{Status: "Start", User: `CORP\alice`, Addrs: []string{"10.0.0.5"}, NAS: "sw1", Groups: []string{"staff"}}, 0, lookup)
	e, ok := m.Lookup(netip.MustParseAddr("10.0.0.5"))
	if !ok || e.User != `CORP\alice` || !slices.Equal(e.Groups, []string{"staff"}) || e.NAS != "sw1" || e.Source != SourceRADIUS {
		t.Fatalf("after start: %+v", e)
	}
	// Without groups in the report, the directory is asked, once a while.
	a.Apply(ctx, Report{Status: "Start", User: "bob", Addrs: []string{"10.0.0.6"}, NAS: "sw1"}, 0, lookup)
	a.Apply(ctx, Report{Status: "Interim-Update", User: "bob", Addrs: []string{"10.0.0.6"}, NAS: "sw1", Interval: time.Minute}, 0, lookup)
	e, _ = m.Lookup(netip.MustParseAddr("10.0.0.6"))
	if !slices.Equal(e.Groups, []string{"cn=bob-team"}) || lookups != 1 {
		t.Errorf("bob: %+v after %d lookups", e, lookups)
	}
	// Three interim intervals without a report end the session.
	if d := e.Expires.Sub(e.Updated); d != 3*time.Minute {
		t.Errorf("bob expires after %s, want 3m", d)
	}
	// A session network access decided carries its source.
	a.Apply(ctx, Report{Status: "Start", User: "j.schmidt", Addrs: []string{"10.0.20.7"}, NAS: "sw-core-01", Source: Source8021X}, 0, nil)
	if e, _ := m.Lookup(netip.MustParseAddr("10.0.20.7")); e.Source != Source8021X {
		t.Errorf("802.1X: %+v", e)
	}
	a.Apply(ctx, Report{Status: "Stop", User: "alice@corp", Addrs: []string{"10.0.0.5"}}, 0, nil)
	if _, ok := m.Lookup(netip.MustParseAddr("10.0.0.5")); ok {
		t.Error("the stop did not end alice's session")
	}
	// The reporter restarted: its sessions are gone.
	a.Apply(ctx, Report{Status: "Accounting-On", NAS: "sw1"}, 0, nil)
	if _, ok := m.Lookup(netip.MustParseAddr("10.0.0.6")); ok {
		t.Error("an Accounting-On left the reporter's sessions")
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
