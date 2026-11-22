//go:build linux

package ipsstage

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/testnet"
)

func id(n int) string                    { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
func meta(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }

// TestIPSOnARealKernel: Suricata inline on NFQUEUE drops what a rule of a
// source drops and what goes to a threat domain, lets the rest through,
// logs the drops, and takes a changed list of domains without a restart.
func TestIPSOnARealKernel(t *testing.T) {
	if _, err := exec.LookPath("suricata"); err != nil {
		t.Skip("suricata is not installed")
	}
	if testnet.Isolate(t) {
		return
	}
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
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	defer ln.Close()
	// The packet filter's part, as it renders it: forwarded traffic from
	// and to the LAN is queued (Suricata needs both directions).
	nft := "table inet ipstest {\n chain ips {\n  type filter hook forward priority filter + 10; policy accept;\n  iifname \"lan\" queue flags bypass to 0\n  oifname \"lan\" queue flags bypass to 0\n }\n}\n"
	cmd := exec.Command("nft", "-f", "-")
	cmd.Stdin = strings.NewReader(nft)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("nft: %v %s", err, out)
	}

	dir := t.TempDir()
	rules := filepath.Join(dir, "source.rules")
	testnet.Must(t, os.WriteFile(rules, []byte(`alert http any any -> any any (msg:"TEST evil path"; flow:to_server,established; http.uri; content:"/evil"; classtype:trojan-activity; sid:1000001; rev:1;)
alert http any any -> any any (msg:"TEST noisy"; flow:to_server,established; http.uri; content:"/noisy"; classtype:misc-activity; sid:1000002; rev:1;)
`), 0o644))
	store, err := confstore.Open(filepath.Join(dir, "config"))
	testnet.Must(t, err)
	defer store.Close()
	for _, e := range []model.Entity{
		&model.Zone{Meta: meta(5, "lan"), DefaultAction: "drop"},
		&model.IPSRuleSource{Meta: meta(6, "local"), Enabled: true, URL: "https://rules.example/local.rules"},
		&model.IPSPolicy{Meta: meta(7, "ips"), Enabled: true, Mode: "ips", Zones: []model.Ref[model.Zone]{{ID: id(5)}},
			RuleSources: []model.Ref[model.IPSRuleSource]{{ID: id(6)}}, Drop: []string{"msg:TEST evil"}, ThreatCategories: []string{"c2"}},
	} {
		if _, err := store.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	var mu sync.Mutex
	domains := []string{"bad.example"}
	feed := []string{"10.1.0.0/24"} // the content of a URL table
	nw := &netops.Writer{AllowWrites: true}
	s := &Stage{Runner: nw, Dir: filepath.Join(dir, "ips"),
		Rules: func(string) (string, bool) { return rules, true },
		Domains: func(cat string) []string {
			mu.Lock()
			defer mu.Unlock()
			return append([]string(nil), domains...)
		},
		Elements: func() map[string][]string {
			mu.Lock()
			defer mu.Unlock()
			return map[string][]string{id(11): append([]string(nil), feed...)}
		}}
	t.Cleanup(func() {
		nw.DaemonControl(netops.DaemonRequest{Name: "suricata", Mode: netops.DaemonStop, RunDir: s.Dir})
	})
	raw, err := s.Render(store.Current())
	testnet.Must(t, err)
	ctx := context.Background()
	testnet.Must(t, s.Check(ctx, raw))
	testnet.Must(t, s.Apply(ctx, raw))
	logs := func() string {
		b, _ := os.ReadFile(filepath.Join(s.Dir, "suricata.log"))
		return string(b)
	}
	// Suricata takes a moment to load its rules; until then the queue's
	// bypass lets everything through.
	for deadline := time.Now().Add(60 * time.Second); ; time.Sleep(250 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(s.Dir, ips.SocketFile)); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Suricata did not come up:\n%s", logs())
		}
	}
	testnet.Must(t, s.Healthy(ctx))

	get := func(path, host string) string {
		var status string
		client.Do(func() error {
			c, err := net.DialTimeout("tcp", "10.2.0.2:80", 2*time.Second)
			if err != nil {
				status = "dial: " + err.Error()
				return nil
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(3 * time.Second))
			fmt.Fprintf(c, "GET %s HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", path, host)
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
	expect := func(path, host, want string) {
		t.Helper()
		if got := get(path, host); !strings.HasPrefix(got, want) {
			t.Errorf("GET %s (Host %s): %q, want %q\n%s", path, host, got, want, logs())
		}
	}
	expect("/ok", "10.2.0.2", "HTTP/1.1 200")
	expect("/noisy", "10.2.0.2", "HTTP/1.1 200") // alerts, passes
	expect("/evil", "10.2.0.2", "no answer")
	expect("/", "bad.example", "no answer")
	// The threat domains change; Suricata keeps running.
	pidof := func() string {
		out, _ := exec.Command("pidof", "suricata").Output()
		return strings.TrimSpace(string(out))
	}
	pid := pidof()
	mu.Lock()
	domains = []string{"worse.example"}
	mu.Unlock()
	testnet.Must(t, s.Refresh(ctx))
	expect("/", "bad.example", "HTTP/1.1 200")
	expect("/", "worse.example", "no answer")
	if now := pidof(); now != pid {
		t.Errorf("Suricata restarted for a list change (%s, then %s)", pid, now)
	}
	// The drops are in its events.
	var blocked []uint64
	time.Sleep(time.Second)
	e := &ips.Eve{Path: filepath.Join(s.Dir, ips.EveFile)}
	e.Read(func(ev ips.Event) {
		if ev.Alert != nil && ev.Alert.Action == "blocked" {
			blocked = append(blocked, ev.Alert.SID)
		}
	})
	got, _ := json.Marshal(blocked)
	for _, sid := range []string{"1000001", "1990003"} {
		if !strings.Contains(string(got), sid) {
			t.Errorf("no blocked alert for sid %s: %s", sid, got)
		}
	}
	// Application rules: HTTP and TLS to blocked.example and its
	// subdomains are dropped for the client's alias, one subdomain is
	// accepted (an accept wins); loaded without a restart.
	for _, e := range []model.Entity{
		&model.Alias{Meta: meta(8, "client"), Type: "host", Entries: []string{"10.1.0.2"}},
		&model.AppRule{Meta: meta(9, "no-blocked"), Enabled: true, Action: "drop", ServerNames: []string{"blocked.example"},
			Source: []model.Ref[model.Alias]{{ID: id(8)}}},
		&model.AppRule{Meta: meta(10, "but-ok"), Enabled: true, Action: "accept", ServerNames: []string{"ok.blocked.example"}},
	} {
		if _, err := store.Create(ctx, "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	raw, err = s.Render(store.Current())
	testnet.Must(t, err)
	testnet.Must(t, s.Check(ctx, raw))
	testnet.Must(t, s.Apply(ctx, raw))
	expect("/", "blocked.example", "no answer")
	expect("/", "www.blocked.example", "no answer")
	expect("/", "ok.blocked.example", "HTTP/1.1 200")
	expect("/", "notblocked.example", "HTTP/1.1 200")
	hello := func(name string) string {
		var got string
		client.Do(func() error {
			c, err := net.DialTimeout("tcp", "10.2.0.2:80", 2*time.Second)
			if err != nil {
				got = "dial: " + err.Error()
				return nil
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(3 * time.Second))
			// The server speaks plain HTTP and answers a TLS hello with an
			// error; a dropped hello gets nothing.
			err = tls.Client(c, &tls.Config{ServerName: name, InsecureSkipVerify: true}).Handshake()
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				got = "no answer"
			} else {
				got = "answered"
			}
			return nil
		})
		return got
	}
	for name, want := range map[string]string{"blocked.example": "no answer", "ok.blocked.example": "answered", "other.example": "answered"} {
		if got := hello(name); got != want {
			t.Errorf("TLS hello for %s: %s, want %s\n%s", name, got, want, logs())
		}
	}
	if now := pidof(); now != pid {
		t.Errorf("Suricata restarted for application rules (%s, then %s)", pid, now)
	}

	// An application rule over a URL table: its networks are dropped,
	// and new content of the table is loaded without a restart.
	for _, e := range []model.Entity{
		&model.Alias{Meta: meta(11, "feed"), Type: "url_table", URL: "https://lists.example/feed.txt"},
		&model.AppRule{Meta: meta(12, "feed-names"), Enabled: true, Action: "drop", ServerNames: []string{"feed.example"},
			Source: []model.Ref[model.Alias]{{ID: id(11)}}},
	} {
		if _, err := store.Create(ctx, "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	raw, err = s.Render(store.Current())
	testnet.Must(t, err)
	testnet.Must(t, s.Check(ctx, raw))
	testnet.Must(t, s.Apply(ctx, raw))
	expect("/", "feed.example", "no answer")
	pid = pidof() // the reputation's first set restarts Suricata once
	mu.Lock()
	feed = []string{"10.99.0.0/24"}
	mu.Unlock()
	testnet.Must(t, s.Refresh(ctx))
	expect("/", "feed.example", "HTTP/1.1 200")
	if now := pidof(); now != pid {
		t.Errorf("Suricata restarted for new content of a URL table (%s, then %s)", pid, now)
	}

	// Disabled: Suricata stops.
	cur, _ := store.Current().Get(model.KindIPSPolicy, id(7))
	off := *cur.(*model.IPSPolicy)
	off.Enabled = false
	if _, err := store.Update(ctx, "test", &off, off.Version); err != nil {
		t.Fatal(err)
	}
	raw, err = s.Render(store.Current())
	testnet.Must(t, err)
	testnet.Must(t, s.Apply(ctx, raw))
	if p := pidof(); p != "" {
		t.Errorf("Suricata still runs: %s", p)
	}
}
