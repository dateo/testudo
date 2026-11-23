package netops

import (
	"errors"
	"fmt"
	"net"
	"net/netip"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// RouteDecision is the kernel's answer to "where would a packet to dst
// go": `ip route get dst from src iif <iif>`. Reading it needs no
// privilege.
type RouteDecision struct {
	// Kind is unicast, local (delivered to this node), unreachable,
	// blackhole or prohibit.
	Kind    string `json:"kind"`
	Iface   string `json:"iface,omitempty"`
	Gateway string `json:"gateway,omitempty"`
	// Src is the address the node would send from.
	Src   string `json:"src,omitempty"`
	Table int    `json:"table,omitempty"`
}

// RouteTo asks the kernel how it routes a packet to dst. src and iif are
// optional: with them the kernel answers for a packet that arrived on iif
// from src (policy routes and VRFs apply).
func RouteTo(dst, src netip.Addr, iif string) (RouteDecision, error) {
	if !dst.IsValid() {
		return RouteDecision{}, errors.New("no destination")
	}
	opts := &netlink.RouteGetOptions{Iif: iif}
	if src.IsValid() && iif != "" {
		opts.SrcAddr = net.IP(src.AsSlice())
	}
	rs, err := netlink.RouteGetWithOptions(net.IP(dst.AsSlice()), opts)
	if err != nil {
		switch {
		case errors.Is(err, unix.ENETUNREACH), errors.Is(err, unix.EHOSTUNREACH):
			return RouteDecision{Kind: "unreachable"}, nil
		case errors.Is(err, unix.EINVAL):
			return RouteDecision{Kind: "unreachable"}, nil
		case errors.Is(err, unix.EACCES), errors.Is(err, unix.EPERM):
			return RouteDecision{Kind: "prohibit"}, nil
		}
		return RouteDecision{}, fmt.Errorf("route get %s: %w", dst, err)
	}
	if len(rs) == 0 {
		return RouteDecision{Kind: "unreachable"}, nil
	}
	r := rs[0]
	d := RouteDecision{Kind: routeKind(r.Type), Table: r.Table}
	if r.Gw != nil {
		d.Gateway = r.Gw.String()
	}
	if r.Src != nil {
		d.Src = r.Src.String()
	}
	if r.LinkIndex > 0 {
		if l, err := netlink.LinkByIndex(r.LinkIndex); err == nil {
			d.Iface = l.Attrs().Name
		}
	}
	return d, nil
}

func routeKind(t int) string {
	switch t {
	case unix.RTN_LOCAL:
		return "local"
	case unix.RTN_UNREACHABLE:
		return "unreachable"
	case unix.RTN_BLACKHOLE:
		return "blackhole"
	case unix.RTN_PROHIBIT:
		return "prohibit"
	}
	return "unicast"
}
