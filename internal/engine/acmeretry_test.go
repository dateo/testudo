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
	t0 := time.Date(2026, 11, 24, 7, 0, 0, 0, time.UTC)
	at := func(d time.Duration) time.Time { return t0.Add(d) }
	if r.due(true, at(0)) {
		t.Fatal("retried at once")
	}
	if r.due(true, at(4*time.Minute)) {
		t.Fatal("retried before 5 minutes")
	}
	var retries []time.Duration
	for m := time.Duration(0); m <= 4*time.Hour; m += time.Minute {
		if r.due(true, at(m)) {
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
	if r.due(false, at(5*time.Hour)) {
		t.Fatal("retried with every certificate there")
	}
	if r.due(true, at(5*time.Hour)) || r.due(true, at(5*time.Hour+4*time.Minute)) || !r.due(true, at(5*time.Hour+5*time.Minute)) {
		t.Fatal("a new miss does not start over at 5 minutes")
	}
}
