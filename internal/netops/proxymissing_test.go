package netops

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestProxyMissing: a node without Traefik (an image that lost it, issue
// #184) says so, and refuses to start the proxy instead of pretending.
func TestProxyMissing(t *testing.T) {
	saved := proxyPaths
	t.Cleanup(func() { proxyPaths = saved })
	proxyPaths = []string{filepath.Join(t.TempDir(), "traefik")}
	t.Setenv("PATH", t.TempDir())

	if got := RunProxy(ProxyRequest{Mode: ProxyStatus}); got.Output != "missing" {
		t.Fatalf("status = %+v, want missing", got)
	}
	conf := filepath.Join(t.TempDir(), "traefik.yml")
	got := RunProxy(ProxyRequest{Mode: ProxyEnsure, ConfigFile: conf})
	if !strings.Contains(got.Error, "not installed") {
		t.Fatalf("ensure without traefik = %+v, want the not-installed error", got)
	}
}

// TestProxyPrefersThePackage: the package's /usr/bin/traefik comes before a
// copy put in by hand (issue #184).
func TestProxyPrefersThePackage(t *testing.T) {
	if len(proxyPaths) < 2 || proxyPaths[0] != "/usr/bin/traefik" {
		t.Fatalf("proxyPaths = %v, want /usr/bin/traefik first", proxyPaths)
	}
}
