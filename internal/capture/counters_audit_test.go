//go:build audit

package capture

import (
	"net"
	"testing"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

// TestFlowCountersUnitsSameBytesOnL2AndL3 (causes 5 and 6, flow counter
// audit, docs/testing/flow-counters-audit.md): the capture counts the
// captured frame length. On an Ethernet interface that includes the 14-byte
// MAC header; on a tunnel (wg0, tun0, ppp0) it does not, and conntrack and
// the nftables counters count the IP packet without it. The same 128-byte
// IPv4 datagram therefore counts 142 bytes on eth0, 128 on wg0 and 128 in
// the Sessions view, so one conversation shows three different sizes.
func TestFlowCountersUnitsSameBytesOnL2AndL3(t *testing.T) {
	ip := &layers.IPv4{Version: 4, IHL: 5, TTL: 64, Protocol: layers.IPProtocolUDP,
		SrcIP: net.ParseIP("10.0.0.1").To4(), DstIP: net.ParseIP("10.0.0.2").To4()}
	udp := &layers.UDP{SrcPort: 40000, DstPort: 53}
	_ = udp.SetNetworkLayerForChecksum(ip)
	payload := gopacket.Payload(make([]byte, 100))
	opts := gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}

	l3 := gopacket.NewSerializeBuffer()
	if err := gopacket.SerializeLayers(l3, opts, ip, udp, payload); err != nil {
		t.Fatal(err)
	}
	l2 := gopacket.NewSerializeBuffer()
	eth := &layers.Ethernet{SrcMAC: net.HardwareAddr{2, 0, 0, 0, 0, 1}, DstMAC: net.HardwareAddr{2, 0, 0, 0, 0, 2}, EthernetType: layers.EthernetTypeIPv4}
	if err := gopacket.SerializeLayers(l2, opts, eth, ip, udp, payload); err != nil {
		t.Fatal(err)
	}
	pkt := func(data []byte, first gopacket.Decoder) gopacket.Packet {
		p := gopacket.NewPacket(data, first, gopacket.Default)
		md := p.Metadata()
		md.CaptureLength, md.Length = len(data), len(data)
		return p
	}
	onEth := decode(pkt(l2.Bytes(), layers.LayerTypeEthernet), "eth0")
	onWG := decode(pkt(l3.Bytes(), rawIPDecoder{}), "wg0")
	if onEth == nil || onWG == nil {
		t.Fatalf("decode failed: eth=%v wg=%v", onEth, onWG)
	}
	const ipLen = 20 + 8 + 100
	if onEth.Bytes != ipLen || onWG.Bytes != ipLen {
		t.Errorf("one %d-byte IP datagram counts %d bytes on eth0 and %d on wg0; conntrack counts %d",
			ipLen, onEth.Bytes, onWG.Bytes, ipLen)
	}
}
