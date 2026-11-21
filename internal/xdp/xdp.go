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
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sort"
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
)

// XDP verdicts.
const (
	xdpDrop = 1
	xdpPass = 2
)

// lookup checks the source address of an IPv4 or IPv6 packet whose layer 3
// header starts at off against the lists, and jumps to drop on a match.
func lookup(v6 bool, off int16, tag string) asm.Instructions {
	pass := "pass"
	if !v6 {
		return asm.Instructions{
			// The header up to the source address must be in the packet.
			asm.Mov.Reg(asm.R4, asm.R2).WithSymbol("v4_" + tag),
			asm.Add.Imm(asm.R4, int32(off)+20),
			asm.JGT.Reg(asm.R4, asm.R3, pass),
			// key: prefix length 32, then the address as it is on the wire
			asm.StoreImm(asm.RFP, -8, 32, asm.Word),
			asm.LoadMem(asm.R0, asm.R2, off+12, asm.Word),
			asm.StoreMem(asm.RFP, -4, asm.R0, asm.Word),
			asm.LoadMapPtr(asm.R1, 0).WithReference("v4"),
			asm.Mov.Reg(asm.R2, asm.RFP),
			asm.Add.Imm(asm.R2, -8),
			asm.FnMapLookupElem.Call(),
			asm.JEq.Imm(asm.R0, 0, pass),
			asm.Ja.Label("drop"),
		}
	}
	ins := asm.Instructions{
		asm.Mov.Reg(asm.R4, asm.R2).WithSymbol("v6_" + tag),
		asm.Add.Imm(asm.R4, int32(off)+40),
		asm.JGT.Reg(asm.R4, asm.R3, pass),
		asm.StoreImm(asm.RFP, -24, 128, asm.Word),
	}
	for i := int16(0); i < 4; i++ {
		ins = append(ins, asm.LoadMem(asm.R0, asm.R2, off+8+4*i, asm.Word), asm.StoreMem(asm.RFP, -20+4*i, asm.R0, asm.Word))
	}
	return append(ins,
		asm.LoadMapPtr(asm.R1, 0).WithReference("v6"),
		asm.Mov.Reg(asm.R2, asm.RFP),
		asm.Add.Imm(asm.R2, -24),
		asm.FnMapLookupElem.Call(),
		asm.JEq.Imm(asm.R0, 0, pass),
		asm.Ja.Label("drop"),
	)
}

// Ethernet types as a little-endian load of the wire's big-endian value.
const (
	ethIPv4  = 0x0008
	ethIPv6  = 0xDD86
	eth8021Q = 0x0081
	eth8021A = 0xA888
)

// Spec is the program and its maps.
func Spec() *ebpf.CollectionSpec {
	ins := asm.Instructions{
		asm.LoadMem(asm.R2, asm.R1, 0, asm.Word), // data
		asm.LoadMem(asm.R3, asm.R1, 4, asm.Word), // data_end
		asm.Mov.Reg(asm.R4, asm.R2),
		asm.Add.Imm(asm.R4, 14),
		asm.JGT.Reg(asm.R4, asm.R3, "pass"),
		asm.LoadMem(asm.R5, asm.R2, 12, asm.Half),
		asm.JEq.Imm(asm.R5, ethIPv4, "v4_plain"),
		asm.JEq.Imm(asm.R5, ethIPv6, "v6_plain"),
		asm.JEq.Imm(asm.R5, eth8021Q, "vlan"),
		asm.JEq.Imm(asm.R5, eth8021A, "vlan"),
		asm.Ja.Label("pass"),
		// One VLAN tag.
		asm.Mov.Reg(asm.R4, asm.R2).WithSymbol("vlan"),
		asm.Add.Imm(asm.R4, 18),
		asm.JGT.Reg(asm.R4, asm.R3, "pass"),
		asm.LoadMem(asm.R5, asm.R2, 16, asm.Half),
		asm.JEq.Imm(asm.R5, ethIPv4, "v4_vlan"),
		asm.JEq.Imm(asm.R5, ethIPv6, "v6_vlan"),
		asm.Ja.Label("pass"),
	}
	ins = append(ins, lookup(false, 14, "plain")...)
	ins = append(ins, lookup(true, 14, "plain")...)
	ins = append(ins, lookup(false, 18, "vlan")...)
	ins = append(ins, lookup(true, 18, "vlan")...)
	ins = append(ins,
		// Count the drop (per CPU, no atomics needed).
		asm.StoreImm(asm.RFP, -32, 0, asm.Word).WithSymbol("drop"),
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
			"v4":    {Name: "testudo_drop4", Type: ebpf.LPMTrie, KeySize: 8, ValueSize: 1, MaxEntries: MaxV4, Flags: unix.BPF_F_NO_PREALLOC},
			"v6":    {Name: "testudo_drop6", Type: ebpf.LPMTrie, KeySize: 20, ValueSize: 1, MaxEntries: MaxV6, Flags: unix.BPF_F_NO_PREALLOC},
			"stats": {Name: "testudo_dstats", Type: ebpf.PerCPUArray, KeySize: 4, ValueSize: 8, MaxEntries: 1},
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

// Status is what the filter does now.
type Status struct {
	Interfaces map[string]string `json:"interfaces"` // name -> mode it runs in
	Networks   int               `json:"networks"`
	Dropped    uint64            `json:"dropped"`
}

// Filter is the loaded program and its lists. The zero value loads on
// first use.
type Filter struct {
	mu    sync.Mutex
	coll  *ebpf.Collection
	links map[string]attached
	have  map[netip.Prefix]bool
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
	f.coll, f.links, f.have = coll, map[string]attached{}, map[netip.Prefix]bool{}
	return nil
}

// Sync attaches the program to exactly the interfaces and makes the lists
// hold exactly the networks. With no interfaces everything is released.
func (f *Filter) Sync(ifaces []Iface, nets []netip.Prefix) error {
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
	errs = append(errs, f.fillLocked(nets))
	return errors.Join(errs...)
}

// fillLocked brings the lists to nets.
func (f *Filter) fillLocked(nets []netip.Prefix) error {
	want := map[netip.Prefix]bool{}
	v4, v6 := 0, 0
	for _, p := range nets {
		p = p.Masked()
		if p.Addr().Is4In6() {
			p = netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96).Masked()
		}
		if !p.IsValid() {
			continue
		}
		if p.Addr().Is4() {
			v4++
		} else {
			v6++
		}
		want[p] = true
	}
	if v4 > MaxV4 || v6 > MaxV6 {
		return fmt.Errorf("xdp: %d IPv4 and %d IPv6 networks are more than the lists hold (%d, %d)", v4, v6, MaxV4, MaxV6)
	}
	// What goes is removed first, so a list near the maps' size fits; a
	// network in both versions is never touched.
	for p := range f.have {
		if want[p] {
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
	one := []byte{1}
	for p := range want {
		if f.have[p] {
			continue
		}
		m := f.coll.Maps["v4"]
		if !p.Addr().Is4() {
			m = f.coll.Maps["v6"]
		}
		if err := m.Update(key(p), one, ebpf.UpdateAny); err != nil {
			return fmt.Errorf("xdp: %s: %w", p, err)
		}
		f.have[p] = true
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
	f.coll, f.links, f.have = nil, nil, nil
}

// Status reports the interfaces, the size of the lists and the drops.
func (f *Filter) Status() Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := Status{Interfaces: map[string]string{}}
	if f.coll == nil {
		return st
	}
	for name, a := range f.links {
		st.Interfaces[name] = a.mode
	}
	st.Networks = len(f.have)
	var per []uint64
	if err := f.coll.Maps["stats"].Lookup(uint32(0), &per); err == nil {
		for _, v := range per {
			st.Dropped += v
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
