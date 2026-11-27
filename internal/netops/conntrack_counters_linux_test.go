//go:build linux

package netops

import (
	"encoding/json"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/testnet"
)

// TestFlowCountersConntrackExactOnARealKernel (causes 1 and 3, flow counter
// audit, docs/references/audits/flow-counters-audit.md): known UDP traffic between a
// client namespace and this one, read back through ListConntrackQuery.
//
//   - A fresh namespace starts with nf_conntrack_acct=0 (the module default,
//     as on stock Ubuntu/Debian). A connection made then must not read as
//     "0 bytes".
//   - Testudo must be able to switch accounting on through its privileged
//     side (the test switches it on directly when it cannot, to go on).
//   - With accounting on, 5 x 100-byte requests and 2 x 300-byte replies are
//     5 x 128 = 640 bytes original and 2 x 328 = 656 bytes reply (IP bytes),
//     7 packets; the read must give the total and each direction.
func TestFlowCountersConntrackExactOnARealKernel(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	w := &Writer{AllowWrites: true}
	if !w.NftAvailable() {
		t.Skip("nft cannot load rulesets here")
	}
	client := testnet.NewNS(t, "client")
	testnet.Veth(t, "lan0", client, "eth0")
	testnet.Must(t, testnet.Addr("lan0", "10.79.1.1/24"))
	testnet.Must(t, client.Do(func() error { return testnet.Addr("eth0", "10.79.1.2/24") }))
	// Connection tracking runs in a namespace once a rule uses it.
	testnet.Must(t, w.NftApply("table inet audit {\n\tchain in {\n\t\ttype filter hook input priority 0; policy accept;\n\t\tct state established,related counter accept\n\t}\n}\n"))

	run := func(port int, nReq, reqSize, nResp, respSize int) {
		t.Helper()
		srv, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("10.79.1.1"), Port: port})
		testnet.Must(t, err)
		defer srv.Close()
		var cli *net.UDPConn
		testnet.Must(t, client.Do(func() error {
			var err error
			cli, err = net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("10.79.1.2"), Port: port + 1000})
			return err
		}))
		defer cli.Close()
		_ = srv.SetDeadline(time.Now().Add(5 * time.Second))
		_ = cli.SetDeadline(time.Now().Add(5 * time.Second))
		buf := make([]byte, 2048)
		var from *net.UDPAddr
		for i := 0; i < nReq; i++ {
			if _, err := cli.WriteToUDP(make([]byte, reqSize), srv.LocalAddr().(*net.UDPAddr)); err != nil {
				t.Fatal(err)
			}
			var err error
			if _, from, err = srv.ReadFromUDP(buf); err != nil {
				t.Fatal(err)
			}
		}
		for i := 0; i < nResp; i++ {
			if _, err := srv.WriteToUDP(make([]byte, respSize), from); err != nil {
				t.Fatal(err)
			}
			if _, _, err := cli.ReadFromUDP(buf); err != nil {
				t.Fatal(err)
			}
		}
	}
	find := func(port uint16) (ConntrackFlow, map[string]any) {
		t.Helper()
		res, err := w.ListConntrackQuery(ConntrackQuery{SrcIPs: []string{"10.79.1.2"}})
		testnet.Must(t, err)
		for _, f := range res.Flows {
			if f.Proto == "udp" && f.OrigDport == port {
				b, _ := json.Marshal(f)
				var m map[string]any
				_ = json.Unmarshal(b, &m)
				return f, m
			}
		}
		t.Fatalf("no conntrack entry for udp/%d: %+v", port, res.Flows)
		return ConntrackFlow{}, nil
	}

	acct, _ := os.ReadFile("/proc/sys/net/netfilter/nf_conntrack_acct")
	t.Logf("nf_conntrack_acct in a fresh namespace: %s", strings.TrimSpace(string(acct)))

	// Accounting as the system has it.
	run(6001, 5, 100, 2, 300)
	if strings.TrimSpace(string(acct)) == "0" {
		_, m := find(6001)
		if v, ok := m["bytes"]; ok && v != nil {
			t.Errorf("with nf_conntrack_acct=0 a connection of 1296 bytes reads as %v bytes, not as 'not counted': %s", v, mustJSON(m))
		}
	}

	// Testudo switches accounting on.
	if err := w.SetSysctl("net/netfilter/nf_conntrack_acct", "1"); err != nil {
		t.Errorf("Testudo cannot enable conntrack accounting: %v", err)
		testnet.Must(t, testnet.Sysctl("net/netfilter/nf_conntrack_acct", "1"))
	}
	run(6002, 5, 100, 2, 300)
	f, m := find(6002)
	const orig, reply = 5 * (20 + 8 + 100), 2 * (20 + 8 + 300)
	if f.Bytes != orig+reply || f.Packets != 7 {
		t.Errorf("total = %d bytes / %d packets, want %d / 7", f.Bytes, f.Packets, orig+reply)
	}
	for k, v := range map[string]float64{"orig_bytes": orig, "reply_bytes": reply, "orig_packets": 5, "reply_packets": 2} {
		if got, ok := m[k].(float64); !ok || got != v {
			t.Errorf("%s = %v, want %v: %s", k, m[k], v, mustJSON(m))
		}
	}
}
