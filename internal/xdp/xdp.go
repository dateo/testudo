// Package xdp drops packets from listed networks in the driver, before the
// kernel builds a socket buffer: the first line against floods from
// networks that are known to be hostile. The program is assembled here (no
// compiler, no cgo); its lists are longest-prefix-match maps the node
// fills from the packet filter's aliases.
//
// The program is attached through a BPF link: when the process that holds
// it goes away, so does the program, and traffic passes again.
package xdp

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/asm"
	"github.com/cilium/ebpf/link"
	"golang.org/x/sys/unix"
)

// Sizes of the lists.
const (
	MaxV4 = 1 << 20
	MaxV6 = 1 << 18
	// MaxLists is how many named lists the drops are counted for (ADR
	// 0032, E7); list 0 is whatever has no name or did not fit.
	MaxLists = 256
)

// XDP verdicts.
const (
	xdpDrop = 1
	xdpPass = 2
)

// Drop reasons: the counters' indexes.
const (
	reasonList = iota
	reasonPort
	reasonSYN
	reasons
)

// reasonNames name the counters in Status.
var reasonNames = [reasons]string{"lists", "ports", "syn"}

// The ports map: one entry per direction, protocol and port, at
// dir<<17 | udp<<16 | the port's two bytes as the packet carries them
// read as a number of this host.
const (
	dirDst    = 0
	dirSrc    = 1
	portsSize = 4 << 16
)

// The SYN rate is counted per source (an IPv4 address, an IPv6 /64) over
// windows of a second in least-recently-used tables of this size.
const synSources = 1 << 16

// Ethernet types as a little-endian load of the wire's big-endian value.
const (
	ethIPv4  = 0x0008
	ethIPv6  = 0xDD86
	eth8021Q = 0x0081
	eth8021A = 0xA888
)

// wire is two bytes as the packet carries them, read as a number of this
// host: what the program compares to.
func wire(hi, lo byte) uint16 { return binary.NativeEndian.Uint16([]byte{hi, lo}) }

// portCheck looks the port at off of the layer 4 header (R9) up for the
// direction and drops on a match. R6 bit 0 says UDP.
func portCheck(off int16, dir int32, done string) asm.Instructions {
	return asm.Instructions{
		asm.LoadMem(asm.R0, asm.R9, off, asm.Half),
		asm.Mov.Reg(asm.R1, asm.R6),
		asm.And.Imm(asm.R1, 1),
		asm.LSh.Imm(asm.R1, 16),
		asm.Add.Reg(asm.R0, asm.R1),
		asm.Add.Imm(asm.R0, dir<<17),
		asm.StoreMem(asm.RFP, -28, asm.R0, asm.Word),
		asm.LoadMapPtr(asm.R1, 0).WithReference("ports"),
		asm.Mov.Reg(asm.R2, asm.RFP),
		asm.Add.Imm(asm.R2, -28),
		asm.FnMapLookupElem.Call(),
		asm.JEq.Imm(asm.R0, 0, done),
		asm.LoadMem(asm.R0, asm.R0, 0, asm.Byte),
		asm.JNE.Imm(asm.R0, 0, "drop_port"),
		asm.Mov.Imm(asm.R0, 0).WithSymbol(done),
	}
}

// synCheck counts a connection attempt of the source whose key is on the
// stack at keyOff in the table and drops it over the limit (R7); R9 is
// the time. (A 64-bit store of a constant assembles to no valid opcode
// here, so constants go through a register.)
func synCheck(table string, keyOff int16) asm.Instructions {
	return asm.Instructions{
		asm.LoadMapPtr(asm.R1, 0).WithReference(table).WithSymbol("check_" + table),
		asm.Mov.Reg(asm.R2, asm.RFP),
		asm.Add.Imm(asm.R2, int32(keyOff)),
		asm.FnMapLookupElem.Call(),
		asm.JNE.Imm(asm.R0, 0, "seen_"+table),
		// A source not seen lately: one attempt, from now.
		asm.Mov.Imm(asm.R1, 1),
		asm.StoreMem(asm.RFP, -56, asm.R1, asm.DWord),
		asm.StoreMem(asm.RFP, -48, asm.R9, asm.DWord),
		asm.LoadMapPtr(asm.R1, 0).WithReference(table),
		asm.Mov.Reg(asm.R2, asm.RFP),
		asm.Add.Imm(asm.R2, int32(keyOff)),
		asm.Mov.Reg(asm.R3, asm.RFP),
		asm.Add.Imm(asm.R3, -56),
		asm.Mov.Imm(asm.R4, 0),
		asm.FnMapUpdateElem.Call(),
		asm.Ja.Label("pass"),
		// Its window: count {attempts, start}.
		asm.LoadMem(asm.R1, asm.R0, 8, asm.DWord).WithSymbol("seen_" + table),
		asm.Mov.Reg(asm.R2, asm.R9),
		asm.Sub.Reg(asm.R2, asm.R1),
		asm.JGT.Imm(asm.R2, 1e9, "new_"+table),
		asm.Mov.Imm(asm.R1, 1),
		asm.StoreXAdd(asm.R0, asm.R1, asm.DWord),
		asm.LoadMem(asm.R1, asm.R0, 0, asm.DWord),
		asm.JGT.Reg(asm.R1, asm.R7, "drop_syn"),
		asm.Ja.Label("pass"),
		asm.StoreMem(asm.R0, 8, asm.R9, asm.DWord).WithSymbol("new_" + table),
		asm.Mov.Imm(asm.R1, 1),
		asm.StoreMem(asm.R0, 0, asm.R1, asm.DWord),
		asm.Ja.Label("pass"),
	}
}

// IPv6 extension headers the program steps over to reach TCP or UDP.
const (
	extHopByHop = 0
	extRouting  = 43
	extFragment = 44
	extAuth     = 51
	extDestOpts = 60
	// maxExtHeaders is how many it steps over; a packet with more passes.
	maxExtHeaders = 4
)

// extHeaders follows the IPv6 header chain from R9 (the header after the
// fixed one) and R5 (its type) to TCP or UDP and goes on at l4 with R6 set,
// or passes. A fragment other than the first carries no ports; ESP hides
// them.
func extHeaders() asm.Instructions {
	fragOffset := int32(wire(0xff, 0xf8)) // the offset's 13 bits
	var ins asm.Instructions
	for i := 0; i <= maxExtHeaders; i++ {
		at := func(name string) string { return fmt.Sprintf("v6_%s_%d", name, i) }
		next := fmt.Sprintf("v6_hdr_%d", i+1)
		ins = append(ins,
			asm.Mov.Imm(asm.R6, 2).WithSymbol(fmt.Sprintf("v6_hdr_%d", i)),
			asm.JEq.Imm(asm.R5, unix.IPPROTO_TCP, "l4"),
			asm.Mov.Imm(asm.R6, 3),
			asm.JEq.Imm(asm.R5, unix.IPPROTO_UDP, "l4"),
		)
		if i == maxExtHeaders {
			ins = append(ins, asm.Ja.Label("pass"))
			break
		}
		ins = append(ins,
			asm.JEq.Imm(asm.R5, extHopByHop, at("opts")),
			asm.JEq.Imm(asm.R5, extRouting, at("opts")),
			asm.JEq.Imm(asm.R5, extDestOpts, at("opts")),
			asm.JEq.Imm(asm.R5, extFragment, at("frag")),
			asm.JEq.Imm(asm.R5, extAuth, at("auth")),
			asm.Ja.Label("pass"),
			// Options and routing: (length + 1) * 8 bytes.
			asm.Mov.Reg(asm.R4, asm.R9).WithSymbol(at("opts")),
			asm.Add.Imm(asm.R4, 8),
			asm.JGT.Reg(asm.R4, asm.R8, "pass"),
			asm.LoadMem(asm.R5, asm.R9, 0, asm.Byte),
			asm.LoadMem(asm.R0, asm.R9, 1, asm.Byte),
			asm.Add.Imm(asm.R0, 1),
			asm.LSh.Imm(asm.R0, 3),
			asm.Add.Reg(asm.R9, asm.R0),
			asm.Ja.Label(next),
			// A fragment: 8 bytes; only the first has the ports.
			asm.Mov.Reg(asm.R4, asm.R9).WithSymbol(at("frag")),
			asm.Add.Imm(asm.R4, 8),
			asm.JGT.Reg(asm.R4, asm.R8, "pass"),
			asm.LoadMem(asm.R0, asm.R9, 2, asm.Half),
			asm.And.Imm(asm.R0, fragOffset),
			asm.JNE.Imm(asm.R0, 0, "pass"),
			asm.LoadMem(asm.R5, asm.R9, 0, asm.Byte),
			asm.Add.Imm(asm.R9, 8),
			asm.Ja.Label(next),
			// Authentication: (length + 2) * 4 bytes.
			asm.Mov.Reg(asm.R4, asm.R9).WithSymbol(at("auth")),
			asm.Add.Imm(asm.R4, 8),
			asm.JGT.Reg(asm.R4, asm.R8, "pass"),
			asm.LoadMem(asm.R5, asm.R9, 0, asm.Byte),
			asm.LoadMem(asm.R0, asm.R9, 1, asm.Byte),
			asm.Add.Imm(asm.R0, 2),
			asm.LSh.Imm(asm.R0, 2),
			asm.Add.Reg(asm.R9, asm.R0),
			asm.Ja.Label(next),
		)
	}
	return ins
}

// Spec is the program and its maps. The program drops, in this order:
// packets from the listed networks; TCP and UDP packets to the listed
// destination ports or from the listed source ports; TCP connection
// attempts (SYN without ACK) of a source over the rate. In IPv6 it steps
// over up to four extension headers to find TCP or UDP.
//
// Registers: R7 and R8 hold the packet's start and end, R9 the layer 3
// and then the layer 4 header, R6 bit 0 UDP and bit 1 IPv6.
func Spec() *ebpf.CollectionSpec {
	fragMask := int32(wire(0x1f, 0xff)) // the fragment offset
	ins := asm.Instructions{
		asm.LoadMem(asm.R7, asm.R1, 0, asm.Word), // data
		asm.LoadMem(asm.R8, asm.R1, 4, asm.Word), // data_end
		asm.Mov.Reg(asm.R4, asm.R7),
		asm.Add.Imm(asm.R4, 14),
		asm.JGT.Reg(asm.R4, asm.R8, "pass"),
		asm.LoadMem(asm.R5, asm.R7, 12, asm.Half),
		asm.Mov.Reg(asm.R9, asm.R7),
		asm.Add.Imm(asm.R9, 14),
		asm.JEq.Imm(asm.R5, ethIPv4, "v4"),
		asm.JEq.Imm(asm.R5, ethIPv6, "v6"),
		asm.JEq.Imm(asm.R5, eth8021Q, "vlan"),
		asm.JEq.Imm(asm.R5, eth8021A, "vlan"),
		asm.Ja.Label("pass"),
		// One VLAN tag.
		asm.Mov.Reg(asm.R4, asm.R7).WithSymbol("vlan"),
		asm.Add.Imm(asm.R4, 18),
		asm.JGT.Reg(asm.R4, asm.R8, "pass"),
		asm.LoadMem(asm.R5, asm.R7, 16, asm.Half),
		asm.Mov.Reg(asm.R9, asm.R7),
		asm.Add.Imm(asm.R9, 18),
		asm.JEq.Imm(asm.R5, ethIPv4, "v4"),
		asm.JEq.Imm(asm.R5, ethIPv6, "v6"),
		asm.Ja.Label("pass"),

		// IPv4: the source in the lists (key: prefix length 32, then the
		// address as on the wire).
		asm.Mov.Reg(asm.R4, asm.R9).WithSymbol("v4"),
		asm.Add.Imm(asm.R4, 20),
		asm.JGT.Reg(asm.R4, asm.R8, "pass"),
		asm.StoreImm(asm.RFP, -8, 32, asm.Word),
		asm.LoadMem(asm.R0, asm.R9, 12, asm.Word),
		asm.StoreMem(asm.RFP, -4, asm.R0, asm.Word),
		asm.LoadMapPtr(asm.R1, 0).WithReference("v4"),
		asm.Mov.Reg(asm.R2, asm.RFP),
		asm.Add.Imm(asm.R2, -8),
		asm.FnMapLookupElem.Call(),
		asm.JNE.Imm(asm.R0, 0, "list_hit"),
		// Fragments after the first carry no ports.
		asm.LoadMem(asm.R0, asm.R9, 6, asm.Half),
		asm.And.Imm(asm.R0, fragMask),
		asm.JNE.Imm(asm.R0, 0, "pass"),
		asm.LoadMem(asm.R0, asm.R9, 9, asm.Byte),
		asm.Mov.Imm(asm.R6, 0),
		asm.JEq.Imm(asm.R0, unix.IPPROTO_TCP, "v4_l4"),
		asm.Mov.Imm(asm.R6, 1),
		asm.JEq.Imm(asm.R0, unix.IPPROTO_UDP, "v4_l4"),
		asm.Ja.Label("pass"),
		asm.LoadMem(asm.R0, asm.R9, 0, asm.Byte).WithSymbol("v4_l4"),
		asm.And.Imm(asm.R0, 0x0f),
		asm.LSh.Imm(asm.R0, 2),
		asm.JLT.Imm(asm.R0, 20, "pass"),
		asm.Add.Reg(asm.R9, asm.R0),
		asm.Ja.Label("l4"),

		// IPv6: the source in the lists; TCP and UDP right after the
		// header (no extension headers).
		asm.Mov.Reg(asm.R4, asm.R9).WithSymbol("v6"),
		asm.Add.Imm(asm.R4, 40),
		asm.JGT.Reg(asm.R4, asm.R8, "pass"),
		asm.StoreImm(asm.RFP, -24, 128, asm.Word),
	}
	for i := int16(0); i < 4; i++ {
		ins = append(ins, asm.LoadMem(asm.R0, asm.R9, 8+4*i, asm.Word), asm.StoreMem(asm.RFP, -20+4*i, asm.R0, asm.Word))
	}
	ins = append(ins,
		asm.LoadMapPtr(asm.R1, 0).WithReference("v6"),
		asm.Mov.Reg(asm.R2, asm.RFP),
		asm.Add.Imm(asm.R2, -24),
		asm.FnMapLookupElem.Call(),
		asm.JNE.Imm(asm.R0, 0, "list_hit"),
		asm.LoadMem(asm.R5, asm.R9, 6, asm.Byte),
		asm.Add.Imm(asm.R9, 40),
	)
	ins = append(ins, extHeaders()...)
	ins = append(ins,
		// Ports.
		asm.Mov.Reg(asm.R4, asm.R9).WithSymbol("l4"),
		asm.Add.Imm(asm.R4, 4),
		asm.JGT.Reg(asm.R4, asm.R8, "pass"),
	)
	ins = append(ins, portCheck(2, dirDst, "dst_done")...)
	ins = append(ins, portCheck(0, dirSrc, "src_done")...)
	ins = append(ins,
		// The SYN rate: TCP, SYN without ACK, a limit set.
		asm.Mov.Reg(asm.R0, asm.R6),
		asm.And.Imm(asm.R0, 1),
		asm.JNE.Imm(asm.R0, 0, "pass"),
		asm.Mov.Reg(asm.R4, asm.R9),
		asm.Add.Imm(asm.R4, 14),
		asm.JGT.Reg(asm.R4, asm.R8, "pass"),
		asm.LoadMem(asm.R0, asm.R9, 13, asm.Byte),
		asm.And.Imm(asm.R0, 0x12),
		asm.JNE.Imm(asm.R0, 0x02, "pass"),
		asm.StoreImm(asm.RFP, -40, 0, asm.Word),
		asm.LoadMapPtr(asm.R1, 0).WithReference("conf"),
		asm.Mov.Reg(asm.R2, asm.RFP),
		asm.Add.Imm(asm.R2, -40),
		asm.FnMapLookupElem.Call(),
		asm.JEq.Imm(asm.R0, 0, "pass"),
		asm.LoadMem(asm.R7, asm.R0, 0, asm.Word),
		asm.JEq.Imm(asm.R7, 0, "pass"),
		asm.FnKtimeGetNs.Call(),
		asm.Mov.Reg(asm.R9, asm.R0),
		asm.JSet.Imm(asm.R6, 2, "check_syn6"),
	)
	ins = append(ins, synCheck("syn4", -4)...)
	ins = append(ins, synCheck("syn6", -20)...)
	ins = append(ins,
		// A listed source: count it for its list (the entry's value is
		// the list's number), then by its reason.
		asm.LoadMem(asm.R1, asm.R0, 0, asm.Half).WithSymbol("list_hit"),
		asm.StoreMem(asm.RFP, -36, asm.R1, asm.Word),
		asm.LoadMapPtr(asm.R1, 0).WithReference("lists"),
		asm.Mov.Reg(asm.R2, asm.RFP),
		asm.Add.Imm(asm.R2, -36),
		asm.FnMapLookupElem.Call(),
		asm.JEq.Imm(asm.R0, 0, "drop_list"),
		asm.LoadMem(asm.R1, asm.R0, 0, asm.DWord),
		asm.Add.Imm(asm.R1, 1),
		asm.StoreMem(asm.R0, 0, asm.R1, asm.DWord),
		// Count the drop by its reason (per CPU, no atomics needed).
		asm.Mov.Imm(asm.R1, reasonList).WithSymbol("drop_list"),
		asm.Ja.Label("count"),
		asm.Mov.Imm(asm.R1, reasonPort).WithSymbol("drop_port"),
		asm.Ja.Label("count"),
		asm.Mov.Imm(asm.R1, reasonSYN).WithSymbol("drop_syn"),
		asm.StoreMem(asm.RFP, -32, asm.R1, asm.Word).WithSymbol("count"),
		asm.LoadMapPtr(asm.R1, 0).WithReference("stats"),
		asm.Mov.Reg(asm.R2, asm.RFP),
		asm.Add.Imm(asm.R2, -32),
		asm.FnMapLookupElem.Call(),
		asm.JEq.Imm(asm.R0, 0, "verdict_drop"),
		asm.LoadMem(asm.R1, asm.R0, 0, asm.DWord),
		asm.Add.Imm(asm.R1, 1),
		asm.StoreMem(asm.R0, 0, asm.R1, asm.DWord),
		asm.Mov.Imm(asm.R0, xdpDrop).WithSymbol("verdict_drop"),
		asm.Return(),
		asm.Mov.Imm(asm.R0, xdpPass).WithSymbol("pass"),
		asm.Return(),
	)
	return &ebpf.CollectionSpec{
		Maps: map[string]*ebpf.MapSpec{
			// The value of a listed network is its list's number.
			"v4":    {Name: "testudo_drop4", Type: ebpf.LPMTrie, KeySize: 8, ValueSize: 2, MaxEntries: MaxV4, Flags: unix.BPF_F_NO_PREALLOC},
			"v6":    {Name: "testudo_drop6", Type: ebpf.LPMTrie, KeySize: 20, ValueSize: 2, MaxEntries: MaxV6, Flags: unix.BPF_F_NO_PREALLOC},
			"lists": {Name: "testudo_dlists", Type: ebpf.PerCPUArray, KeySize: 4, ValueSize: 8, MaxEntries: MaxLists},
			"ports": {Name: "testudo_dports", Type: ebpf.Array, KeySize: 4, ValueSize: 1, MaxEntries: portsSize},
			"conf":  {Name: "testudo_dconf", Type: ebpf.Array, KeySize: 4, ValueSize: 4, MaxEntries: 1},
			"syn4":  {Name: "testudo_syn4", Type: ebpf.LRUHash, KeySize: 4, ValueSize: 16, MaxEntries: synSources},
			"syn6":  {Name: "testudo_syn6", Type: ebpf.LRUHash, KeySize: 8, ValueSize: 16, MaxEntries: synSources},
			"stats": {Name: "testudo_dstats", Type: ebpf.PerCPUArray, KeySize: 4, ValueSize: 8, MaxEntries: reasons},
		},
		Programs: map[string]*ebpf.ProgramSpec{
			"drop": {Name: "testudo_drop", Type: ebpf.XDP, License: "Dual MIT/GPL", Instructions: ins},
		},
	}
}

func key(p netip.Prefix) []byte {
	a := p.Addr().AsSlice()
	k := make([]byte, 4+len(a))
	// The prefix length in host order (the trie's own field), then the
	// address as on the wire.
	*(*uint32)(ptr(k)) = uint32(p.Bits())
	copy(k[4:], a)
	return k
}

// Iface is an interface to filter on and how: "native" in the driver,
// "generic" after it (any device), or "" to try native first.
type Iface struct {
	Name string `json:"name"`
	Mode string `json:"mode,omitempty"`
}

// PortRange is a range of TCP or UDP ports.
type PortRange struct {
	Proto    string `json:"proto"` // "tcp" or "udp"
	From, To uint16
}

// ParsePort reads tcp/N, udp/N or a range of them, tcp/N-M.
func ParsePort(s string) (PortRange, error) {
	proto, ports, ok := strings.Cut(s, "/")
	if !ok || proto != "tcp" && proto != "udp" {
		return PortRange{}, fmt.Errorf("xdp: %q is not tcp/<port> or udp/<port>", s)
	}
	lo, hi, isRange := strings.Cut(ports, "-")
	if !isRange {
		hi = lo
	}
	from, err1 := strconv.ParseUint(lo, 10, 16)
	to, err2 := strconv.ParseUint(hi, 10, 16)
	if err1 != nil || err2 != nil || from == 0 || to < from {
		return PortRange{}, fmt.Errorf("xdp: %q is not a port or a range of ports", s)
	}
	return PortRange{Proto: proto, From: uint16(from), To: uint16(to)}, nil
}

func (r PortRange) String() string {
	if r.From == r.To {
		return fmt.Sprintf("%s/%d", r.Proto, r.From)
	}
	return fmt.Sprintf("%s/%d-%d", r.Proto, r.From, r.To)
}

// Rules are what the filter drops besides the lists.
type Rules struct {
	// Ports are destination ports; SourcePorts source ports (the
	// services that reflection floods come from).
	Ports, SourcePorts []PortRange
	// SYNRate is how many TCP connection attempts a second one source (an
	// IPv4 address, an IPv6 /64) may make; 0 is no limit.
	SYNRate uint32
}

// Status is what the filter does now.
type Status struct {
	Interfaces map[string]string `json:"interfaces"` // name -> mode it runs in
	Networks   int               `json:"networks"`
	// Ports counts the listed ports, both directions.
	Ports   int    `json:"ports"`
	SYNRate uint32 `json:"syn_rate,omitempty"`
	Dropped uint64 `json:"dropped"`
	// Drops are the drops by reason: lists, ports, syn.
	Drops map[string]uint64 `json:"drops"`
	// ListDrops are the drops by list, by the list's key; a network on
	// several lists counts for the first that names it.
	ListDrops map[string]uint64 `json:"list_drops,omitempty"`
}

// List is a named list of networks: what the drops of its networks are
// counted under.
type List struct {
	Key  string
	Nets []netip.Prefix
}

// Filter is the loaded program and its lists. The zero value loads on
// first use.
type Filter struct {
	mu    sync.Mutex
	coll  *ebpf.Collection
	links map[string]attached
	have  map[netip.Prefix]uint16 // listed networks and their list's number
	keys  []string                // list numbers' keys (0 is unnamed)
	ports map[uint32]bool         // the ports map's entries that are set
	syn   uint32
}

type attached struct {
	l    link.Link
	mode string
}

func (f *Filter) load() error {
	if f.coll != nil {
		return nil
	}
	coll, err := ebpf.NewCollection(Spec())
	if err != nil {
		var ve *ebpf.VerifierError
		if errors.As(err, &ve) {
			return fmt.Errorf("xdp: the kernel refuses the program: %+v", ve)
		}
		return fmt.Errorf("xdp: %w", err)
	}
	f.coll, f.links, f.have, f.ports, f.syn = coll, map[string]attached{}, map[netip.Prefix]uint16{}, map[uint32]bool{}, 0
	return nil
}

// Sync attaches the program to exactly the interfaces and makes the lists
// hold exactly the networks and rules. With no interfaces everything is
// released.
func (f *Filter) Sync(ifaces []Iface, nets []netip.Prefix, rules Rules) error {
	return f.SyncLists(ifaces, []List{{Nets: nets}}, rules)
}

// SyncLists is Sync with named lists: the drops of each list's networks
// are counted under its key.
func (f *Filter) SyncLists(ifaces []Iface, lists []List, rules Rules) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(ifaces) == 0 {
		f.closeLocked()
		return nil
	}
	if err := f.load(); err != nil {
		return err
	}
	var errs []error
	want := map[string]Iface{}
	for _, i := range ifaces {
		want[i.Name] = i
	}
	for name, a := range f.links {
		if w, ok := want[name]; !ok || (w.Mode != "" && w.Mode != a.mode) {
			a.l.Close()
			delete(f.links, name)
		}
	}
	for name, i := range want {
		if _, ok := f.links[name]; ok {
			continue
		}
		ifc, err := net.InterfaceByName(name)
		if err != nil {
			errs = append(errs, fmt.Errorf("xdp: %s: %w", name, err))
			continue
		}
		modes := []string{i.Mode}
		if i.Mode == "" {
			modes = []string{"native", "generic"}
		}
		var lastErr error
		for _, m := range modes {
			flags := link.XDPDriverMode
			if m == "generic" {
				flags = link.XDPGenericMode
			}
			l, err := link.AttachXDP(link.XDPOptions{Program: f.coll.Programs["drop"], Interface: ifc.Index, Flags: flags})
			if err == nil {
				f.links[name] = attached{l, m}
				lastErr = nil
				break
			}
			lastErr = err
		}
		if lastErr != nil {
			errs = append(errs, fmt.Errorf("xdp: %s: %w", name, lastErr))
		}
	}
	errs = append(errs, f.fillLocked(lists), f.rulesLocked(rules))
	return errors.Join(errs...)
}

// portIndex is the ports map's entry of a port.
func portIndex(dir uint32, proto string, port uint16) uint32 {
	i := dir << 17
	if proto == "udp" {
		i |= 1 << 16
	}
	return i | uint32(wire(byte(port>>8), byte(port)))
}

// rulesLocked brings the ports map and the SYN rate to rules.
func (f *Filter) rulesLocked(rules Rules) error {
	want := map[uint32]bool{}
	for _, l := range []struct {
		dir    uint32
		ranges []PortRange
	}{{dirDst, rules.Ports}, {dirSrc, rules.SourcePorts}} {
		for _, r := range l.ranges {
			for p := uint32(r.From); p <= uint32(r.To); p++ {
				want[portIndex(l.dir, r.Proto, uint16(p))] = true
			}
		}
	}
	m := f.coll.Maps["ports"]
	for i := range f.ports {
		if !want[i] {
			if err := m.Update(i, uint8(0), ebpf.UpdateAny); err != nil {
				return fmt.Errorf("xdp: ports: %w", err)
			}
			delete(f.ports, i)
		}
	}
	for i := range want {
		if !f.ports[i] {
			if err := m.Update(i, uint8(1), ebpf.UpdateAny); err != nil {
				return fmt.Errorf("xdp: ports: %w", err)
			}
			f.ports[i] = true
		}
	}
	if rules.SYNRate != f.syn {
		if err := f.coll.Maps["conf"].Update(uint32(0), rules.SYNRate, ebpf.UpdateAny); err != nil {
			return fmt.Errorf("xdp: syn rate: %w", err)
		}
		f.syn = rules.SYNRate
	}
	return nil
}

// fillLocked brings the lists to nets.
func (f *Filter) fillLocked(lists []List) error {
	// Numbers: named lists from 1 in their order, as long as they fit;
	// the rest and the unnamed are 0.
	keys := []string{""}
	number := map[string]uint16{"": 0}
	want := map[netip.Prefix]uint16{}
	v4, v6 := 0, 0
	for _, l := range lists {
		n, ok := number[l.Key]
		if !ok {
			if len(keys) < MaxLists {
				n = uint16(len(keys))
				keys = append(keys, l.Key)
			}
			number[l.Key] = n
		}
		for _, p := range l.Nets {
			p = p.Masked()
			if p.Addr().Is4In6() {
				p = netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96).Masked()
			}
			if !p.IsValid() {
				continue
			}
			if _, seen := want[p]; seen {
				continue // the first list that names it counts it
			}
			if p.Addr().Is4() {
				v4++
			} else {
				v6++
			}
			want[p] = n
		}
	}
	if v4 > MaxV4 || v6 > MaxV6 {
		return fmt.Errorf("xdp: %d IPv4 and %d IPv6 networks are more than the lists hold (%d, %d)", v4, v6, MaxV4, MaxV6)
	}
	// A list's number may now count drops of another key: start the
	// counters over where a number changed its key.
	for n := range keys {
		if n < len(f.keys) && f.keys[n] == keys[n] {
			continue
		}
		zero := make([]uint64, ebpf.MustPossibleCPU())
		_ = f.coll.Maps["lists"].Update(uint32(n), zero, ebpf.UpdateAny)
	}
	f.keys = keys
	// What goes is removed first, so a list near the maps' size fits; a
	// network in both versions with the same list is never touched.
	for p := range f.have {
		if _, ok := want[p]; ok {
			continue
		}
		m := f.coll.Maps["v4"]
		if !p.Addr().Is4() {
			m = f.coll.Maps["v6"]
		}
		if err := m.Delete(key(p)); err != nil && !errors.Is(err, ebpf.ErrKeyNotExist) {
			return fmt.Errorf("xdp: %s: %w", p, err)
		}
		delete(f.have, p)
	}
	for p, n := range want {
		if cur, ok := f.have[p]; ok && cur == n {
			continue
		}
		m := f.coll.Maps["v4"]
		if !p.Addr().Is4() {
			m = f.coll.Maps["v6"]
		}
		if err := m.Update(key(p), binary.NativeEndian.AppendUint16(nil, n), ebpf.UpdateAny); err != nil {
			return fmt.Errorf("xdp: %s: %w", p, err)
		}
		f.have[p] = n
	}
	return nil
}

func (f *Filter) closeLocked() {
	for _, a := range f.links {
		a.l.Close()
	}
	if f.coll != nil {
		f.coll.Close()
	}
	f.coll, f.links, f.have, f.keys, f.ports, f.syn = nil, nil, nil, nil, nil, 0
}

// Status reports the interfaces, the size of the lists and the drops.
func (f *Filter) Status() Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := Status{Interfaces: map[string]string{}, Drops: map[string]uint64{}}
	if f.coll == nil {
		return st
	}
	for name, a := range f.links {
		st.Interfaces[name] = a.mode
	}
	st.Networks, st.Ports, st.SYNRate = len(f.have), len(f.ports), f.syn
	st.ListDrops = map[string]uint64{}
	for n, k := range f.keys {
		var per []uint64
		if k == "" || f.coll.Maps["lists"].Lookup(uint32(n), &per) != nil {
			continue
		}
		for _, v := range per {
			st.ListDrops[k] += v
		}
	}
	for reason, name := range reasonNames {
		var per []uint64
		if err := f.coll.Maps["stats"].Lookup(uint32(reason), &per); err == nil {
			for _, v := range per {
				st.Drops[name] += v
				st.Dropped += v
			}
		}
	}
	return st
}

// Networks lists the networks in the lists, sorted (for tests).
func (f *Filter) Networks() []netip.Prefix {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]netip.Prefix, 0, len(f.have))
	for p := range f.have {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out
}
