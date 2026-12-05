package engine

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

func osFiles(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	rc, tf := filepath.Join(dir, "resolv.conf"), filepath.Join(dir, "chrony.conf")
	_ = os.WriteFile(rc, []byte("nameserver 192.0.2.53\nsearch corp.example\n"), 0o600)
	_ = os.WriteFile(tf, []byte("pool 2.debian.pool.ntp.org iburst\n"), 0o600)
	oldRC, oldTF := resolvConf, timeFiles
	resolvConf, timeFiles = rc, []string{tf}
	t.Cleanup(func() { resolvConf, timeFiles = oldRC, oldTF })
}

// Without settings the node uses what the operating system says, and
// says so.
func TestNamingFromTheSystem(t *testing.T) {
	osFiles(t)
	e := credEngine(t)
	defer e.conf.store.Close()
	n := e.EffectiveNaming()
	if n.DNS.Mode != "system" || len(n.DNS.Servers) != 1 || n.DNS.Servers[0].Address != "192.0.2.53" || !strings.Contains(n.DNS.Servers[0].Origin, "operating system") {
		t.Fatalf("dns: %+v", n.DNS)
	}
	if len(n.DNS.Search) != 1 || len(n.Time.Servers) != 1 || n.Time.Servers[0].Address != "2.debian.pool.ntp.org" {
		t.Fatalf("search or time: %+v %+v", n.DNS.Search, n.Time)
	}
	if n.DHCP.DNS != "this_firewall" || n.DHCP.Lease != "1h" {
		t.Fatalf("dhcp defaults: %+v", n.DHCP)
	}
	if e.Resolver() != net.DefaultResolver || e.hostNameServer(e.conf.store.Current(), "", "") != "192.0.2.53:53" {
		t.Fatal("the system's resolver is not the one used")
	}
}

// Custom servers win, with their origin; a TLS-only list takes the host
// names through the node's resolver.
func TestNamingCustom(t *testing.T) {
	osFiles(t)
	e := credEngine(t)
	defer e.conf.store.Close()
	ns := &model.NodeSettings{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000e1", Name: "defaults", Scope: model.ScopeGlobal},
		DNSMode: "custom", DNSServers: []string{"9.9.9.9#dns.quad9.net"}, NTPMode: "custom", NTPServers: []string{"nts:time.cloudflare.com"},
		TimeZone: "Europe/Berlin", DHCPDefaultDNS: "global"}
	if _, err := e.conf.store.Create(context.Background(), "test", ns); err != nil {
		t.Fatal(err)
	}
	n := e.EffectiveNaming()
	if n.DNS.Mode != "custom" || n.DNS.Servers[0].Address != "9.9.9.9#dns.quad9.net" || !strings.Contains(n.DNS.Servers[0].Origin, "TLS") {
		t.Fatalf("dns: %+v", n.DNS)
	}
	// Without a time service the operating system keeps the clock, and
	// the custom servers are said to be unused.
	if n.Time.Servers[0].Address != "2.debian.pool.ntp.org" || !strings.Contains(n.Time.Note, "not in use") || n.Time.Zone != "Europe/Berlin" {
		t.Fatalf("time: %+v", n.Time)
	}
	// A time service without upstreams asks them.
	svc := &model.NTPService{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000e2", Name: "clock", Scope: model.ScopeGlobal}, Enabled: true}
	if _, err := e.conf.store.Create(context.Background(), "test", svc); err != nil {
		t.Fatal(err)
	}
	n = e.EffectiveNaming()
	if n.Time.Servers[0].Address != "nts:time.cloudflare.com" || !strings.Contains(n.Time.Servers[0].Origin, "NTS") || n.Time.Note != "" {
		t.Fatalf("time with a service: %+v", n.Time)
	}
	if !strings.HasPrefix(n.Settings, "defaults") || n.SettingsID != ns.ID || n.DHCP.DNS != "global" {
		t.Fatalf("settings: %q %+v", n.Settings, n.DHCP)
	}
	if e.Resolver() == net.DefaultResolver {
		t.Fatal("custom servers are not used")
	}
	if s := e.hostNameServer(e.conf.store.Current(), "", ""); s != "" {
		t.Fatalf("a TLS-only list asked in the clear: %q", s)
	}
}

// Behind systemd-resolved's stub the servers DHCP hands out as "global"
// are the stub's upstreams.
func TestSystemServersBehindTheStub(t *testing.T) {
	osFiles(t)
	dir := t.TempDir()
	stub, up := filepath.Join(dir, "stub.conf"), filepath.Join(dir, "upstream.conf")
	_ = os.WriteFile(stub, []byte("nameserver 127.0.0.53\nsearch .\n"), 0o600)
	_ = os.WriteFile(up, []byte("nameserver 192.0.2.1\nnameserver 2001:db8::1\n"), 0o600)
	oldRC, oldUp := resolvConf, resolvedUpstreams
	resolvConf, resolvedUpstreams = stub, up
	t.Cleanup(func() { resolvConf, resolvedUpstreams = oldRC, oldUp })
	dns, ntp := systemServers()
	if strings.Join(dns, " ") != "192.0.2.1 2001:db8::1" || strings.Join(ntp, " ") != "2.debian.pool.ntp.org" {
		t.Fatalf("dns %v, ntp %v", dns, ntp)
	}
}
