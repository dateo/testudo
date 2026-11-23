package engine

import (
	"context"
	"net"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// fakeDNS answers A and AAAA for one name with the given TTL.
func fakeDNS(t *testing.T, name string, ttl uint32) string {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	go func() {
		buf := make([]byte, 1500)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			var q dnsmessage.Message
			if q.Unpack(buf[:n]) != nil || len(q.Questions) != 1 {
				continue
			}
			r := dnsmessage.Message{Header: dnsmessage.Header{ID: q.ID, Response: true}, Questions: q.Questions}
			qq := q.Questions[0]
			if qq.Name.String() == name {
				h := dnsmessage.ResourceHeader{Name: qq.Name, Class: dnsmessage.ClassINET, TTL: ttl}
				switch qq.Type {
				case dnsmessage.TypeA:
					h.Type = dnsmessage.TypeA
					r.Answers = append(r.Answers, dnsmessage.Resource{Header: h, Body: &dnsmessage.AResource{A: [4]byte{198, 51, 100, 7}}})
				case dnsmessage.TypeAAAA:
					h.Type = dnsmessage.TypeAAAA
					r.Answers = append(r.Answers, dnsmessage.Resource{Header: h, Body: &dnsmessage.AAAAResource{AAAA: [16]byte{0x20, 0x01, 0x0d, 0xb8, 15: 7}}})
				}
			} else {
				r.RCode = dnsmessage.RCodeNameError
			}
			b, _ := r.Pack()
			_, _ = pc.WriteTo(b, from)
		}
	}()
	return pc.LocalAddr().String()
}

func TestLookupWithTTL(t *testing.T) {
	ctx := context.Background()
	srv := fakeDNS(t, "mirror.example.org.", 120)
	addrs, ttl, err := lookupWithTTL(ctx, srv, "mirror.example.org", nil)
	if err != nil || len(addrs) != 2 || addrs[0] != "198.51.100.7" || addrs[1] != "2001:db8::7" || ttl != 120*time.Second {
		t.Fatalf("answer: %v %v %v", addrs, ttl, err)
	}
	// A TTL below the floor is raised to it.
	short := fakeDNS(t, "short.example.org.", 2)
	if _, ttl, _ := lookupWithTTL(ctx, short, "short.example.org", nil); ttl != hostNameMinTTL {
		t.Errorf("short TTL: %v", ttl)
	}
	if _, _, err := lookupWithTTL(ctx, srv, "nowhere.example.org", nil); err == nil {
		t.Error("a name that does not exist resolved")
	}
}
