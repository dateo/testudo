package netops

import (
	"fmt"
	"net/netip"
	"regexp"
)

// The fabric's NAT discovery (docs/decisions/0048-nat-traversal.md,
// decision 2): a NAT maps each fabric tunnel's port on its own, and kernel
// WireGuard owns that port, so the helper sends one small UDP packet from
// it through a raw socket. A member that reaches it sees the mapping and
// tells the node over the member API. The packet carries only a nonce.

// OpQueryFabricProbe sends one probe. It changes no state, so it is a
// query; it is narrow: the source must be a fabric tunnel's port, the
// payload is fixed.
const OpQueryFabricProbe OpKind = "fabric_probe"

// ProbePrefix starts every probe's payload; the nonce follows.
const ProbePrefix = "testudo-probe/1 "

var probeNonce = regexp.MustCompile(`^[0-9a-f]{32}$`)

// FabricProbe is one probe: from the port of the fabric device Device
// (which must listen on SrcPort) to Dst.
type FabricProbe struct {
	Device  string `json:"device"`
	SrcPort int    `json:"src_port"`
	Dst     string `json:"dst"` // IPv4 address:port
	Nonce   string `json:"nonce"`
}

// fabricDevice is the name of a fabric tunnel (internal/mesh.Device).
var fabricDevice = regexp.MustCompile(`^tm[0-9]{2}c[0-3]s[0-3]$`)

// Check validates a probe on both sides of the helper.
func (p FabricProbe) Check() error {
	if !fabricDevice.MatchString(p.Device) {
		return fmt.Errorf("probe: %q is not a fabric tunnel", p.Device)
	}
	if p.SrcPort < 1024 || p.SrcPort > 65535 {
		return fmt.Errorf("probe: source port %d out of range", p.SrcPort)
	}
	dst, err := netip.ParseAddrPort(p.Dst)
	if err != nil || !dst.Addr().Is4() || dst.Addr().IsUnspecified() || dst.Addr().IsMulticast() || dst.Port() < 1022 {
		return fmt.Errorf("probe: destination %q is not an IPv4 address and port above 1021", p.Dst)
	}
	if !probeNonce.MatchString(p.Nonce) {
		return fmt.Errorf("probe: bad nonce")
	}
	return nil
}

// Payload is what the probe carries.
func (p FabricProbe) Payload() []byte { return []byte(ProbePrefix + p.Nonce) }

// FabricProbe sends one probe from a fabric tunnel's port.
func (w *Writer) FabricProbe(p FabricProbe) error {
	if err := p.Check(); err != nil {
		return err
	}
	var ok bool
	return w.queryInto(Op{Kind: OpQueryFabricProbe, Probe: &p}, &ok)
}

// fabricProbeDirect sends the probe, after checking that the device is a
// WireGuard device that listens on the source port: the helper sends from
// no other port.
func (w *Writer) fabricProbeDirect(p FabricProbe) (bool, error) {
	if err := p.Check(); err != nil {
		return false, err
	}
	devs, err := w.listWGDevicesDirect()
	if err != nil {
		return false, err
	}
	for _, d := range devs {
		if d.Name == p.Device {
			if d.ListenPort != p.SrcPort {
				return false, fmt.Errorf("probe: %s listens on %d, not %d", p.Device, d.ListenPort, p.SrcPort)
			}
			return true, sendProbe(p)
		}
	}
	return false, fmt.Errorf("probe: no WireGuard device %s", p.Device)
}

// OpFabricEndpoint points a fabric tunnel's peer at another endpoint: the
// hole punching of ADR 0048 (decision 3). It changes nothing else, and the
// WireGuard stage leaves an endpoint that is an address where it is.
const OpFabricEndpoint OpKind = "fabric_endpoint"

// FabricEndpoint is the peer endpoint for one fabric device.
type FabricEndpoint struct {
	Device   string `json:"device"`
	Endpoint string `json:"endpoint"` // IPv4 address:port
}

// Check validates the request on both sides of the helper.
func (f FabricEndpoint) Check() error {
	if !fabricDevice.MatchString(f.Device) {
		return fmt.Errorf("endpoint: %q is not a fabric tunnel", f.Device)
	}
	ep, err := netip.ParseAddrPort(f.Endpoint)
	if err != nil || !ep.Addr().Is4() || ep.Addr().IsUnspecified() || ep.Addr().IsMulticast() || ep.Port() == 0 {
		return fmt.Errorf("endpoint: %q is not an IPv4 address and port", f.Endpoint)
	}
	return nil
}

// SetFabricEndpoint sets the endpoint of a fabric device's one peer.
func (w *Writer) SetFabricEndpoint(f FabricEndpoint) error {
	if !w.AllowWrites {
		return ErrWritesDisabled
	}
	if err := f.Check(); err != nil {
		return err
	}
	return w.mutate(Op{Kind: OpFabricEndpoint, Endpoint: &f})
}
