package nac

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
	"layeh.com/radius/rfc2866"
	"layeh.com/radius/rfc2869"
)

// fakeNAS answers CoA and Disconnect requests after checking both
// authenticators the way RFC 5176 says, independently of the sender.
func fakeNAS(t *testing.T, secret string, nak bool) (netip.AddrPort, chan *radius.Packet) {
	t.Helper()
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	got := make(chan *radius.Packet, 4)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, from, err := conn.ReadFrom(buf)
			if err != nil {
				return
			}
			raw := append([]byte(nil), buf[:n]...)
			// Request Authenticator: MD5(packet with zero authenticator + secret).
			check := append([]byte(nil), raw...)
			for i := 4; i < 20; i++ {
				check[i] = 0
			}
			h := md5.Sum(append(append([]byte(nil), check...), secret...))
			if !hmac.Equal(h[:], raw[4:20]) {
				continue // not signed with our secret: dropped unanswered, as a NAS does
			}
			// Message-Authenticator: HMAC-MD5 with the authenticator and
			// itself zeroed.
			off := maOffset(raw)
			if off < 0 {
				t.Errorf("no Message-Authenticator")
				continue
			}
			want := append([]byte(nil), raw[off:off+16]...)
			for i := off; i < off+16; i++ {
				check[i] = 0
			}
			m := hmac.New(md5.New, []byte(secret))
			m.Write(check)
			if !hmac.Equal(m.Sum(nil), want) {
				t.Errorf("bad Message-Authenticator")
				continue
			}
			p, err := radius.Parse(raw, []byte(secret))
			if err != nil {
				t.Error(err)
				continue
			}
			got <- p
			code := radius.CodeDisconnectACK
			if p.Code == radius.CodeCoARequest {
				code = radius.CodeCoAACK
			}
			if nak {
				code = radius.CodeDisconnectNAK
			}
			resp := p.Response(code)
			out, _ := resp.Encode()
			conn.WriteTo(out, from)
		}
	}()
	return netip.MustParseAddrPort(conn.LocalAddr().String()), got
}

func TestCoA(t *testing.T) {
	ap, got := fakeNAS(t, "coa-secret", false)
	ctx := context.Background()
	// Cisco: a CoA-Request with the re-authenticate command.
	res := CoA{To: ap.Addr(), Port: int(ap.Port()), Secret: "coa-secret", Vendor: "cisco", Action: CoAReauthenticate,
		MAC: "3c-7c-3f-12-aa-91", User: "LT-0391", Port_: "Gi1/0/13"}.Send(ctx)
	if !res.Ack || res.Sent != "CoA-Request" {
		t.Fatalf("cisco: %+v", res)
	}
	p := <-got
	if rfc2865.CallingStationID_GetString(p) != "3c-7c-3f-12-aa-91" || rfc2869.NASPortID_GetString(p) != "Gi1/0/13" ||
		!strings.Contains(string(p.Get(rfc2865.VendorSpecific_Type)), "subscriber:command=reauthenticate") {
		t.Errorf("cisco packet: %v", p.Attributes)
	}
	// Everyone else: a Disconnect-Request.
	res = CoA{To: ap.Addr(), Port: int(ap.Port()), Secret: "coa-secret", Vendor: "voss", Action: CoAReauthenticate, MAC: "aa:bb:cc:00:00:01"}.Send(ctx)
	if !res.Ack || res.Sent != "Disconnect-Request" {
		t.Fatalf("voss: %+v", res)
	}
	<-got
	// hostapd: a Disconnect-Request by the station and its session, no
	// user name (it knows the outer EAP identity only).
	res = CoA{To: ap.Addr(), Port: int(ap.Port()), Secret: "coa-secret", Vendor: "hostapd", Action: CoAReauthenticate,
		MAC: "aa-bb-cc-00-00-02", User: "ana", Port_: "x", SessionID: "5F3A"}.Send(ctx)
	if !res.Ack || res.Sent != "Disconnect-Request" {
		t.Fatalf("hostapd: %+v", res)
	}
	p = <-got
	if rfc2865.CallingStationID_GetString(p) != "aa-bb-cc-00-00-02" || rfc2866.AcctSessionID_GetString(p) != "5F3A" ||
		p.Get(rfc2865.UserName_Type) != nil || p.Get(rfc2869.NASPortID_Type) != nil {
		t.Errorf("hostapd packet: %v", p.Attributes)
	}
	// A wrong secret: the answer does not verify.
	res = CoA{To: ap.Addr(), Port: int(ap.Port()), Secret: "wrong-secret", Vendor: "voss", Action: CoADisconnect}.Send(ctx)
	if res.Ack || res.Error != "no answer" {
		t.Errorf("wrong secret: %+v", res)
	}
	// A NAK names itself.
	nap, _ := fakeNAS(t, "coa-secret", true)
	res = CoA{To: nap.Addr(), Port: int(nap.Port()), Secret: "coa-secret", Vendor: "exos", Action: CoADisconnect}.Send(ctx)
	if res.Ack || !strings.Contains(res.Error, "Disconnect-NAK") {
		t.Errorf("nak: %+v", res)
	}
}

// TestCoAAgainstFreeRADIUS: Testudo's FreeRADIUS build, set to require a
// Message-Authenticator, takes the requests as a NAS would.
func TestCoAAgainstFreeRADIUS(t *testing.T) {
	image := os.Getenv("TESTUDO_FREERADIUS_IMAGE")
	if image == "" {
		t.Skip("TESTUDO_FREERADIUS_IMAGE is not set")
	}
	dir := t.TempDir()
	files := map[string]string{
		"radiusd.conf": `prefix = /usr/lib/testudo/freeradius
libdir = ${prefix}/lib
confdir = /conf
logdir = /tmp
run_dir = /tmp
security {
	require_message_authenticator = yes
	limit_proxy_state = yes
}
client any {
	ipaddr = 0.0.0.0/0
	secret = coa-secret
	require_message_authenticator = yes
}
modules {
	always ok {
		rcode = ok
	}
}
server coa {
	listen {
		type = coa
		ipaddr = *
		port = 3799
	}
	recv-coa {
		ok
	}
	send-coa {
		ok
	}
}
`}
	for n, body := range files {
		os.WriteFile(filepath.Join(dir, n), []byte(body), 0o644)
	}
	name := fmt.Sprintf("testudo-coa-%d", time.Now().UnixNano())
	if out, err := exec.Command("docker", "run", "-d", "--rm", "--name", name, "-v", dir+":/conf:ro", image,
		"/usr/lib/testudo/freeradius/sbin/radiusd", "-X", "-d", "/conf").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	defer exec.Command("docker", "rm", "-f", name).Run()
	ipb, _ := exec.Command("docker", "inspect", "-f", "{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}", name).Output()
	ip := netip.MustParseAddr(strings.TrimSpace(string(ipb)))
	var res CoAResult
	for i := 0; i < 20; i++ {
		time.Sleep(300 * time.Millisecond)
		res = CoA{To: ip, Secret: "coa-secret", Vendor: "voss", Action: CoADisconnect, MAC: "aa:bb:cc:00:00:01", User: "x"}.Send(context.Background())
		if res.Ack {
			break
		}
	}
	if !res.Ack {
		logs, _ := exec.Command("docker", "logs", name).CombinedOutput()
		t.Fatalf("Disconnect-Request not acknowledged: %+v\n%s", res, logs)
	}
	res = CoA{To: ip, Secret: "coa-secret", Vendor: "cisco", Action: CoAReauthenticate, MAC: "aa:bb:cc:00:00:01", User: "x"}.Send(context.Background())
	if !res.Ack {
		logs, _ := exec.Command("docker", "logs", name).CombinedOutput()
		t.Fatalf("CoA-Request not acknowledged: %+v\n%s", res, logs)
	}
}
