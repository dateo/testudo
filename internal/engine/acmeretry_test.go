package engine

import (
	"testing"
	"time"
)

// A certificate the proxy could not obtain (its ACME server unreachable,
// as in the scan lab before tdo-rtr announced Pebble's network) is ordered
// again after 5 minutes, then after 10, 20, 40 and every hour; once it is
// there the count starts over.
func TestACMERetryBacksOff(t *testing.T) {
	r := newACMERetry()
	shop := []string{"shop.example"}
	t0 := time.Date(2026, 11, 24, 7, 0, 0, 0, time.UTC)
	at := func(d time.Duration) time.Time { return t0.Add(d) }
	if r.due(shop, at(0)) {
		t.Fatal("retried at once")
	}
	if r.due(shop, at(4*time.Minute)) {
		t.Fatal("retried before 5 minutes")
	}
	var retries []time.Duration
	for m := time.Duration(0); m <= 4*time.Hour; m += time.Minute {
		if r.due(shop, at(m)) {
			retries = append(retries, m)
		}
	}
	want := []time.Duration{5, 15, 35, 75, 135, 195} // +10, +20, +40, +60, +60 minutes
	for i, w := range want {
		if i >= len(retries) || retries[i] != w*time.Minute {
			t.Fatalf("retries at %v, want the first ones at %v minutes", retries, want)
		}
	}
	// There: nothing more, and a later miss waits 5 minutes again.
	if r.due(nil, at(5*time.Hour)) {
		t.Fatal("retried with every certificate there")
	}
	if r.due(shop, at(5*time.Hour)) || r.due(shop, at(5*time.Hour+4*time.Minute)) || !r.due(shop, at(5*time.Hour+5*time.Minute)) {
		t.Fatal("a new miss does not start over at 5 minutes")
	}
}

// A certificate that goes missing while another has been missing for
// hours (its retries an hour apart) is retried after 5 minutes, not at
// the other one's next hour (the scan lab, 2026-11-25).
func TestACMERetryStartsOverForANewMiss(t *testing.T) {
	r := newACMERetry()
	t0 := time.Date(2026, 11, 25, 7, 0, 0, 0, time.UTC)
	at := func(d time.Duration) time.Time { return t0.Add(d) }
	gone := []string{"gone.example"}
	for m := time.Duration(0); m <= 3*time.Hour; m += time.Minute {
		r.due(gone, at(m))
	}
	both := []string{"gone.example", "shop.example"}
	start := 3*time.Hour + time.Minute
	if r.due(both, at(start)) || r.due(both, at(start+4*time.Minute)) {
		t.Fatal("retried before 5 minutes")
	}
	if !r.due(both, at(start+5*time.Minute)) {
		t.Fatal("the new miss waits for the old one's back-off")
	}
	// The one that came back leaves the other's back-off where it is.
	if r.due(gone, at(start+6*time.Minute)) {
		t.Fatal("retried again at once")
	}
}
