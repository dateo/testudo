package spirerender

import (
	"flag"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffeid"
)

var update = flag.Bool("update", false, "rewrite the golden files")

var td = spiffeid.RequireTrustDomainFromString("fw.example.com")

func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	p := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(p, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("%s differs (run with -update after review):\n%s", name, got)
	}
}

func TestServer(t *testing.T) {
	b, err := RenderServer(Server{
		TrustDomain: td, BindAddress: netip.MustParseAddr("10.255.255.1"), BindPort: 8081,
		CATTL: 168 * time.Hour, SVIDTTL: time.Hour, JWTSVIDTTL: 5 * time.Minute, AgentTTL: 24 * time.Hour,
		HealthPort: 18082, MetricsPort: 18083,
	})
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "server.conf", b)
}

func TestAgent(t *testing.T) {
	core := spiffeid.RequireFromString("spiffe://fw.example.com/testudo/node/5e0c9f1a-2b3c-4d5e-8f70-112233445566/core")
	b, err := RenderAgent(Agent{
		TrustDomain: td, ServerAddress: netip.MustParseAddr("127.0.0.1"), ServerPort: 18081,
		Delegates: []spiffeid.ID{core}, HealthPort: 18084, MetricsPort: 18085,
	})
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "agent.conf", b)
}

func TestRefusals(t *testing.T) {
	good := Server{TrustDomain: td, BindAddress: netip.MustParseAddr("10.0.0.1"), BindPort: 8081, CATTL: time.Hour, SVIDTTL: time.Hour, JWTSVIDTTL: time.Minute, AgentTTL: time.Hour}
	for name, mut := range map[string]func(*Server){
		"no trust domain": func(s *Server) { s.TrustDomain = spiffeid.TrustDomain{} },
		"no address":      func(s *Server) { s.BindAddress = netip.Addr{} },
		"no port":         func(s *Server) { s.BindPort = 0 },
		"no ca ttl":       func(s *Server) { s.CATTL = 0 },
	} {
		s := good
		mut(&s)
		if _, err := RenderServer(s); err == nil {
			t.Errorf("server, %s: rendered", name)
		}
	}
	other := spiffeid.RequireFromString("spiffe://other.example/testudo/node/x/core")
	if _, err := RenderAgent(Agent{TrustDomain: td, ServerAddress: netip.MustParseAddr("127.0.0.1"), ServerPort: 1, Delegates: []spiffeid.ID{other}}); err == nil {
		t.Error("agent with a delegate of another trust domain: rendered")
	}
	if _, err := RenderAgent(Agent{TrustDomain: td, ServerPort: 1}); err == nil {
		t.Error("agent without a server address: rendered")
	}
}

func TestQuoteAndDuration(t *testing.T) {
	if got := q("a\"b\\c\nd"); got != `"a\"b\\cd"` {
		t.Errorf("q: %s", got)
	}
	for d, want := range map[time.Duration]string{168 * time.Hour: "168h", 90 * time.Minute: "90m", 45 * time.Second: "45s", 1500 * time.Millisecond: "2s"} {
		if got := dur(d); got != want {
			t.Errorf("dur(%s) = %s, want %s", d, got, want)
		}
	}
	if strings.Contains(q("x"), "\n") {
		t.Error("newline")
	}
}

// TestSPIREAcceptsTheConfigs runs SPIRE's own validator over the golden
// files where its binaries are: the netns image and the appliance, or a
// directory named by TESTUDO_SPIRE_BIN.
func TestSPIREAcceptsTheConfigs(t *testing.T) {
	dir := os.Getenv("TESTUDO_SPIRE_BIN")
	if dir == "" {
		dir = "/usr/lib/testudo/spire/bin"
	}
	for _, c := range []struct{ bin, conf string }{{"spire-server", "server.conf"}, {"spire-agent", "agent.conf"}} {
		bin := filepath.Join(dir, c.bin)
		if _, err := os.Stat(bin); err != nil {
			t.Skipf("%s is not installed", bin)
		}
		out, err := exec.Command(bin, "validate", "-config", filepath.Join("testdata", c.conf)).CombinedOutput()
		if err != nil || !strings.Contains(string(out), "is valid") || strings.Contains(strings.ToLower(string(out)), "warn") {
			t.Errorf("%s validate %s: %v\n%s", c.bin, c.conf, err, out)
		}
	}
}
