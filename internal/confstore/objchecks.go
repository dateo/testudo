package confstore

import (
	"strings"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/services"
)

// objectChecks keep hosts, services and their groups meaningful: a host
// names an address or a DNS name, a group does not contain itself, ports
// go with protocols that have them, catalogue entries exist.
func objectChecks(s *State, add func(model.Entity, string, string, ...any)) {
	for _, e := range sortedByName(s.objects[model.KindHost]) {
		h := e.(*model.Host)
		if len(h.Addresses) == 0 && len(h.FQDNs) == 0 {
			add(h, "addresses", "a host needs an address or a DNS name")
		}
	}
	for _, kind := range []model.Kind{model.KindHostGroup, model.KindServiceGroup} {
		for _, e := range sortedByName(s.objects[kind]) {
			if groupCycle(s, e.GetMeta().ID, e.GetMeta().ID, map[string]bool{}) {
				add(e, "members", "%s contains itself through its members", e.GetMeta().Name)
			}
		}
	}
	catalog := map[string]bool{}
	for _, c := range services.Catalog() {
		catalog[strings.ToLower(c.Name)] = true
	}
	for _, e := range sortedByName(s.objects[model.KindServiceGroup]) {
		g := e.(*model.ServiceGroup)
		for _, n := range g.Catalog {
			if !catalog[strings.ToLower(n)] {
				add(g, "catalog", "%q is not in the service catalogue", n)
			}
		}
	}
	for _, e := range sortedByName(s.objects[model.KindService]) {
		v := e.(*model.Service)
		switch v.Protocol {
		case "icmp", "icmpv6", "any":
			if len(v.Ports) > 0 || len(v.SourcePorts) > 0 {
				add(v, "ports", "%s has no ports", v.Protocol)
			}
		default:
			if v.ICMPType != "" {
				add(v, "icmp_type", "an ICMP type goes with icmp or icmpv6")
			}
		}
	}
}

// groupCycle reports a host or service group that reaches start through
// its members.
func groupCycle(s *State, start, at string, seen map[string]bool) bool {
	if seen[at] {
		return false
	}
	seen[at] = true
	var members []model.ObjRef
	switch g := s.peek(model.KindHostGroup, at).(type) {
	case *model.HostGroup:
		members = g.Members
	}
	if g, ok := s.peek(model.KindServiceGroup, at).(*model.ServiceGroup); ok {
		members = g.Members
	}
	for _, m := range members {
		if m.ID == start || groupCycle(s, start, m.ID, seen) {
			return true
		}
	}
	return false
}
