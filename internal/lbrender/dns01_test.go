package lbrender

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestDNS01FromDynamicDNS: a certificate that takes DNS-01 from a dynamic
// DNS entry (ADR 0035, DD6) gets a resolver of its own with the proxy's
// provider code, and the proxy's environment names the entry's credential,
// never a value. A wildcard is fine; a provider that cannot answer DNS-01
// is refused.
func TestDNS01FromDynamicDNS(t *testing.T) {
	cred := func(n int, name, typ string) *model.Credential {
		return &model.Credential{Meta: meta(n, name), Type: typ, Username: map[bool]string{true: "ddns-key"}[typ == "basic"]}
	}
	ddns := func(n int, name, provider string, c int) *model.DynamicDNS {
		d := &model.DynamicDNS{Meta: meta(n, name), Enabled: true, Provider: provider, Zone: "example.org", Hostnames: []string{"home.example.org"},
			Credential: model.Ref[model.Credential]{ID: id(c)}, AddressFrom: "lookup", LookupURL: "https://ip.example/"}
		switch provider {
		case "rfc2136":
			d.Server = "ns1.example.org"
		case "dyndns2":
			d.Server, d.Zone = "https://dynupdate.no-ip.com/nic/update", ""
		}
		return d
	}
	cert := func(n int, name string, from int, domains ...string) *model.Certificate {
		return &model.Certificate{Meta: meta(n, name), Source: "acme", Domains: domains, Challenge: "dns-01", Email: "o@example.org",
			DNSFrom: model.Ref[model.DynamicDNS]{ID: id(from)}}
	}
	https := service(31, "https", "https", 443)
	router := func(n int, c int, host string) *model.LBRouter {
		return &model.LBRouter{Meta: meta(n, "r"+host), Enabled: true, Service: svc(31), Hosts: []string{host}, TLS: "terminate",
			Certificate: model.Ref[model.Certificate]{ID: id(c)}, Pool: pool(20)}
	}
	st := build(t, https, cred(80, "cf-token", "bearer"), cred(81, "tsig", "basic"),
		ddns(90, "cf", "cloudflare", 80), ddns(91, "own", "rfc2136", 81),
		cert(51, "wild", 90, "*.example.org", "example.org"), cert(52, "own", 91, "nas.example.org"),
		router(70, 51, "a.example.org"), router(71, 52, "nas.example.org"))
	res, err := Render(st, opts())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"acme-dns-01-cloudflare:", "acme-dns-01-rfc2136:", "provider: cloudflare", "provider: rfc2136"} {
		if !strings.Contains(res.Static, want) {
			t.Errorf("static configuration lacks %q:\n%s", want, res.Static)
		}
	}
	// RFC 2136: the zone and the TXT record are looked up on the entry's
	// server (a private zone public DNS does not know); Cloudflare's
	// through the node's resolver as before.
	if !strings.Contains(res.Static, "- ns1.example.org:53") || strings.Count(res.Static, "resolvers:") != 1 {
		t.Errorf("the rfc2136 resolver does not check on ns1.example.org:53 alone:\n%s", res.Static)
	}
	if strings.Count(res.Static, "disableANSChecks: true") != 1 || !strings.Contains(res.Static, "delayBeforeChecks: 30s") {
		t.Errorf("the rfc2136 resolver still asks the zone's NS hosts by name:\n%s", res.Static)
	}
	got, _ := json.Marshal(res.Env)
	want := `[{"name":"CF_DNS_API_TOKEN","credential":"` + id(80) + `","part":"value"},` +
		`{"name":"RFC2136_NAMESERVER","value":"ns1.example.org:53"},{"name":"RFC2136_TSIG_KEY","credential":"` + id(81) + `","part":"username"},` +
		`{"name":"RFC2136_TSIG_SECRET","credential":"` + id(81) + `","part":"value"},{"name":"RFC2136_TSIG_ALGORITHM","value":"hmac-sha256."}]`
	if string(got) != want {
		t.Fatalf("env\n%s\nwant\n%s", got, want)
	}

	// dyndns2 cannot set a TXT record.
	st = build(t, https, cred(80, "acct", "basic"), ddns(90, "noip", "dyndns2", 80), cert(51, "c", 90, "home.example.org"), router(70, 51, "home.example.org"))
	if _, err := Render(st, opts()); err == nil || !strings.Contains(err.Error(), "cannot answer DNS-01") {
		t.Fatalf("dyndns2: %v", err)
	}
	// Two Cloudflare entries with different tokens: the proxy holds one.
	st = build(t, https, cred(80, "a", "bearer"), cred(81, "b", "bearer"), ddns(90, "cf-a", "cloudflare", 80), ddns(91, "cf-b", "cloudflare", 81),
		cert(51, "a", 90, "a.example.org"), cert(52, "b", 91, "b.example.org"), router(70, 51, "a.example.org"), router(71, 52, "b.example.org"))
	if _, err := Render(st, opts()); err == nil || !strings.Contains(err.Error(), "one set of credentials per provider") {
		t.Fatalf("two tokens: %v", err)
	}
}

// TestDNS01ProviderCodeKeepsItsResolver: a certificate with a provider
// code keeps the resolver it had, and with it what the proxy stored.
func TestDNS01ProviderCodeKeepsItsResolver(t *testing.T) {
	st := build(t, service(31, "https", "https", 443),
		&model.Certificate{Meta: meta(51, "c"), Source: "acme", Domains: []string{"a.example.org"}, Challenge: "dns-01", Email: "o@example.org", DNSProvider: "ovh"},
		&model.LBRouter{Meta: meta(70, "r"), Enabled: true, Service: svc(31), Hosts: []string{"a.example.org"}, TLS: "terminate",
			Certificate: model.Ref[model.Certificate]{ID: id(51)}, Pool: pool(20)})
	res, err := Render(st, opts())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Static, "acme-dns-01:") || len(res.Env) != 0 {
		t.Fatalf("%s %v", res.Static, res.Env)
	}
}
