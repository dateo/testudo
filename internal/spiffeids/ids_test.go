package spiffeids

import (
	"errors"
	"strings"
	"testing"

	"github.com/spiffe/go-spiffe/v2/spiffeid"
)

const node = "5e0c9f1a-2b3c-4d5e-8f70-112233445566"

var td = spiffeid.RequireTrustDomainFromString("fw.example.com")

func TestIDs(t *testing.T) {
	cases := []struct {
		name string
		got  func() (spiffeid.ID, error)
		want string
	}{
		{"node", func() (spiffeid.ID, error) { return Node(td, node) }, "spiffe://fw.example.com/testudo/node/" + node},
		{"core", func() (spiffeid.ID, error) { return NodeComponent(td, node, Core) }, "spiffe://fw.example.com/testudo/node/" + node + "/core"},
		{"proxy", func() (spiffeid.ID, error) { return NodeComponent(td, node, Proxy) }, "spiffe://fw.example.com/testudo/node/" + node + "/proxy"},
		{"exchange node", func() (spiffeid.ID, error) { return Exchange(td, ExchangeNode, node) }, "spiffe://fw.example.com/spire-exchange/node/" + node},
		{"exchange host", func() (spiffeid.ID, error) { return Exchange(td, ExchangeHost, node) }, "spiffe://fw.example.com/spire-exchange/host/" + node},
		{"node agent", func() (spiffeid.ID, error) { return NodeAgent(td, node) }, "spiffe://fw.example.com/spire/agent/x509pop/node/" + node},
		{"host agent", func() (spiffeid.ID, error) { return HostAgent(td, node) }, "spiffe://fw.example.com/spire/agent/x509pop/host/" + node},
		{"workload short", func() (spiffeid.ID, error) { return Workload(td, "payments/api") }, "spiffe://fw.example.com/workload/payments/api"},
		{"workload full", func() (spiffeid.ID, error) { return Workload(td, "/workload/ci/Deployer") }, "spiffe://fw.example.com/workload/ci/Deployer"},
	}
	for _, c := range cases {
		id, err := c.got()
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if id.String() != c.want {
			t.Errorf("%s: got %s, want %s", c.name, id, c.want)
		}
	}
}

// The agent ID SPIRE derives in x509pop spiffe mode is the credential's
// path with the exchange prefix trimmed, under /spire/agent/x509pop.
func TestAgentMatchesTrimmedExchange(t *testing.T) {
	ex, _ := Exchange(td, ExchangeNode, node)
	ag, _ := NodeAgent(td, node)
	if want := "/spire/agent/x509pop" + strings.TrimPrefix(ex.Path(), ExchangePrefix); ag.Path() != want {
		t.Fatalf("agent %s, want path %s", ag, want)
	}
}

func TestRefusals(t *testing.T) {
	bad := map[string]func() error{
		"uppercase uuid":    func() error { _, err := Node(td, strings.ToUpper(node)); return err },
		"not a uuid":        func() error { _, err := Node(td, "fw1"); return err },
		"unknown component": func() error { _, err := NodeComponent(td, node, "helper"); return err },
		"unknown exchange":  func() error { _, err := Exchange(td, "user", node); return err },
		"empty workload":    func() error { _, err := Workload(td, "/workload/"); return err },
		"bad segment":       func() error { _, err := Workload(td, "a/b c"); return err },
		"empty segment":     func() error { _, err := Workload(td, "a//b"); return err },
		"too deep":          func() error { _, err := Workload(td, "1/2/3/4/5/6/7/8/9"); return err },
	}
	for name, f := range bad {
		if f() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for _, p := range []string{"/testudo/node/x", "/spire/agent", "spire-exchange/host/x", "/spire"} {
		if _, err := Workload(td, p); !errors.Is(err, ErrReserved) {
			t.Errorf("workload %q: got %v, want ErrReserved", p, err)
		}
	}
	if _, err := Workload(td, "1/2/3/4/5/6/7/8"); err != nil {
		t.Errorf("eight segments: %v", err)
	}
	if _, err := Workload(td, "spireish/x"); err != nil {
		t.Errorf("a prefix of a reserved word is not reserved: %v", err)
	}
}

func TestReserved(t *testing.T) {
	for _, s := range []string{"spiffe://fw.example.com/testudo/node/x", "spiffe://fw.example.com/spire/server", "spiffe://fw.example.com/spire-exchange/node/x"} {
		if !Reserved(spiffeid.RequireFromString(s)) {
			t.Errorf("%s: not reserved", s)
		}
	}
	for _, s := range []string{"spiffe://fw.example.com/workload/a", "spiffe://fw.example.com/spireish", "spiffe://fw.example.com/testudoX"} {
		if Reserved(spiffeid.RequireFromString(s)) {
			t.Errorf("%s: reserved", s)
		}
	}
}

func TestParseNodeComponent(t *testing.T) {
	for _, c := range Components {
		id, err := NodeComponent(td, node, c)
		if err != nil {
			t.Fatal(err)
		}
		n, got, ok := ParseNodeComponent(id)
		if !ok || n != node || got != c {
			t.Errorf("%s: got %q %q %v", id, n, got, ok)
		}
	}
	for _, s := range []string{
		"spiffe://fw.example.com/testudo/node/" + node,
		"spiffe://fw.example.com/testudo/node/" + node + "/helper",
		"spiffe://fw.example.com/testudo/node/fw1/core",
		"spiffe://fw.example.com/workload/testudo/node/" + node + "/core",
	} {
		if _, _, ok := ParseNodeComponent(spiffeid.RequireFromString(s)); ok {
			t.Errorf("%s: parsed", s)
		}
	}
}

func TestTrustDomain(t *testing.T) {
	cluster := "7c1e0000-0000-4000-8000-000000000001"
	d, err := DefaultTrustDomain(cluster)
	if err != nil || d.Name() != cluster+".testudo.invalid" || !IsDefault(d) {
		t.Fatalf("default: %v %v", d, err)
	}
	if IsDefault(td) {
		t.Error("fw.example.com is not a default")
	}
	if _, err := TrustDomain("FW.example.com"); err == nil {
		t.Error("uppercase trust domain accepted")
	}
	if _, err := DefaultTrustDomain("not-a-uuid"); err == nil {
		t.Error("bad cluster id accepted")
	}
}
