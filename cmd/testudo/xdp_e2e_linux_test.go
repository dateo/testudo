//go:build linux

package main

import (
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/testnet"
)

// TestEarlyDropEndToEnd: an early-drop filter of the model drops a listed
// network and a listed port on an uplink before the packet filter;
// another source and port still connect, and the console reports the
// drops by reason.
func TestEarlyDropEndToEnd(t *testing.T) {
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
	peer := testnet.NewNS(t, "peer")
	testnet.Veth(t, "wan0", peer, "eth0")
	testnet.Must(t, testnet.Addr("wan0", "10.4.0.1/24"))
	testnet.Must(t, peer.Do(func() error {
		for _, a := range []string{"10.4.0.2/24", "10.4.0.66/24"} {
			if err := testnet.Addr("eth0", a); err != nil {
				return err
			}
		}
		return nil
	}))
	for _, port := range []string{"7100", "7101"} {
		ln, err := net.Listen("tcp", "10.4.0.1:"+port)
		testnet.Must(t, err)
		defer ln.Close()
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				c.Close()
			}
		}()
	}
	connectTo := func(from, port string) bool {
		ok := false
		peer.Do(func() error {
			d := net.Dialer{Timeout: 500 * time.Millisecond, LocalAddr: &net.TCPAddr{IP: net.ParseIP(from)}}
			if c, err := d.Dial("tcp", "10.4.0.1:"+port); err == nil {
				c.Close()
				ok = true
			}
			return nil
		})
		return ok
	}
	connect := func(from string) bool { return connectTo(from, "7100") }

	d := startDaemon(t, 18093)
	bad := d.write("/api/v1/aliases", map[string]any{"name": "flooders", "type": "network", "entries": []string{"10.4.0.64/30", "203.0.113.0/24"}})
	d.write("/api/v1/xdp-filters", map[string]any{"name": "uplink", "enabled": true, "interfaces": []string{"wan0"},
		"aliases": []string{bad["id"].(string)}, "tcp_ports": []string{"7101"}})
	var dropped bool
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline) && !dropped; time.Sleep(200 * time.Millisecond) {
		dropped = !connect("10.4.0.66")
	}
	if !dropped {
		var rt map[string]any
		d.get("/api/v1/runtime", &rt)
		t.Fatalf("the listed network still connects; runtime %s", toJSON(rt["xdp"]))
	}
	if !connect("10.4.0.2") {
		t.Error("an unlisted source was dropped")
	}
	if connectTo("10.4.0.2", "7101") {
		t.Error("the listed port connects")
	}
	var rt map[string]any
	d.get("/api/v1/runtime", &rt)
	if s := toJSON(rt["xdp"]); !strings.Contains(s, `"wan0"`) || !strings.Contains(s, `"networks":2`) || strings.Contains(s, `"dropped":0`) ||
		!strings.Contains(s, `"ports":1,`) || strings.Contains(s, `"ports":0,"syn"`) {
		t.Errorf("runtime xdp: %s", s)
	}
}
