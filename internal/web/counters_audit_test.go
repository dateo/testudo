package web

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Flow counter audit (docs/references/audits/flow-counters-audit.md). These tests failed
// on the code as audited; they guard the fixes (ADR flow counters).

// TestFlowCountersUnitsOverviewMatchesTables (cause 6): the tables, the
// flows page and the overview panels print bytes the same way, with
// decimal prefixes (ADR flow counters C6, QC1): 1 MB is 1,000,000 bytes
// everywhere.
func TestFlowCountersUnitsOverviewMatchesTables(t *testing.T) {
	table, err := os.ReadFile("assets/table.js")
	if err != nil {
		t.Fatal(err)
	}
	app, err := os.ReadFile("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`const bytes = n => scaled\(n, 1000, \['B', 'kB', 'MB'`).Match(table) {
		t.Error("the tables (TQ.bytes) do not print decimal prefixes")
	}
	if regexp.MustCompile(`KiB|MiB|GiB|v >= 1024`).Match(app) {
		t.Error("the flows page (fmtBytes) prints binary prefixes")
	}
	for n, want := range map[uint64]string{1_000_000: "1.0 MB", 1_000_000_000: "1.0 GB", 1000: "1.0 kB"} {
		if got := bytesWords(n); got != want {
			t.Errorf("bytesWords(%d) = %q, want %q as the tables print it", n, got, want)
		}
	}
}

// TestFlowCountersSourceLabelled (cause 5): a flow row of the Web UI comes
// from the packet capture (frame bytes, per interface, both directions
// summed), from per-socket telemetry with no byte counts at all
// (ApplyTCPStats creates such rows), or - in the Sankey with the capture
// off - from conntrack (IP bytes, 0 when accounting is off). Nothing in the
// row says which. The network-device views carry a DataSourceChip; the
// flow views have no field to hang one on.
func TestFlowCountersSourceLabelled(t *testing.T) {
	for name, v := range map[string]any{"flowView": flowView{}, "conntrackFlowView": conntrackFlowView{}} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		found := false
		for k := range m {
			if k == "source" || k == "counter_source" || strings.HasSuffix(k, "_source") && k != "tcp_source" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s has no source of its byte counters: %s", name, b)
		}
	}
}
