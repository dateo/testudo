//go:build linux

package netops

import (
	"fmt"
	"net"

	"golang.org/x/sys/unix"
)

// OpenPacket opens an AF_PACKET socket bound to iface for the ethertype
// proto (0 is every frame) in this process, which needs CAP_NET_RAW.
func OpenPacket(iface string, proto uint16) (int, error) {
	if proto == 0 {
		proto = unix.ETH_P_ALL
	}
	p := proto<<8&0xff00 | proto>>8
	ifi, err := net.InterfaceByName(iface)
	if err != nil {
		return -1, err
	}
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW|unix.SOCK_CLOEXEC, int(p))
	if err != nil {
		return -1, fmt.Errorf("open af_packet socket on %s: %w", iface, err)
	}
	if err := unix.Bind(fd, &unix.SockaddrLinklayer{Protocol: p, Ifindex: ifi.Index}); err != nil {
		unix.Close(fd)
		return -1, fmt.Errorf("bind af_packet socket to %s: %w", iface, err)
	}
	return fd, nil
}

// OpenRawICMP opens a raw IPv4 ICMP socket in this process, which needs
// CAP_NET_RAW.
func OpenRawICMP() (int, error) {
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.IPPROTO_ICMP)
	if err != nil {
		return -1, fmt.Errorf("open icmp socket: %w", err)
	}
	return fd, nil
}
