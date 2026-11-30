package model

import (
	"sort"
	"strings"
	"testing"
)

// ddnsRules is an entry's rule violations as "field:rule", sorted.
func ddnsRules(d *DynamicDNS) string {
	var out []string
	for _, f := range d.Rules() {
		out = append(out, f.Field+":"+f.Rule)
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

func ddnsEntry(provider string) *DynamicDNS {
	return &DynamicDNS{Provider: provider, Hostnames: []string{"home.example.org"}, Credential: Ref[Credential]{ID: idA},
		Interface: Ref[Interface]{ID: idB}}
}

// TestDynamicDNSRules: what each provider needs, the address source and
// the fields that belong to other providers (ADR 0035, DD1).
func TestDynamicDNSRules(t *testing.T) {
	for name, c := range map[string]struct {
		mut  func(*DynamicDNS)
		want string
	}{
		"dyndns2 needs its URL":         {func(d *DynamicDNS) { d.Provider = "dyndns2" }, "server:required"},
		"dyndns2 https":                 {func(d *DynamicDNS) { d.Provider, d.Server = "dyndns2", "https://dynupdate.no-ip.com/nic/update" }, ""},
		"dyndns2 http to a private":     {func(d *DynamicDNS) { d.Provider, d.Server = "dyndns2", "http://10.66.1.21:8053/cgi-bin/update" }, ""},
		"dyndns2 http to the internet":  {func(d *DynamicDNS) { d.Provider, d.Server = "dyndns2", "http://example.org/nic/update" }, "server:url"},
		"dyndns2 nonsense":              {func(d *DynamicDNS) { d.Provider, d.Server = "dyndns2", "::nope" }, "server:url"},
		"rfc2136 needs server and zone": {func(d *DynamicDNS) { d.Provider = "rfc2136" }, "server:required,zone:required"},
		"rfc2136 complete": {func(d *DynamicDNS) {
			d.Provider, d.Server, d.Zone, d.TSIGAlgorithm = "rfc2136", "ns1.example.org:53", "example.org", "hmac-sha512"
		}, ""},
		"rfc2136 bad server":          {func(d *DynamicDNS) { d.Provider, d.Server, d.Zone = "rfc2136", "not a host", "example.org" }, "server:hostport"},
		"cloudflare needs its zone":   {func(d *DynamicDNS) { d.Provider = "cloudflare" }, "zone:required"},
		"cloudflare name not in zone": {func(d *DynamicDNS) { d.Provider, d.Zone = "cloudflare", "example.net" }, "hostnames[0]:in_zone"},
		"desec own API base": {func(d *DynamicDNS) {
			d.Provider, d.Zone, d.Server = "desec", "example.org", "https://desec.example/api/v1"
		}, ""},
		"desec bad API base": {func(d *DynamicDNS) { d.Provider, d.Zone, d.Server = "desec", "example.org", "ftp://x" }, "server:url"},
		"duckdns names":      {func(d *DynamicDNS) { d.Provider = "duckdns" }, "hostnames[0]:duckdns"},
		"duckdns right":      {func(d *DynamicDNS) { d.Provider, d.Hostnames = "duckdns", []string{"home.duckdns.org."} }, ""},
		"no credential": {func(d *DynamicDNS) {
			d.Provider, d.Credential = "duckdns", Ref[Credential]{}
			d.Hostnames = []string{"a.duckdns.org"}
		}, "credential:required"},
		"tsig for another provider": {func(d *DynamicDNS) { d.Provider, d.Zone, d.TSIGAlgorithm = "cloudflare", "example.org", "hmac-sha256" }, "tsig_algorithm:unused"},
		"custom fields elsewhere":   {func(d *DynamicDNS) { d.Provider, d.Zone, d.CustomBody = "cloudflare", "example.org", "x" }, "custom_url:unused"},
		"interface needs one":       {func(d *DynamicDNS) { d.Provider, d.Zone, d.Interface = "cloudflare", "example.org", Ref[Interface]{} }, "interface:required"},
		"lookup url with interface": {func(d *DynamicDNS) {
			d.Provider, d.Zone, d.LookupURL = "cloudflare", "example.org", "https://ip.example/"
		}, "lookup_url:unused"},
		"lookup needs its url": {func(d *DynamicDNS) { d.Provider, d.Zone, d.AddressFrom = "cloudflare", "example.org", "lookup" }, "lookup_url:required"},
		"lookup https": {func(d *DynamicDNS) {
			d.Provider, d.Zone, d.AddressFrom, d.LookupURL = "cloudflare", "example.org", "lookup", "https://ip.example/"
		}, ""},
		"lookup http to the router": {func(d *DynamicDNS) {
			d.Provider, d.Zone, d.AddressFrom, d.LookupURL = "cloudflare", "example.org", "lookup", "http://192.168.1.1/ip"
		}, ""},
		"lookup http to the internet": {func(d *DynamicDNS) {
			d.Provider, d.Zone, d.AddressFrom, d.LookupURL = "cloudflare", "example.org", "lookup", "http://ip.example/"
		}, "lookup_url:url"},
		"zone apex is in its own zone": {func(d *DynamicDNS) {
			d.Provider, d.Zone, d.Hostnames = "desec", "example.org.", []string{"Example.org"}
		}, ""},
	} {
		d := ddnsEntry("")
		c.mut(d)
		if got := ddnsRules(d); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// TestDynamicDNSCustomRules: the templates of the custom provider are
// checked when the entry is saved.
func TestDynamicDNSCustomRules(t *testing.T) {
	ok := func() *DynamicDNS {
		d := ddnsEntry("custom")
		d.CustomURL = "https://api.example/{hostname}?ip={ip}"
		d.CustomHeaders = map[string]string{"Authorization": "Bearer {secret}"}
		d.CustomBody = `{"a":"{ipv4}","aaaa":"{ipv6}","user":"{username}"}`
		d.CustomSuccess, d.CustomSuccessMatch, d.CustomStop = "200-204, 207", "ok|nochg", "(?i)badauth"
		return d
	}
	if got := ddnsRules(ok()); got != "" {
		t.Fatalf("a good entry: %s", got)
	}
	for name, c := range map[string]struct {
		mut  func(*DynamicDNS)
		want string
	}{
		"no url":              {func(d *DynamicDNS) { d.CustomURL = "" }, "custom_url:required"},
		"no host":             {func(d *DynamicDNS) { d.CustomURL = "https:///path" }, "custom_url:url"},
		"host is a template":  {func(d *DynamicDNS) { d.CustomURL = "https://{hostname}/u" }, "custom_url:url"},
		"ftp":                 {func(d *DynamicDNS) { d.CustomURL = "ftp://api.example/u" }, "custom_url:url"},
		"http to a private":   {func(d *DynamicDNS) { d.CustomURL = "http://[fd00::1]:8080/u?ip={ip}" }, ""},
		"secret in the clear": {func(d *DynamicDNS) { d.CustomURL = "http://127.0.0.1/u?u={username}" }, "custom_url:secret_in_clear"},
		"unknown in url":      {func(d *DynamicDNS) { d.CustomURL = "https://api.example/{token}" }, "custom_url:placeholder"},
		"unknown in body":     {func(d *DynamicDNS) { d.CustomBody = "{}{x}" }, "custom_body:placeholder"},
		"bad header name":     {func(d *DynamicDNS) { d.CustomHeaders = map[string]string{"X Bad": "v"} }, "custom_headers.X Bad:header"},
		"bad codes":           {func(d *DynamicDNS) { d.CustomSuccess = "ok" }, "custom_success:codes"},
		"code out of range":   {func(d *DynamicDNS) { d.CustomSuccess = "99" }, "custom_success:codes"},
		"bad range":           {func(d *DynamicDNS) { d.CustomSuccess = "300-200" }, "custom_success:codes"},
		"bad stop":            {func(d *DynamicDNS) { d.CustomStop = "(" }, "custom_stop:regexp"},
		"bad match":           {func(d *DynamicDNS) { d.CustomSuccessMatch = "[" }, "custom_success_match:regexp"},
	} {
		d := ok()
		c.mut(d)
		if got := ddnsRules(d); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	if got, err := ParseDDNSCodes(""); err != nil || len(got) != 1 || got[0] != [2]int{200, 299} {
		t.Fatalf("empty codes: %v %v", got, err)
	}
	if got := DDNSUnknownPlaceholders("{ip}{secret}{nope}{}"); strings.Join(got, "") != "{nope}{}" {
		t.Fatalf("%v", got)
	}
	for host, want := range map[string]bool{"10.0.0.1": true, "10.0.0.1:80": true, "[::1]:8080": true, "198.51.100.7": false, "example.org": false} {
		if DDNSPrivateHost(host) != want {
			t.Errorf("DDNSPrivateHost(%q) != %v", host, want)
		}
	}
}

// TestCertificateDNSFrom: DNS-01 takes a dynamic DNS entry or a provider
// code, not both, and DNS from is only for DNS-01 (ADR 0035, DD6).
func TestCertificateDNSFrom(t *testing.T) {
	rules := func(c *Certificate) string {
		var out []string
		for _, f := range c.Rules() {
			out = append(out, f.Field+":"+f.Rule)
		}
		return strings.Join(out, ",")
	}
	from := Ref[DynamicDNS]{ID: idA}
	for name, c := range map[string]struct {
		cert Certificate
		want string
	}{
		"dns-01 from an entry":   {Certificate{Source: "acme", Challenge: "dns-01", DNSFrom: from}, ""},
		"dns-01 by code":         {Certificate{Source: "acme", Challenge: "dns-01", DNSProvider: "ovh"}, ""},
		"dns-01 with nothing":    {Certificate{Source: "acme", Challenge: "dns-01"}, "dns_from:required"},
		"dns-01 with both":       {Certificate{Source: "acme", Challenge: "dns-01", DNSProvider: "ovh", DNSFrom: from}, "dns_from:one_of"},
		"http-01 with dns from":  {Certificate{Source: "acme", Challenge: "http-01", DNSFrom: from}, "dns_from:unused"},
		"imported, nothing else": {Certificate{Source: "import"}, ""},
	} {
		if got := rules(&c.cert); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	if DNS01Providers["dyndns2"] != "" || DNS01Providers["duckdns"] != "duckdns" {
		t.Fatal("DNS-01 providers")
	}
}

// TestDynamicDNSAbsoluteNames: a host name may end in a dot (some dyndns2
// services want the absolute name), but no more than one.
func TestDynamicDNSAbsoluteNames(t *testing.T) {
	for name, ok := range map[string]bool{"home.example.org": true, "home.example.org.": true, "*.example.org.": true,
		"home.example.org..": false, ".": false, "": false} {
		d := ddnsEntry("dyndns2")
		d.Meta = Meta{ID: idC, Name: "home", Scope: ScopeGlobal}
		d.Server, d.Hostnames = "https://dyndns.example/nic/update", []string{name}
		err := Validate(d)
		if (err == nil) != ok {
			t.Errorf("%q: %v", name, err)
		}
	}
}
