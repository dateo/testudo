package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/netops"
)

// TestAuditArgsKeepTheProxyEnvironmentOut: a proxy request that carries the
// DNS-01 credentials is audited with the variables' names, not their
// values (ADR 0035, DD6).
func TestAuditArgsKeepTheProxyEnvironmentOut(t *testing.T) {
	o := netops.Op{Kind: netops.OpProxyControl, Actor: "system", Proxy: &netops.ProxyRequest{Mode: netops.ProxyRestart,
		ConfigFile: "/var/lib/testudo/proxy/traefik.yml", SetEnv: true, Env: map[string]string{"CF_DNS_API_TOKEN": "s3cr3t-token"}}}
	body, _ := json.Marshal(o)
	got := auditArgs(o, body)
	if strings.Contains(got, "s3cr3t") || !strings.Contains(got, "CF_DNS_API_TOKEN") {
		t.Fatal(got)
	}
}
