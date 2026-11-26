package bindings

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 26, 8, 0, 0, 0, time.UTC)

// §6.4 time correctness: an address moves from device A to device B;
// traffic before and after is attributed to the right device and user.
func TestAddressMovesBetweenDevices(t *testing.T) {
	h := New()
	h.Report(SourceDHCP, t0, []Binding{{Address: "10.0.0.50", DeviceID: "A", MAC: "aa"}})
	h.Report(SourceIdentity, t0, []Binding{{Address: "10.0.0.50", User: "alice"}})
	h.Report(SourceDHCP, t0.Add(time.Hour), []Binding{{Address: "10.0.0.50", DeviceID: "A", MAC: "aa"}})
	// At 10:00 the lease goes to B, and bob signs in there.
	h.Report(SourceDHCP, t0.Add(2*time.Hour), []Binding{{Address: "10.0.0.50", DeviceID: "B", MAC: "bb"}})
	h.Report(SourceIdentity, t0.Add(2*time.Hour), []Binding{{Address: "10.0.0.50", User: "bob"}})

	before := h.Resolve("10.0.0.50", t0.Add(90*time.Minute))
	after := h.Resolve("10.0.0.50", t0.Add(3*time.Hour))
	if before.DeviceID != "A" || before.User != "alice" || before.Quality != Exact {
		t.Errorf("before the move: %+v", before)
	}
	if after.DeviceID != "B" || after.User != "bob" {
		t.Errorf("after the move: %+v", after)
	}
	if r := h.Resolve("10.0.0.50", t0.Add(-time.Minute)); r.Quality != Unknown {
		t.Errorf("before anything was bound: %+v", r)
	}
}

// A binding the source no longer reports ends; exact sources win over the
// inventory's evidence for a field.
func TestEndsAndPrecedence(t *testing.T) {
	h := New()
	h.Report(SourceDevice, t0, []Binding{{Address: "10.0.0.7", DeviceID: "dev-guess", MAC: "11"}})
	h.Report(SourceHost, t0, []Binding{{Address: "10.0.0.7", HostID: "nas"}})
	r := h.Resolve("10.0.0.7", t0.Add(time.Minute))
	if r.HostID != "nas" || r.DeviceID != "dev-guess" || r.Quality != Exact || len(r.Sources) != 2 {
		t.Fatalf("%+v", r)
	}
	h.Report(SourceHost, t0.Add(time.Hour), nil)
	if r := h.Resolve("10.0.0.7", t0.Add(2*time.Hour)); r.HostID != "" || r.Quality != Derived {
		t.Fatalf("after the host was gone: %+v", r)
	}
	if r := h.Resolve("10.0.0.7", t0.Add(30*time.Minute)); r.HostID != "nas" {
		t.Fatalf("history lost: %+v", r)
	}
}

func TestChangesLoadAndPrune(t *testing.T) {
	h := New()
	h.Report(SourceDHCP, t0, []Binding{{Address: "10.0.0.1", DeviceID: "A"}})
	h.Report(SourceDHCP, t0.Add(time.Hour), nil)
	ch := h.Changes()
	if len(ch["10.0.0.1"]) != 1 || ch["10.0.0.1"][0].Until.IsZero() {
		t.Fatalf("changes: %+v", ch)
	}
	if again := h.Changes(); len(again) != 0 {
		t.Fatalf("changes twice: %+v", again)
	}
	g := New()
	g.Load(ch["10.0.0.1"])
	if r := g.Resolve("10.0.0.1", t0.Add(time.Minute)); r.DeviceID != "A" {
		t.Fatalf("after load: %+v", r)
	}
	g.Prune(t0.Add(2 * time.Hour))
	if r := g.Resolve("10.0.0.1", t0.Add(time.Minute)); r.Quality != Unknown {
		t.Fatalf("after prune: %+v", r)
	}
	if ch := g.Changes(); len(ch) != 1 || len(ch["10.0.0.1"]) != 0 {
		t.Fatalf("prune changes: %+v", ch)
	}
}
