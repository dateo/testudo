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

// XDPSpec is the early-drop filter: the interfaces it runs on and the
// networks it drops. No interfaces releases it.
type XDPSpec struct {
	Interfaces []xdp.Iface `json:"interfaces,omitempty"`
	Networks   []string    `json:"networks,omitempty"`
}

// Validate checks names and networks before the privileged side sees them.
func (s XDPSpec) Validate() ([]netip.Prefix, error) {
	for _, i := range s.Interfaces {
		if !ifaceRe.MatchString(i.Name) {
			return nil, fmt.Errorf("xdp: %q is not an interface name", i.Name)
		}
		switch i.Mode {
		case "", "native", "generic":
		default:
			return nil, fmt.Errorf("xdp: mode %q", i.Mode)
		}
	}
	nets := make([]netip.Prefix, 0, len(s.Networks))
	for _, n := range s.Networks {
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

// The helper holds the one filter of the node: its program lives as long
// as the helper does.
var xdpFilter xdp.Filter

// SyncXDP makes the early-drop filter match spec.
func (w *Writer) SyncXDP(spec XDPSpec) error {
	if !w.AllowWrites {
		return fmt.Errorf("xdp: %w", ErrWritesDisabled)
	}
	if _, err := spec.Validate(); err != nil {
		return err
	}
	return w.mutate(Op{Kind: OpSyncXDP, XDP: &spec})
}

func (w *Writer) syncXDPDirect(spec XDPSpec) error {
	nets, err := spec.Validate()
	if err != nil {
		return err
	}
	return xdpFilter.Sync(spec.Interfaces, nets)
}

// XDPStatus reports the filter's interfaces, lists and drops.
func (w *Writer) XDPStatus() (xdp.Status, error) {
	var out xdp.Status
	err := w.queryInto(Op{Kind: OpQueryXDP}, &out)
	return out, err
}
