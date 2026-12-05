package engine

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/resolv"
)

// How this node itself resolves names and keeps time (ADR 0015): the
// node settings say system or custom; system is the built-in resolver or
// time service when one runs here, else the operating system's. The
// console's own lookups (host names, intelligence downloads) go through
// the resolver this gives.

// NamingSource is one server in effect and where it comes from.
type NamingSource struct {
	Address string `json:"address"`
	Origin  string `json:"origin"`
}

// EffectiveNaming is what is in effect on this node, with its origins.
type EffectiveNaming struct {
	// Settings names the node settings object that decides, if one does.
	Settings string `json:"settings,omitempty"`
	// SettingsID is that object's id, and Site and Node where this node
	// sits: /node-settings/{id}/effective?site=&node= is what applies.
	SettingsID string `json:"settings_id,omitempty"`
	Site       string `json:"site,omitempty"`
	Node       string `json:"node,omitempty"`
	DNS        struct {
		Mode    string         `json:"mode"`
		Servers []NamingSource `json:"servers"`
		// Upstreams are where the built-in resolver asks in turn.
		Upstreams []string `json:"upstreams,omitempty"`
		Search    []string `json:"search,omitempty"`
	} `json:"dns"`
	Time struct {
		Mode       string         `json:"mode"`
		Servers    []NamingSource `json:"servers"`
		Zone       string         `json:"zone"`
		ZoneOrigin string         `json:"zone_origin"`
		// Note says why custom servers are not in use.
		Note string `json:"note,omitempty"`
	} `json:"time"`
	DHCP struct {
		DNS        string   `json:"dns"`
		DNSServers []string `json:"dns_servers,omitempty"`
		NTP        string   `json:"ntp"`
		Domain     string   `json:"domain,omitempty"`
		Lease      string   `json:"lease"`
	} `json:"dhcp_defaults"`
}

// resolvConf and timeFiles are where the operating system keeps its own.
var (
	resolvConf = "/etc/resolv.conf"
	// resolvedUpstreams is where systemd-resolved lists its upstreams.
	resolvedUpstreams = "/run/systemd/resolve/resolv.conf"
	timeFiles         = resolv.TimeSourceFiles
)

// EffectiveNaming works out what is in effect on this node.
func (e *Engine) EffectiveNaming() EffectiveNaming {
	var out EffectiveNaming
	var st *confstore.State
	if e.conf.store != nil {
		st = e.conf.store.Current()
	}
	var ns *model.NodeSettings
	site, node := "", ""
	if st != nil {
		site, node = e.locate(st)
		ns = nodeSettings(st, site, node)
	}
	if ns == nil {
		ns = &model.NodeSettings{}
	} else {
		out.Settings = fmt.Sprintf("%s (%s)", ns.Name, ns.Scope.Level())
		out.SettingsID, out.Site, out.Node = ns.ID, site, node
	}

	// DNS.
	out.DNS.Mode = orDefault(ns.DNSMode, "system")
	out.DNS.Search = ns.SearchDomains
	osServers, osSearch := resolv.ResolvConf(resolvConf)
	switch {
	case out.DNS.Mode == "custom" && len(ns.DNSServers) > 0:
		for _, s := range ns.DNSServers {
			origin := "custom, in the node settings"
			if strings.Contains(s, "#") {
				origin += "; DNS over TLS"
			}
			out.DNS.Servers = append(out.DNS.Servers, NamingSource{Address: s, Origin: origin})
		}
	case st != nil && builtinResolver(st, site, node) != nil:
		r := builtinResolver(st, site, node)
		out.DNS.Servers = []NamingSource{{Address: "127.0.0.1", Origin: fmt.Sprintf("the built-in resolver %s, answering on %s", r.Name,
			orDefault(strings.Join(st.Devices(r.Interfaces, site, node), ", "), "no interface"))}}
		out.DNS.Upstreams = r.Upstreams
		if len(r.Upstreams) == 0 {
			out.DNS.Upstreams = []string{"the root servers (it resolves recursively)"}
		}
	default:
		for _, s := range osServers {
			out.DNS.Servers = append(out.DNS.Servers, NamingSource{Address: s, Origin: "the operating system (" + resolvConf + ", where the uplink's DHCP client writes what it learned)"})
		}
	}
	if len(out.DNS.Search) == 0 {
		out.DNS.Search = osSearch
	}

	// Time.
	out.Time.Mode = orDefault(ns.NTPMode, "system")
	// The time service's own upstreams win; one without takes the custom
	// servers. Without a time service the operating system sets the clock.
	var svc *model.NTPService
	if st != nil {
		svc = builtinTime(st, site, node)
	}
	custom := out.Time.Mode == "custom" && len(ns.NTPServers) > 0
	switch {
	case svc != nil && len(svc.Servers)+len(svc.Pools) > 0:
		for _, s := range append(append([]string{}, svc.Servers...), svc.Pools...) {
			out.Time.Servers = append(out.Time.Servers, NamingSource{Address: s, Origin: "the built-in time service " + svc.Name})
		}
		if custom {
			out.Time.Note = "The custom time servers are not in use: the time service " + svc.Name + " names its own."
		}
	case svc != nil && custom:
		for _, s := range ns.NTPServers {
			origin := "custom, in the node settings, asked by the time service " + svc.Name
			if strings.HasPrefix(s, "nts:") {
				origin += "; NTS"
			}
			out.Time.Servers = append(out.Time.Servers, NamingSource{Address: s, Origin: origin})
		}
	default:
		srv, from := resolv.OSTimeSources(timeFiles)
		for _, s := range srv {
			out.Time.Servers = append(out.Time.Servers, NamingSource{Address: s, Origin: "the operating system (" + from + ")"})
		}
		if custom {
			out.Time.Note = "The custom time servers are not in use: no time service runs on this node, so the operating system sets the clock. Add a time service; one without interfaces keeps the clock only."
		}
	}
	out.Time.Zone, out.Time.ZoneOrigin = ns.TimeZone, "the node settings"
	if out.Time.Zone == "" {
		out.Time.Zone, out.Time.ZoneOrigin = orDefault(resolv.LocalZone(), time.Local.String()), "the operating system"
	}

	// What DHCP hands out when a scope does not say.
	out.DHCP.DNS = orDefault(ns.DHCPDefaultDNS, "this_firewall")
	out.DHCP.DNSServers = ns.DHCPDefaultDNSServers
	out.DHCP.NTP = orDefault(ns.DHCPDefaultNTP, "this_firewall")
	out.DHCP.Domain = ns.DHCPDefaultDomain
	out.DHCP.Lease = orDefault(ns.DHCPDefaultLease, "1h")
	return out
}

// systemServers are the name and time servers the operating system
// uses. Where /etc/resolv.conf names only a local stub (systemd-resolved
// at 127.0.0.53), the stub's own upstreams are read.
func systemServers() (dns, ntp []string) {
	dns, _ = resolv.ResolvConf(resolvConf)
	if onlyLoopback(dns) {
		if up, _ := resolv.ResolvConf(resolvedUpstreams); len(up) > 0 {
			dns = up
		}
	}
	ntp, _ = resolv.OSTimeSources(timeFiles)
	return dns, ntp
}

func onlyLoopback(list []string) bool {
	for _, s := range list {
		if ip := net.ParseIP(s); ip == nil || !ip.IsLoopback() {
			return false
		}
	}
	return true
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func builtinResolver(st *confstore.State, site, node string) *model.DNSResolver {
	for _, o := range st.List(model.KindDNSResolver) {
		if r := o.(*model.DNSResolver); r.Enabled && model.AppliesTo(r, site, node) {
			if eff, _, err := model.Effective(r, site, node); err == nil {
				return eff.(*model.DNSResolver)
			}
		}
	}
	return nil
}

func builtinTime(st *confstore.State, site, node string) *model.NTPService {
	for _, o := range st.List(model.KindNTPService) {
		if t := o.(*model.NTPService); t.Enabled && model.AppliesTo(t, site, node) {
			if eff, _, err := model.Effective(t, site, node); err == nil {
				return eff.(*model.NTPService)
			}
		}
	}
	return nil
}

// customUpstreams are the custom DNS servers in effect, or none.
func (e *Engine) customUpstreams() []resolv.Upstream {
	n := e.EffectiveNaming()
	if n.DNS.Mode != "custom" {
		return nil
	}
	var ups []resolv.Upstream
	for _, s := range n.DNS.Servers {
		if u, err := resolv.ParseUpstream(s.Address); err == nil {
			ups = append(ups, u)
		}
	}
	return ups
}

// Resolver is the resolver for the node's own lookups.
func (e *Engine) Resolver() *net.Resolver {
	if ups := e.customUpstreams(); len(ups) > 0 {
		return resolv.New(ups)
	}
	if e.conf.store != nil {
		st := e.conf.store.Current()
		site, node := e.locate(st)
		if builtinResolver(st, site, node) != nil {
			u, _ := resolv.ParseUpstream("127.0.0.1")
			return resolv.New([]resolv.Upstream{u})
		}
	}
	return net.DefaultResolver
}

// outboundTransport dials through the node's resolver, so downloads
// follow the setting as it is now.
func (e *Engine) outboundTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		d := net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second, Resolver: e.Resolver()}
		return d.DialContext(ctx, network, addr)
	}
	return t
}

// NamingTest is the answer of TestNaming.
type NamingTest struct {
	Name      string          `json:"name,omitempty"`
	Addresses []string        `json:"addresses,omitempty"`
	DNSError  string          `json:"dns_error,omitempty"`
	DNSTook   time.Duration   `json:"dns_took_ns,omitempty"`
	Clock     *resolv.Clock   `json:"clock,omitempty"`
	TimeError string          `json:"time_error,omitempty"`
	Settings  EffectiveNaming `json:"effective"`
}

// TestNaming resolves name through the node's resolver, and reads the
// offset of this node's clock against the first time source.
func (e *Engine) TestNaming(ctx context.Context, name string) NamingTest {
	out := NamingTest{Name: name, Settings: e.EffectiveNaming()}
	if name != "" {
		c, cancel := context.WithTimeout(ctx, 5*time.Second)
		t0 := time.Now()
		ips, err := e.Resolver().LookupHost(c, name)
		cancel()
		out.DNSTook = time.Since(t0)
		if err != nil {
			out.DNSError = err.Error()
		} else {
			out.Addresses = ips
		}
	}
	for _, s := range out.Settings.Time.Servers {
		c, cancel := context.WithTimeout(ctx, 4*time.Second)
		clk, err := resolv.SNTP(c, s.Address)
		cancel()
		if err != nil {
			out.TimeError = s.Address + ": " + err.Error()
			continue
		}
		out.Clock, out.TimeError = &clk, ""
		break
	}
	if len(out.Settings.Time.Servers) == 0 {
		out.TimeError = "no time source is known on this node"
	}
	return out
}
