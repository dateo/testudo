// Package flows aggregates packet-level updates into bidirectional 5-tuple
// summaries. Each FlowKey normalises endpoint order so traffic in both
// directions of a single conversation collapses into one entry.
package flows

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

// Endpoint identifies one side of a flow.
type Endpoint struct {
	IP   string
	Port uint16
}

func (e Endpoint) String() string {
	if e.Port == 0 {
		return e.IP
	}
	return net.JoinHostPort(e.IP, fmt.Sprintf("%d", e.Port))
}

// FlowKey identifies a bidirectional flow. In every flow the aggregator
// hands out, A is the client (the side that opened the connection) and B
// the server (ADR flow counters C3): the sender of the first packet seen,
// unless that packet came from a service port to a client port (the
// capture started mid-connection). Iface lets a single conversation be
// tracked separately on each interface it traverses (NAT, bridges, VPN).
type FlowKey struct {
	Iface string
	A, B  Endpoint
	Proto string
}

// FlowStats holds aggregated counters for one flow key. Process and DNSName
// are populated by correlators after-the-fact; they may be empty.
type FlowStats struct {
	Key         FlowKey
	Packets     uint64
	Bytes       uint64
	FirstSeen   time.Time
	LastSeen    time.Time
	BytesAtoB   uint64 // from the client (A) to the server: out
	BytesBtoA   uint64 // to the client: in
	PacketsAtoB uint64
	PacketsBtoA uint64
	Process     string  // populated by proc-correlation
	ProcessName string  // alias used by external consumers / replay format
	DNSName     string  // populated by DNS reverse-correlation
	Service     string  // populated by services catalog (e.g. "HTTPS")
	AvgLatency  float64 // ms, populated by analyzers
	PacketLoss  float64 // 0..1, populated by analyzers

	// Cross-subsystem correlation tags populated by the engine's correlator.
	// Empty when the relevant subsystem hasn't observed this flow.
	FirewallChain string // e.g. "INPUT/ACCEPT" or "FORWARD/DROP"
	NATMapping    string // e.g. "DNAT 192.168.1.10:443 => 10.0.0.5:443"
	RouteVia      string // e.g. "10.0.0.1 dev eth0"

	// Attrs say where the flow belongs in the appliance: zone, tunnel,
	// identity, address translation, load balancer. See internal/flowattr.
	Attrs Attrs

	// TCP carries per-flow TCP quality joined from the telemetry source
	// (INET_DIAG/ss -ti or eBPF). TCP.Source is empty when no telemetry has
	// been observed for this flow. See internal/telemetry.
	TCP FlowTCPStats

	// clientB is set while the flow is stored under its canonical key with
	// the client at B; flows handed out are turned around.
	clientB bool
}

// oriented returns the flow with the client at A.
func (fs FlowStats) oriented() FlowStats {
	if !fs.clientB {
		return fs
	}
	fs.Key.A, fs.Key.B = fs.Key.B, fs.Key.A
	fs.BytesAtoB, fs.BytesBtoA = fs.BytesBtoA, fs.BytesAtoB
	fs.PacketsAtoB, fs.PacketsBtoA = fs.PacketsBtoA, fs.PacketsAtoB
	fs.clientB = false
	return fs
}

// servicePort reports whether p is where a server listens: a privileged
// port, or one of the well-known ones above it.
func servicePort(p uint16) bool {
	if p != 0 && p < 1024 {
		return true
	}
	switch p {
	case 1194, 1433, 1521, 1883, 3306, 3389, 5060, 5432, 5672, 6379, 6443, 8080, 8443, 9000, 9090, 9200, 27017, 51820:
		return true
	}
	return false
}

// clientIsSender decides who opened a connection from its first packet:
// the sender, unless the packet goes from a service port to a port that is
// not one (a reply: the capture started mid-connection).
func clientIsSender(srcPort, dstPort uint16) bool {
	return !(servicePort(srcPort) && !servicePort(dstPort))
}

// Attrs place a flow in the appliance's own terms. Every field is empty
// when nothing is known about it.
type Attrs struct {
	// Site is the site that saw the flow; Zone and VRF are those of the
	// interface it was seen on.
	Site string `json:"site,omitempty"`
	Zone string `json:"zone,omitempty"`
	VRF  string `json:"vrf,omitempty"`
	// Tunnel is the WireGuard tunnel the flow travels in ("fabric" for the
	// network between the sites), Peer the peer at its other end, PeerSite
	// that peer's site and Path the fabric color.
	Tunnel   string `json:"tunnel,omitempty"`
	Peer     string `json:"peer,omitempty"`
	PeerSite string `json:"peer_site,omitempty"`
	Path     string `json:"path,omitempty"`
	// Carrier is set on the encrypted traffic of a tunnel: the flow that
	// carries Tunnel/Peer over an uplink.
	Carrier bool `json:"carrier,omitempty"`
	// User is the person behind the flow, where a tunnel peer is bound to
	// one.
	User string `json:"user,omitempty"`
	// PreNAT and PostNAT are the connection before and after address
	// translation, "proto src:port > dst:port".
	PreNAT  string `json:"pre_nat,omitempty"`
	PostNAT string `json:"post_nat,omitempty"`
	// Load balancing: whether the flow is a client's connection to a
	// service or the balancer's connection to a backend, and what routed
	// it where.
	LBRole    string `json:"lb_role,omitempty"`
	LBService string `json:"lb_service,omitempty"`
	LBRouter  string `json:"lb_router,omitempty"`
	LBHost    string `json:"lb_host,omitempty"`
	LBBackend string `json:"lb_backend,omitempty"`
	// What the intelligence sources know about the flow's remote end: its
	// country, autonomous system and organisation, the service it belongs
	// to, and a threat with the list that named it ("c2 feodo-tracker").
	Country string `json:"country,omitempty"`
	ASN     uint32 `json:"asn,omitempty"`
	Org     string `json:"org,omitempty"`
	Service string `json:"service,omitempty"`
	Threat  string `json:"threat,omitempty"`
	// App is the application protocol the IPS recognised (tls, http,
	// ssh) and Host the TLS server name or the HTTP host it saw.
	App  string `json:"app,omitempty"`
	Host string `json:"host,omitempty"`
	// Observer is the switch or router that exported the flow (IPFIX or
	// NetFlow v9); empty for what Testudo saw itself.
	Observer string `json:"observer,omitempty"`
	// QName is the name the client asked the resolver for just before,
	// that answered with the server's address (dnstap).
	QName string `json:"qname,omitempty"`
	// Conversation is shared by flows that are parts of one exchange: both
	// sides of an address translation, a client's connection and the
	// backend connection it was passed to.
	Conversation string `json:"conversation,omitempty"`
	// Ends are the flow's two endpoints resolved to what the model and
	// the inventory knew at the flow's start (§6 of
	// docs/development/testing/journeys.md); nil when neither is known.
	Ends *Ends `json:"ends,omitempty"`
}

// Ends are a flow's client (A) and server (B) side.
type Ends struct {
	A End `json:"a"`
	B End `json:"b"`
}

// End is one side of a flow as the model knew it then: the device, host
// and user by stable ID, where it was plugged in, and a snapshot of the
// name to show when the objects are renamed or gone.
type End struct {
	DeviceID   string `json:"device_id,omitempty"`
	HostID     string `json:"host_id,omitempty"`
	User       string `json:"user,omitempty"`
	MAC        string `json:"mac,omitempty"`
	Switch     string `json:"switch,omitempty"`
	SwitchPort string `json:"switch_port,omitempty"`
	NACRole    string `json:"nac_role,omitempty"`
	// Behind is the internal address a translation leads to when it is
	// not the flow's own (the host behind a port forward).
	Behind string `json:"behind,omitempty"`
	// Name is the snapshot: the host's, else the device's, name then.
	Name string `json:"name,omitempty"`
	// Quality: exact (a lease, a host, an authentication), derived (the
	// inventory), guessed, or unknown.
	Quality string `json:"quality,omitempty"`
}

// Known reports whether the end resolved to anything.
func (e End) Known() bool { return e.DeviceID != "" || e.HostID != "" || e.User != "" }

// Empty reports whether nothing is known.
func (a Attrs) Empty() bool { return a == Attrs{} }

// FlowTCPStats holds per-flow TCP quality sampled from tcp_info - delivered by
// the kernel via INET_DIAG (pure-Go, Stage A) or an eBPF tracepoint (Stage B).
// It joins the flow table on the same 5-tuple key so the Flows tab enriches in
// place rather than maintaining a parallel table. Source tags the backend so
// the UI can label it the way WiFi labels its nl80211/proc backend.
type FlowTCPStats struct {
	RTTus       uint32    // smoothed RTT, microseconds (tcpi_rtt)
	RTTVarus    uint32    // RTT variance, microseconds (tcpi_rttvar)
	Retrans     uint32    // cumulative total retransmits (tcpi_total_retrans)
	RetransRate float64   // derived per-interval: % of segments retransmitted
	Cwnd        uint32    // congestion window in segments (tcpi_snd_cwnd)
	Source      string    // "inet_diag" | "ebpf"; empty when unobserved
	Updated     time.Time // when this sample was applied
}

// HasTCP reports whether per-flow TCP telemetry has been observed for this flow.
func (fs FlowStats) HasTCP() bool { return fs.TCP.Source != "" }

// RTTms returns the smoothed RTT in milliseconds for rendering/grade math.
func (s FlowTCPStats) RTTms() float64 { return float64(s.RTTus) / 1000.0 }

// FlowSummary is the Layer-2 storage shape: a flat, persistence-friendly
// projection of a FlowStats with both directions of byte counters separated
// into BytesIn / BytesOut relative to the client (SrcIP): out is what the
// client sent, in what it received.
//
// This matches the schema documented in the project specification and is what the storage
// and replay layers serialise.
type FlowSummary struct {
	Interface string

	SrcIP string
	DstIP string

	Protocol string

	BytesIn  uint64
	BytesOut uint64

	AvgLatency float64
	PacketLoss float64

	DNSName     string
	ProcessName string
}

// Summarize projects a FlowStats into the persistence-friendly FlowSummary
// shape. BytesIn/BytesOut are taken relative to the client (endpoint A).
func (fs FlowStats) Summarize() FlowSummary {
	proc := fs.ProcessName
	if proc == "" {
		proc = fs.Process
	}
	return FlowSummary{
		Interface:   fs.Key.Iface,
		SrcIP:       fs.Key.A.IP,
		DstIP:       fs.Key.B.IP,
		Protocol:    fs.Key.Proto,
		BytesIn:     fs.BytesBtoA,
		BytesOut:    fs.BytesAtoB,
		AvgLatency:  fs.AvgLatency,
		PacketLoss:  fs.PacketLoss,
		DNSName:     fs.DNSName,
		ProcessName: proc,
	}
}

// Aggregator is the in-memory flow table. Safe for concurrent use.
type Aggregator struct {
	mu      sync.RWMutex
	table   map[FlowKey]*FlowStats
	maxKeep int // bounds memory; oldest are evicted when exceeded
}

func NewAggregator() *Aggregator {
	return &Aggregator{table: make(map[FlowKey]*FlowStats), maxKeep: 4096}
}

// Update merges a single packet observation into the aggregator.
func (a *Aggregator) Update(iface string, srcIP string, srcPort uint16, dstIP string, dstPort uint16, proto string, bytes uint64) {
	src := Endpoint{IP: srcIP, Port: srcPort}
	dst := Endpoint{IP: dstIP, Port: dstPort}
	key, srcIsA := canonicalKey(iface, src, dst, proto)

	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	st, ok := a.table[key]
	if !ok {
		if len(a.table) >= a.maxKeep {
			a.evictOldest()
		}
		st = &FlowStats{Key: key, FirstSeen: now}
		// The first packet says who the client is.
		st.clientB = srcIsA != clientIsSender(srcPort, dstPort)
		a.table[key] = st
	}
	st.Packets++
	st.Bytes += bytes
	st.LastSeen = now
	if srcIsA {
		st.BytesAtoB += bytes
		st.PacketsAtoB++
	} else {
		st.BytesBtoA += bytes
		st.PacketsBtoA++
	}
}

// ApplyTCPStats joins a per-flow TCP telemetry sample onto the flow table.
// The directional (src,dst) tuple is canonicalised to the same key the capture
// path uses, so telemetry enriches an existing flow in place. When no flow is
// tracked yet (e.g. capture is disabled) the entry is created so the TCP stats
// are still surfaced - the socket is, by definition, active. LastSeen is bumped
// so a telemetry-only flow isn't immediately evicted as stale.
func (a *Aggregator) ApplyTCPStats(iface, srcIP string, srcPort uint16, dstIP string, dstPort uint16, proto string, st FlowTCPStats) {
	key, srcIsA := canonicalKey(iface, Endpoint{IP: srcIP, Port: srcPort}, Endpoint{IP: dstIP, Port: dstPort}, proto)

	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	fs, ok := a.table[key]
	if !ok {
		if len(a.table) >= a.maxKeep {
			a.evictOldest()
		}
		fs = &FlowStats{Key: key, FirstSeen: now}
		// A socket's own ports say which side serves.
		fs.clientB = srcIsA != clientIsSender(srcPort, dstPort)
		a.table[key] = fs
	}
	st.Updated = now
	fs.TCP = st
	if fs.LastSeen.Before(now) {
		fs.LastSeen = now
	}
}

// TopByRecency returns up to n flows sorted by most-recent activity.
func (a *Aggregator) TopByRecency(n int) []FlowStats {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]FlowStats, 0, len(a.table))
	for _, st := range a.table {
		out = append(out, st.oriented())
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].LastSeen.After(out[j].LastSeen)
	})
	if n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

// Snapshot returns a defensive copy of every flow currently tracked.
func (a *Aggregator) Snapshot() []FlowStats {
	return a.TopByRecency(0)
}

// Reset empties the flow table. Useful when an operator wants a clean slate
// without restarting the engine - e.g. after enabling/disabling capture from
// the TUI.
func (a *Aggregator) Reset() {
	a.mu.Lock()
	a.table = make(map[FlowKey]*FlowStats)
	a.mu.Unlock()
}

// canonicalKey returns the FlowKey with endpoints ordered, plus a flag
// indicating whether the original src is endpoint A.
func canonicalKey(iface string, src, dst Endpoint, proto string) (FlowKey, bool) {
	if endpointLess(src, dst) {
		return FlowKey{Iface: iface, A: src, B: dst, Proto: proto}, true
	}
	return FlowKey{Iface: iface, A: dst, B: src, Proto: proto}, false
}

func endpointLess(a, b Endpoint) bool {
	if a.IP != b.IP {
		return a.IP < b.IP
	}
	return a.Port < b.Port
}

// evictOldest removes the least-recently-seen flow. Caller holds a.mu.
func (a *Aggregator) evictOldest() {
	var oldestKey FlowKey
	var oldestTime time.Time
	first := true
	for k, v := range a.table {
		if first || v.LastSeen.Before(oldestTime) {
			oldestKey = k
			oldestTime = v.LastSeen
			first = false
		}
	}
	if !first {
		delete(a.table, oldestKey)
	}
}
