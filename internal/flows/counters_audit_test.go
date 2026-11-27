package flows

import (
	"testing"
	"time"
)

// Flow counter audit (docs/references/audits/flow-counters-audit.md). These tests failed
// on the code as audited; they guard the fixes (ADR flow counters).

// TestFlowCountersDirectionSummarizeIsLocalSide (cause 3): FlowSummary's
// BytesIn / BytesOut are documented as "relative to the local endpoint", but
// Summarize takes endpoint A, which is only the lexicographically smaller
// address string. A LAN host 192.168.1.20 talking to 172.217.16.142 sorts
// behind the remote ("172..." < "192..."), so upload and download swap. The
// persisted flows (flows table BytesAtoB/BytesBtoA via engine.go) and the
// flow snapshots (quality.go) inherit the swap.
func TestFlowCountersDirectionSummarizeIsLocalSide(t *testing.T) {
	a := NewAggregator()
	const local, remote = "192.168.1.20", "172.217.16.142"
	// The LAN host uploads 1 x 100 bytes and downloads 3 x 1500 bytes.
	a.Update("eth0", local, 50000, remote, 443, "tcp", 100)
	for i := 0; i < 3; i++ {
		a.Update("eth0", remote, 443, local, 50000, "tcp", 1500)
	}
	snap := a.Snapshot()
	if len(snap) != 1 {
		t.Fatalf("%d flows, want 1", len(snap))
	}
	s := snap[0].Summarize()
	if s.SrcIP != local || s.BytesOut != 100 || s.BytesIn != 4500 {
		t.Errorf("summary relative to %s: out=%d in=%d; want relative to the local host %s: out=100 in=4500",
			s.SrcIP, s.BytesOut, s.BytesIn, local)
	}
	// The same holds for the client/server reading the Web UI's
	// "sessions.biggest" panel gives A and B ("From", "To").
	f := snap[0]
	if f.Key.A.IP != local {
		t.Errorf("endpoint A (shown as 'From') is %s:%d, the server; the client is %s:50000",
			f.Key.A.IP, f.Key.A.Port, local)
	}
}

// TestFlowCountersDeltaDeviceBandwidthSurvivesFlowChurn (cause 4): the
// per-device chart differences the SUM of the cumulative counters of all
// flows of a device. When one flow leaves the table (eviction at 4096
// flows, Reset, capture restart) and another one carries traffic in the same
// bucket, the sum goes down and the bucket records 0: the new traffic is
// lost. Rates must be built from per-flow deltas.
func TestFlowCountersDeltaDeviceBandwidthSurvivesFlowChurn(t *testing.T) {
	d := NewDeviceBandwidth(5*time.Second, 12)
	t0 := time.Unix(1700000000, 0)
	key := func(port uint16) FlowKey {
		return FlowKey{Iface: "eth0", Proto: "tcp", A: Endpoint{IP: "192.168.1.20", Port: port}, B: Endpoint{IP: "203.0.113.9", Port: 443}}
	}
	old := FlowStats{Key: key(40000), BytesAtoB: 0, BytesBtoA: 10000}
	d.Sample([]FlowStats{old}, t0)
	// Next bucket: the old flow is gone from the table, a new one received
	// 4000 bytes.
	fresh := FlowStats{Key: key(40001), BytesBtoA: 4000}
	d.Sample([]FlowStats{fresh}, t0.Add(5*time.Second))
	s := d.Snapshot("192.168.1.20")
	last := s.RX[len(s.RX)-1]
	if last != 4000 {
		t.Errorf("received in the last bucket = %d bytes, want 4000 (the new flow's traffic)", last)
	}
}

// TestFlowCountersForwardedFlowCountedOnce (cause 4): the capture keys flows
// per interface, so a connection a router forwards appears once on the
// ingress and once on the egress interface (see TestFlowBaseline, which
// expects exactly that). Talkers, process and service rollups and the
// overview panels add all of them up and report twice the traffic.
func TestFlowCountersForwardedFlowCountedOnce(t *testing.T) {
	a := NewAggregator()
	for _, ifc := range []string{"lan0", "wan0"} {
		a.Update(ifc, "10.77.1.2", 40001, "10.77.2.2", 5301, "udp", 1000)
		a.Update(ifc, "10.77.2.2", 5301, "10.77.1.2", 40001, "udp", 500)
	}
	snap := a.Snapshot()
	for _, h := range TopHosts(snap, 0) {
		if h.Bytes != 1500 || h.Packets != 2 {
			t.Errorf("host %s: %d bytes / %d packets in %d flows, want 1500 / 2 in 1 conversation",
				h.Host, h.Bytes, h.Packets, h.Flows)
		}
	}
	for _, s := range TopServices(snap, 0) {
		if s.Bytes != 1500 {
			t.Errorf("service %s/%d: %d bytes, want 1500", s.Proto, s.Port, s.Bytes)
		}
	}
}
