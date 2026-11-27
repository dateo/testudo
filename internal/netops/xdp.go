package netops

import (
	"fmt"
	"net/netip"

	"github.com/noahzmr/testudo/internal/xdp"
)

const (
	// OpSyncXDP makes the early-drop filter match an XDPSpec (Op.XDP).
	OpSyncXDP OpKind = "xdp_sync"
	// OpQueryXDP reports what the filter does.
	OpQueryXDP OpKind = "xdp_status"
)

// XDPSpec is the early-drop filter: the interfaces it runs on, the
// networks it drops, the ports (tcp/N, udp/N-M) it drops packets to and
// from, and the connection attempts a second it allows a source. No
// interfaces releases it.
type XDPSpec struct {
	Interfaces []xdp.Iface `json:"interfaces,omitempty"`
	// Networks are dropped without a list's name; Lists name what their
	// networks' drops are counted under (ADR 0032, E7).
	Networks    []string  `json:"networks,omitempty"`
	Lists       []XDPList `json:"lists,omitempty"`
	Ports       []string  `json:"ports,omitempty"`
	SourcePorts []string  `json:"source_ports,omitempty"`
	SYNRate     uint32    `json:"syn_rate,omitempty"`
}

// XDPList is a named list of the early-drop filter.
type XDPList struct {
	Key      string   `json:"key"`
	Networks []string `json:"networks"`
}

// Validate checks names, networks and ports before the privileged side
// sees them.
func (s XDPSpec) Validate() ([]xdp.List, xdp.Rules, error) {
	rules := xdp.Rules{SYNRate: s.SYNRate}
	for _, i := range s.Interfaces {
		if !ifaceRe.MatchString(i.Name) {
			return nil, rules, fmt.Errorf("xdp: %q is not an interface name", i.Name)
		}
		switch i.Mode {
		case "", "native", "generic":
		default:
			return nil, rules, fmt.Errorf("xdp: mode %q", i.Mode)
		}
	}
	for _, l := range []struct {
		in  []string
		out *[]xdp.PortRange
	}{{s.Ports, &rules.Ports}, {s.SourcePorts, &rules.SourcePorts}} {
		for _, p := range l.in {
			r, err := xdp.ParsePort(p)
			if err != nil {
				return nil, rules, err
			}
			*l.out = append(*l.out, r)
		}
	}
	parse := func(in []string) ([]netip.Prefix, error) {
		nets := make([]netip.Prefix, 0, len(in))
		for _, n := range in {
			p, err := netip.ParsePrefix(n)
			if err != nil {
				a, aerr := netip.ParseAddr(n)
				if aerr != nil {
					return nil, fmt.Errorf("xdp: %q is not a network", n)
				}
				p = netip.PrefixFrom(a, a.BitLen())
			}
			nets = append(nets, p)
		}
		return nets, nil
	}
	var lists []xdp.List
	for _, l := range s.Lists {
		if len(l.Key) > 128 {
			return nil, rules, fmt.Errorf("xdp: a list key of %d bytes", len(l.Key))
		}
		nets, err := parse(l.Networks)
		if err != nil {
			return nil, rules, err
		}
		lists = append(lists, xdp.List{Key: l.Key, Nets: nets})
	}
	nets, err := parse(s.Networks)
	if err != nil {
		return nil, rules, err
	}
	lists = append(lists, xdp.List{Nets: nets})
	return lists, rules, nil
}

// The helper holds the one filter of the node: its program lives as long
// as the helper does.
var xdpFilter xdp.Filter

// SyncXDP makes the early-drop filter match spec.
func (w *Writer) SyncXDP(spec XDPSpec) error {
	if !w.AllowWrites {
		return fmt.Errorf("xdp: %w", ErrWritesDisabled)
	}
	if _, _, err := spec.Validate(); err != nil {
		return err
	}
	return w.mutate(Op{Kind: OpSyncXDP, XDP: &spec})
}

func (w *Writer) syncXDPDirect(spec XDPSpec) error {
	lists, rules, err := spec.Validate()
	if err != nil {
		return err
	}
	return xdpFilter.SyncLists(spec.Interfaces, lists, rules)
}

// XDPStatus reports the filter's interfaces, lists and drops.
func (w *Writer) XDPStatus() (xdp.Status, error) {
	var out xdp.Status
	err := w.queryInto(Op{Kind: OpQueryXDP}, &out)
	return out, err
}
