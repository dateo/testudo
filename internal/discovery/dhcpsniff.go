package discovery

import (
	"context"
	"encoding/hex"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"golang.org/x/net/bpf"
	"golang.org/x/sys/unix"
)

// DHCPListener reads the DHCP requests clients broadcast and records what
// they say about themselves (docs/integration/adr-journeys.md, step 3.3):
// the name they ask for (option 12), their client ID (61), the options
// they ask for (55, the fingerprint) and their vendor class (60). A lease
// says none of 55 and 60, and Kea does not keep them, so they come from
// the packets. It sends nothing.
type DHCPListener struct {
	Inventory *Inventory
	Open      OpenFunc
}

const ethPIP = 0x0800

// dhcpFilter passes IPv4 UDP datagrams to port 67 that are not later
// fragments: client requests, and a relay's forwards.
var dhcpFilter = func() []unix.SockFilter {
	raw, err := bpf.Assemble([]bpf.Instruction{
		bpf.LoadAbsolute{Off: 12, Size: 2},                           // ethertype
		bpf.JumpIf{Cond: bpf.JumpNotEqual, Val: ethPIP, SkipTrue: 8}, //
		bpf.LoadAbsolute{Off: 23, Size: 1},                           // IP protocol
		bpf.JumpIf{Cond: bpf.JumpNotEqual, Val: 17, SkipTrue: 6},     // UDP
		bpf.LoadAbsolute{Off: 20, Size: 2},                           // flags and fragment offset
		bpf.JumpIf{Cond: bpf.JumpBitsSet, Val: 0x1fff, SkipTrue: 4},  // a later fragment
		bpf.LoadMemShift{Off: 14},                                    // X = IP header length
		bpf.LoadIndirect{Off: 16, Size: 2},                           // UDP destination port
		bpf.JumpIf{Cond: bpf.JumpNotEqual, Val: 67, SkipTrue: 1},     //
		bpf.RetConstant{Val: 1600},                                   //
		bpf.RetConstant{Val: 0},                                      //
	})
	if err != nil {
		panic(err)
	}
	out := make([]unix.SockFilter, len(raw))
	for i, r := range raw {
		out[i] = unix.SockFilter{Code: r.Op, Jt: r.Jt, Jf: r.Jf, K: r.K}
	}
	return out
}()

// Run listens on every interface that is up until ctx ends.
func (l *DHCPListener) Run(ctx context.Context) error {
	if l == nil || l.Inventory == nil {
		return nil
	}
	ifs, err := net.Interfaces()
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	for _, ifi := range ifs {
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
			continue
		}
		wg.Add(1)
		go func(ifi net.Interface) {
			defer wg.Done()
			l.listenOn(ctx, ifi)
		}(ifi)
	}
	wg.Wait()
	return nil
}

func (l *DHCPListener) listenOn(ctx context.Context, ifi net.Interface) {
	fd, err := openPacket(l.Open, ifi, ethPIP, unix.Timeval{Sec: 2})
	if err != nil {
		return
	}
	defer unix.Close(fd)
	prog := unix.SockFprog{Len: uint16(len(dhcpFilter)), Filter: &dhcpFilter[0]}
	if unix.SetsockoptSockFprog(fd, unix.SOL_SOCKET, unix.SO_ATTACH_FILTER, &prog) != nil {
		// Without the filter every IPv4 frame would come up: not worth it.
		return
	}
	buf := make([]byte, 1600)
	for ctx.Err() == nil {
		n, _, err := unix.Recvfrom(fd, buf, 0)
		if err != nil {
			if err == syscall.EAGAIN || err == syscall.EWOULDBLOCK || err == syscall.EINTR {
				continue
			}
			return
		}
		if d, ok := ParseDHCPRequest(buf[:n]); ok {
			d.Iface = ifi.Name
			l.Inventory.Observe(d)
			if os := d.osFromVendorClass(); os.OSHint != "" {
				l.Inventory.Observe(os)
			}
		}
	}
}

// ParseDHCPRequest reads a client's DHCP message from an Ethernet frame.
// Messages a server sends, and relayed ones, are not the client's word
// about itself.
func ParseDHCPRequest(frame []byte) (Device, bool) {
	pkt := gopacket.NewPacket(frame, layers.LayerTypeEthernet, gopacket.DecodeOptions{Lazy: true, NoCopy: true})
	l := pkt.Layer(layers.LayerTypeDHCPv4)
	if l == nil {
		return Device{}, false
	}
	m := l.(*layers.DHCPv4)
	if m.Operation != layers.DHCPOpRequest || m.RelayAgentIP != nil && !m.RelayAgentIP.IsUnspecified() || len(m.ClientHWAddr) != 6 {
		return Device{}, false
	}
	d := Device{MAC: strings.ToUpper(m.ClientHWAddr.String()), Source: "dhcp"}
	// A client that has its address (renewing) says so in ciaddr.
	if m.ClientIP != nil && !m.ClientIP.IsUnspecified() {
		d.IP = m.ClientIP.String()
	}
	for _, o := range m.Options {
		switch o.Type {
		case layers.DHCPOptHostname:
			d.Hostname = strings.ToLower(strings.TrimSpace(string(o.Data)))
		case layers.DHCPOptClientID:
			d.ClientID = hex.EncodeToString(o.Data)
		case layers.DHCPOptParamsRequest:
			parts := make([]string, len(o.Data))
			for i, b := range o.Data {
				parts[i] = strconv.Itoa(int(b))
			}
			d.DHCPFingerprint = strings.Join(parts, ",")
		case layers.DHCPOptClassID:
			d.DHCPVendorClass = strings.TrimSpace(string(o.Data))
		}
	}
	return d, true
}

var (
	androidVC = regexp.MustCompile(`^android-dhcp-(\d+)`)
	// dhcpcd says its host: "dhcpcd-9.4.1:Linux-6.1.0-13-amd64:x86_64:…".
	dhcpcdVC = regexp.MustCompile(`^dhcpcd-[\d.]+:([A-Za-z]+)-([\d.]+)`)
)

// osFromVendorClass is what a vendor class says of the operating system,
// as evidence of the source dhcp_fp. Only vendor classes that name it
// plainly count; the option 55 fingerprint is kept as evidence and not
// guessed from.
func (d Device) osFromVendorClass() Device {
	vc := d.DHCPVendorClass
	var os, family string
	switch {
	case strings.HasPrefix(vc, "MSFT 5.0"):
		os, family = "Windows", "Windows"
	case androidVC.MatchString(vc):
		v := androidVC.FindStringSubmatch(vc)[1]
		os, family = "Android "+v, "Android"
	case dhcpcdVC.MatchString(vc):
		m := dhcpcdVC.FindStringSubmatch(vc)
		os, family = m[1]+" "+m[2], m[1]
	case strings.HasPrefix(vc, "udhcp"):
		os, family = "Linux (BusyBox)", "Linux"
	default:
		return Device{}
	}
	return Device{MAC: d.MAC, IP: d.IP, OSHint: os, OSFamily: family, Source: "dhcp_fp"}
}
