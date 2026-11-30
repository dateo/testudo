package ipfix

import (
	"net"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/counters"
	"github.com/noahzmr/testudo/internal/flows"
	"github.com/noahzmr/testudo/internal/netops"
)

// TestConntrackRecs: without packet capture the IPFIX records come from the
// connection table (ADR 0030; the scan lab's pair sent only templates): two
// unidirectional records per counted connection, opened direction first,
// each with its own deltas; a translated connection carries its addresses
// after the translation; an uncounted one is left out; the next export
// carries only what grew.
func TestConntrackRecs(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	since := now.Add(-time.Minute)
	plain := netops.ConntrackFlow{Proto: "tcp", OrigSrc: "10.66.80.102", OrigSport: 40000, OrigDst: "10.66.81.11", OrigDport: 80,
		ReplySrc: "10.66.81.11", ReplySport: 80, ReplyDst: "10.66.80.102", ReplyDport: 40000,
		OrigBytes: 600, OrigPackets: 6, ReplyBytes: 9000, ReplyPackets: 8, Counted: true}
	// tdo-c1 to 1.1.1.1, masqueraded out of the uplink.
	nat := netops.ConntrackFlow{Proto: "udp", OrigSrc: "10.66.80.102", OrigSport: 5353, OrigDst: "1.1.1.1", OrigDport: 53,
		ReplySrc: "1.1.1.1", ReplySport: 53, ReplyDst: "10.0.0.15", ReplyDport: 61000, NATed: true,
		OrigBytes: 70, OrigPackets: 1, ReplyBytes: 120, ReplyPackets: 1, Counted: true}
	uncounted := netops.ConntrackFlow{Proto: "tcp", OrigSrc: "10.66.80.103", OrigDst: "10.66.81.12", OrigDport: 80}
	var d counters.Deltas

	recs := conntrackRecs([]netops.ConntrackFlow{plain, nat, uncounted}, &d, since, now)
	if len(recs) != 4 {
		t.Fatalf("%d records, want 4: %+v", len(recs), recs)
	}
	up, down := recs[0], recs[1]
	if up.SrcIP.String() != "10.66.80.102" || up.DstIP.String() != "10.66.81.11" || up.DstPort != 80 || up.Proto != 6 ||
		up.Bytes != 600 || up.Packets != 6 || !up.Start.Equal(since) || !up.End.Equal(now) || up.PostSrcIP != nil {
		t.Errorf("opened direction: %+v", up)
	}
	if down.SrcIP.String() != "10.66.81.11" || down.SrcPort != 80 || down.DstIP.String() != "10.66.80.102" || down.Bytes != 9000 || down.Packets != 8 {
		t.Errorf("reply: %+v", down)
	}
	nup, ndown := recs[2], recs[3]
	if nup.SrcIP.String() != "10.66.80.102" || nup.DstIP.String() != "1.1.1.1" || nup.Proto != 17 ||
		nup.PostSrcIP.String() != "10.0.0.15" || nup.PostSrcPort != 61000 || nup.PostDstIP.String() != "1.1.1.1" {
		t.Errorf("translated, opened direction: %+v", nup)
	}
	if ndown.SrcIP.String() != "1.1.1.1" || ndown.DstIP.String() != "10.0.0.15" || ndown.DstPort != 61000 ||
		ndown.PostDstIP.String() != "10.66.80.102" || ndown.PostDstPort != 5353 {
		t.Errorf("translated, reply: %+v", ndown)
	}

	// A minute later: only the plain connection's reply grew.
	plain.ReplyBytes, plain.ReplyPackets = 9500, 9
	recs = conntrackRecs([]netops.ConntrackFlow{plain, nat}, &d, now, now.Add(time.Minute))
	if len(recs) != 1 || recs[0].Bytes != 500 || recs[0].Packets != 1 || recs[0].SrcIP.String() != "10.66.81.11" {
		t.Fatalf("the next export: %+v", recs)
	}
	// The first export (no last send) covers an instant.
	if r := conntrackRecs([]netops.ConntrackFlow{plain}, &counters.Deltas{}, time.Time{}, now); !r[0].Start.Equal(now) {
		t.Errorf("first export's start: %v", r[0].Start)
	}
}

// TestManagerSendsConntrackWithoutCapture: with capture off the manager
// sends the connection table's records, which a collector decodes as
// flows; with capture on it sends the aggregator's (here: none).
func TestManagerSendsConntrackWithoutCapture(t *testing.T) {
	ln, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	exp, err := NewExporter(Config{Endpoint: ln.LocalAddr().String(), Interval: time.Minute, DomainID: 6681})
	if err != nil {
		t.Fatal(err)
	}
	defer exp.Close()
	capturing := false
	m := &Manager{flowAgg: flows.NewAggregator(), exporter: exp, state: state{Enabled: true, Interval: time.Minute},
		Capturing: func() bool { return capturing },
		Conntrack: func() ([]netops.ConntrackFlow, error) {
			return []netops.ConntrackFlow{{Proto: "tcp", OrigSrc: "10.66.80.102", OrigSport: 40000, OrigDst: "10.66.81.11", OrigDport: 80,
				ReplySrc: "10.66.81.11", ReplySport: 80, ReplyDst: "10.66.80.102", ReplyDport: 40000,
				OrigBytes: 600, OrigPackets: 6, ReplyBytes: 9000, ReplyPackets: 8, Counted: true}}, nil
		}}
	tpl := NewTemplates()
	receive := func() []flows.FlowStats {
		t.Helper()
		var all []flows.FlowStats
		buf := make([]byte, 65535)
		for {
			_ = ln.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
			n, from, err := ln.ReadFromUDPAddrPort(buf)
			if err != nil {
				return all
			}
			fs, err := Decode(buf[:n], from.Addr(), tpl)
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, fs...)
		}
	}

	m.maybeExport()
	got := receive()
	if len(got) == 0 {
		t.Fatal("without capture the manager sent no flows (only the template)")
	}
	var bytes uint64
	for _, f := range got {
		bytes += f.Bytes
	}
	if bytes != 9600 {
		t.Errorf("bytes %d, want 600 + 9000: %+v", bytes, got)
	}

	// With capture on the aggregator decides; it has nothing.
	capturing = true
	m.lastSend = time.Time{}
	m.maybeExport()
	if got := receive(); len(got) != 0 {
		t.Errorf("with capture on, the connection table was sent: %+v", got)
	}
}
