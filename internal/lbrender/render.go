// Package lbrender turns the configuration model's load-balancing objects
// into the configuration of the managed proxy (Traefik): the static part
// with one entry point per listener, the dynamic part with routers, services
// and middlewares, and the certificate files.
//
// Render is pure. Services in kernel mode are not rendered here; the packet
// filter balances those.
package lbrender

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// Options are the node-local facts the model does not hold.
type Options struct {
	SiteID, NodeID string
	// Dir is where the proxy's files live.
	Dir string
	// SecretsDir is the node's secret store; private keys are referenced
	// there, never copied.
	SecretsDir string
	// APIAddr is the loopback address of the proxy's own API and metrics.
	APIAddr string
	// AuthURL is where the proxy asks whether a request may pass, for
	// routers that require a login.
	AuthURL string
	// ACMEDirectory replaces the Let's Encrypt directory, for tests against
	// a local ACME server.
	ACMEDirectory string
	// ACMEPassive is set on the node of an HA pair that does not hold the
	// pair's addresses. ACME challenges reach the node that does, so only
	// that one orders and renews; this one serves the copies of what it got
	// (ACMECopies) and orders nothing.
	ACMEPassive bool
	// AuthorityPEM is the certificate of one of this appliance's
	// authorities by name, for backends checked against it; nil refuses.
	AuthorityPEM func(name string) (string, error)
	// ACMECopies names the ACME certificates (model ids) whose copy is in
	// the secret store, as ACMECertRef and ACMEKeyRef. The passive node of
	// a pair serves them; the active one puts them into its ACME stores
	// when it takes over (lbstage), so it renews them.
	ACMECopies map[string]bool
}

// ACMECertRef and ACMEKeyRef name the secret-store entries that hold the
// copy of an ACME certificate (model id) and its key.
func ACMECertRef(id string) string { return "acme-cert-" + id }
func ACMEKeyRef(id string) string  { return "acme-key-" + id }

// The ACME directories of Let's Encrypt.
const (
	LetsEncrypt        = "https://acme-v02.api.letsencrypt.org/directory"
	LetsEncryptStaging = "https://acme-staging-v02.api.letsencrypt.org/directory"
)

// Result is everything the proxy stage writes.
type Result struct {
	// Files maps a path below Options.Dir to its content.
	Files map[string]string `json:"files"`
	// Static is the proxy's static configuration; it is also in Files. A
	// change to it needs a restart, everything else is picked up live.
	Static string `json:"static"`
	// Empty is true when the model asks nothing of the proxy.
	Empty bool `json:"empty"`
	// Listeners names what the proxy listens on, for the firewall hints.
	Listeners []Listener `json:"listeners,omitempty"`
	// Routers and Pools map the proxy's object names back to model ids, so
	// its state and metrics can be reported per model object.
	Routers map[string]string `json:"routers,omitempty"`
	Pools   map[string]string `json:"pools,omitempty"`
	// ACME lists the certificates the proxy orders itself: which resolver
	// and which store file, for the copies a pair shares.
	ACME []ACMECert `json:"acme,omitempty"`
	// ACMEPassive repeats Options.ACMEPassive: this node orders nothing.
	ACMEPassive bool `json:"acme_passive,omitempty"`
	// Env is the proxy's environment for the DNS-01 providers that come
	// from dynamic DNS entries (ADR 0035, DD6). It names credentials; their
	// values are filled in by the stage and reach only the privileged
	// side's environment file.
	Env []EnvVar `json:"env,omitempty"`
}

// EnvVar is one variable of the proxy's environment: a literal value, or
// a credential's value or user name.
type EnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value,omitempty"`
	// Credential and Part ("value" or "username") say where a secret comes
	// from.
	Credential string `json:"credential,omitempty"`
	Part       string `json:"part,omitempty"`
}

// dns01Env is the environment the proxy's DNS-01 provider reads (lego's
// variable names) for a dynamic DNS entry.
func dns01Env(d *model.DynamicDNS) []EnvVar {
	cred := func(name, part string) EnvVar { return EnvVar{Name: name, Credential: d.Credential.ID, Part: part} }
	switch d.Provider {
	case "cloudflare":
		return []EnvVar{cred("CF_DNS_API_TOKEN", "value")}
	case "desec":
		return []EnvVar{cred("DESEC_TOKEN", "value")}
	case "duckdns":
		return []EnvVar{cred("DUCKDNS_TOKEN", "value")}
	case "rfc2136":
		server := rfc2136Server(d)
		alg := d.TSIGAlgorithm
		if alg == "" {
			alg = "hmac-sha256"
		}
		return []EnvVar{{Name: "RFC2136_NAMESERVER", Value: server}, cred("RFC2136_TSIG_KEY", "username"),
			cred("RFC2136_TSIG_SECRET", "value"), {Name: "RFC2136_TSIG_ALGORITHM", Value: alg + "."}}
	}
	return nil
}

// rfc2136Server is an RFC 2136 entry's server with its port (53 when it
// names none).
func rfc2136Server(d *model.DynamicDNS) string {
	if _, _, err := net.SplitHostPort(d.Server); err == nil {
		return d.Server
	}
	return net.JoinHostPort(strings.Trim(d.Server, "[]"), "53")
}

// ACMECert is a certificate the proxy obtains by ACME.
type ACMECert struct {
	ID       string   `json:"id"` // model id
	Resolver string   `json:"resolver"`
	Store    string   `json:"store"` // the resolver's storage file
	Domains  []string `json:"domains"`
}

// Listener is one address the proxy binds.
type Listener struct {
	Service  string `json:"service"` // model id
	Name     string `json:"name"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
}

const (
	StaticFile  = "traefik.yml"
	DynamicFile = "dynamic/testudo.yml"
)

type renderer struct {
	st   *confstore.State
	opt  Options
	errs []string
}

func (r *renderer) fail(e model.Entity, format string, a ...any) {
	r.errs = append(r.errs, fmt.Sprintf("%s %q: %s", e.Kind(), e.GetMeta().Name, fmt.Sprintf(format, a...)))
}

func effective[T model.Entity](r *renderer, kind model.Kind) map[string]T {
	out := map[string]T{}
	for _, e := range r.st.List(kind) {
		if !model.AppliesTo(e, r.opt.SiteID, r.opt.NodeID) {
			continue
		}
		eff, _, err := model.Effective(e, r.opt.SiteID, r.opt.NodeID)
		if err != nil {
			r.fail(e, "%v", err)
			continue
		}
		out[eff.GetMeta().ID] = eff.(T)
	}
	return out
}

// ident builds a proxy object name that is readable and cannot collide.
// Ident is the name the proxy knows a model object by; prefixes are "rt"
// (routers), "svc" (services), "pool" (pools).
func Ident(prefix string, m *model.Meta) string { return ident(prefix, m) }

// AccessLogFile is the proxy's request log, below Options.Dir.
const AccessLogFile = "access.log"

func ident(prefix string, m *model.Meta) string {
	name := strings.Map(func(c rune) rune {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			return c
		}
		return '-'
	}, m.Name)
	if len(name) > 40 {
		name = name[:40]
	}
	return prefix + "-" + name + "-" + strings.ReplaceAll(m.ID, "-", "")[:6]
}

func sortedIDs[V model.Entity](m map[string]V) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := m[ids[i]].GetMeta(), m[ids[j]].GetMeta()
		return a.Name+a.ID < b.Name+b.ID
	})
	return ids
}

func marshal(v any) string {
	out, err := yaml.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(out)
}

// hostRule matches a list of names for HTTP (Host) or TLS (HostSNI). A
// leading "*." label becomes a regular expression for one or more labels.
func hostRule(fn string, names []string) string {
	var parts []string
	for _, n := range names {
		if rest, ok := strings.CutPrefix(n, "*."); ok {
			parts = append(parts, fmt.Sprintf("%sRegexp(`^.+\\.%s$`)", fn, strings.ReplaceAll(rest, ".", `\.`)))
		} else {
			parts = append(parts, fmt.Sprintf("%s(`%s`)", fn, n))
		}
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return "(" + strings.Join(parts, " || ") + ")"
}

func duration(e model.Entity, r *renderer, s, fallback string) string {
	if s == "" {
		return fallback
	}
	if _, err := time.ParseDuration(s); err != nil {
		r.fail(e, "bad duration %q", s)
	}
	return s
}

// Render builds the proxy's configuration for the node.
func Render(st *confstore.State, opt Options) (Result, error) {
	r := &renderer{st: st, opt: opt}
	services := effective[*model.LBService](r, model.KindLBService)
	pools := effective[*model.LBBackendPool](r, model.KindLBBackendPool)
	routers := effective[*model.LBRouter](r, model.KindLBRouter)
	middlewares := effective[*model.Middleware](r, model.KindMiddleware)
	certs := effective[*model.Certificate](r, model.KindCertificate)

	res := Result{Files: map[string]string{}, Routers: map[string]string{}, Pools: map[string]string{}}
	entryPoints := map[string]any{"traefik": map[string]any{"address": opt.APIAddr}}
	epName := map[string]string{}
	binds := map[string]string{}
	for _, id := range sortedIDs(services) {
		s := services[id]
		if !s.Enabled || s.Mode != "proxy" {
			continue
		}
		name := ident("svc", &s.Meta)
		addr := net.JoinHostPort(s.Address, strconv.Itoa(s.Port))
		l4 := "tcp"
		ep := map[string]any{"address": addr}
		if s.Protocol == "udp" {
			l4 = "udp"
			ep["address"] = addr + "/udp"
		}
		if other, dup := binds[addr+"/"+l4]; dup {
			r.fail(s, "listens on %s like %q", addr, other)
			continue
		}
		binds[addr+"/"+l4] = s.Name
		if s.Protocol == "https" {
			ep["http3"] = map[string]any{}
		}
		entryPoints[name], epName[id] = ep, name
		res.Listeners = append(res.Listeners, Listener{Service: id, Name: s.Name, Address: s.Address, Port: s.Port, Protocol: s.Protocol})
	}

	httpRouters, httpServices, httpMW := map[string]any{}, map[string]any{}, map[string]any{}
	// HTTPS to the backends (issue #12): one transport per pool that needs
	// one, and the authorities they check against, as files below Dir.
	transports, backendCAs := map[string]any{}, map[string]string{}
	tcpRouters, tcpServices := map[string]any{}, map[string]any{}
	udpRouters, udpServices := map[string]any{}, map[string]any{}
	usedCerts := map[string]bool{}
	resolvers := map[string]any{}
	acmeCAs := map[string]string{} // file below Dir -> an ACME server's authority
	acmeUsed := map[string]bool{}  // ACME certificates a router uses
	acmeListed := map[string]bool{}
	var env []EnvVar
	envSeen := map[string]EnvVar{}
	var acmeCerts []ACMECert

	// pool renders a backend pool as a service of the given family and
	// returns its name. A pool is rendered once per family it is used in.
	pool := func(e model.Entity, id, family string) string {
		p := pools[id]
		if p == nil {
			r.fail(e, "its backend pool is not in effect on this node")
			return ""
		}
		name := ident("pool", &p.Meta)
		res.Pools[name] = p.ID
		if p.Algorithm != "weighted_round_robin" {
			r.fail(p, "%s is not available; use weighted round robin", strings.ReplaceAll(p.Algorithm, "_", " "))
			return ""
		}
		var servers []map[string]any
		equal := true
		for _, b := range p.Backends {
			if b.Drain {
				continue // no new traffic; connections that exist run out
			}
			w := b.Weight
			if w == 0 {
				w = 1
			}
			if len(servers) > 0 && w != servers[0]["weight"] {
				equal = false
			}
			servers = append(servers, map[string]any{"address": b.Address, "weight": w, "site": b.Site.ID})
		}
		switch family {
		case "http":
			if _, done := httpServices[name]; done {
				return name
			}
			if p.ProxyProtocol != "" {
				r.fail(p, "the PROXY protocol toward backends is available for TCP services only")
			}
			scheme, transport := "http://", r.backendTransport(p, transports, backendCAs)
			if p.BackendTLS != "" {
				scheme = "https://"
			}
			balancer := func(list []map[string]any) map[string]any {
				lb := map[string]any{"passHostHeader": true}
				var out []any
				for _, s := range list {
					out = append(out, map[string]any{"url": scheme + s["address"].(string), "weight": s["weight"]})
				}
				lb["servers"] = out
				if transport != "" {
					lb["serversTransport"] = transport
				}
				if p.HealthCheck.Type == "http" {
					lb["healthCheck"] = map[string]any{"path": p.HealthCheck.Path,
						"interval": duration(p, r, p.HealthCheck.Interval, "10s"), "timeout": duration(p, r, p.HealthCheck.Timeout, "3s")}
				}
				if p.Sticky {
					lb["sticky"] = map[string]any{"cookie": map[string]any{"name": "testudo_lb", "httpOnly": true}}
				}
				return map[string]any{"loadBalancer": lb}
			}
			// Backends at several sites: the ones here (or without a site)
			// take the traffic, the others only when none of those is
			// healthy.
			var local, remote []map[string]any
			for _, s := range servers {
				if site := s["site"].(string); site == "" || site == r.opt.SiteID {
					local = append(local, s)
				} else {
					remote = append(remote, s)
				}
			}
			switch {
			case len(local) > 0 && len(remote) > 0 && r.opt.SiteID != "":
				if p.HealthCheck.Type != "http" {
					r.fail(p, "backends at other sites take over when the local ones fail an HTTP health check; set one")
				}
				httpServices[name+"-local"], httpServices[name+"-remote"] = balancer(local), balancer(remote)
				httpServices[name] = map[string]any{"failover": map[string]any{"service": name + "-local", "fallback": name + "-remote"}}
			default:
				httpServices[name] = balancer(servers)
			}
		case "tcp":
			if _, done := tcpServices[name]; done {
				return name
			}
			if p.BackendTLS != "" {
				r.fail(p, "HTTPS to the backends is for HTTP services; a TCP service passes TLS through")
			}
			if p.Sticky {
				r.fail(p, "sticky sessions need an HTTP service")
			}
			one := func(list []map[string]any) map[string]any {
				var out []any
				for _, s := range list {
					out = append(out, map[string]any{"address": s["address"]})
				}
				lb := map[string]any{"servers": out}
				if p.ProxyProtocol != "" {
					lb["proxyProtocol"] = map[string]any{"version": int(p.ProxyProtocol[1] - '0')}
				}
				return map[string]any{"loadBalancer": lb}
			}
			if equal {
				tcpServices[name] = one(servers)
			} else {
				// TCP servers carry no weight; a weighted service over one
				// service per backend does.
				var weighted []any
				for i, s := range servers {
					sub := fmt.Sprintf("%s-b%d", name, i)
					tcpServices[sub] = one([]map[string]any{s})
					weighted = append(weighted, map[string]any{"name": sub, "weight": s["weight"]})
				}
				tcpServices[name] = map[string]any{"weighted": map[string]any{"services": weighted}}
			}
		case "udp":
			var list []any
			for _, s := range servers {
				list = append(list, map[string]any{"address": s["address"]})
			}
			udpServices[name] = map[string]any{"loadBalancer": map[string]any{"servers": list}}
		}
		return name
	}

	tlsFor := func(rt *model.LBRouter, family string) map[string]any {
		switch rt.TLS {
		case "passthrough":
			return map[string]any{"passthrough": true}
		case "terminate":
			c := certs[rt.Certificate.ID]
			if c == nil {
				r.fail(rt, "its certificate is not in effect on this node")
				return nil
			}
			if c.Source != "acme" {
				usedCerts[c.ID] = true
				return map[string]any{}
			}
			acmeUsed[c.ID] = true
			// Certificates come from Let's Encrypt unless the certificate
			// names another ACME server. The directory is named explicitly
			// so that the proxy's own default cannot change it. Each
			// directory has an account and a store of its own.
			res, dir, store := "acme-"+c.Challenge, LetsEncrypt, "acme.json"
			if c.Staging {
				res, dir, store = res+"-staging", LetsEncryptStaging, "acme-staging.json"
			}
			var caFile string
			if c.ACMEDirectory != "" {
				if c.Staging {
					r.fail(c, "staging is Let's Encrypt's; another ACME server is named by its directory alone")
				}
				sum := sha256.Sum256([]byte(c.ACMEDirectory))
				tag := hex.EncodeToString(sum[:4])
				res, dir, store = "acme-"+c.Challenge+"-"+tag, c.ACMEDirectory, "acme-"+tag+".json"
				if strings.TrimSpace(c.ACMECA) != "" {
					if !strings.Contains(c.ACMECA, "-----BEGIN CERTIFICATE-----") {
						r.fail(c, "the ACME server's authority is not a PEM certificate")
					}
					caFile = "acme-ca-" + tag + ".pem"
					acmeCAs[caFile] = c.ACMECA
				}
			} else if strings.TrimSpace(c.ACMECA) != "" {
				r.fail(c, "an ACME server's authority goes with its directory")
			}
			if r.opt.ACMEDirectory != "" {
				dir = r.opt.ACMEDirectory
			}
			if prev, ok := resolvers[res].(map[string]any); ok && prev["acme"].(map[string]any)["email"] != c.Email {
				r.fail(c, "certificates that use the same challenge share one Let's Encrypt account; use the same account email")
			}
			for _, d := range c.Domains {
				if strings.HasPrefix(d, "*.") && c.Challenge != "dns-01" {
					r.fail(c, "Let's Encrypt issues wildcard names only through the DNS-01 challenge")
				}
			}
			acme := map[string]any{"email": c.Email, "caServer": dir, "storage": filepath.Join(r.opt.Dir, store)}
			if caFile != "" {
				acme["caCertificates"] = []any{filepath.Join(r.opt.Dir, caFile)}
			}
			switch c.Challenge {
			case "http-01":
				web := ""
				for _, id := range sortedIDs(services) {
					if s := services[id]; s.Enabled && s.Mode == "proxy" && s.Protocol == "http" && s.Port == 80 {
						web = epName[id]
					}
				}
				if web == "" {
					r.fail(c, "the HTTP-01 challenge needs an enabled HTTP service on port 80")
				}
				acme["httpChallenge"] = map[string]any{"entryPoint": web}
			case "tls-alpn-01":
				on443 := false
				for _, s := range services {
					on443 = on443 || (s.Enabled && s.Mode == "proxy" && s.Protocol != "udp" && s.Port == 443)
				}
				if !on443 {
					r.fail(c, "the TLS-ALPN-01 challenge needs an enabled service on port 443")
				}
				acme["tlsChallenge"] = map[string]any{}
			case "dns-01":
				provider := c.DNSProvider
				var nameservers []string
				if c.DNSFrom.ID != "" {
					o, ok := r.st.Get(model.KindDynamicDNS, c.DNSFrom.ID)
					code := ""
					if ok {
						code = model.DNS01Providers[o.(*model.DynamicDNS).Provider]
					}
					switch {
					case !ok:
						r.fail(c, "the dynamic DNS entry it takes DNS-01 from does not exist")
					case code == "":
						r.fail(c, "the provider %s of its dynamic DNS entry cannot answer DNS-01; cloudflare, desec, rfc2136 and duckdns can", o.(*model.DynamicDNS).Provider)
					default:
						provider = code
						// RFC 2136 updates the zone on its own server, which
						// may be a private one public DNS does not know (a
						// company's BIND, split horizon): the proxy finds the
						// zone and waits for the TXT record there, not through
						// the node's resolver.
						if d := o.(*model.DynamicDNS); d.Provider == "rfc2136" {
							nameservers = []string{rfc2136Server(d)}
						}
						for _, v := range dns01Env(o.(*model.DynamicDNS)) {
							if prev, seen := envSeen[v.Name]; seen && prev != v {
								r.fail(c, "two dynamic DNS entries of the provider %s with different settings answer DNS-01; the proxy holds one set of credentials per provider", code)
								continue
							}
							if _, seen := envSeen[v.Name]; !seen {
								envSeen[v.Name] = v
								env = append(env, v)
							}
						}
					}
				}
				// A provider from a dynamic DNS entry is a resolver of its
				// own (the one of a provider code keeps its name, and with
				// it what the proxy stored for it).
				if c.DNSFrom.ID != "" && provider != "" {
					res += "-" + provider
					if prev, ok := resolvers[res].(map[string]any); ok && prev["acme"].(map[string]any)["email"] != c.Email {
						r.fail(c, "certificates that use the same challenge share one Let's Encrypt account; use the same account email")
					}
				}
				dc := map[string]any{"provider": provider}
				if len(nameservers) > 0 {
					dc["resolvers"] = nameservers
					// The proxy would also ask the zone's NS hosts, found
					// by name through the node's resolver, which does not
					// know a private zone's. The entry's server is the
					// zone's primary, the one the update went to: the
					// check asks it alone, after 30 s for secondaries to
					// follow its NOTIFY.
					dc["propagation"] = map[string]any{"disableANSChecks": true, "delayBeforeChecks": "30s"}
				}
				acme["dnsChallenge"] = dc
			}
			resolvers[res] = map[string]any{"acme": acme}
			if !acmeListed[c.ID] {
				acmeListed[c.ID] = true
				acmeCerts = append(acmeCerts, ACMECert{ID: c.ID, Resolver: res, Store: filepath.Join(r.opt.Dir, store), Domains: c.Domains})
			}
			if r.opt.ACMEPassive {
				// The partner orders; this node serves its copy by name.
				return map[string]any{}
			}
			domain := map[string]any{"main": c.Domains[0]}
			if len(c.Domains) > 1 {
				domain["sans"] = c.Domains[1:]
			}
			return map[string]any{"certResolver": res, "domains": []any{domain}}
		}
		return nil
	}

	accessFor := accessRoutes(r, services, routers, pools)
	for _, id := range sortedIDs(routers) {
		rt := routers[id]
		s := services[rt.Service.ID]
		if !rt.Enabled || s == nil || epName[s.ID] == "" {
			continue
		}
		name := ident("rt", &rt.Meta)
		res.Routers[name] = rt.ID
		entry := []string{epName[s.ID]}
		switch s.Protocol {
		case "http", "https":
			var rule []string
			if len(rt.Hosts) > 0 {
				rule = append(rule, hostRule("Host", rt.Hosts))
			}
			if rt.PathPrefix != "" {
				rule = append(rule, fmt.Sprintf("PathPrefix(`%s`)", rt.PathPrefix))
			}
			if len(rule) == 0 {
				rule = []string{"PathPrefix(`/`)"}
			}
			if len(rt.SNI) > 0 {
				r.fail(rt, "SNI matching needs a tcp service; an HTTP router matches host names")
			}
			route := map[string]any{"entryPoints": entry, "rule": strings.Join(rule, " && "), "service": pool(rt, rt.Pool.ID, "http")}
			if rt.Priority > 0 {
				route["priority"] = rt.Priority
			}
			var mws []string
			if res := accessFor[rt.ID]; res != "" {
				// An https resource of the access layer: the person needs a
				// grant for it (or a policy without approval), checked on
				// every request.
				auth := name + "-auth"
				httpMW[auth] = map[string]any{"forwardAuth": map[string]any{
					"address": r.opt.AuthURL + "?resource=" + res, "authResponseHeaders": []string{"X-Forwarded-User", GrantHeader}}}
				mws = append(mws, auth)
			} else if len(rt.RequireGroups) > 0 {
				// The proxy asks the appliance whether the request's user is
				// in one of the groups; without an answer it refuses.
				var groups []string
				for _, g := range rt.RequireGroups {
					groups = append(groups, g.ID)
				}
				sort.Strings(groups)
				auth := name + "-auth"
				httpMW[auth] = map[string]any{"forwardAuth": map[string]any{
					"address": r.opt.AuthURL + "?groups=" + strings.Join(groups, ","), "authResponseHeaders": []string{"X-Forwarded-User"}}}
				mws = append(mws, auth)
			}
			for _, ref := range rt.Middlewares {
				m := middlewares[ref.ID]
				if m == nil {
					r.fail(rt, "one of its middlewares is not in effect on this node")
					continue
				}
				mn := ident("mw", &m.Meta)
				if _, done := httpMW[mn]; !done {
					httpMW[mn] = r.middleware(m)
				}
				mws = append(mws, mn)
			}
			if len(mws) > 0 {
				route["middlewares"] = mws
			}
			switch {
			case rt.TLS == "passthrough":
				r.fail(rt, "TLS passthrough needs a tcp service")
			case rt.TLS == "terminate":
				if t := tlsFor(rt, "http"); t != nil {
					route["tls"] = t
				}
			case s.Protocol == "https":
				r.fail(rt, "a router on an https service has to terminate TLS")
			}
			httpRouters[name] = route
		case "tcp":
			rule := "HostSNI(`*`)"
			if len(rt.SNI) > 0 {
				if rt.TLS == "none" {
					r.fail(rt, "SNI matching needs TLS passthrough or termination")
				}
				rule = hostRule("HostSNI", rt.SNI)
			}
			route := map[string]any{"entryPoints": entry, "rule": rule, "service": pool(rt, rt.Pool.ID, "tcp")}
			if rt.Priority > 0 {
				route["priority"] = rt.Priority
			}
			if t := tlsFor(rt, "tcp"); t != nil {
				route["tls"] = t
			}
			if len(rt.Hosts) > 0 || rt.PathPrefix != "" || len(rt.Middlewares) > 0 || len(rt.RequireGroups) > 0 {
				r.fail(rt, "host names, paths, middlewares and required groups need an http or https service")
			}
			tcpRouters[name] = route
		case "udp":
			r.fail(rt, "a udp service has no routers; it sends everything to its fallback pool")
		}
	}

	// A service's fallback pool takes what no router matched. For UDP it is
	// the only way traffic is assigned.
	for _, id := range sortedIDs(services) {
		s := services[id]
		if epName[id] == "" || s.DefaultPool.ID == "" {
			if epName[id] != "" && s.Protocol == "udp" {
				r.fail(s, "a udp service needs a fallback pool")
			}
			continue
		}
		name := ident("svc", &s.Meta) + "-fallback"
		entry := []string{epName[id]}
		switch s.Protocol {
		case "http":
			httpRouters[name] = map[string]any{"entryPoints": entry, "rule": "PathPrefix(`/`)", "priority": 1, "service": pool(s, s.DefaultPool.ID, "http")}
		case "https":
			r.fail(s, "a fallback pool on an https service would need a certificate; use a router with a wildcard host instead")
		case "tcp":
			// Two routers: one for plain connections and one that passes TLS
			// with an unknown name through untouched. Without the second the
			// proxy would answer such a client itself with its default
			// certificate.
			svc := pool(s, s.DefaultPool.ID, "tcp")
			tcpRouters[name] = map[string]any{"entryPoints": entry, "rule": "HostSNI(`*`)", "priority": 1, "service": svc}
			tcpRouters[name+"-tls"] = map[string]any{"entryPoints": entry, "rule": "HostSNI(`*`)", "priority": 1, "service": svc,
				"tls": map[string]any{"passthrough": true}}
		case "udp":
			udpRouters[name] = map[string]any{"entryPoints": entry, "service": pool(s, s.DefaultPool.ID, "udp")}
		}
	}

	// Certificates the node uses elsewhere: network access's EAP server
	// certificate. The proxy orders an ACME certificate only for a router
	// that uses it, so each gets one of its own on the first HTTPS service,
	// answering nothing (noop@internal). Without an HTTPS service it is not
	// ordered, and network access says it waits for it.
	tlsEP := ""
	for _, id := range sortedIDs(services) {
		if services[id].Protocol == "https" && epName[id] != "" {
			tlsEP = epName[id]
			break
		}
	}
	nacs := effective[*model.NACSettings](r, model.KindNACSettings)
	for _, id := range sortedIDs(nacs) {
		ns := nacs[id]
		c := certs[ns.Server.ID]
		if !ns.Enabled || c == nil || c.Source != "acme" || acmeUsed[c.ID] || tlsEP == "" {
			continue
		}
		tls := tlsFor(&model.LBRouter{Meta: c.Meta, TLS: "terminate", Certificate: model.Ref[model.Certificate]{ID: c.ID}}, "http")
		if tls == nil {
			continue
		}
		httpRouters[ident("acme", &c.Meta)] = map[string]any{"entryPoints": []string{tlsEP}, "rule": hostRule("Host", c.Domains),
			"service": "noop@internal", "tls": tls}
	}

	dynamic := map[string]any{}
	section := func(key string, parts map[string]map[string]any) {
		out := map[string]any{}
		for k, v := range parts {
			if len(v) > 0 {
				out[k] = v
			}
		}
		if len(out) > 0 {
			dynamic[key] = out
		}
	}
	section("http", map[string]map[string]any{"routers": httpRouters, "services": httpServices, "middlewares": httpMW, "serversTransports": transports})
	for f, pem := range backendCAs {
		res.Files[f] = pem
	}
	section("tcp", map[string]map[string]any{"routers": tcpRouters, "services": tcpServices})
	section("udp", map[string]map[string]any{"routers": udpRouters, "services": udpServices})

	var tlsCerts []any
	for _, id := range sortedIDs(certs) {
		c := certs[id]
		if !usedCerts[id] {
			continue
		}
		if c.ChainPEM == "" || c.KeyRef == "" {
			r.fail(c, "has no certificate chain or no private key entry")
			continue
		}
		file := "certs/" + c.ID + ".pem"
		res.Files[file] = c.ChainPEM
		// The key is used from the secret store, where it already is.
		tlsCerts = append(tlsCerts, map[string]any{"certFile": filepath.Join(opt.Dir, file), "keyFile": filepath.Join(opt.SecretsDir, c.KeyRef)})
	}
	// Copies of ACME certificates the pair's active node obtained, on its
	// partner only: the proxy orders no name a file certificate covers, so
	// on the active node a copy would stop its own orders and renewals.
	for _, id := range sortedIDs(certs) {
		if opt.ACMEPassive && acmeUsed[id] && opt.ACMECopies[id] {
			tlsCerts = append(tlsCerts, map[string]any{"certFile": filepath.Join(opt.SecretsDir, ACMECertRef(id)),
				"keyFile": filepath.Join(opt.SecretsDir, ACMEKeyRef(id))})
		}
	}
	if len(tlsCerts) > 0 {
		dynamic["tls"] = map[string]any{"certificates": tlsCerts}
	}

	static := map[string]any{
		"entryPoints": entryPoints,
		"api":         map[string]any{"insecure": true, "dashboard": false},
		"ping":        map[string]any{"entryPoint": "traefik"},
		"metrics":     map[string]any{"prometheus": map[string]any{"entryPoint": "traefik", "addRoutersLabels": true, "addServicesLabels": true}},
		"providers":   map[string]any{"file": map[string]any{"directory": filepath.Join(opt.Dir, "dynamic"), "watch": true}},
		"log":         map[string]any{"level": "INFO"},
		// Who made each request, and under which grant: the check's answer
		// headers on the forwarded request (ADR 0036, DA4).
		"accessLog": map[string]any{"filePath": filepath.Join(opt.Dir, AccessLogFile), "format": "json",
			"fields": map[string]any{"headers": map[string]any{"names": map[string]string{"X-Forwarded-User": "keep", GrantHeader: "keep"}}}},
		"global": map[string]any{"checkNewVersion": false, "sendAnonymousUsage": false},
	}
	if len(resolvers) > 0 {
		static["certificatesResolvers"] = resolvers
	}
	for f, pem := range acmeCAs {
		res.Files[f] = pem
	}
	sort.Slice(acmeCerts, func(i, j int) bool { return acmeCerts[i].ID < acmeCerts[j].ID })
	res.ACME = acmeCerts
	res.Env = env
	res.ACMEPassive = opt.ACMEPassive
	res.Static = marshal(static)
	res.Files[StaticFile] = res.Static
	res.Files[DynamicFile] = marshal(dynamic)
	res.Empty = len(entryPoints) == 1
	if len(r.errs) > 0 {
		sort.Strings(r.errs)
		return res, fmt.Errorf("lbrender: %s", strings.Join(r.errs, "; "))
	}
	return res, nil
}

// middleware translates a middleware's settings. Unknown settings are an
// error, so a typo never silently leaves a protection off.
func (r *renderer) middleware(m *model.Middleware) map[string]any {
	left := map[string]string{}
	for k, v := range m.Settings {
		left[k] = v
	}
	take := func(key string) string { v := left[key]; delete(left, key); return v }
	num := func(key string) (int, bool) {
		v := take(key)
		if v == "" {
			return 0, false
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			r.fail(m, "setting %s must be a number", key)
		}
		return n, true
	}
	list := func(key string) []string {
		var out []string
		for _, p := range strings.Split(take(key), ",") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}
	var out map[string]any
	switch m.Type {
	case "headers":
		req, resp := map[string]string{}, map[string]string{}
		for k, v := range m.Settings {
			if h, ok := strings.CutPrefix(k, "request."); ok {
				req[h] = v
				delete(left, k)
			} else if h, ok := strings.CutPrefix(k, "response."); ok {
				resp[h] = v
				delete(left, k)
			}
		}
		h := map[string]any{}
		if len(req) > 0 {
			h["customRequestHeaders"] = req
		}
		if len(resp) > 0 {
			h["customResponseHeaders"] = resp
		}
		out = map[string]any{"headers": h}
	case "rate_limit":
		rl := map[string]any{}
		if n, ok := num("average"); ok {
			rl["average"] = n
		} else {
			r.fail(m, "needs the setting average (requests per second)")
		}
		if n, ok := num("burst"); ok {
			rl["burst"] = n
		}
		out = map[string]any{"rateLimit": rl}
	case "ip_allow_list":
		src := list("source_range")
		if len(src) == 0 {
			r.fail(m, "needs the setting source_range (comma-separated networks)")
		}
		out = map[string]any{"ipAllowList": map[string]any{"sourceRange": src}}
	case "retry":
		n, ok := num("attempts")
		if !ok {
			n = 2
		}
		out = map[string]any{"retry": map[string]any{"attempts": n}}
	case "circuit_breaker":
		expr := take("expression")
		if expr == "" {
			expr = "NetworkErrorRatio() > 0.30"
		}
		out = map[string]any{"circuitBreaker": map[string]any{"expression": expr}}
	case "compress":
		out = map[string]any{"compress": map[string]any{}}
	case "redirect":
		scheme := take("scheme")
		if scheme == "" {
			scheme = "https"
		}
		out = map[string]any{"redirectScheme": map[string]any{"scheme": scheme, "permanent": true}}
	case "forward_auth":
		addr := take("address")
		if addr == "" {
			r.fail(m, "needs the setting address")
		}
		out = map[string]any{"forwardAuth": map[string]any{"address": addr}}
	}
	if len(left) > 0 {
		keys := make([]string, 0, len(left))
		for k := range left {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		r.fail(m, "unknown setting for %s: %s", m.Type, strings.Join(keys, ", "))
	}
	return out
}
