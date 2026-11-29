package netops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestProxyEnvFile: the proxy's environment is a 0600 file beside its
// configuration, read back for its start; no variable removes it; the
// audit's view names the variables only.
func TestProxyEnvFile(t *testing.T) {
	conf := filepath.Join(t.TempDir(), "traefik.yml")
	if err := writeProxyEnv(conf, map[string]string{"CF_DNS_API_TOKEN": "s3cr3t", "RFC2136_NAMESERVER": "ns1:53"}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(filepath.Join(filepath.Dir(conf), ProxyEnvFile))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("%v %v", fi, err)
	}
	if got := readProxyEnv(conf); strings.Join(got, "|") != "CF_DNS_API_TOKEN=s3cr3t|RFC2136_NAMESERVER=ns1:53" {
		t.Fatalf("%v", got)
	}
	if err := writeProxyEnv(conf, map[string]string{"BAD": "a\nINJECTED=1"}); err == nil {
		t.Fatal("a value with a newline was written")
	}
	if err := writeProxyEnv(conf, nil); err != nil || readProxyEnv(conf) != nil {
		t.Fatalf("not removed: %v", err)
	}
	b, _ := json.Marshal(RedactedProxy(ProxyRequest{Mode: ProxyRestart, SetEnv: true, Env: map[string]string{"CF_DNS_API_TOKEN": "s3cr3t"}}))
	if strings.Contains(string(b), "s3cr3t") || !strings.Contains(string(b), "CF_DNS_API_TOKEN") {
		t.Fatal(string(b))
	}
}
