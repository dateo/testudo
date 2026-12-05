//go:build linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/tls"
	"encoding/json"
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

	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
	"layeh.com/radius/rfc2869"

	"github.com/dateo/testudo/internal/testnet"
)

// TestNACPortalEndToEnd: network access and the captive portal with
// Testudo's FreeRADIUS. An unknown device's MAB request puts it in
// registration; signing in at the portal registers its endpoint, and its
// next request gets the registered devices' role. In quarantine the portal
// shows it why and what to do instead of a sign-in, refuses a sign-in,
// takes one request for a check (an entry in Logs › Network access), and
// its next request gets the quarantine VLAN.
func TestNACPortalEndToEnd(t *testing.T) {
	if os.Getenv("TESTUDO_E2E_BIN") == "" {
		t.Skip("TESTUDO_E2E_BIN is not set")
	}
	if testnet.Isolate(t) {
		return
	}
	if os.Geteuid() != 0 {
		t.Skip("needs root for the helper to hold network capabilities")
	}
	if _, err := os.Stat("/usr/lib/testudo/freeradius/sbin/radiusd"); err != nil {
		t.Fatal("testudo-freeradius is not installed: rebuild the netns image (scripts/netns-image/build.sh)")
	}
	testnet.Must(t, exec.Command("ip", "link", "set", "lo", "up").Run())
	guest := testnet.NewNS(t, "guest")
	testnet.Veth(t, "guest", guest, "eth0")
	testnet.Must(t, testnet.Addr("guest", "10.5.0.1/24"))
	var mac string
	testnet.Must(t, guest.Do(func() error {
		if err := testnet.Addr("eth0", "10.5.0.2/24"); err != nil {
			return err
		}
		ifc, err := net.InterfaceByName("eth0")
		if err == nil {
			mac = ifc.HardwareAddr.String()
		}
		return err
	}))

	d := startDaemon(t, 18096)
	host, _ := os.Hostname()
	site := d.write("/api/v1/sites", map[string]any{"name": "hq"})["id"].(string)
	node := d.write("/api/v1/cluster-nodes", map[string]any{"name": "fw1", "site": site, "hostname": strings.ToLower(host), "address": "10.5.0.1"})["id"].(string)
	gz := d.write("/api/v1/zones", map[string]any{"name": "guest", "default_action": "drop"})["id"].(string)
	qz := d.write("/api/v1/zones", map[string]any{"name": "quarantine", "default_action": "drop"})["id"].(string)
	cz := d.write("/api/v1/zones", map[string]any{"name": "corp", "default_action": "drop"})["id"].(string)
	d.write("/api/v1/interfaces", map[string]any{"name": "guest", "scope": "node:" + node, "device": "guest", "zone": gz, "enabled": true})
	d.write("/api/v1/firewall-policies", map[string]any{"name": "default", "default_deny": true, "allow_established": true, "allow_loopback": true, "allow_icmp": true})
	d.write("/api/v1/captive-portals", map[string]any{"name": "lobby", "enabled": true, "zones": []string{gz, qz},
		"methods": []string{"vouchers"}, "port": 8008, "title": "Lobby Wi-Fi", "remediation": "Run the virus scanner from the IT page, then ask for a check."})
	var portals []map[string]any
	d.get("/api/v1/captive-portals", &portals)
	portal := portals[0]
	batch := d.write("/api/v1/voucher-batches", map[string]any{"name": "today", "enabled": true, "portal": portal["id"], "count": 1, "duration": "2h"})["id"].(string)
	var codes []map[string]any
	d.get("/api/v1/voucher-batches/"+batch+"/codes", &codes)

	secret := d.write("/api/v1/credentials", map[string]any{"name": "switches", "type": "psk", "value": "switch-secret-01"})["id"]
	d.write("/api/v1/radius-clients", map[string]any{"name": "sw1", "enabled": true, "addresses": []string{"127.0.0.0/8"}, "secret": secret, "vendor": "generic"})
	corp := d.write("/api/v1/nac-roles", map[string]any{"name": "Corporate", "zone": cz, "vlans": []map[string]any{{"vid": 20}}})["id"]
	d.write("/api/v1/nac-roles", map[string]any{"name": "Registration", "zone": gz, "vlans": []map[string]any{{"vid": 900}}, "builtin": "registration"})
	d.write("/api/v1/nac-roles", map[string]any{"name": "Quarantine", "zone": qz, "vlans": []map[string]any{{"vid": 999}}, "builtin": "quarantine"})
	d.write("/api/v1/nac-settings", map[string]any{"name": "hq", "enabled": true, "mab": true})
	d.write("/api/v1/nac-scopes", map[string]any{"name": "hq", "applies": "site", "mode": "enforce", "site": site})
	d.write("/api/v1/nac-policies", map[string]any{"name": "quarantined", "enabled": true, "sequence": 1, "when": map[string]any{"endpoint_state": "quarantined"}, "result": "quarantine"})
	d.write("/api/v1/nac-policies", map[string]any{"name": "registered", "enabled": true, "sequence": 2, "when": map[string]any{"endpoint_state": "registered"}, "result": "role", "role": corp})
	d.write("/api/v1/nac-policies", map[string]any{"name": "others", "enabled": true, "sequence": 9, "result": "registration"})

	// mab asks FreeRADIUS for the guest's MAC (a switch's MAB request,
	// signed with a Message-Authenticator) and returns the VLAN it gets.
	mab := func() string {
		t.Helper()
		user := strings.ReplaceAll(mac, ":", "")
		for i := 0; i < 100; i++ { // FreeRADIUS starts with the apply
			p := radius.New(radius.CodeAccessRequest, []byte("switch-secret-01"))
			rfc2865.UserName_SetString(p, user)
			rfc2865.UserPassword_SetString(p, user)
			rfc2865.CallingStationID_SetString(p, strings.ToUpper(strings.ReplaceAll(mac, ":", "-")))
			rfc2865.ServiceType_Set(p, rfc2865.ServiceType_Value_CallCheck)
			rfc2869.NASPortID_SetString(p, "1:5")
			p.Add(80, make([]byte, 16))
			raw, err := p.Encode()
			testnet.Must(t, err)
			h := hmac.New(md5.New, []byte("switch-secret-01"))
			h.Write(raw)
			p.Set(80, h.Sum(nil))
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			res, err := radius.Exchange(ctx, p, "127.0.0.1:1812")
			cancel()
			if err != nil {
				time.Sleep(200 * time.Millisecond)
				continue
			}
			if res.Code != radius.CodeAccessAccept {
				return res.Code.String()
			}
			v := res.Get(81) // Tunnel-Private-Group-Id, maybe with a tag
			if len(v) > 0 && v[0] < 0x20 {
				v = v[1:]
			}
			return string(v)
		}
		t.Fatal("FreeRADIUS does not answer")
		return ""
	}
	waitVLAN := func(what, want string) {
		t.Helper()
		got := ""
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(500 * time.Millisecond) {
			if got = mab(); got == want {
				return
			}
		}
		t.Fatalf("%s: VLAN %q, want %s", what, got, want)
	}
	// page does a request from the guest to the portal.
	page := func(method, path string, form url.Values) string {
		t.Helper()
		var out string
		guest.Do(func() error {
			dl := net.Dialer{Timeout: 2 * time.Second}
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
			req, _ := http.NewRequest(method, "https://10.5.0.1:8009"+path, strings.NewReader(form.Encode()))
			if method == "POST" {
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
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
	endpoint := func() map[string]any {
		var eps []map[string]any
		d.get("/api/v1/nac-endpoints", &eps)
		for _, e := range eps {
			if e["mac"] == mac {
				return e
			}
		}
		return nil
	}

	// Unknown: registration.
	waitVLAN("an unknown device", "900")
	// The guest opens the portal (its address and MAC are then known) and
	// signs in: its endpoint is registered.
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(500 * time.Millisecond) {
		if strings.Contains(page("GET", "/", nil), "Lobby Wi-Fi") {
			break
		}
	}
	if p := page("POST", "/portal/voucher", url.Values{"code": {codes[0]["code"].(string)}}); !strings.Contains(p, "online") {
		t.Fatalf("the voucher:\n%s", p)
	}
	var ep map[string]any
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		if ep = endpoint(); ep != nil && ep["registered_by"] != nil {
			break
		}
	}
	if ep == nil || !strings.HasPrefix(fmt.Sprint(ep["registered_by"]), "voucher:") {
		t.Fatalf("signing in did not register the endpoint: %v", ep)
	}
	waitVLAN("a registered device", "20")

	// Quarantine.
	ep["quarantined"], ep["quarantine_reason"] = true, "malware found by the scanner"
	js, _ := json.Marshal(ep)
	req, _ := http.NewRequest("PUT", d.base+"/api/v1/nac-endpoints/"+ep["id"].(string), bytes.NewReader(js))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("If-Match", fmt.Sprintf(`"%v"`, ep["version"]))
	res, err := d.hc.Do(req)
	testnet.Must(t, err)
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("quarantine: %d %s", res.StatusCode, raw)
	}
	if r2, err := d.hc.Post(d.base+"/api/v1/apply/confirm", "", nil); err == nil {
		r2.Body.Close()
	}
	var got string
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(300 * time.Millisecond) {
		if got = page("GET", "/", nil); strings.Contains(got, "This device is in quarantine") {
			break
		}
	}
	for _, want := range []string{"This device is in quarantine", "malware found by the scanner", mac, "Run the virus scanner", "Ask for a check"} {
		if !strings.Contains(got, want) {
			t.Errorf("the quarantine page lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "/portal/voucher") {
		t.Error("the quarantine page offers a sign-in")
	}
	if p := page("POST", "/portal/voucher", url.Values{"code": {codes[0]["code"].(string)}}); !strings.Contains(p, "cannot go online here") {
		t.Errorf("a sign-in in quarantine:\n%s", p)
	}
	if p := page("POST", "/portal/check", nil); !strings.Contains(p, "The IT team has your request") {
		t.Errorf("asking for a check:\n%s", p)
	}
	if p := page("POST", "/portal/check", nil); !strings.Contains(p, "already with the IT team") {
		t.Errorf("asking again at once:\n%s", p)
	}
	var logs struct {
		Records []map[string]any `json:"records"`
	}
	found := 0
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline) && found == 0; time.Sleep(300 * time.Millisecond) {
		d.get("/api/v1/logs?category=nac", &logs)
		for _, r := range logs.Records {
			if strings.Contains(fmt.Sprint(r["message"]), "asks for a check") {
				found++
			}
		}
	}
	if found != 1 {
		t.Errorf("%d log entries for the request, want 1: %v", found, logs.Records)
	}
	waitVLAN("a quarantined device", "999")
}
