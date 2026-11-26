//go:build audit

package pam

import (
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/netops"
)

// TestFlowCountersDeltaGrantObservedBytesAccumulates (cause 4, flow counter
// audit, docs/testing/flow-counters-audit.md): a grant's "Seen" figure (the
// only per-user traffic counter) keeps the largest conntrack SUM it ever saw
// at one moment, not the traffic. A connection that ends between two samples
// takes its bytes with it, and the next connection counts only once it is
// bigger than the old maximum. After a 100-byte session and a 50-byte
// session the grant says "1 flow, 100 B".
func TestFlowCountersDeltaGrantObservedBytesAccumulates(t *testing.T) {
	h := newHarness(t)
	db := h.resource(t, "db", "10.1.0.5", KindL3)
	h.policy(t, "role:operator", db.ID, time.Hour, false, false)
	g, err := h.m.Request(h.ctx, alice, db.ID, time.Hour, "maintenance", "")
	if err != nil {
		t.Fatal(err)
	}
	h.flows.flows = []netops.ConntrackFlow{
		{Proto: "tcp", OrigSrc: "10.8.0.2", OrigDst: "10.1.0.5", OrigSport: 50000, OrigDport: 5432, Bytes: 100},
	}
	h.m.Observe(h.ctx)
	// The first connection closed; a second one carried 50 bytes so far.
	h.flows.flows = []netops.ConntrackFlow{
		{Proto: "tcp", OrigSrc: "10.8.0.2", OrigDst: "10.1.0.5", OrigSport: 50001, OrigDport: 5432, Bytes: 50},
	}
	h.m.Observe(h.ctx)
	got, _ := h.st.GetPAMGrant(h.ctx, g.ID)
	if got.ObservedFlows != 2 || got.ObservedBytes != 150 {
		t.Errorf("grant saw %d flows / %d bytes, want 2 flows / 150 bytes over its lifetime", got.ObservedFlows, got.ObservedBytes)
	}
}
