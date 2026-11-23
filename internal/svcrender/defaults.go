package svcrender

import (
	"net"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// What DHCP hands out where a scope does not say, from the node settings
// (dhcp_default_*). Without settings a scope gets what it got before: this
// node's address on the interface when its resolver or time service
// answers there, and a lease of an hour.

const fallbackLease = 3600

// defaultLease is the node settings' lease in seconds, or an hour.
func (r *renderer) defaultLease() int {
	if r.settings == nil || r.settings.DHCPDefaultLease == "" {
		return fallbackLease
	}
	d, err := time.ParseDuration(r.settings.DHCPDefaultLease)
	if err != nil || d < time.Minute {
		r.fail("node settings %q: the DHCP lease %q is not a duration of a minute or more", r.settings.Name, r.settings.DHCPDefaultLease)
		return fallbackLease
	}
	return int(d / time.Second)
}

// defaultDNS are the name servers a scope on iface hands out.
func (r *renderer) defaultDNS(iface string, v6 bool) []string {
	mode := ""
	if r.settings != nil {
		mode = r.settings.DHCPDefaultDNS
	}
	switch mode {
	case "custom":
		return addrsOf(r.settings.DHCPDefaultDNSServers, v6)
	case "global":
		// The servers this node asks, in the order the node settings take
		// them: their custom servers, else its own resolver (the address on
		// the interface where it answers there), else the operating
		// system's.
		if r.settings.DNSMode == "custom" {
			if a := addrsOf(r.settings.DNSServers, v6); len(a) > 0 {
				return a
			}
		}
		if a := r.ownDNS(iface, v6); a != nil {
			return a
		}
		return addrsOf(r.opt.SystemDNS, v6)
	default:
		return r.ownDNS(iface, v6)
	}
}

func (r *renderer) ownDNS(iface string, v6 bool) []string {
	if r.resolver != nil && r.serves(model.IDs(r.resolver.Interfaces), iface) {
		if a := r.addrOn(iface, v6, nil); a != "" {
			return []string{a}
		}
	}
	return nil
}

// defaultNTP are the time servers a scope on iface hands out:
// this_firewall is this node where its time service answers on the
// interface; global the servers this node takes its time from (the custom
// servers of the settings, its time service's, else the operating
// system's). DHCP names a time server by its address, so one given by
// name is left out.
func (r *renderer) defaultNTP(iface string, v6 bool) []string {
	if r.settings == nil || r.settings.DHCPDefaultNTP != "global" {
		if r.ntp != nil && r.serves(model.IDs(r.ntp.Interfaces), iface) {
			if a := r.addrOn(iface, v6, nil); a != "" {
				return []string{a}
			}
		}
		return nil
	}
	if r.settings.NTPMode == "custom" {
		if a := addrsOf(r.settings.NTPServers, v6); len(a) > 0 {
			return a
		}
	}
	if r.ntp != nil {
		return addrsOf(append(append([]string{}, r.ntp.Servers...), r.ntp.Pools...), v6)
	}
	return addrsOf(r.opt.SystemNTP, v6)
}

// addrsOf keeps the addresses of one family a client can reach: no
// loopback (a local stub resolver), no link-local, no names. "nts:" in
// front of a time server, "#name" after a DNS-over-TLS server and "@port"
// go: DHCP names the address alone.
func addrsOf(in []string, v6 bool) []string {
	var out []string
	for _, s := range in {
		s = strings.TrimPrefix(strings.TrimSpace(s), "nts:")
		s, _, _ = strings.Cut(s, "#")
		s, _, _ = strings.Cut(s, "@")
		if h, _, err := net.SplitHostPort(s); err == nil {
			s = h
		}
		ip := net.ParseIP(strings.Trim(s, "[]"))
		if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || (ip.To4() == nil) != v6 {
			continue
		}
		out = append(out, ip.String())
	}
	return sortedUnique(out)
}
