//go:build linux

package main

import (
	"context"
	"net"
	"os"
	"os/exec"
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
// accounting to Testudo's FreeRADIUS, which hands them to the decision API
// (network access R9: no second RADIUS server); the identity alias of a
// rule fills with the addresses of the users it names, directly or through
// a group, and empties when the sessions stop. A WireGuard peer's user is
// in it too. Needs testudo-freeradius installed (the netns image has it).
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
	if _, err := os.Stat("/usr/lib/testudo/freeradius/sbin/radiusd"); err != nil {
		t.Fatal("testudo-freeradius is not installed: rebuild the netns image (scripts/netns-image/build.sh)")
	}
	testnet.Must(t, exec.Command("ip", "link", "set", "lo", "up").Run())
	write := startDaemon(t, 18089).write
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
	acct := write("/api/v1/credentials", map[string]any{"name": "switches-secret", "type": "psk", "value": "acct-secret"})["id"]
	write("/api/v1/radius-clients", map[string]any{"name": "switches", "enabled": true, "addresses": []string{"127.0.0.0/8"},
		"secret": acct, "vendor": "generic", "accounting_only": true, "group_attribute": "Filter-Id"})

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
		for i := 0; i < 100; i++ { // FreeRADIUS starts with the apply
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			_, err = radius.Exchange(ctx, p, "127.0.0.1:1813")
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
	_, err := radius.Exchange(ctx, p, "127.0.0.1:1813")
	testnet.Must(t, err)
	waitFor([]string{"10.8.0.2"}, []string{"10.0.0.6"})
}
