package ipfix

import (
	"net"
	"net/netip"
	"testing"
	"time"
)

// The collector decodes what an exporter sends, IPFIX and NetFlow v9: the
// exporter of this package is the other side.
func TestCollectorDecodesAnExporter(t *testing.T) {
	start := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	for _, proto := range []string{"ipfix", "netflow9"} {
		t.Run(proto, func(t *testing.T) {
			ln, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			ex, err := NewExporter(Config{Endpoint: ln.LocalAddr().String(), Protocol: proto, DomainID: 7})
			if err != nil {
				t.Fatal(err)
			}
			defer ex.Close()
			if err := ex.Export([]FlowRec{{SrcIP: net.IPv4(10, 1, 0, 10), DstIP: net.IPv4(20, 190, 151, 68), SrcPort: 50000, DstPort: 443,
				Proto: 6, Bytes: 12345, Packets: 17, Start: start, End: start.Add(30 * time.Second)}}); err != nil {
				t.Fatal(err)
			}
			buf := make([]byte, 65535)
			_ = ln.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, from, err := ln.ReadFromUDPAddrPort(buf)
			if err != nil {
				t.Fatal(err)
			}
			fs, err := Decode(buf[:n], from.Addr(), NewTemplates())
			if err != nil || len(fs) != 1 {
				t.Fatalf("%v %+v", err, fs)
			}
			f := fs[0]
			if f.Key.A.IP != "10.1.0.10" || f.Key.B.IP != "20.190.151.68" || f.Key.A.Port != 50000 || f.Key.B.Port != 443 || f.Key.Proto != "tcp" ||
				f.Bytes != 12345 || f.Packets != 17 || f.Attrs.Observer != "127.0.0.1" || f.Key.Iface != "exporter:127.0.0.1" {
				t.Fatalf("decoded %+v", f)
			}
			if proto == "ipfix" && (!f.FirstSeen.Equal(start) || !f.LastSeen.Equal(start.Add(30*time.Second))) {
				t.Errorf("times %v %v", f.FirstSeen, f.LastSeen)
			}
		})
	}
}

// Data before its template is skipped, not misread; a garbled message is
// an error.
func TestCollectorWithoutTemplate(t *testing.T) {
	exp := netip.MustParseAddr("192.0.2.9")
	msg := []byte{0, 10, 0, 24, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 8, 1, 2, 3, 4}
	if fs, err := Decode(msg, exp, NewTemplates()); err != nil || len(fs) != 0 {
		t.Fatalf("%v %+v", err, fs)
	}
	if _, err := Decode([]byte{0, 5, 0, 0}, exp, NewTemplates()); err == nil {
		t.Error("NetFlow v5 was taken")
	}
}
