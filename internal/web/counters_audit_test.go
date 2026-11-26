//go:build audit

package web

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Flow counter audit (docs/testing/flow-counters-audit.md). These tests fail
// on the code as audited.

// TestFlowCountersUnitsOverviewMatchesTables (cause 6): the tables
// (assets/table.js TQ.bytes) and the flows page (app.js fmtBytes) print
// bytes with binary prefixes (1024, KiB/MiB), the overview panels
// (bytesWords) with decimal ones (1000, KB/MB). The same flow reads
// "976.6 KiB" in Flows and "1 MB" on the overview; 1 MiB reads "1.05 MB".
func TestFlowCountersUnitsOverviewMatchesTables(t *testing.T) {
	src, err := os.ReadFile("assets/table.js")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`const bytes = n => scaled\(n, 1024, \['B', 'KiB'`).Match(src) {
		t.Skip("the table's byte format changed; re-check this audit test")
	}
	for _, c := range []struct {
		n    uint64
		want string
	}{{1 << 20, "MiB"}, {1 << 30, "GiB"}, {1 << 10, "KiB"}} {
		if got := bytesWords(c.n); !strings.HasSuffix(got, " "+c.want) {
			t.Errorf("bytesWords(%d) = %q; the tables print it in %s", c.n, got, c.want)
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
