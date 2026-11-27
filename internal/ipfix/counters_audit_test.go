package ipfix

import (
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/flows"
)

// Flow counter audit (docs/references/audits/flow-counters-audit.md). These tests failed
// on the code as audited; they guard the fixes (ADR flow counters).

type auditRec struct {
	src, dst     string
	sport, dport uint16
	pkts, octets uint64
}

// auditRead decodes one IPFIX message from pc into records.
func auditRead(t *testing.T, pc net.PacketConn) []auditRec {
	t.Helper()
	buf := make([]byte, 65535)
	_ = pc.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, _, err := pc.ReadFrom(buf)
	if err != nil {
		t.Fatal(err)
	}
	msg := buf[:n]
	fields := map[uint16]int{}
	recordLen := 0
	var out []auditRec
	for off := 16; off < n; {
		id, l := binary.BigEndian.Uint16(msg[off:]), int(binary.BigEndian.Uint16(msg[off+2:]))
		body := msg[off+4 : off+l]
		switch id {
		case setIDTemplate:
			count := int(binary.BigEndian.Uint16(body[2:]))
			pos := 0
			for i := 0; i < count; i++ {
				ie, w := binary.BigEndian.Uint16(body[4+i*4:]), int(binary.BigEndian.Uint16(body[6+i*4:]))
				fields[ie] = pos
				pos += w
			}
			recordLen = pos
		case templateID:
			for i := 0; i+recordLen <= len(body) && recordLen > 0; i += recordLen {
				r := body[i : i+recordLen]
				out = append(out, auditRec{
					src:    net.IP(r[fields[ieSourceIPv4Address] : fields[ieSourceIPv4Address]+4]).String(),
					dst:    net.IP(r[fields[ieDestinationIPv4Address] : fields[ieDestinationIPv4Address]+4]).String(),
					sport:  binary.BigEndian.Uint16(r[fields[ieSourceTransportPort]:]),
					dport:  binary.BigEndian.Uint16(r[fields[ieDestinationTransportPort]:]),
					pkts:   binary.BigEndian.Uint64(r[fields[iePacketDeltaCount]:]),
					octets: binary.BigEndian.Uint64(r[fields[ieOctetDeltaCount]:]),
				})
			}
		}
		off += l
	}
	return out
}

func auditManager(t *testing.T) (*Manager, *flows.Aggregator, net.PacketConn) {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	exp, err := NewExporter(Config{Endpoint: pc.LocalAddr().String(), DomainID: 7})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exp.Close() })
	agg := flows.NewAggregator()
	m := &Manager{flowAgg: agg, exporter: exp, state: state{Enabled: true, Interval: time.Hour}}
	return m, agg, pc
}

// TestFlowCountersDeltaIPFIXExportsDeltas (cause 4): the exporter declares
// packetDeltaCount / octetDeltaCount (IE 2 / IE 1) but fills them with the
// flow's cumulative totals and re-sends every flow in the table on every
// interval. A collector adds deltas up, so a long-lived flow is counted
// again on every export: after k exports it holds k times the traffic.
func TestFlowCountersDeltaIPFIXExportsDeltas(t *testing.T) {
	m, agg, pc := auditManager(t)
	agg.Update("eth0", "192.168.1.20", 50000, "203.0.113.9", 443, "tcp", 1000)
	m.maybeExport()
	first := auditRead(t, pc)
	if len(first) != 1 || first[0].octets != 1000 {
		t.Fatalf("first export: %+v, want one record of 1000 octets", first)
	}
	// 300 more bytes in the next interval.
	agg.Update("eth0", "192.168.1.20", 50000, "203.0.113.9", 443, "tcp", 300)
	m.lastSend = time.Time{}
	m.maybeExport()
	second := auditRead(t, pc)
	if len(second) != 1 || second[0].octets != 300 || second[0].pkts != 1 {
		t.Errorf("second export: %+v; want octetDeltaCount=300 packetDeltaCount=1 (the growth since the first export)", second)
	}
	var sum uint64
	for _, r := range append(first, second...) {
		sum += r.octets
	}
	if sum != 1300 {
		t.Errorf("a collector summing the deltas sees %d octets, the flow carried 1300", sum)
	}
}

// TestFlowCountersDirectionIPFIXSourceIsInitiator (cause 3): an IPFIX record
// is unidirectional (RFC 7011; biflows need RFC 5103 reverse elements). The
// exporter sends endpoint A as the source - the lexicographically smaller
// address - and the octets of both directions in one record. For a LAN
// client 192.168.1.20:50000 opening 172.217.16.142:443 the record names the
// server as the source.
func TestFlowCountersDirectionIPFIXSourceIsInitiator(t *testing.T) {
	m, agg, pc := auditManager(t)
	agg.Update("eth0", "192.168.1.20", 50000, "172.217.16.142", 443, "tcp", 100)  // request
	agg.Update("eth0", "172.217.16.142", 443, "192.168.1.20", 50000, "tcp", 4000) // response
	m.maybeExport()
	recs := auditRead(t, pc)
	var up, down *auditRec
	for i := range recs {
		r := &recs[i]
		switch {
		case r.src == "192.168.1.20" && r.sport == 50000:
			up = r
		case r.src == "172.217.16.142" && r.sport == 443:
			down = r
		}
	}
	if up == nil || up.octets != 100 {
		t.Errorf("client->server record: %+v; want source 192.168.1.20:50000 with 100 octets; got records %+v", up, recs)
	}
	if down != nil && down.octets != 4000 {
		t.Errorf("server->client record carries %d octets, want 4000 (both directions folded into one record)", down.octets)
	}
}
