package discovery

import (
	"net"
	"testing"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"golang.org/x/net/bpf"
)

// dhcpFrame builds a client's DHCPREQUEST as it goes on the wire.
func dhcpFrame(t *testing.T, op layers.DHCPOp, relay net.IP, opts ...layers.DHCPOption) []byte {
	t.Helper()
	mac, _ := net.ParseMAC("3c:52:82:11:22:33")
	eth := &layers.Ethernet{SrcMAC: mac, DstMAC: layers.EthernetBroadcast, EthernetType: layers.EthernetTypeIPv4}
	ip := &layers.IPv4{Version: 4, TTL: 64, Protocol: layers.IPProtocolUDP, SrcIP: net.IPv4zero, DstIP: net.IPv4bcast}
	udp := &layers.UDP{SrcPort: 68, DstPort: 67}
	_ = udp.SetNetworkLayerForChecksum(ip)
	m := &layers.DHCPv4{Operation: op, HardwareType: layers.LinkTypeEthernet, HardwareLen: 6, Xid: 7, ClientHWAddr: mac,
		ClientIP: net.IPv4zero, YourClientIP: net.IPv4zero, NextServerIP: net.IPv4zero, RelayAgentIP: relay,
		Options: append([]layers.DHCPOption{layers.NewDHCPOption(layers.DHCPOptMessageType, []byte{byte(layers.DHCPMsgTypeRequest)})}, opts...)}
	buf := gopacket.NewSerializeBuffer()
	if err := gopacket.SerializeLayers(buf, gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}, eth, ip, udp, m); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestParseDHCPRequest(t *testing.T) {
	f := dhcpFrame(t, layers.DHCPOpRequest, net.IPv4zero,
		layers.NewDHCPOption(layers.DHCPOptHostname, []byte("Laptop-7")),
		layers.NewDHCPOption(layers.DHCPOptClientID, []byte{1, 0x3c, 0x52, 0x82, 0x11, 0x22, 0x33}),
		layers.NewDHCPOption(layers.DHCPOptParamsRequest, []byte{1, 3, 6, 15, 31, 33, 43, 44, 46, 47, 119, 121, 249, 252}),
		layers.NewDHCPOption(layers.DHCPOptClassID, []byte("MSFT 5.0")))
	d, ok := ParseDHCPRequest(f)
	if !ok || d.MAC != "3C:52:82:11:22:33" || d.Hostname != "laptop-7" || d.ClientID != "013c5282112233" ||
		d.DHCPFingerprint != "1,3,6,15,31,33,43,44,46,47,119,121,249,252" || d.DHCPVendorClass != "MSFT 5.0" || d.Source != "dhcp" {
		t.Fatalf("%v %+v", ok, d)
	}
	if os := d.osFromVendorClass(); os.OSHint != "Windows" || os.Source != "dhcp_fp" || os.MAC != d.MAC {
		t.Fatalf("vendor class: %+v", os)
	}
	// A server's reply and a relayed request are not the client's word.
	if _, ok := ParseDHCPRequest(dhcpFrame(t, layers.DHCPOpReply, net.IPv4zero)); ok {
		t.Error("a reply was taken")
	}
	if _, ok := ParseDHCPRequest(dhcpFrame(t, layers.DHCPOpRequest, net.IPv4(10, 0, 0, 1))); ok {
		t.Error("a relayed request was taken")
	}
}

func TestVendorClassNamesTheOS(t *testing.T) {
	for vc, want := range map[string]string{
		"MSFT 5.0": "Windows", "android-dhcp-13": "Android 13", "dhcpcd-9.4.1:Linux-6.1.0-13-amd64:x86_64:GenuineIntel": "Linux 6.1.0",
		"udhcp 1.36.1": "Linux (BusyBox)", "Cisco Systems, Inc. IP Phone": "",
	} {
		if got := (Device{DHCPVendorClass: vc}).osFromVendorClass().OSHint; got != want {
			t.Errorf("%q: %q, want %q", vc, got, want)
		}
	}
}

// The socket filter passes DHCP requests and nothing else.
func TestDHCPFilter(t *testing.T) {
	raw := make([]bpf.RawInstruction, len(dhcpFilter))
	for i, f := range dhcpFilter {
		raw[i] = bpf.RawInstruction{Op: f.Code, Jt: f.Jt, Jf: f.Jf, K: f.K}
	}
	insns, ok := bpf.Disassemble(raw)
	if !ok {
		t.Fatal("disassemble")
	}
	vm, err := bpf.NewVM(insns)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := vm.Run(dhcpFrame(t, layers.DHCPOpRequest, net.IPv4zero)); n == 0 {
		t.Error("a DHCP request was filtered out")
	}
	// A DNS query is not.
	eth := &layers.Ethernet{SrcMAC: net.HardwareAddr{2, 0, 0, 0, 0, 1}, DstMAC: net.HardwareAddr{2, 0, 0, 0, 0, 2}, EthernetType: layers.EthernetTypeIPv4}
	ip := &layers.IPv4{Version: 4, TTL: 64, Protocol: layers.IPProtocolUDP, SrcIP: net.IPv4(10, 0, 0, 2), DstIP: net.IPv4(10, 0, 0, 1)}
	udp := &layers.UDP{SrcPort: 5353, DstPort: 53}
	buf := gopacket.NewSerializeBuffer()
	_ = gopacket.SerializeLayers(buf, gopacket.SerializeOptions{FixLengths: true}, eth, ip, udp, gopacket.Payload([]byte("x")))
	if n, _ := vm.Run(buf.Bytes()); n != 0 {
		t.Error("a DNS query passed")
	}
}
