//go:build linux

package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/testnet"
)

// TestCaptivePortalEndToEnd: a guest on a portal's zone reaches nothing
// but the portal, whose page its web requests are sent to; with a voucher
// of the model it gets through, and only its own address does. Signing out
// holds it again.
func TestCaptivePortalEndToEnd(t *testing.T) {
	if os.Getenv("TESTUDO_E2E_BIN") == "" {
		t.Skip("TESTUDO_E2E_BIN is not set")
	}
	if testnet.Isolate(t) {
		return
	}
	if os.Geteuid() != 0 {
		t.Skip("needs root for the helper to hold network capabilities")
	}
	testnet.Must(t, exec.Command("ip", "link", "set", "lo", "up").Run())
	guest, server := testnet.NewNS(t, "guest"), testnet.NewNS(t, "server")
	testnet.Veth(t, "guest", guest, "eth0")
	testnet.Veth(t, "wan", server, "eth0")
	testnet.Must(t, testnet.Sysctl("net/ipv4/ip_forward", "1"))
	testnet.Must(t, testnet.Addr("guest", "10.5.0.1/24"))
	testnet.Must(t, testnet.Addr("wan", "10.6.0.1/24"))
	testnet.Must(t, guest.Do(func() error {
		for _, a := range []string{"10.5.0.2/24", "10.5.0.3/24"} {
			if err := testnet.Addr("eth0", a); err != nil {
				return err
			}
		}
		return testnet.DefaultRoute("10.5.0.1")
	}))
	var ln net.Listener
	testnet.Must(t, server.Do(func() error {
		if err := testnet.Addr("eth0", "10.6.0.2/24"); err != nil {
			return err
		}
		if err := testnet.DefaultRoute("10.6.0.1"); err != nil {
			return err
		}
		var err error
		ln, err = net.Listen("tcp", "10.6.0.2:80")
		return err
	}))
	defer ln.Close()
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "the internet") }))

	d := startDaemon(t, 18094)
	host, _ := os.Hostname()
	site := d.write("/api/v1/sites", map[string]any{"name": "hq"})["id"].(string)
	node := d.write("/api/v1/cluster-nodes", map[string]any{"name": "fw1", "site": site, "hostname": strings.ToLower(host), "address": "10.5.0.1"})["id"].(string)
	gz := d.write("/api/v1/zones", map[string]any{"name": "guest", "default_action": "drop"})["id"].(string)
	wan := d.write("/api/v1/zones", map[string]any{"name": "wan", "default_action": "drop"})["id"].(string)
	d.write("/api/v1/interfaces", map[string]any{"name": "guest", "scope": "node:" + node, "device": "guest", "zone": gz, "enabled": true})
	d.write("/api/v1/interfaces", map[string]any{"name": "wan", "scope": "node:" + node, "device": "wan", "zone": wan, "enabled": true})
	d.write("/api/v1/firewall-policies", map[string]any{"name": "default", "default_deny": true, "allow_established": true, "allow_loopback": true, "allow_icmp": true})
	d.write("/api/v1/filter-rules", map[string]any{"name": "guests-out", "enabled": true, "action": "accept", "direction": "forward",
		"source_zone": gz, "destination_zone": wan, "protocol": "any"})
	portal := d.write("/api/v1/captive-portals", map[string]any{"name": "lobby", "enabled": true, "zones": []string{gz},
		"methods": []string{"vouchers"}, "port": 8008, "title": "Lobby Wi-Fi"})["id"].(string)
	batch := d.write("/api/v1/voucher-batches", map[string]any{"name": "today", "enabled": true, "portal": portal, "count": 3, "duration": "2h"})["id"].(string)
	var codes []map[string]any
	d.get("/api/v1/voucher-batches/"+batch+"/codes", &codes)
	if len(codes) != 3 {
		t.Fatalf("codes: %v", codes)
	}

	// from does a request from the guest's address src: "GET path" to the
	// server through the router, or a raw TCP connect.
	web := func(src string) string {
		var out string
		guest.Do(func() error {
			dl := net.Dialer{Timeout: 2 * time.Second, LocalAddr: &net.TCPAddr{IP: net.ParseIP(src)}}
			c, err := dl.Dial("tcp", "10.6.0.2:80")
			if err != nil {
				out = "dial: " + err.Error()
				return nil
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(3 * time.Second))
			fmt.Fprintf(c, "GET / HTTP/1.1\r\nHost: 10.6.0.2\r\nConnection: close\r\n\r\n")
			b, _ := io.ReadAll(bufio.NewReader(c))
			out = string(b)
			return nil
		})
		return out
	}
	post := func(src, path string, form url.Values) string {
		var out string
		guest.Do(func() error {
			// Dialled here, in the guest's namespace; the request goes over
			// that connection.
			dl := net.Dialer{Timeout: 2 * time.Second, LocalAddr: &net.TCPAddr{IP: net.ParseIP(src)}}
			raw, err := dl.Dial("tcp", "10.5.0.1:8009")
			if err != nil {
				out = err.Error()
				return nil
			}
			defer raw.Close()
			// The page is on HTTPS (ADR 0038), with the local authority's
			// certificate, which this test does not trust.
			c := tls.Client(raw, &tls.Config{InsecureSkipVerify: true}) //nolint:gosec // the test's own portal
			c.SetDeadline(time.Now().Add(5 * time.Second))
			req, _ := http.NewRequest("POST", "https://10.5.0.1:8009"+path, strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Close = true
			if err := req.Write(c); err != nil {
				out = err.Error()
				return nil
			}
			res, err := http.ReadResponse(bufio.NewReader(c), req)
			if err != nil {
				out = err.Error()
				return nil
			}
			b, _ := io.ReadAll(res.Body)
			res.Body.Close()
			out = string(b)
			return nil
		})
		return out
	}
	// Held at the portal: the web request is answered by the portal.
	var got string
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(500 * time.Millisecond) {
		if got = web("10.5.0.2"); strings.Contains(got, "Location: https://10.5.0.1:8009/") || strings.Contains(got, "Lobby Wi-Fi") {
			break
		}
	}
	if !strings.Contains(got, "https://10.5.0.1:8009/") && !strings.Contains(got, "Lobby Wi-Fi") {
		t.Fatalf("a guest's web request was not sent to the portal:\n%s", got)
	}
	if page := post("10.5.0.2", "/portal/voucher", url.Values{"code": {"ABCDE-FGHJK"}}); !strings.Contains(page, "does not work") {
		t.Errorf("a wrong code:\n%s", page)
	}
	if page := post("10.5.0.2", "/portal/voucher", url.Values{"code": {codes[0]["code"].(string)}}); !strings.Contains(page, "online") {
		t.Fatalf("the voucher:\n%s", page)
	}
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(500 * time.Millisecond) {
		if got = web("10.5.0.2"); strings.Contains(got, "the internet") {
			break
		}
	}
	if !strings.Contains(got, "the internet") {
		t.Fatalf("the signed-in guest does not get through:\n%s", got)
	}
	// Another device of the network is still held.
	if other := web("10.5.0.3"); strings.Contains(other, "the internet") {
		t.Error("an address that did not sign in got through")
	}
	// The same code on a second device: one device per code.
	if page := post("10.5.0.3", "/portal/voucher", url.Values{"code": {codes[0]["code"].(string)}}); !strings.Contains(page, "in use on 1 devices") {
		t.Errorf("a code on a second device:\n%s", page)
	}
	// Signing out holds the guest again.
	post("10.5.0.2", "/portal/logout", nil)
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(500 * time.Millisecond) {
		if got = web("10.5.0.2"); !strings.Contains(got, "the internet") {
			break
		}
	}
	if strings.Contains(got, "the internet") {
		t.Error("a signed-out guest still gets through")
	}
}
