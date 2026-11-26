package confstore

import (
	"net"
	"net/netip"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
)

// Derived objects follow their source (I3 of docs/integration/
// adr-journeys.md): a DNS record of a host publishes the host's addresses,
// a DHCP reservation for a host gives out the host's address in the subnet
// to the host's hardware address under its name. The checks and the
// renderers read them through these functions, so they agree.

// hostAddrs are a host's single addresses (not networks or ranges).
func hostAddrs(h *model.Host) []netip.Addr {
	var out []netip.Addr
	for _, a := range h.Addresses {
		if ip, err := netip.ParseAddr(a); err == nil {
			out = append(out, ip.Unmap())
		}
	}
	return out
}

// RecordValues are the values an A or AAAA record answers with: its own,
// or its host's addresses of its type. Other types answer their value.
func (s *State) RecordValues(r *model.DNSRecord) []string {
	if r.Target.ID == "" {
		return []string{r.Value}
	}
	h, ok := s.peek(model.KindHost, r.Target.ID).(*model.Host)
	if !ok {
		return nil
	}
	var out []string
	for _, a := range hostAddrs(h) {
		if (r.Type == "A") == a.Is4() && (r.Type == "A" || r.Type == "AAAA") {
			out = append(out, a.String())
		}
	}
	return out
}

// FollowReservation is a reservation with its host's values: the host's
// hardware address, its address in subnet, and its name unless the
// reservation names the client itself. ok is false when the host is gone.
func (s *State) FollowReservation(r model.DHCPReservation, subnet *net.IPNet) (model.DHCPReservation, bool) {
	if r.HostRef.ID == "" {
		return r, true
	}
	h, ok := s.peek(model.KindHost, r.HostRef.ID).(*model.Host)
	if !ok {
		return r, false
	}
	r.MAC = h.MAC
	r.Address = ""
	for _, a := range hostAddrs(h) {
		if subnet != nil && subnet.Contains(net.IP(a.AsSlice())) {
			r.Address = a.String()
			break
		}
	}
	if r.Hostname == "" && model.ValidHostname(strings.ToLower(h.Name)) {
		r.Hostname = strings.ToLower(h.Name)
	}
	return r, true
}

// nameOf is an object's name for a message, its ID when it is gone.
func (s *State) nameOf(kind model.Kind, id string) string {
	if e := s.peek(kind, id); e != nil {
		return e.GetMeta().Name
	}
	return id
}

// NATTarget is the address a translation leads to: its own, or its
// host's first single address (IPv4 first).
func (s *State) NATTarget(n *model.NATRule) string {
	if n.TranslateHost.ID == "" {
		return n.TranslateTo
	}
	h, ok := s.peek(model.KindHost, n.TranslateHost.ID).(*model.Host)
	if !ok {
		return ""
	}
	as := hostAddrs(h)
	for _, a := range as {
		if a.Is4() {
			return a.String()
		}
	}
	if len(as) > 0 {
		return as[0].String()
	}
	return ""
}

// FollowNAT is a translation with its host's address in TranslateTo; the
// rule itself when it names an address.
func (s *State) FollowNAT(n *model.NATRule) *model.NATRule {
	if n.TranslateHost.ID == "" {
		return n
	}
	c := *n
	c.TranslateTo = s.NATTarget(n)
	return &c
}

// natChecks: a translation names its target once, and a host it leads to
// has an address.
func natChecks(s *State, add func(model.Entity, string, string, ...any)) {
	for _, e := range sortedByName(s.objects[model.KindNATRule]) {
		n := e.(*model.NATRule)
		switch {
		case n.TranslateHost.ID != "" && n.TranslateTo != "":
			add(n, "translate_to", "a translation to a host takes its address from the host: leave the address empty")
		case n.TranslateHost.ID != "" && s.NATTarget(n) == "":
			add(n, "translate_host", "host %q has no single address to translate to", s.nameOf(model.KindHost, n.TranslateHost.ID))
		case n.TranslateHost.ID == "" && n.TranslateTo == "" && n.Type != "masquerade":
			add(n, "translate_to", "a %s needs an address or a host to translate to", n.Type)
		}
	}
}

// InterfacesByName lists the objects whose interface references still
// hold a device name (from before interfaces were referenced by ID): the
// consistency checks report them.
func (s *State) InterfacesByName() []Use {
	var out []Use
	for kind, objs := range s.objects {
		for _, e := range objs {
			if hasInterfaceNames(e) {
				out = append(out, Use{Kind: kind, ID: e.GetMeta().ID, Name: e.GetMeta().Name})
			}
		}
	}
	return out
}
