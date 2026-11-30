package ipfix

import (
	"context"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/config"
	"github.com/noahzmr/testudo/internal/counters"
	"github.com/noahzmr/testudo/internal/flows"
	"github.com/noahzmr/testudo/internal/netops"
)

// Manager keeps an Exporter's lifecycle in sync with what the operator has
// configured in the Settings tab. It polls the live SettingsStore on a
// short cadence; when the endpoint / interval / enabled flag changes it
// transparently re-dials.
type Manager struct {
	// Attribute, when set, fills in each flow's attribution before it is
	// sent; the translated addresses go out with the flow.
	Attribute func([]flows.FlowStats) []flows.FlowStats
	// Capturing says whether packet capture runs; Conntrack reads the
	// connection table. While capture is off the flows come from the
	// table, as the flow table's do (ADR 0030): its counters are exact
	// with nf_conntrack_acct on, and without capture the aggregator holds
	// only socket telemetry, which counts nothing.
	Capturing func() bool
	Conntrack func() ([]netops.ConntrackFlow, error)

	settings *config.SettingsStore
	flowAgg  *flows.Aggregator

	mu       sync.Mutex
	exporter *Exporter
	state    state
	lastSend time.Time
	lastErr  string
	// deltas turns the flows' running totals into what each export
	// carries since the last; ctDeltas the connection table's.
	deltas, ctDeltas counters.Deltas
}

// state mirrors the parts of the threshold snapshot we react to.
type state struct {
	Enabled  bool
	Endpoint string
	Interval time.Duration
	Domain   uint32
	Protocol string
}

func NewManager(settings *config.SettingsStore, flowAgg *flows.Aggregator) *Manager {
	return &Manager{settings: settings, flowAgg: flowAgg}
}

// Status is a snapshot of what the manager is doing right now.
type Status struct {
	Enabled  bool
	Endpoint string
	Interval time.Duration
	LastSend time.Time
	LastErr  string
	Dialed   bool
}

// Status reports current state. Safe to call from any goroutine.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Status{
		Enabled:  m.state.Enabled,
		Endpoint: m.state.Endpoint,
		Interval: m.state.Interval,
		LastSend: m.lastSend,
		LastErr:  m.lastErr,
		Dialed:   m.exporter != nil,
	}
}

// Run blocks until ctx ends, periodically reconciling exporter state with
// settings and emitting flow snapshots. The reconcile tick is 5s; the
// export tick is whatever the operator has configured.
func (m *Manager) Run(ctx context.Context) error {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	m.reconcile()
	m.maybeExport()
	for {
		select {
		case <-ctx.Done():
			m.shutdown()
			return nil
		case <-t.C:
			m.reconcile()
			m.maybeExport()
		}
	}
}

// reconcile re-dials the exporter if the operator changed any of the
// settings that affect the transport.
func (m *Manager) reconcile() {
	if m.settings == nil {
		return
	}
	th := m.settings.Snapshot()
	target := state{
		Enabled:  th.IPFIXEnabled,
		Endpoint: strings.TrimSpace(th.IPFIXEndpoint),
		Interval: time.Duration(th.IPFIXIntervalSec) * time.Second,
		Domain:   th.IPFIXDomainID,
		Protocol: th.IPFIXProtocol,
	}
	if target.Interval <= 0 {
		target.Interval = 30 * time.Second
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if target == m.state {
		return
	}
	// Tear down the previous exporter regardless of why we're reconciling.
	if m.exporter != nil {
		_ = m.exporter.Close()
		m.exporter = nil
	}
	m.state = target
	m.lastErr = ""
	if !target.Enabled || target.Endpoint == "" {
		return
	}
	exp, err := NewExporter(Config{
		Endpoint: target.Endpoint,
		Interval: target.Interval,
		DomainID: target.Domain,
		Protocol: target.Protocol,
	})
	if err != nil {
		m.lastErr = err.Error()
		log.Printf("ipfix: dial failed: %v", err)
		return
	}
	m.exporter = exp
	log.Printf("ipfix: exporter ready => %s every %s", target.Endpoint, target.Interval)
}

// maybeExport sends one IPFIX message when the configured interval has
// elapsed since the last send.
func (m *Manager) maybeExport() {
	m.mu.Lock()
	exp := m.exporter
	interval := m.state.Interval
	due := m.lastSend.IsZero() || time.Since(m.lastSend) >= interval
	m.mu.Unlock()
	if exp == nil || !due {
		return
	}
	var recs []FlowRec
	if m.Conntrack != nil && (m.Capturing == nil || !m.Capturing()) {
		cts, err := m.Conntrack()
		if err != nil {
			m.mu.Lock()
			m.lastErr = "conntrack: " + err.Error()
			m.mu.Unlock()
			log.Printf("ipfix: read the connection table: %v", err)
			return
		}
		m.mu.Lock()
		since := m.lastSend
		m.mu.Unlock()
		recs = conntrackRecs(cts, &m.ctDeltas, since, time.Now())
	} else {
		snap := m.flowAgg.Snapshot()
		if m.Attribute != nil {
			snap = m.Attribute(snap)
		}
		recs = toFlowRecs(snap, &m.deltas)
	}
	if err := exp.Export(recs); err != nil {
		m.mu.Lock()
		m.lastErr = err.Error()
		m.mu.Unlock()
		log.Printf("ipfix: export failed: %v", err)
		return
	}
	m.mu.Lock()
	m.lastErr = ""
	m.lastSend = time.Now()
	m.mu.Unlock()
}

func (m *Manager) shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.exporter != nil {
		_ = m.exporter.Close()
		m.exporter = nil
	}
}

// toFlowRecs converts the engine's flow snapshot into IPFIX records (ADR
// flow counters C3, C4, QC2): every flow is two unidirectional records,
// client to server first, each with the octets and packets of its own
// direction since the last export (octetDeltaCount, packetDeltaCount); a
// direction that carried nothing since is not sent. Proto strings
// ("tcp"/"udp") are mapped to IANA numbers.
func toFlowRecs(snap []flows.FlowStats, deltas *counters.Deltas) []FlowRec {
	out := make([]FlowRec, 0, 2*len(snap))
	for _, f := range snap {
		srcIP, dstIP := parseIPOrNil(f.Key.A.IP), parseIPOrNil(f.Key.B.IP)
		if srcIP == nil || dstIP == nil {
			continue
		}
		id := f.Key.Iface + "|" + f.Key.Proto + "|" + f.Key.A.String() + "|" + f.Key.B.String()
		gen := f.FirstSeen.UnixNano()
		up := FlowRec{
			SrcIP: srcIP, DstIP: dstIP, SrcPort: f.Key.A.Port, DstPort: f.Key.B.Port,
			Proto: protoNumber(f.Key.Proto), Start: f.FirstSeen, End: f.LastSeen,
			Bytes: deltas.Delta(id+"|out|b", gen, f.BytesAtoB), Packets: deltas.Delta(id+"|out|p", gen, f.PacketsAtoB),
		}
		down := FlowRec{
			SrcIP: dstIP, DstIP: srcIP, SrcPort: f.Key.B.Port, DstPort: f.Key.A.Port,
			Proto: up.Proto, Start: f.FirstSeen, End: f.LastSeen,
			Bytes: deltas.Delta(id+"|in|b", gen, f.BytesBtoA), Packets: deltas.Delta(id+"|in|p", gen, f.PacketsBtoA),
		}
		// A translated connection is sent the way it was opened, with the
		// addresses and ports it had after the translation; the reply the
		// other way round.
		if pre, ok := parseTuple(f.Attrs.PreNAT); ok {
			if post, ok := parseTuple(f.Attrs.PostNAT); ok {
				up.SrcIP, up.SrcPort, up.DstIP, up.DstPort = pre.src, pre.sport, pre.dst, pre.dport
				up.PostSrcIP, up.PostSrcPort, up.PostDstIP, up.PostDstPort = post.src, post.sport, post.dst, post.dport
				down.SrcIP, down.SrcPort, down.DstIP, down.DstPort = post.dst, post.dport, post.src, post.sport
				down.PostSrcIP, down.PostSrcPort, down.PostDstIP, down.PostDstPort = pre.dst, pre.dport, pre.src, pre.sport
			}
		}
		if up.Bytes > 0 || up.Packets > 0 {
			out = append(out, up)
		}
		if down.Bytes > 0 || down.Packets > 0 {
			out = append(out, down)
		}
	}
	deltas.Sweep()
	return out
}

func parseIPOrNil(s string) []byte {
	if s == "" {
		return nil
	}
	ip := netParseIP(s)
	return ip
}

// netParseIP is split out so we don't have to drag net into the recs path
// directly - keeps the test surface small.
func netParseIP(s string) []byte {
	return netParseIPImpl(s)
}

// protoNumber maps the proto strings we store in FlowKey to IANA numbers.
func protoNumber(s string) uint8 {
	switch strings.ToLower(s) {
	case "tcp":
		return 6
	case "udp":
		return 17
	case "icmp":
		return 1
	case "icmpv6", "icmp6":
		return 58
	}
	// Numeric fallback in case the producer ever puts "6", "17" etc.
	if v, err := strconv.Atoi(s); err == nil && v >= 0 && v <= 255 {
		return uint8(v)
	}
	return 0
}

type natTuple struct {
	src, dst     net.IP
	sport, dport uint16
}

// parseTuple reads the "proto src:port > dst:port" form of flows.Attrs.
func parseTuple(s string) (natTuple, bool) {
	_, rest, ok := strings.Cut(s, " ")
	if !ok {
		return natTuple{}, false
	}
	a, b, ok := strings.Cut(rest, " > ")
	if !ok {
		return natTuple{}, false
	}
	var t natTuple
	for _, part := range []struct {
		hp   string
		ip   *net.IP
		port *uint16
	}{{a, &t.src, &t.sport}, {b, &t.dst, &t.dport}} {
		h, p, err := net.SplitHostPort(part.hp)
		if err != nil {
			return natTuple{}, false
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > 65535 {
			return natTuple{}, false
		}
		*part.ip, *part.port = net.ParseIP(h), uint16(n)
		if *part.ip == nil {
			return natTuple{}, false
		}
	}
	return t, true
}

// conntrackRecs turns the connection table into IPFIX records (ADR flow
// counters QC2): two unidirectional records per counted connection, the
// way it was opened first, each with the octets and packets of its own
// direction since the last export; a direction that carried nothing since
// is not sent. A translated connection carries its addresses after the
// translation, as from the capture. The table has no start times: a
// record covers the time since the last export.
func conntrackRecs(cts []netops.ConntrackFlow, deltas *counters.Deltas, since, now time.Time) []FlowRec {
	if since.IsZero() || !since.Before(now) {
		since = now
	}
	out := make([]FlowRec, 0, 2*len(cts))
	for _, c := range cts {
		if !c.Counted {
			continue // no counters kept for it: nothing to report
		}
		osrc, odst := parseIPOrNil(c.OrigSrc), parseIPOrNil(c.OrigDst)
		rsrc, rdst := parseIPOrNil(c.ReplySrc), parseIPOrNil(c.ReplyDst)
		if osrc == nil || odst == nil {
			continue
		}
		if rsrc == nil || rdst == nil { // no reply tuple: as if untranslated
			rsrc, rdst = odst, osrc
			c.ReplySport, c.ReplyDport = c.OrigDport, c.OrigSport
		}
		proto := protoNumber(c.Proto)
		id := "ct|" + c.Proto + "|" + c.OrigSrc + ":" + strconv.Itoa(int(c.OrigSport)) + "|" + c.OrigDst + ":" + strconv.Itoa(int(c.OrigDport))
		up := FlowRec{SrcIP: osrc, DstIP: odst, SrcPort: c.OrigSport, DstPort: c.OrigDport, Proto: proto, Start: since, End: now,
			Bytes: deltas.Delta(id+"|o|b", 0, c.OrigBytes), Packets: deltas.Delta(id+"|o|p", 0, c.OrigPackets)}
		// The reply travels from the reply tuple's source to its destination:
		// after a translation that is the real server and the translated
		// client.
		down := FlowRec{SrcIP: rsrc, DstIP: rdst, SrcPort: c.ReplySport, DstPort: c.ReplyDport, Proto: proto, Start: since, End: now,
			Bytes: deltas.Delta(id+"|r|b", 0, c.ReplyBytes), Packets: deltas.Delta(id+"|r|p", 0, c.ReplyPackets)}
		if c.NATed {
			// After the translation the connection goes from the reply's
			// destination to its source; the reply as it was before.
			up.PostSrcIP, up.PostSrcPort, up.PostDstIP, up.PostDstPort = rdst, c.ReplyDport, rsrc, c.ReplySport
			down.PostSrcIP, down.PostSrcPort, down.PostDstIP, down.PostDstPort = odst, c.OrigDport, osrc, c.OrigSport
		}
		if up.Bytes > 0 || up.Packets > 0 {
			out = append(out, up)
		}
		if down.Bytes > 0 || down.Packets > 0 {
			out = append(out, down)
		}
	}
	deltas.Sweep()
	return out
}
