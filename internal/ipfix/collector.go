package ipfix

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/flows"
)

// The receiving side (§6.1 of docs/development/testing/journeys.md, Q7): flows
// that switches and routers export as IPFIX (RFC 7011) or NetFlow v9 (RFC
// 3954) are decoded into the same flow records Testudo makes itself,
// resolved the same way, and labelled with the exporter that observed
// them.

// Information elements the collector reads (IANA; NetFlow v9 shares the
// numbers for these).
const (
	ieOctets        = 1
	iePackets       = 2
	ieProtocol      = 4
	ieSrcPort       = 7
	ieSrcV4         = 8
	ieDstPort       = 11
	ieDstV4         = 12
	ieLastSwitched  = 21 // NetFlow v9: ms of system uptime
	ieFirstSwitched = 22
	ieSrcV6         = 27
	ieDstV6         = 28
	ieOctetsTotal   = 85
	iePacketsTotal  = 86
	ieStartSec      = 150
	ieEndSec        = 151
	ieStartMs       = 152
	ieEndMs         = 153
)

type tfield struct {
	id, length uint16
	enterprise bool
}

// Templates remembers the templates each exporter announced.
type Templates struct {
	mu sync.Mutex
	m  map[string][]tfield // exporter|domain|template
}

// NewTemplates is an empty cache.
func NewTemplates() *Templates { return &Templates{m: map[string][]tfield{}} }

func tkey(exporter netip.Addr, domain uint32, id uint16) string {
	return exporter.String() + "|" + strconv.FormatUint(uint64(domain), 10) + "|" + strconv.Itoa(int(id))
}

// Decode reads one IPFIX or NetFlow v9 message from exporter. Data sets
// whose template has not been seen yet are skipped (the exporter sends it
// again).
func Decode(pkt []byte, exporter netip.Addr, tpl *Templates) ([]flows.FlowStats, error) {
	if len(pkt) < 4 {
		return nil, fmt.Errorf("ipfix: short message")
	}
	switch binary.BigEndian.Uint16(pkt) {
	case 10:
		return decodeIPFIX(pkt, exporter, tpl)
	case 9:
		return decodeV9(pkt, exporter, tpl)
	}
	return nil, fmt.Errorf("ipfix: version %d is neither IPFIX nor NetFlow v9", binary.BigEndian.Uint16(pkt))
}

func decodeIPFIX(pkt []byte, exporter netip.Addr, tpl *Templates) ([]flows.FlowStats, error) {
	if len(pkt) < 16 {
		return nil, fmt.Errorf("ipfix: short header")
	}
	n := int(binary.BigEndian.Uint16(pkt[2:]))
	if n > len(pkt) || n < 16 {
		return nil, fmt.Errorf("ipfix: length %d of %d", n, len(pkt))
	}
	export := time.Unix(int64(binary.BigEndian.Uint32(pkt[4:])), 0).UTC()
	domain := binary.BigEndian.Uint32(pkt[12:])
	var out []flows.FlowStats
	for b := pkt[16:n]; len(b) >= 4; {
		id, l := binary.BigEndian.Uint16(b), int(binary.BigEndian.Uint16(b[2:]))
		if l < 4 || l > len(b) {
			return out, fmt.Errorf("ipfix: set length %d", l)
		}
		set := b[4:l]
		b = b[l:]
		switch {
		case id == 2:
			readTemplates(set, exporter, domain, tpl, true)
		case id >= 256:
			out = append(out, readData(set, tpl.get(tkey(exporter, domain, id)), exporter, export, 0, true)...)
		}
	}
	return out, nil
}

func decodeV9(pkt []byte, exporter netip.Addr, tpl *Templates) ([]flows.FlowStats, error) {
	if len(pkt) < 20 {
		return nil, fmt.Errorf("netflow9: short header")
	}
	uptime := binary.BigEndian.Uint32(pkt[4:])
	export := time.Unix(int64(binary.BigEndian.Uint32(pkt[8:])), 0).UTC()
	// The moment the exporter's uptime counter was zero.
	boot := export.Add(-time.Duration(uptime) * time.Millisecond)
	source := binary.BigEndian.Uint32(pkt[16:])
	var out []flows.FlowStats
	for b := pkt[20:]; len(b) >= 4; {
		id, l := binary.BigEndian.Uint16(b), int(binary.BigEndian.Uint16(b[2:]))
		if l < 4 || l > len(b) {
			return out, fmt.Errorf("netflow9: flowset length %d", l)
		}
		set := b[4:l]
		b = b[l:]
		switch {
		case id == 0:
			readTemplates(set, exporter, source, tpl, false)
		case id >= 256:
			out = append(out, readData(set, tpl.get(tkey(exporter, source, id)), exporter, export, boot.UnixMilli(), false)...)
		}
	}
	return out, nil
}

func (t *Templates) get(k string) []tfield {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.m[k]
}

func readTemplates(set []byte, exporter netip.Addr, domain uint32, tpl *Templates, ipfix bool) {
	for len(set) >= 4 {
		id, count := binary.BigEndian.Uint16(set), int(binary.BigEndian.Uint16(set[2:]))
		set = set[4:]
		var fs []tfield
		for i := 0; i < count; i++ {
			if len(set) < 4 {
				return
			}
			f := tfield{id: binary.BigEndian.Uint16(set), length: binary.BigEndian.Uint16(set[2:])}
			set = set[4:]
			if ipfix && f.id&0x8000 != 0 {
				f.enterprise, f.id = true, f.id&0x7fff
				if len(set) < 4 {
					return
				}
				set = set[4:]
			}
			fs = append(fs, f)
		}
		if id < 256 {
			return
		}
		tpl.mu.Lock()
		tpl.m[tkey(exporter, domain, id)] = fs
		tpl.mu.Unlock()
	}
}

// readData decodes the records of a data set with its template. bootMs is
// a NetFlow v9 exporter's boot time (its switched times are uptime).
func readData(set []byte, fs []tfield, exporter netip.Addr, export time.Time, bootMs int64, ipfix bool) []flows.FlowStats {
	if len(fs) == 0 {
		return nil
	}
	var out []flows.FlowStats
	for len(set) > 0 {
		f := flows.FlowStats{Key: flows.FlowKey{Iface: "exporter:" + exporter.String()}, FirstSeen: export, LastSeen: export}
		f.Attrs.Observer = exporter.String()
		for _, fl := range fs {
			l := int(fl.length)
			if ipfix && fl.length == 65535 { // variable length
				if len(set) < 1 {
					return out
				}
				l, set = int(set[0]), set[1:]
				if l == 255 {
					if len(set) < 2 {
						return out
					}
					l, set = int(binary.BigEndian.Uint16(set)), set[2:]
				}
			}
			if l > len(set) {
				// Padding at the end of the set.
				return out
			}
			v := set[:l]
			set = set[l:]
			if fl.enterprise {
				continue
			}
			switch fl.id {
			case ieOctets, ieOctetsTotal:
				f.Bytes = num(v)
				f.BytesAtoB = f.Bytes
			case iePackets, iePacketsTotal:
				f.Packets = num(v)
				f.PacketsAtoB = f.Packets
			case ieProtocol:
				f.Key.Proto = protoName(num(v))
			case ieSrcPort:
				f.Key.A.Port = uint16(num(v))
			case ieDstPort:
				f.Key.B.Port = uint16(num(v))
			case ieSrcV4, ieSrcV6:
				if a, ok2 := netip.AddrFromSlice(v); ok2 {
					f.Key.A.IP = a.Unmap().String()
				}
			case ieDstV4, ieDstV6:
				if a, ok2 := netip.AddrFromSlice(v); ok2 {
					f.Key.B.IP = a.Unmap().String()
				}
			case ieStartSec:
				f.FirstSeen = time.Unix(int64(num(v)), 0).UTC()
			case ieEndSec:
				f.LastSeen = time.Unix(int64(num(v)), 0).UTC()
			case ieStartMs:
				f.FirstSeen = time.UnixMilli(int64(num(v))).UTC()
			case ieEndMs:
				f.LastSeen = time.UnixMilli(int64(num(v))).UTC()
			case ieFirstSwitched:
				if bootMs != 0 {
					f.FirstSeen = time.UnixMilli(bootMs + int64(num(v))).UTC()
				}
			case ieLastSwitched:
				if bootMs != 0 {
					f.LastSeen = time.UnixMilli(bootMs + int64(num(v))).UTC()
				}
			}
		}
		if f.Key.A.IP != "" && f.Key.B.IP != "" {
			out = append(out, f)
		}
	}
	return out
}

// num reads a big-endian unsigned number of 1 to 8 bytes.
func num(v []byte) uint64 {
	var n uint64
	for _, b := range v {
		n = n<<8 | uint64(b)
	}
	return n
}

func protoName(p uint64) string {
	switch p {
	case 6:
		return "tcp"
	case 17:
		return "udp"
	case 1:
		return "icmp"
	case 58:
		return "icmpv6"
	}
	return strconv.FormatUint(p, 10)
}

// Collector receives flows on a UDP port and hands each message's flows
// to Flows.
type Collector struct {
	Port  int
	Flows func([]flows.FlowStats)
}

// Run serves until ctx ends.
func (c *Collector) Run(ctx context.Context) error {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{Port: c.Port})
	if err != nil {
		return err
	}
	go func() { <-ctx.Done(); conn.Close() }()
	tpl := NewTemplates()
	buf := make([]byte, 65535)
	for {
		n, from, err := conn.ReadFromUDPAddrPort(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		fs, _ := Decode(buf[:n], from.Addr().Unmap(), tpl)
		if len(fs) > 0 && c.Flows != nil {
			c.Flows(fs)
		}
	}
}
