// Package ipfix exports Testudo flow data over the IETF IPFIX protocol
// (RFC 7011). Wire format is hand-rolled over net.Conn - no external
// dependency. The exporter speaks UDP by default; the manager hooks it
// up to the engine and the Settings tab so operators can point the feed
// at any IPFIX-aware collector (Opsanio, ipfixcol2, nProbe, Elastic
// Network Flow integration, …) with a single endpoint and an interval.
package ipfix

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"
	"net"
	"os"
	"strings"
	"time"
)

// Wire constants ------------------------------------------------------

const (
	versionIPFIX uint16 = 0x000A

	// Reserved set IDs - anything ≥ 256 is a data-set ID matched against
	// a template the exporter previously announced.
	setIDTemplate uint16 = 2

	// Our private template ID. Picked at the bottom of the user range so
	// it doesn't collide with anything well-known.
	templateID uint16 = 256

	// IANA Information Element IDs we ship in the template. Field widths
	// are documented in https://www.iana.org/assignments/ipfix/ipfix.xhtml
	ieProtocolIdentifier       uint16 = 4
	ieSourceTransportPort      uint16 = 7
	ieSourceIPv4Address        uint16 = 8
	ieDestinationTransportPort uint16 = 11
	ieDestinationIPv4Address   uint16 = 12
	ieOctetDeltaCount          uint16 = 1
	iePacketDeltaCount         uint16 = 2
	ieFlowStartMilliseconds    uint16 = 152
	ieFlowEndMilliseconds      uint16 = 153
	// After address translation (RFC 7659 style, IANA 225-228).
	iePostNATSourceIPv4Address         uint16 = 225
	iePostNATDestinationIPv4Address    uint16 = 226
	iePostNAPTSourceTransportPort      uint16 = 227
	iePostNAPTDestinationTransportPort uint16 = 228
)

// Config holds the operator-supplied knobs.
type Config struct {
	// Endpoint is "host:port" of the collector. Empty disables the exporter.
	Endpoint string
	// Interval is the period between exports. Defaults to 30s.
	Interval time.Duration
	// DomainID is the IPFIX Observation Domain ID. Defaults to a stable
	// hash of the local hostname so multiple Testudo instances on the same
	// collector are distinguishable.
	DomainID uint32
	// TemplateEvery puts the template into every Nth message. Defaults to
	// 1, every message: over UDP a collector that lost the one with the
	// template, or one of several collectors behind one address (each sees
	// only some of the messages), decodes every message on its own. The
	// template costs some 60 bytes of a message.
	TemplateEvery int
	// Protocol is "ipfix" (the default) or "netflow9" (RFC 3954) for
	// collectors that only speak NetFlow version 9.
	Protocol string
}

// FlowRec is the input shape - one bidirectional flow worth of data. The
// exporter handles only IPv4 endpoints; v6 records are filtered out.
type FlowRec struct {
	SrcIP   net.IP
	DstIP   net.IP
	SrcPort uint16
	DstPort uint16
	Proto   uint8 // IANA protocol number (6=tcp, 17=udp, etc.)
	Bytes   uint64
	Packets uint64
	Start   time.Time
	End     time.Time
	// The connection after address translation; nil and zero when it was
	// not translated, and then the same as before it is sent.
	PostSrcIP, PostDstIP     net.IP
	PostSrcPort, PostDstPort uint16
}

// Exporter is the live UDP-bound exporter instance.
type Exporter struct {
	cfg      Config
	conn     net.Conn
	seq      uint32
	messages int // messages sent; every TemplateEvery-th carries the template
	boot     time.Time
}

// NewExporter dials the collector and returns a ready exporter. Pass an
// empty endpoint to get ErrDisabled.
func NewExporter(cfg Config) (*Exporter, error) {
	if cfg.Endpoint == "" {
		return nil, ErrDisabled
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 30 * time.Second
	}
	if cfg.TemplateEvery <= 0 {
		cfg.TemplateEvery = 1
	}
	if cfg.DomainID == 0 {
		cfg.DomainID = defaultDomainID()
	}
	conn, err := net.Dial("udp", cfg.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", cfg.Endpoint, err)
	}
	return &Exporter{cfg: cfg, conn: conn, boot: time.Now()}, nil
}

// ErrDisabled is returned when the exporter is asked to run with no
// configured endpoint. Callers can swallow it as a benign no-op.
var ErrDisabled = errors.New("ipfix: no endpoint configured")

// Endpoint reports the configured collector address.
func (e *Exporter) Endpoint() string { return e.cfg.Endpoint }

// Close releases the UDP socket.
func (e *Exporter) Close() error {
	if e == nil || e.conn == nil {
		return nil
	}
	return e.conn.Close()
}

// maxMessage is the most an export message may take: one UDP datagram that
// travels unfragmented on any path, IPv6's minimum MTU (1280) less the
// IPv6 and UDP headers - the size DNS settled on for the same reason.
// Fragments are lost at many NATs, firewalls and overlays, RFC 7011
// (10.3.3) asks for the path MTU, which an exporter seldom knows, and the
// message length field cannot count past 65535 anyway. 1400 was not
// enough: a Kubernetes overlay with an MTU of 1400 fragmented every full
// message, and one of two workers lost the fragments (ADR 0030).
const maxMessage = 1232

// Export sends the data records for the supplied flows in as many messages
// as they need, each at most maxMessage bytes, the template in every
// cfg.TemplateEvery-th message. IPv6 flows are silently skipped.
//
// Returns nil when there is nothing to send (no v4 flows, no template due).
func (e *Exporter) Export(flows []FlowRec) error {
	if e == nil || e.conn == nil {
		return ErrDisabled
	}
	var v4 []FlowRec
	for _, f := range flows {
		if f.SrcIP.To4() != nil && f.DstIP.To4() != nil {
			v4 = append(v4, f)
		}
	}
	due := func() bool { return e.messages%e.cfg.TemplateEvery == 0 }
	if !due() && len(v4) == 0 {
		return nil
	}
	per := e.perMessage()
	for first := true; first || len(v4) > 0; first = false {
		n := min(per, len(v4))
		if err := e.send(v4[:n], due()); err != nil {
			return err
		}
		e.messages++
		v4 = v4[n:]
	}
	return nil
}

// perMessage is how many records fit into one message next to the
// template.
func (e *Exporter) perMessage() int {
	if e.cfg.Protocol == "netflow9" {
		// header, template flowset, data flowset header, padding
		return (maxMessage - 20 - (8 + 4*len(netflowTemplate)) - 4 - 3) / netflowRecordLen
	}
	var tmpl bytes.Buffer
	_ = writeTemplateSet(&tmpl)
	return (maxMessage - 16 - tmpl.Len() - 4) / ipfixRecordLen
}

// send writes one message with these records, and the template first when
// asked for.
func (e *Exporter) send(recs []FlowRec, template bool) error {
	if e.cfg.Protocol == "netflow9" {
		msg := e.netflow9(recs, template, time.Now())
		if _, err := e.conn.Write(msg); err != nil {
			return fmt.Errorf("netflow write: %w", err)
		}
		e.seq++ // NetFlow v9 counts packets, IPFIX records
		return nil
	}

	body := new(bytes.Buffer)
	if template {
		if err := writeTemplateSet(body); err != nil {
			return err
		}
	}
	if len(recs) > 0 {
		if err := writeDataSet(body, recs); err != nil {
			return err
		}
	}
	if body.Len() == 0 {
		return nil
	}

	totalLen := 16 + body.Len() // 16-byte message header
	header := make([]byte, 16)
	binary.BigEndian.PutUint16(header[0:2], versionIPFIX)
	binary.BigEndian.PutUint16(header[2:4], uint16(totalLen))
	binary.BigEndian.PutUint32(header[4:8], uint32(time.Now().Unix()))
	// The sequence number counts the data records sent before this
	// message, in every message of an export.
	binary.BigEndian.PutUint32(header[8:12], e.seq)
	binary.BigEndian.PutUint32(header[12:16], e.cfg.DomainID)

	msg := append(header, body.Bytes()...)
	if _, err := e.conn.Write(msg); err != nil {
		return fmt.Errorf("ipfix write: %w", err)
	}
	e.seq += uint32(len(recs))
	return nil
}

// writeTemplateSet emits the template-set bytes onto b.
func writeTemplateSet(b *bytes.Buffer) error {
	tmpl := []struct {
		IE  uint16
		Len uint16
	}{
		{ieSourceIPv4Address, 4},
		{ieDestinationIPv4Address, 4},
		{ieSourceTransportPort, 2},
		{ieDestinationTransportPort, 2},
		{ieProtocolIdentifier, 1},
		{iePacketDeltaCount, 8},
		{ieOctetDeltaCount, 8},
		{ieFlowStartMilliseconds, 8},
		{ieFlowEndMilliseconds, 8},
		{iePostNATSourceIPv4Address, 4},
		{iePostNATDestinationIPv4Address, 4},
		{iePostNAPTSourceTransportPort, 2},
		{iePostNAPTDestinationTransportPort, 2},
	}
	const setHdrLen = 4
	const tmplHdrLen = 4
	const fieldLen = 4
	setLen := setHdrLen + tmplHdrLen + fieldLen*len(tmpl)

	if err := binary.Write(b, binary.BigEndian, setIDTemplate); err != nil {
		return err
	}
	if err := binary.Write(b, binary.BigEndian, uint16(setLen)); err != nil {
		return err
	}
	if err := binary.Write(b, binary.BigEndian, templateID); err != nil {
		return err
	}
	if err := binary.Write(b, binary.BigEndian, uint16(len(tmpl))); err != nil {
		return err
	}
	for _, f := range tmpl {
		if err := binary.Write(b, binary.BigEndian, f.IE); err != nil {
			return err
		}
		if err := binary.Write(b, binary.BigEndian, f.Len); err != nil {
			return err
		}
	}
	return nil
}

// ipfixRecordLen is one data record as writeTemplateSet declares it.
const ipfixRecordLen = 4 + 4 + 2 + 2 + 1 + 8 + 8 + 8 + 8 + 4 + 4 + 2 + 2 // = 57 bytes

// writeDataSet emits the data-set bytes onto b. Record layout MUST match
// the order/widths declared in writeTemplateSet.
func writeDataSet(b *bytes.Buffer, flows []FlowRec) error {
	const setHdrLen = 4
	setLen := setHdrLen + ipfixRecordLen*len(flows)
	if err := binary.Write(b, binary.BigEndian, templateID); err != nil {
		return err
	}
	if err := binary.Write(b, binary.BigEndian, uint16(setLen)); err != nil {
		return err
	}
	for _, f := range flows {
		src4 := f.SrcIP.To4()
		dst4 := f.DstIP.To4()
		if src4 == nil || dst4 == nil {
			continue
		}
		b.Write(src4)
		b.Write(dst4)
		_ = binary.Write(b, binary.BigEndian, f.SrcPort)
		_ = binary.Write(b, binary.BigEndian, f.DstPort)
		b.WriteByte(f.Proto)
		_ = binary.Write(b, binary.BigEndian, f.Packets)
		_ = binary.Write(b, binary.BigEndian, f.Bytes)
		_ = binary.Write(b, binary.BigEndian, uint64(f.Start.UnixMilli()))
		_ = binary.Write(b, binary.BigEndian, uint64(f.End.UnixMilli()))
		psrc, pdst, psp, pdp := src4, dst4, f.SrcPort, f.DstPort
		if p := f.PostSrcIP.To4(); p != nil {
			psrc, psp = p, f.PostSrcPort
		}
		if p := f.PostDstIP.To4(); p != nil {
			pdst, pdp = p, f.PostDstPort
		}
		b.Write(psrc)
		b.Write(pdst)
		_ = binary.Write(b, binary.BigEndian, psp)
		_ = binary.Write(b, binary.BigEndian, pdp)
	}
	return nil
}

func defaultDomainID() uint32 {
	h := fnv.New32a()
	if hn, err := os.Hostname(); err == nil {
		_, _ = h.Write([]byte(strings.ToLower(hn)))
	} else {
		_, _ = h.Write([]byte("testudo"))
	}
	// Domain ID 0 is reserved per RFC; nudge if our hash lands there.
	v := h.Sum32()
	if v == 0 {
		v = 1
	}
	return v
}

// NetFlow version 9 (RFC 3954) uses the same fields with its own numbers
// for the times (relative to the exporter's start) and the same numbers
// for the rest, NAT included.
const (
	versionNetFlow9  uint16 = 9
	nfTemplateSet    uint16 = 0
	nfLastSwitched   uint16 = 21
	nfFirstSwitched  uint16 = 22
	netflowRecordLen        = 4 + 4 + 2 + 2 + 1 + 8 + 8 + 4 + 4 + 4 + 4 + 2 + 2 // 49
)

var netflowTemplate = []struct{ typ, length uint16 }{
	{ieSourceIPv4Address, 4}, {ieDestinationIPv4Address, 4},
	{ieSourceTransportPort, 2}, {ieDestinationTransportPort, 2},
	{ieProtocolIdentifier, 1}, {iePacketDeltaCount, 8}, {ieOctetDeltaCount, 8},
	{nfFirstSwitched, 4}, {nfLastSwitched, 4},
	{iePostNATSourceIPv4Address, 4}, {iePostNATDestinationIPv4Address, 4},
	{iePostNAPTSourceTransportPort, 2}, {iePostNAPTDestinationTransportPort, 2},
}

// netflow9 builds one NetFlow v9 export packet.
func (e *Exporter) netflow9(flows []FlowRec, template bool, now time.Time) []byte {
	be := binary.BigEndian
	uptime := func(t time.Time) uint32 {
		if t.Before(e.boot) {
			return 0
		}
		return uint32(t.Sub(e.boot).Milliseconds())
	}
	var body bytes.Buffer
	count := 0
	if template {
		set := make([]byte, 8, 8+4*len(netflowTemplate))
		be.PutUint16(set[0:], nfTemplateSet)
		be.PutUint16(set[2:], uint16(8+4*len(netflowTemplate)))
		be.PutUint16(set[4:], templateID)
		be.PutUint16(set[6:], uint16(len(netflowTemplate)))
		for _, f := range netflowTemplate {
			set = be.AppendUint16(set, f.typ)
			set = be.AppendUint16(set, f.length)
		}
		body.Write(set)
		count++
	}
	if len(flows) > 0 {
		data := make([]byte, 4, 4+netflowRecordLen*len(flows)+3)
		for _, f := range flows {
			src, dst := f.SrcIP.To4(), f.DstIP.To4()
			data = append(data, src...)
			data = append(data, dst...)
			data = be.AppendUint16(data, f.SrcPort)
			data = be.AppendUint16(data, f.DstPort)
			data = append(data, f.Proto)
			data = be.AppendUint64(data, f.Packets)
			data = be.AppendUint64(data, f.Bytes)
			data = be.AppendUint32(data, uptime(f.Start))
			data = be.AppendUint32(data, uptime(f.End))
			psrc, pdst, psp, pdp := src, dst, f.SrcPort, f.DstPort
			if p := f.PostSrcIP.To4(); p != nil {
				psrc, psp = p, f.PostSrcPort
			}
			if p := f.PostDstIP.To4(); p != nil {
				pdst, pdp = p, f.PostDstPort
			}
			data = append(data, psrc...)
			data = append(data, pdst...)
			data = be.AppendUint16(data, psp)
			data = be.AppendUint16(data, pdp)
			count++
		}
		for len(data)%4 != 0 {
			data = append(data, 0) // a FlowSet ends on a four-byte boundary
		}
		be.PutUint16(data[0:], templateID)
		be.PutUint16(data[2:], uint16(len(data)))
		body.Write(data)
	}
	h := make([]byte, 20, 20+body.Len())
	be.PutUint16(h[0:], versionNetFlow9)
	be.PutUint16(h[2:], uint16(count))
	be.PutUint32(h[4:], uptime(now))
	be.PutUint32(h[8:], uint32(now.Unix()))
	be.PutUint32(h[12:], e.seq)
	be.PutUint32(h[16:], e.cfg.DomainID)
	return append(h, body.Bytes()...)
}
