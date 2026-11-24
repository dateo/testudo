package lanid

import (
	"net/netip"
	"testing"
	"time"
)

// TestASignOutEndsThePartnersSession: a device signed in on the portal of
// one node of a pair (b), which therefore holds the session as its own,
// then signed in again on the other (a) after a failover and signed out
// there. Its session ends on both: b drops its own older entry when it
// gets the end, and does not hand it back to a. (The scan lab: tdo-g1
// stayed online after "Sign out", through tdo2's session from before.)
func TestASignOutEndsThePartnersSession(t *testing.T) {
	t0 := time.Date(2026, 11, 24, 15, 0, 0, 0, time.UTC)
	clock := t0
	now := func() time.Time { return clock }
	a, b := New(""), New("")
	a.Now, b.Now = now, now
	guest := Entry{Address: "10.66.82.100", User: "guest:10.66.82.100", Source: SourcePortal, NAS: "p1", Expires: t0.Add(8 * time.Hour)}

	b.Put(guest) // signed in on b while b held the addresses
	a.Merge("b", b.Local())
	clock = t0.Add(time.Hour)
	again := guest
	again.User, again.Updated = "voucher:ABCD", time.Time{}
	a.Put(again) // signed in again on a after the failover
	b.Merge("a", a.Local())

	clock = t0.Add(2 * time.Hour)
	a.End(again.Address, again.User) // "Sign out" on a
	b.Merge("a", a.Local())
	a.Merge("b", b.Local())

	for name, m := range map[string]*Map{"a": a, "b": b} {
		if e, ok := m.Lookup(netip.MustParseAddr(guest.Address)); ok {
			t.Errorf("%s still lets the device through as %q (via %q)", name, e.User, e.Via)
		}
	}
	// The end itself lets nobody through, on a partner that does not know
	// the mark either: it has expired already.
	for _, e := range a.Local() {
		if e.Ended && e.Expires.After(clock) {
			t.Errorf("the end of a session expires %v, after now", e.Expires)
		}
	}
	// A new sign-in after the sign-out is a session again, on both.
	clock = t0.Add(3 * time.Hour)
	fresh := guest
	fresh.User, fresh.Updated = "alice", time.Time{}
	a.Put(fresh)
	b.Merge("a", a.Local())
	if e, ok := b.Lookup(netip.MustParseAddr(guest.Address)); !ok || e.User != "alice" {
		t.Errorf("the partner after a new sign-in: %+v %v", e, ok)
	}
}
