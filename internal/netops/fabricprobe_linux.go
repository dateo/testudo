package netops

import (
	"encoding/binary"
	"fmt"
	"net/netip"

	"golang.org/x/sys/unix"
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
