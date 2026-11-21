//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
	"layeh.com/radius/rfc2866"

	"github.com/noahzmr/testudo/internal/testnet"
)

// TestLANIdentityEndToEnd: a switch reports sessions over RADIUS
// accounting; the identity alias of a rule fills with the addresses of the
// users it names, directly or through a group, and empties when the
// sessions stop. A WireGuard peer's user is in it too.
func TestLANIdentityEndToEnd(t *testing.T) {
	bin := os.Getenv("TESTUDO_E2E_BIN")
	if bin == "" {
		t.Skip("TESTUDO_E2E_BIN is not set")
	}
	if testnet.Isolate(t) {
		return
	}
	if os.Geteuid() != 0 {
		t.Skip("needs root for the helper to hold network capabilities")
	}
	testnet.Must(t, exec.Command("ip", "link", "set", "lo", "up").Run())
	dir := t.TempDir()
	var stderr bytes.Buffer
	cmd := exec.Command(bin, "web", "--listen", "127.0.0.1:18089", "--storage", dir, "--db", filepath.Join(dir, "testudo.db"),
		"--allow-netops-write")
	cmd.Env = append(os.Environ(), "HOME="+dir)
	cmd.Stderr = &stderr
	testnet.Must(t, cmd.Start())
	defer func() {
		cmd.Process.Signal(os.Interrupt)
		cmd.Wait()
		if t.Failed() {
			t.Logf("daemon stderr:\n%s", stderr.String())
		}
	}()
	const base = "http://127.0.0.1:18089"
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar, Timeout: 30 * time.Second}
	var pw string
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline) && pw == ""; time.Sleep(100 * time.Millisecond) {
		if m := regexp.MustCompile(`password: (\S+)`).FindStringSubmatch(stderr.String()); m != nil {
			if c, err := net.DialTimeout("tcp", "127.0.0.1:18089", time.Second); err == nil {
				c.Close()
				pw = m[1]
			}
		}
	}
	if pw == "" {
		t.Fatal("the daemon did not come up")
	}
	res, err := hc.PostForm(base+"/login", url.Values{"username": {"testudo"}, "password": {pw}})
	testnet.Must(t, err)
	res.Body.Close()
	write := func(path string, body any) map[string]any {
		t.Helper()
		js, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", base+path, bytes.NewReader(js))
		req.Header.Set("Content-Type", "application/json")
		res, err := hc.Do(req)
		testnet.Must(t, err)
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 201 {
			t.Fatalf("POST %s: %d %s", path, res.StatusCode, raw)
		}
		var out map[string]any
		json.Unmarshal(raw, &out)
		creq, _ := http.NewRequest("POST", base+"/api/v1/apply/confirm", nil)
		if r2, err := hc.Do(creq); err == nil {
			r2.Body.Close()
		}
		return out
	}
	write("/api/v1/firewall-policies", map[string]any{"name": "default", "default_deny": true, "allow_established": true,
		"allow_loopback": true, "allow_icmp": true})
	write("/api/v1/groups", map[string]any{"name": "ops", "claim": "ops"})
	carol := write("/api/v1/users", map[string]any{"name": "carol", "username": "carol", "source": "local"})
	host, _ := os.Hostname()
	site := write("/api/v1/sites", map[string]any{"name": "hq"})["id"].(string)
	node := write("/api/v1/cluster-nodes", map[string]any{"name": "fw1", "site": site, "hostname": strings.ToLower(host), "address": "192.0.2.1"})["id"].(string)
	vpn := write("/api/v1/zones", map[string]any{"name": "vpn", "default_action": "drop"})["id"].(string)
	key := write("/api/v1/wg/tunnel-key", nil)
	tunnel := write("/api/v1/wg-tunnels", map[string]any{"name": "wg0", "scope": "node:" + node, "enabled": true, "device": "wg0",
		"mode": "road_warrior", "listen_port": 51820, "addresses": []string{"10.8.0.1/24"}, "public_key": key["public_key"],
		"key_ref": key["key_ref"], "zone": vpn, "endpoint": "192.0.2.1:51820"})
	write("/api/v1/wg-peers", map[string]any{"name": "carol-laptop", "enabled": true, "tunnel": tunnel["id"],
		"public_key": "xTIBA5rboUvnH4htodjb6e697QjLERt1NAB4mZqp8Dg=", "allowed_ips": []string{"10.8.0.2/32"}, "user": carol["id"]})
	alias := write("/api/v1/aliases", map[string]any{"name": "admins", "type": "identity", "entries": []string{"alice", "carol", "group:ops"}})
	write("/api/v1/filter-rules", map[string]any{"name": "admins-ssh", "enabled": true, "action": "accept", "direction": "forward",
		"protocol": "tcp", "source": []string{alias["id"].(string)}, "ports": []string{"22"}})
	write("/api/v1/radius-accounting", map[string]any{"name": "switches", "enabled": true, "listen": "127.0.0.1:11813",
		"clients": []string{"127.0.0.0/8"}, "secret": "acct-secret", "group_attribute": "Filter-Id"})

	report := func(status rfc2866.AcctStatusType, user, ip string, groups ...string) {
		t.Helper()
		p := radius.New(radius.CodeAccountingRequest, []byte("acct-secret"))
		rfc2866.AcctStatusType_Set(p, status)
		rfc2865.UserName_SetString(p, user)
		rfc2865.NASIdentifier_SetString(p, "sw1")
		rfc2865.FramedIPAddress_Set(p, net.ParseIP(ip))
		for _, g := range groups {
			rfc2865.FilterID_AddString(p, g)
		}
		var err error
		for i := 0; i < 50; i++ { // the listener starts with the apply
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			_, err = radius.Exchange(ctx, p, "127.0.0.1:11813")
			cancel()
			if err == nil {
				return
			}
		}
		t.Fatalf("accounting: %v", err)
	}
	set := regexp.MustCompile(`set a4_admins_\w+ \{[^}]*?(elements = \{([^}]*)\})?\s*\}`)
	waitFor := func(want []string, not []string) {
		t.Helper()
		var got string
		for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
			out, err := exec.Command("nft", "list", "table", "inet", "testudo").CombinedOutput()
			testnet.Must(t, err)
			m := set.FindStringSubmatch(string(out))
			if m == nil {
				got = string(out)
				continue
			}
			got = m[2]
			ok := true
			for _, w := range want {
				ok = ok && strings.Contains(got, w)
			}
			for _, n := range not {
				ok = ok && !strings.Contains(got, n)
			}
			if ok {
				return
			}
		}
		t.Fatalf("the admins set holds %q, want %v and not %v", got, want, not)
	}
	// carol is a peer's user from the start; dave is no admin.
	report(rfc2866.AcctStatusType_Value_Start, `CORP\alice`, "10.0.0.5")
	report(rfc2866.AcctStatusType_Value_Start, "bob", "10.0.0.6", "ops")
	report(rfc2866.AcctStatusType_Value_Start, "dave", "10.0.0.7", "sales")
	waitFor([]string{"10.0.0.5", "10.0.0.6", "10.8.0.2"}, []string{"10.0.0.7"})
	report(rfc2866.AcctStatusType_Value_Stop, "alice", "10.0.0.5")
	waitFor([]string{"10.0.0.6", "10.8.0.2"}, []string{"10.0.0.5"})
	// The switch restarts: its sessions are gone, the peer stays.
	p := radius.New(radius.CodeAccountingRequest, []byte("acct-secret"))
	rfc2866.AcctStatusType_Set(p, rfc2866.AcctStatusType_Value_AccountingOn)
	rfc2865.NASIdentifier_SetString(p, "sw1")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err = radius.Exchange(ctx, p, "127.0.0.1:11813")
	testnet.Must(t, err)
	waitFor([]string{"10.8.0.2"}, []string{"10.0.0.6"})
}
