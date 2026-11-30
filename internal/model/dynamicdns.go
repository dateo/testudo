package model

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Dynamic DNS (docs/decisions/0035-dynamic-dns.md, DD1): a set of names a
// provider keeps pointed at the address the site has now. The provider's
// token, password or TSIG secret is a credential (ADR 0007); the engine's
// update loop (internal/engine/dynamicdns.go) keeps the names current.

const KindDynamicDNS Kind = "dynamic_dns"

func init() {
	register("dynamic-dns", "Dynamic DNS", "services/dynamic-dns", allLevels, func() Entity { return &DynamicDNS{} })
}

// DynamicDNS keeps host names pointed at an address that changes.
type DynamicDNS struct {
	_       KindDesc `kind:"name=dynamic_dns,label=Dynamic DNS,group=services,perm=services.dynamic_dns,actions=dynamic_dns.update,ai=read+propose,risk=medium" doc:"DynamicDNS keeps host names at a DNS provider pointed at the address this site has now (a home line, DSL or LTE whose address changes); it decides where a name points, not what is allowed."`
	Meta    `yaml:",inline"`
	Enabled bool `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled entry is never updated."`
	// Provider is the update protocol.
	Provider string `json:"provider" yaml:"provider" validate:"required,oneof=dyndns2 duckdns cloudflare desec rfc2136 custom" ui:"label=Provider,widget=select,order=10,fact=1,help=dyndns2 is the common protocol of No-IP and Dynu and Strato and OVH DynHost and FreeDNS and many more; rfc2136 is one's own DNS server with TSIG; custom is any HTTP update API" doc:"The update protocol: dyndns2 (the common protocol of No-IP, Dynu, Strato, OVH DynHost, FreeDNS and many more), duckdns, cloudflare, desec, rfc2136 (one's own DNS server with TSIG) or custom (any HTTP update API, described by templates)." sensitive:"none" perm:"field=provider" audit:"diff" ai:"read"`
	// Server is the dyndns2 update URL, the RFC 2136 server, or another API
	// base for the providers that have one.
	Server string `json:"server,omitempty" yaml:"server,omitempty" validate:"max=512" ui:"label=Server,order=20,help=dyndns2: the update URL (presets per provider); rfc2136: the DNS server as host:port; cloudflare and desec and duckdns: empty is the provider's own API" doc:"For dyndns2 the provider's update URL (the presets name the known ones); for rfc2136 the DNS server as host or host:port (port 53 when none); for cloudflare, desec and duckdns another API base than the provider's, for a test or a proxy; empty is the provider's own." sensitive:"none" perm:"field=provider" audit:"diff" ai:"read"`
	// Zone is the zone the names are in, for the providers that edit zones.
	Zone string `json:"zone,omitempty" yaml:"zone,omitempty" validate:"omitempty,fqdn_or_wildcard,max=253" ui:"label=Zone,order=25,help=cloudflare and desec and rfc2136: the zone the names are in such as example.org" doc:"For cloudflare, desec and rfc2136: the zone the names are in, such as example.org; every name must be in it." sensitive:"none" perm:"field=provider" audit:"diff" ai:"read"`
	// Hostnames are the names kept pointed at the address.
	Hostnames []string `json:"hostnames" yaml:"hostnames" validate:"required,min=1,max=16,dive,dnsname" ui:"label=Host names,widget=list,list=domain,order=30,fact=2,help=The names kept pointed at this site's address; at most 16; dyndns2 and custom send them as written (a trailing dot too)" doc:"The names kept pointed at this site's address (FQDNs, at most 16); for duckdns the names under duckdns.org. dyndns2 and custom send each name as it is written here, a trailing dot included (some services want the absolute name); the providers that edit zones take it without." sensitive:"none" perm:"field=names" audit:"diff" ai:"read"`
	// Credential holds the provider's token, password or TSIG secret.
	Credential Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Credential,widget=ref-picker,ref=credential,role=authenticates_with,order=40,help=dyndns2: basic with the account and its password; duckdns and cloudflare and desec: the token; rfc2136: basic with the TSIG key name and its base64 secret; custom: {username} and {secret} or {basic}" ref:"role=authenticates_with" sensitive:"none" perm:"field=provider" audit:"diff" ai:"read" doc:"The credential with the provider's secret: for dyndns2 a basic credential (the account and its password); for duckdns, cloudflare and desec the token; for rfc2136 a basic credential with the TSIG key name as user name and its base64 secret as value; for custom the {username} and {secret} of the templates. The secret stays in the secret store."`
	// TSIGAlgorithm is the RFC 2136 key's algorithm.
	TSIGAlgorithm string `json:"tsig_algorithm,omitempty" yaml:"tsig_algorithm,omitempty" validate:"omitempty,oneof=hmac-sha256 hmac-sha384 hmac-sha512 hmac-sha1" ui:"label=TSIG algorithm,widget=select,order=45,help=rfc2136 only; empty is hmac-sha256" doc:"For rfc2136: the TSIG key's algorithm; empty is hmac-sha256." sensitive:"none" perm:"field=provider" audit:"diff" ai:"read"`
	// AddressFrom says where the address comes from.
	AddressFrom string `json:"address_from,omitempty" yaml:"address_from,omitempty" validate:"omitempty,oneof=interface lookup" ui:"label=Address from,widget=select,order=50,fact=3,help=interface: the WAN interface's own address; lookup: the address the outside sees for a firewall behind a router or CGNAT" doc:"Where the address comes from: interface (the WAN interface's own address, the default) or lookup (the address the outside sees, asked of the lookup URL; for a firewall behind a router or CGNAT)." sensitive:"none" perm:"field=address" audit:"diff" ai:"read"`
	// Interface is the WAN interface whose address is published.
	Interface Ref[Interface] `json:"interface,omitzero" yaml:"interface,omitempty" validate:"-" ui:"label=Interface,widget=ref-picker,ref=interface,role=publishes_address_of,order=55,help=With address from interface: the WAN interface such as ppp0" ref:"role=publishes_address_of" sensitive:"none" perm:"field=address" audit:"diff" ai:"read" doc:"With address from interface: the WAN interface whose address is published, such as the PPPoE device."`
	// LookupURL answers the caller's address as the outside sees it.
	LookupURL string `json:"lookup_url,omitempty" yaml:"lookup_url,omitempty" validate:"omitempty,url,max=512" ui:"label=Lookup URL,order=60,help=With address from lookup: an HTTPS URL (HTTP only to a private address such as the router) that answers the caller's address as plain text; there is no preset and nothing is asked unless configured" doc:"With address from lookup: an HTTPS URL that answers the caller's address as plain text (HTTP only to a private address, such as the upstream router). There is no preset: nothing is asked of the internet unless one is configured. Asked at most every 5 minutes." sensitive:"none" perm:"field=address" audit:"diff" ai:"read" format:"url"`
	// Family is which records are kept.
	Family string `json:"family,omitempty" yaml:"family,omitempty" validate:"omitempty,oneof=ipv4 ipv6 both" ui:"label=Family,widget=select,order=65,help=ipv4 (A records; the default) or ipv6 (AAAA) or both" doc:"Which records are kept: ipv4 (A, the default), ipv6 (AAAA) or both." sensitive:"none" perm:"field=address" audit:"diff" ai:"read"`
	// TTL is the records' time to live where the provider takes one.
	TTL int `json:"ttl,omitempty" yaml:"ttl,omitempty" validate:"omitempty,min=30,max=86400" ui:"label=TTL,order=70,help=cloudflare and desec and rfc2136 and custom; empty is 60 s (desec: 3600 s its minimum)" doc:"The records' time to live for the providers that take one (cloudflare, desec, rfc2136, custom); empty is 60 seconds (deSEC: its minimum of 3600)." sensitive:"none" perm:"field=address" audit:"diff" ai:"read" unit:"s"`
	// Refresh is how long after the last update the names are updated even
	// though the address did not change.
	Refresh string `json:"refresh,omitempty" yaml:"refresh,omitempty" validate:"omitempty,duration" ui:"label=Refresh,order=75,help=Update even when unchanged after this long; empty is 24h; providers delete names that never update" doc:"Update even when the address did not change after this long; empty is 24h. Some providers delete names that are never updated." sensitive:"none" perm:"field=address" audit:"diff" ai:"read"`

	// The custom provider: any HTTP update API described by templates.
	CustomMethod string `json:"custom_method,omitempty" yaml:"custom_method,omitempty" validate:"omitempty,oneof=GET POST PUT PATCH" ui:"label=Method,widget=select,group=Custom provider,order=100,help=custom only; empty is GET" doc:"For custom: the request's method (GET, POST, PUT or PATCH); empty is GET." sensitive:"none" perm:"field=custom" audit:"diff" ai:"read"`
	CustomURL    string `json:"custom_url,omitempty" yaml:"custom_url,omitempty" validate:"max=1024" ui:"label=URL,group=Custom provider,order=110,help=custom only; HTTPS (HTTP only to a private address); placeholders {hostname} {ipv4} {ipv6} {ip} {username} {secret} {basic}" doc:"For custom: the update URL, a template with the placeholders {hostname}, {ipv4}, {ipv6}, {ip}, {username}, {secret} and {basic} (base64 of username:secret). HTTPS; HTTP only to a private address, and then without {secret} or {username}." sensitive:"none" perm:"field=custom" audit:"diff" ai:"read"`
	// CustomHeaders are header names and value templates.
	CustomHeaders map[string]string `json:"custom_headers,omitempty" yaml:"custom_headers,omitempty" validate:"max=16,dive,keys,max=64,endkeys,max=1024" ui:"label=Headers,widget=key-value,group=Custom provider,order=120,help=custom only; each value a template such as Bearer {secret} or Basic {basic}" doc:"For custom: request headers by name, each value a template (such as Authorization: Bearer {secret}, or Authorization: Basic {basic} for HTTP basic authentication)." sensitive:"none" perm:"field=custom" audit:"diff" ai:"read"`
	CustomBody    string            `json:"custom_body,omitempty" yaml:"custom_body,omitempty" validate:"max=8192" ui:"label=Body,widget=textarea,group=Custom provider,order=130,help=custom only; a template; empty sends none" doc:"For custom: the request body, a template; empty sends none." sensitive:"none" perm:"field=custom" audit:"diff" ai:"read"`
	// CustomSuccess are the HTTP codes that mean the update worked.
	CustomSuccess string `json:"custom_success,omitempty" yaml:"custom_success,omitempty" validate:"max=128" ui:"label=Success codes,group=Custom provider,order=140,help=custom only; HTTP codes and ranges such as 200 or 200-299 or 200 204; empty is 200-299" doc:"For custom: the HTTP codes that mean the update worked, such as 200, 200-299 or 200,204; empty is 200-299." sensitive:"none" perm:"field=custom" audit:"diff" ai:"read"`
	// CustomSuccessMatch is a regular expression the answer must match too.
	CustomSuccessMatch string `json:"custom_success_match,omitempty" yaml:"custom_success_match,omitempty" validate:"max=256" ui:"label=Success answer,group=Custom provider,order=145,help=custom only; a regular expression the answer must match too; empty checks only the code" doc:"For custom: a regular expression the answer's body must match as well as the code; empty checks the code only." sensitive:"none" perm:"field=custom" audit:"diff" ai:"read"`
	// CustomStop is a regular expression whose match means do not retry.
	CustomStop string `json:"custom_stop,omitempty" yaml:"custom_stop,omitempty" validate:"max=256" ui:"label=Stop answer,group=Custom provider,order=150,help=custom only; a regular expression whose match in the answer means do not retry until the entry or its credential changes" doc:"For custom: a regular expression whose match in the answer means do not retry until the entry or its credential changes (HTTP 401 and 403 always do)." sensitive:"none" perm:"field=custom" audit:"diff" ai:"read"`
}

func (DynamicDNS) Kind() Kind { return KindDynamicDNS }

// DDNSPlaceholders are the placeholders a custom provider's templates may
// use. {username} and {secret} come from the credential, {basic} is both
// as HTTP basic authorization credentials (base64 of user:secret); they
// are put into the request only.
var DDNSPlaceholders = []string{"hostname", "ipv4", "ipv6", "ip", "username", "secret", "basic"}

var ddnsPlaceholderRe = regexp.MustCompile(`\{([A-Za-z0-9_]*)\}`)

// DDNSUnknownPlaceholders lists the placeholders of a template that are
// not known.
func DDNSUnknownPlaceholders(tpl string) []string {
	var out []string
	for _, m := range ddnsPlaceholderRe.FindAllStringSubmatch(tpl, -1) {
		if !slices.Contains(DDNSPlaceholders, m[1]) {
			out = append(out, "{"+m[1]+"}")
		}
	}
	return out
}

// ParseDDNSCodes reads a custom provider's success codes: numbers and
// ranges separated by commas or spaces; empty is 200-299.
func ParseDDNSCodes(s string) ([][2]int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return [][2]int{{200, 299}}, nil
	}
	var out [][2]int
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		lo, hi, isRange := strings.Cut(part, "-")
		a, err := strconv.Atoi(lo)
		if err != nil || a < 100 || a > 599 {
			return nil, fmt.Errorf("%q is not an HTTP code", part)
		}
		b := a
		if isRange {
			if b, err = strconv.Atoi(hi); err != nil || b < a || b > 599 {
				return nil, fmt.Errorf("%q is not a range of HTTP codes", part)
			}
		}
		out = append(out, [2]int{a, b})
	}
	return out, nil
}

// DDNSPrivateHost reports whether an HTTP URL's host is a private address,
// the only place a custom provider may be reached without TLS.
func DDNSPrivateHost(host string) bool {
	h := host
	if hh, _, err := net.SplitHostPort(host); err == nil {
		h = hh
	}
	a, err := netip.ParseAddr(strings.Trim(h, "[]"))
	return err == nil && (a.IsPrivate() || a.IsLoopback())
}

// Rules are the checks beyond the tags: what each provider needs, the
// address source, and the custom provider's templates.
func (d *DynamicDNS) Rules() []FieldError {
	var out []FieldError
	add := func(field, rule, msg string) { out = append(out, FieldError{Field: field, Rule: rule, Message: msg}) }
	if d.Credential.ID == "" {
		add("credential", "required", "every provider needs a credential with its secret")
	}
	switch d.Provider {
	case "dyndns2":
		if d.Server == "" {
			add("server", "required", "dyndns2 needs the provider's update URL (a preset or the provider's own)")
		} else if u, err := url.Parse(d.Server); err != nil || u.Host == "" || (u.Scheme != "https" && !(u.Scheme == "http" && DDNSPrivateHost(u.Host))) {
			add("server", "url", "expected an https:// update URL (http:// only to a private address)")
		}
	case "rfc2136":
		if d.Server == "" {
			add("server", "required", "rfc2136 needs the DNS server, as host or host:port")
		} else if !validHostOrIP(d.Server) && !validHostPort(d.Server) {
			add("server", "hostport", "expected the DNS server as host or host:port")
		}
		if d.Zone == "" {
			add("zone", "required", "rfc2136 needs the zone the names are in")
		}
	case "cloudflare", "desec":
		if d.Zone == "" {
			add("zone", "required", d.Provider+" needs the zone the names are in")
		}
		fallthrough
	case "duckdns":
		if d.Server != "" {
			if u, err := url.Parse(d.Server); err != nil || u.Host == "" || (u.Scheme != "https" && !(u.Scheme == "http" && DDNSPrivateHost(u.Host))) {
				add("server", "url", "expected an https:// API base (http:// only to a private address), or empty for the provider's own")
			}
		}
	case "custom":
		out = append(out, d.customRules()...)
	}
	if d.Provider != "rfc2136" && d.TSIGAlgorithm != "" {
		add("tsig_algorithm", "unused", "only rfc2136 uses a TSIG algorithm")
	}
	if d.Provider != "custom" && (d.CustomURL != "" || d.CustomBody != "" || len(d.CustomHeaders) > 0 || d.CustomStop != "" || d.CustomSuccess != "" || d.CustomSuccessMatch != "" || d.CustomMethod != "") {
		add("custom_url", "unused", "the custom fields are for the custom provider only")
	}
	if d.Zone != "" && (d.Provider == "cloudflare" || d.Provider == "desec" || d.Provider == "rfc2136") {
		zone := strings.ToLower(strings.TrimSuffix(d.Zone, "."))
		for i, h := range d.Hostnames {
			h = strings.ToLower(strings.TrimSuffix(h, "."))
			if h != zone && !strings.HasSuffix(h, "."+zone) {
				add(fmt.Sprintf("hostnames[%d]", i), "in_zone", h+" is not in the zone "+zone)
			}
		}
	}
	if d.Provider == "duckdns" {
		for i, h := range d.Hostnames {
			if !strings.HasSuffix(strings.ToLower(strings.TrimSuffix(h, ".")), ".duckdns.org") {
				add(fmt.Sprintf("hostnames[%d]", i), "duckdns", "a DuckDNS name ends in .duckdns.org")
			}
		}
	}
	switch d.AddressFrom {
	case "", "interface":
		if d.Interface.ID == "" {
			add("interface", "required", "with the address from an interface, name the WAN interface")
		}
		if d.LookupURL != "" {
			add("lookup_url", "unused", "the lookup URL is used only with address from lookup")
		}
	case "lookup":
		if d.LookupURL == "" {
			add("lookup_url", "required", "with the address from a lookup, name the HTTPS URL that answers it")
		} else if u, err := url.Parse(d.LookupURL); err != nil || u.Host == "" || (u.Scheme != "https" && !(u.Scheme == "http" && DDNSPrivateHost(u.Host))) {
			add("lookup_url", "url", "expected an https:// URL (http:// only to a private address)")
		}
	}
	return out
}

func (d *DynamicDNS) customRules() []FieldError {
	var out []FieldError
	add := func(field, rule, msg string) { out = append(out, FieldError{Field: field, Rule: rule, Message: msg}) }
	if d.CustomURL == "" {
		add("custom_url", "required", "the custom provider needs its update URL")
	} else {
		// The scheme and host are checked with the placeholders left in.
		u, err := url.Parse(strings.NewReplacer("{", "", "}", "").Replace(d.CustomURL))
		switch {
		case err != nil || u.Host == "":
			add("custom_url", "url", "expected an https:// URL")
		case strings.ContainsAny(hostOf(d.CustomURL), "{}"):
			add("custom_url", "url", "the URL's host cannot be a placeholder")
		case u.Scheme == "https":
		case u.Scheme == "http" && DDNSPrivateHost(u.Host):
			// Plain HTTP goes only to a private address, and never carries
			// the secret: anyone on the path would read it.
			if strings.Contains(d.CustomURL, "{secret}") || strings.Contains(d.CustomURL, "{username}") || strings.Contains(d.CustomURL, "{basic}") {
				add("custom_url", "secret_in_clear", "over plain HTTP the URL cannot carry {secret}, {username} or {basic}")
			}
		default:
			add("custom_url", "url", "expected https:// (http:// only to a private address)")
		}
	}
	check := func(field, tpl string) {
		if bad := DDNSUnknownPlaceholders(tpl); len(bad) > 0 {
			add(field, "placeholder", "unknown placeholder "+strings.Join(bad, ", ")+"; known are {"+strings.Join(DDNSPlaceholders, "}, {")+"}")
		}
	}
	check("custom_url", d.CustomURL)
	check("custom_body", d.CustomBody)
	for k, v := range d.CustomHeaders {
		if !validHeaderName(k) {
			add("custom_headers."+k, "header", "not a header name")
		}
		check("custom_headers."+k, v)
	}
	if _, err := ParseDDNSCodes(d.CustomSuccess); err != nil {
		add("custom_success", "codes", err.Error())
	}
	for field, re := range map[string]string{"custom_success_match": d.CustomSuccessMatch, "custom_stop": d.CustomStop} {
		if re == "" {
			continue
		}
		if _, err := regexp.Compile(re); err != nil {
			add(field, "regexp", "not a regular expression: "+err.Error())
		}
	}
	return out
}

func hostOf(rawURL string) string {
	_, rest, ok := strings.Cut(rawURL, "://")
	if !ok {
		return ""
	}
	host, _, _ := strings.Cut(rest, "/")
	host, _, _ = strings.Cut(host, "?")
	return host
}

var headerNameRe = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]{1,64}$")

func validHeaderName(s string) bool { return headerNameRe.MatchString(s) }

// DNS01Providers are the dynamic DNS providers that can also answer the
// ACME DNS-01 challenge, with the proxy's provider code for each.
var DNS01Providers = map[string]string{"cloudflare": "cloudflare", "desec": "desec", "rfc2136": "rfc2136", "duckdns": "duckdns"}

// Rules of a certificate beyond its tags: DNS-01 needs a provider, either
// by code or from a dynamic DNS entry, not both.
func (c *Certificate) Rules() []FieldError {
	var out []FieldError
	if c.Source == "acme" && c.Challenge == "dns-01" {
		switch {
		case c.DNSProvider == "" && c.DNSFrom.ID == "":
			out = append(out, FieldError{Field: "dns_from", Rule: "required", Message: "DNS-01 needs a dynamic DNS entry (DNS from) or a provider code"})
		case c.DNSProvider != "" && c.DNSFrom.ID != "":
			out = append(out, FieldError{Field: "dns_from", Rule: "one_of", Message: "name either a dynamic DNS entry or a provider code, not both"})
		}
	} else if c.DNSFrom.ID != "" {
		out = append(out, FieldError{Field: "dns_from", Rule: "unused", Message: "DNS from is for the DNS-01 challenge"})
	}
	return out
}
