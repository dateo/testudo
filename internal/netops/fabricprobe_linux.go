package netops

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"

	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// sendProbe writes the probe as a UDP datagram through a raw socket, so it
// leaves from the port WireGuard owns. The kernel adds the IP header and
// picks the source address by the route; a zero UDP checksum means none
// (IPv4). The reply, if any, goes to WireGuard, which drops it.
func sendProbe(p FabricProbe) error {
	dst := netip.MustParseAddrPort(p.Dst) // checked
	payload := p.Payload()
	pkt := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint16(pkt[0:], uint16(p.SrcPort))
	binary.BigEndian.PutUint16(pkt[2:], dst.Port())
	binary.BigEndian.PutUint16(pkt[4:], uint16(len(pkt)))
	copy(pkt[8:], payload)
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.IPPROTO_UDP)
	if err != nil {
		return fmt.Errorf("probe: raw socket: %w", err)
	}
	defer unix.Close(fd)
	if err := unix.Sendto(fd, pkt, 0, &unix.SockaddrInet4{Addr: dst.Addr().As4()}); err != nil {
		return fmt.Errorf("probe: send to %s: %w", p.Dst, err)
	}
	return nil
}

// setFabricEndpointDirect updates the one peer of a fabric device.
func setFabricEndpointDirect(f FabricEndpoint) error {
	if err := f.Check(); err != nil {
		return err
	}
	c, err := wgctrl.New()
	if err != nil {
		return fmt.Errorf("wgctrl new: %w", err)
	}
	defer c.Close()
	d, err := c.Device(f.Device)
	if err != nil {
		return fmt.Errorf("endpoint: %s: %w", f.Device, err)
	}
	if len(d.Peers) != 1 {
		return fmt.Errorf("endpoint: %s has %d peers, not one", f.Device, len(d.Peers))
	}
	ep := netip.MustParseAddrPort(f.Endpoint)
	return c.ConfigureDevice(f.Device, wgtypes.Config{Peers: []wgtypes.PeerConfig{{PublicKey: d.Peers[0].PublicKey, UpdateOnly: true,
		Endpoint: &net.UDPAddr{IP: ep.Addr().AsSlice(), Port: int(ep.Port())}}}})
}
