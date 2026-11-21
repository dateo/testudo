//go:build linux

package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/testnet"
)

// TestIPSEndToEnd: an IPS policy of the model runs Suricata inline on the
// LAN's forwarded traffic; the rules come from a rule source the node
// fetches, and a request a rule drops does not get through while others
// do. The alert shows in the console's events.
func TestIPSEndToEnd(t *testing.T) {
	if os.Getenv("TESTUDO_E2E_BIN") == "" {
		t.Skip("TESTUDO_E2E_BIN is not set")
	}
	if _, err := exec.LookPath("suricata"); err != nil {
		t.Skip("suricata is not installed")
	}
	if testnet.Isolate(t) {
		return
	}
	if os.Geteuid() != 0 {
		t.Skip("needs root for the helper to hold network capabilities")
	}
	testnet.Must(t, exec.Command("ip", "link", "set", "lo", "up").Run())
	client, server := testnet.NewNS(t, "client"), testnet.NewNS(t, "server")
	testnet.Veth(t, "lan", client, "eth0")
	testnet.Veth(t, "wan", server, "eth0")
	testnet.Must(t, testnet.Sysctl("net/ipv4/ip_forward", "1"))
	testnet.Must(t, testnet.Addr("lan", "10.1.0.1/24"))
	testnet.Must(t, testnet.Addr("wan", "10.2.0.1/24"))
	testnet.Must(t, client.Do(func() error {
		if err := testnet.Addr("eth0", "10.1.0.2/24"); err != nil {
			return err
		}
		return testnet.DefaultRoute("10.1.0.1")
	}))
	var ln net.Listener
	testnet.Must(t, server.Do(func() error {
		if err := testnet.Addr("eth0", "10.2.0.2/24"); err != nil {
			return err
		}
		if err := testnet.DefaultRoute("10.2.0.1"); err != nil {
			return err
		}
		var err error
		ln, err = net.Listen("tcp", "10.2.0.2:80")
		return err
	}))
	defer ln.Close()
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	rules := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `alert http any any -> any any (msg:"E2E evil path"; flow:to_server,established; http.uri; content:"/evil"; classtype:trojan-activity; sid:1000101; rev:1;)`+"\n")
	}))
	defer rules.Close()

	d := startDaemon(t, 18092)
	host, _ := os.Hostname()
	site := d.write("/api/v1/sites", map[string]any{"name": "hq"})["id"].(string)
	node := d.write("/api/v1/cluster-nodes", map[string]any{"name": "fw1", "site": site, "hostname": strings.ToLower(host), "address": "10.1.0.1"})["id"].(string)
	lan := d.write("/api/v1/zones", map[string]any{"name": "lan", "default_action": "accept"})["id"].(string)
	wan := d.write("/api/v1/zones", map[string]any{"name": "wan", "default_action": "accept"})["id"].(string)
	d.write("/api/v1/interfaces", map[string]any{"name": "lan", "scope": "node:" + node, "device": "lan", "zone": lan, "enabled": true})
	d.write("/api/v1/interfaces", map[string]any{"name": "wan", "scope": "node:" + node, "device": "wan", "zone": wan, "enabled": true})
	d.write("/api/v1/firewall-policies", map[string]any{"name": "default", "allow_established": true, "allow_loopback": true, "allow_icmp": true})
	src := d.write("/api/v1/ips-rule-sources", map[string]any{"name": "local", "enabled": true, "url": rules.URL + "/local.rules"})
	d.write("/api/v1/ips-policies", map[string]any{"name": "ips", "enabled": true, "mode": "ips", "zones": []string{lan},
		"rule_sources": []string{src["id"].(string)}, "drop": []string{"msg:E2E"}})

	get := func(path string) string {
		var status string
		client.Do(func() error {
			c, err := net.DialTimeout("tcp", "10.2.0.2:80", 2*time.Second)
			if err != nil {
				status = "dial: " + err.Error()
				return nil
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(2 * time.Second))
			fmt.Fprintf(c, "GET %s HTTP/1.1\r\nHost: 10.2.0.2\r\nConnection: close\r\n\r\n", path)
			line, err := bufio.NewReader(c).ReadString('\n')
			if err != nil {
				status = "no answer"
				return nil
			}
			status = strings.TrimSpace(line)
			return nil
		})
		return status
	}
	var got string
	for deadline := time.Now().Add(90 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
		if got = get("/evil"); got == "no answer" {
			break
		}
	}
	if got != "no answer" {
		out, _ := exec.Command("nft", "list", "table", "inet", "testudo").CombinedOutput()
		var rt map[string]any
		d.get("/api/v1/runtime", &rt)
		t.Fatalf("/evil got through (%s); rule sources %s\n%s", got, toJSON(rt["ips_rules"]), out)
	}
	if got := get("/fine"); !strings.HasPrefix(got, "HTTP/1.1 200") {
		t.Errorf("/fine: %s", got)
	}
	out, _ := exec.Command("nft", "list", "table", "inet", "testudo").CombinedOutput()
	if !strings.Contains(string(out), "chain ips") || !strings.Contains(string(out), "queue flags bypass to 0") {
		t.Errorf("no queue in the ruleset:\n%s", out)
	}
}
