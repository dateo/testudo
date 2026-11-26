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
