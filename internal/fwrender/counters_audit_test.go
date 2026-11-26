//go:build audit

package fwrender

import (
	"regexp"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestFlowCountersOffloadFlowtableCounts (cause 2, flow counter audit,
// docs/testing/flow-counters-audit.md): once a connection is on the
// flowtable its packets bypass the forward chain and conntrack's slow path.
// The kernel updates the connection's counters from the fast path only when
// the flowtable is declared with `counter` (NF_FLOWTABLE_COUNTER); without
// it every offloaded connection stops counting after its first packets.
func TestFlowCountersOffloadFlowtableCounts(t *testing.T) {
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true, FlowOffload: true})
	out := f.render(opts())
	ft := regexp.MustCompile(`(?s)flowtable fastpath \{.*?\n\t\}`).FindString(out)
	if ft == "" {
		t.Fatalf("no flowtable rendered:\n%s", out)
	}
	if !regexp.MustCompile(`(?m)^\s*counter\s*$`).MatchString(ft) {
		t.Errorf("the flowtable does not count, so offloaded connections freeze their conntrack counters:\n%s", ft)
	}
}
