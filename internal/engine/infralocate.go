package engine

import (
	"context"
	"errors"
	"net/netip"
	"strings"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/model"
)

// "Where is it plugged in?" (network devices ADR N7): a MAC, an address,
// a host or a device name, resolved to its edge port and the path to this
// firewall, ending at the Testudo interface its VLAN arrives on and that
// interface's zone.

// Located is a location with Testudo's side of it.
type Located struct {
	infra.Location
	Query string `json:"query"`
	// Host is the host object of the MAC or address, if there is one.
	Host *HostRef `json:"host,omitempty"`
	// Interface and Zone are where the VLAN arrives at Testudo.
	Interface string `json:"interface,omitempty"`
	Zone      string `json:"zone,omitempty"`
	ZoneID    string `json:"zone_id,omitempty"`
}

// HostRef names a host object.
type HostRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ErrNotLocated is a query no device's tables know.
var ErrNotLocated = errors.New("no switch has learned that address")

// InfraLocate answers where q is plugged in.
func (e *Engine) InfraLocate(ctx context.Context, q string) (Located, error) {
	q = strings.TrimSpace(q)
	out := Located{Query: q}
	if e.store == nil {
		return out, ErrNotLocated
	}
	devs, err := e.store.InfraDevices(ctx)
	if err != nil {
		return out, err
	}
	var st *confstore.State
	if e.conf.store != nil {
		st = e.conf.store.Current()
	}
	mac := e.macOf(devs, st, q)
	if mac == "" {
		return out, ErrNotLocated
	}
	self := ""
	for _, d := range devs {
		if d.Profile == "local" {
			self = d.ID
		}
	}
	m := infra.Build(devs)
	loc, ok := infra.Locate(devs, m, infra.Roles(devs, m), mac, self)
	if !ok {
		return out, ErrNotLocated
	}
	out.Location = loc
	if st != nil {
		out.Host = hostOf(st, loc.MAC, loc.IP)
		out.Interface, out.Zone, out.ZoneID = arrival(st, loc.TestudoPort, loc.VLAN)
	}
	return out, nil
}

// macOf turns a query into a MAC: a MAC as it is; an address through any
// device's ARP table or the discovery inventory; a name through the
// inventory's host names and the host objects' addresses and MACs.
func (e *Engine) macOf(devs []infra.Device, st *confstore.State, q string) string {
	if m := infra.NormMAC(q); strings.Count(m, ":") == 5 {
		return m
	}
	ips := map[string]bool{}
	if a, err := netip.ParseAddr(q); err == nil {
		ips[a.String()] = true
	}
	if st != nil {
		for _, o := range st.List(model.KindHost) {
			h := o.(*model.Host)
			if !strings.EqualFold(h.Name, q) {
				continue
			}
			if h.MAC != "" {
				return infra.NormMAC(h.MAC)
			}
			for _, a := range h.Addresses {
				if ad, err := netip.ParseAddr(a); err == nil {
					ips[ad.String()] = true
				}
			}
		}
	}
	if e.inventory != nil {
		for _, d := range e.inventory.Snapshot() {
			if (ips[d.IP] || (d.Hostname != "" && strings.EqualFold(d.Hostname, q))) && d.MAC != "" {
				return infra.NormMAC(d.MAC)
			}
		}
	}
	for _, d := range devs {
		for _, a := range d.ARP {
			if ips[a.IP] {
				return a.MAC
			}
		}
	}
	return ""
}

// hostOf is the host object with this MAC or address.
func hostOf(st *confstore.State, mac, ip string) *HostRef {
	for _, o := range st.List(model.KindHost) {
		h := o.(*model.Host)
		if mac != "" && infra.NormMAC(h.MAC) == mac {
			return &HostRef{ID: h.ID, Name: h.Name}
		}
		for _, a := range h.Addresses {
			if ip != "" && a == ip {
				return &HostRef{ID: h.ID, Name: h.Name}
			}
		}
	}
	return nil
}

// arrival is the Testudo interface a VLAN arrives on at a port (the VLAN
// interface on that port with that id, else the port itself) and its
// zone.
func arrival(st *confstore.State, port string, vlan int) (iface, zone, zoneID string) {
	if port == "" {
		return "", "", ""
	}
	iface = port
	if vlan > 0 {
		for _, o := range st.List(model.KindVLAN) {
			v := o.(*model.VLAN)
			if v.VID != vlan {
				continue
			}
			if p, ok := st.Get(model.KindInterface, v.Parent.ID); ok && p.(*model.Interface).Device == port {
				iface = v.Device
				break
			}
		}
	}
	for _, o := range st.List(model.KindInterface) {
		i := o.(*model.Interface)
		if i.Device != iface || i.Zone.ID == "" {
			continue
		}
		if z, ok := st.Get(model.KindZone, i.Zone.ID); ok {
			return iface, z.GetMeta().Name, i.Zone.ID
		}
	}
	return iface, "", ""
}
