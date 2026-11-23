package resolv

import (
	"context"
	"encoding/binary"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

func TestParseUpstream(t *testing.T) {
	for in, want := range map[string]Upstream{
		"9.9.9.9":               {Port: 53},
		"9.9.9.9@5353":          {Port: 5353},
		"9.9.9.9#dns.quad9.net": {Port: 853, TLSName: "dns.quad9.net"},
		"2001:db8::53@54":       {Port: 54},
	} {
		u, err := ParseUpstream(in)
		if err != nil || u.Port != want.Port || u.TLSName != want.TLSName {
			t.Errorf("%s: %+v %v", in, u, err)
		}
		if u.String() != in {
			t.Errorf("%s written back as %s", in, u)
		}
	}
	for _, bad := range []string{"dns.example", "9.9.9.9@0", "9.9.9.9@x"} {
		if _, err := ParseUpstream(bad); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}

func write(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFilesOfTheSystem(t *testing.T) {
	s, d := ResolvConf(write(t, "resolv.conf", "# by dhclient\nnameserver 192.0.2.53\nnameserver 192.0.2.54\nsearch corp.example lab.example\noptions edns0\n"))
	if len(s) != 2 || s[1] != "192.0.2.54" || len(d) != 2 || d[0] != "corp.example" {
		t.Fatalf("resolv.conf: %v %v", s, d)
	}
	srv, from := OSTimeSources([]string{"/nonexistent", write(t, "chrony.conf", "pool 2.debian.pool.ntp.org iburst\n# server old.example\nserver ntp1.example\n")})
	if len(srv) != 2 || srv[0] != "2.debian.pool.ntp.org" || from == "" {
		t.Fatalf("chrony: %v %s", srv, from)
	}
	srv, _ = OSTimeSources([]string{write(t, "timesyncd.conf", "[Time]\nNTP=a.example b.example\n")})
	if len(srv) != 2 {
		t.Fatalf("timesyncd: %v", srv)
	}
	srv, from = OSTimeSources([]string{write(t, "timesyncd.conf", "[Time]\n#NTP=\n#FallbackNTP=ntp.ubuntu.com\n")})
	if len(srv) != 1 || srv[0] != "ntp.ubuntu.com" || !strings.HasSuffix(from, "its fallback") {
		t.Fatalf("timesyncd fallback: %v %s", srv, from)
	}
	if _, d := ResolvConf(write(t, "resolv.conf", "nameserver 127.0.0.53\nsearch .\n")); len(d) != 0 {
		t.Fatalf("search .: %v", d)
	}
}

// A resolver built from upstreams asks them, not the system.
func TestNewAsksTheUpstream(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	go func() {
		buf := make([]byte, 512)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			var p dnsmessage.Parser
			h, err := p.Start(buf[:n])
			if err != nil {
				continue
			}
			q, err := p.Question()
			if err != nil {
				continue
			}
			b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: h.ID, Response: true, Authoritative: true})
			_ = b.StartQuestions()
			_ = b.Question(q)
			_ = b.StartAnswers()
			if q.Type == dnsmessage.TypeA {
				_ = b.AResource(dnsmessage.ResourceHeader{Name: q.Name, Class: dnsmessage.ClassINET, TTL: 60}, dnsmessage.AResource{A: [4]byte{192, 0, 2, 7}})
			}
			out, _ := b.Finish()
			_, _ = pc.WriteTo(out, from)
		}
	}()
	u, _ := ParseUpstream(pc.LocalAddr().(*net.UDPAddr).IP.String() + "@" + strconv.Itoa(pc.LocalAddr().(*net.UDPAddr).Port))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ips, err := New([]Upstream{u}).LookupIP(ctx, "ip4", "only.here.example")
	if err != nil || len(ips) != 1 || ips[0].String() != "192.0.2.7" {
		t.Fatalf("%v %v", ips, err)
	}
}

// SNTP reads the offset from a server that is two seconds ahead.
func TestSNTP(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	go func() {
		buf := make([]byte, 48)
		n, from, err := pc.ReadFrom(buf)
		if err != nil || n < 48 {
			return
		}
		ahead := time.Now().Add(2 * time.Second)
		resp := make([]byte, 48)
		resp[0], resp[1] = 0x24, 2
		copy(resp[24:32], buf[40:48])
		binary.BigEndian.PutUint64(resp[32:], toNTP(ahead))
		binary.BigEndian.PutUint64(resp[40:], toNTP(ahead))
		_, _ = pc.WriteTo(resp, from)
	}()
	c, err := SNTP(context.Background(), pc.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	if c.Stratum != 2 || c.Offset < 1900*time.Millisecond || c.Offset > 2100*time.Millisecond {
		t.Fatalf("%+v", c)
	}
}
