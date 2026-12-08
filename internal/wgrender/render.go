// Package wgrender turns the configuration model into the WireGuard devices
// of one node, and into the configuration a client needs to connect.
//
// Render is pure: the current time is an input, because a peer past its
// expiry is left out.
package wgrender

import (
	"fmt"
	"net"
	"sort"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/mesh"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
)

// Options are the node-local facts the model does not hold.
type Options struct {
	SiteID, NodeID string
	Now            time.Time
}

// Result is the desired WireGuard state of the node.
type Result struct {
	Devices []netops.WGDeviceSpec `json:"devices"`
	// NextExpiry is when the next peer expires and the result has to be
	// rendered again; zero when no peer has an expiry ahead.
	NextExpiry time.Time `json:"next_expiry,omitzero"`
	// Expired names the peers that were left out because they expired.
	Expired []string `json:"expired,omitempty"`
}

func effective[T model.Entity](st *confstore.State, opt Options, kind model.Kind, errs *[]string) []T {
	var out []T
	for _, e := range st.List(kind) {
		if !model.AppliesTo(e, opt.SiteID, opt.NodeID) {
			continue
		}
		eff, _, err := model.Effective(e, opt.SiteID, opt.NodeID)
		if err != nil {
			*errs = append(*errs, fmt.Sprintf("%s %q: %v", kind, e.GetMeta().Name, err))
			continue
		}
		out = append(out, eff.(T))
	}
	return out
}

// Render builds the devices for the node.
func Render(st *confstore.State, opt Options) (Result, error) {
	var res Result
	var errs []string
	fail := func(e model.Entity, format string, a ...any) {
		errs = append(errs, fmt.Sprintf("%s %q: %s", e.Kind(), e.GetMeta().Name, fmt.Sprintf(format, a...)))
	}
	tunnels := map[string]int{} // tunnel id -> index in res.Devices
	names := map[string]string{}
	ports := map[int]string{}
	for _, t := range effective[*model.WGTunnel](st, opt, model.KindWGTunnel, &errs) {
		if !t.Enabled {
			continue
		}
		if other, dup := names[t.Device]; dup {
			fail(t, "device %s is already used by tunnel %q", t.Device, other)
			continue
		}
		if other, dup := ports[t.ListenPort]; dup {
			fail(t, "port %d is already used by tunnel %q", t.ListenPort, other)
			continue
		}
		names[t.Device], ports[t.ListenPort] = t.Name, t.Name
		addrs := append([]string(nil), t.Addresses...)
		sort.Strings(addrs)
		res.Devices = append(res.Devices, netops.WGDeviceSpec{Name: t.Device, ListenPort: t.ListenPort, MTU: t.MTU,
			Addresses: addrs, KeyRef: t.KeyRef, Peers: []netops.WGPeerSpec{}})
		tunnels[t.ID] = len(res.Devices) - 1
	}
	type claim struct {
		net  *net.IPNet
		peer string
	}
	claims := map[string][]claim{}
	keys := map[string]string{}
	peers := effective[*model.WGPeer](st, opt, model.KindWGPeer, &errs)
	sort.Slice(peers, func(i, j int) bool { return peers[i].Name < peers[j].Name })
	for _, p := range peers {
		i, ok := tunnels[p.Tunnel.ID]
		if !p.Enabled || !ok {
			continue
		}
		if p.Device.ID != "" && !deviceActive(st, p.Device.ID) {
			continue // a phone's own peer lasts only while the phone may act
		}
		dev := &res.Devices[i]
		if p.ExpiresAt != nil {
			if !p.ExpiresAt.After(opt.Now) {
				res.Expired = append(res.Expired, p.Name)
				continue
			}
			if res.NextExpiry.IsZero() || p.ExpiresAt.Before(res.NextExpiry) {
				res.NextExpiry = *p.ExpiresAt
			}
		}
		if other, dup := keys[dev.Name+"/"+p.PublicKey]; dup {
			fail(p, "has the same public key as peer %q on this tunnel", other)
			continue
		}
		keys[dev.Name+"/"+p.PublicKey] = p.Name
		allowed := append([]string(nil), p.AllowedIPs...)
		sort.Strings(allowed)
		// WireGuard routes by allowed IPs: two peers of one device cannot
		// both claim an address.
		overlap := false
		for _, a := range allowed {
			_, n, err := net.ParseCIDR(a)
			if err != nil {
				continue
			}
			for _, c := range claims[dev.Name] {
				if c.net.Contains(n.IP) || n.Contains(c.net.IP) {
					fail(p, "allowed IP %s overlaps with peer %q on this tunnel", a, c.peer)
					overlap = true
				}
			}
			claims[dev.Name] = append(claims[dev.Name], claim{n, p.Name})
		}
		if overlap {
			continue
		}
		dev.Peers = append(dev.Peers, netops.WGPeerSpec{PublicKey: p.PublicKey, PresharedRef: p.PresharedRef,
			AllowedIPs: allowed, Endpoint: p.Endpoint, Keepalive: p.Keepalive})
	}
	// The fabric's tunnels: one device per peer node, color and slot, each
	// with a single peer, so that the kernel's routing (filled by BGP)
	// decides which tunnel a packet takes.
	plan, err := mesh.Build(st, opt.SiteID, opt.NodeID)
	if err != nil {
		errs = append(errs, err.Error())
	}
	for _, t := range plan.Tunnels {
		if other, dup := names[t.Device]; dup {
			errs = append(errs, fmt.Sprintf("fabric tunnel %s: the device is already used by tunnel %q", t.Device, other))
			continue
		}
		if other, dup := ports[t.ListenPort]; dup {
			errs = append(errs, fmt.Sprintf("fabric tunnel %s: port %d is already used by tunnel %q", t.Device, t.ListenPort, other))
			continue
		}
		names[t.Device], ports[t.ListenPort] = "fabric", "fabric"
		res.Devices = append(res.Devices, netops.WGDeviceSpec{Name: t.Device, ListenPort: t.ListenPort, MTU: mesh.MTU,
			Addresses: []string{t.Local}, KeyRef: mesh.KeyRef, Peers: []netops.WGPeerSpec{{PublicKey: t.PeerKey,
				AllowedIPs: []string{"0.0.0.0/0", "::/0"}, Endpoint: t.Endpoint, Keepalive: mesh.Keepalive}}})
	}
	sort.Slice(res.Devices, func(i, j int) bool { return res.Devices[i].Name < res.Devices[j].Name })
	if len(errs) > 0 {
		return res, fmt.Errorf("wgrender: %s", strings.Join(errs, "; "))
	}
	return res, nil
}

// Placeholders stand in for the two secrets the server does not have or
// does not show again: the client's private key and the preshared key.
const (
	PrivateKeyPlaceholder   = "<the private key generated on the device>"
	PresharedKeyPlaceholder = "<the preshared key shown when it was created>"
)

// Client is what a peer's own device needs to connect, without its
// private key: the app of a phone builds its tunnel from it (ADR 0042).
type Client struct {
	Name      string   `json:"name"`
	Addresses []string `json:"addresses"`
	DNS       []string `json:"dns,omitempty"`
	MTU       int      `json:"mtu,omitempty"`
	// Server is the tunnel's side.
	ServerName      string   `json:"server_name"`
	ServerPublicKey string   `json:"server_public_key"`
	Endpoint        string   `json:"endpoint"`
	AllowedIPs      []string `json:"allowed_ips"`
	Keepalive       int      `json:"keepalive,omitempty"`
	Preshared       bool     `json:"preshared,omitempty"`
}

// ClientFor is the client side of the peer peerID. A split-tunnel
// client routes the tunnel's networks, what its user may reach now
// (UserRoutes: standing access, grants in force, its groups' routes) and
// the tunnel's static client routes.
func ClientFor(st *confstore.State, peerID string) (Client, error) {
	e, ok := st.Get(model.KindWGPeer, peerID)
	if !ok {
		return Client{}, confstore.ErrNotFound
	}
	p := e.(*model.WGPeer)
	te, ok := st.Get(model.KindWGTunnel, p.Tunnel.ID)
	if !ok {
		return Client{}, fmt.Errorf("wgrender: the peer's tunnel does not exist")
	}
	t := te.(*model.WGTunnel)
	if t.Endpoint == "" {
		return Client{}, fmt.Errorf("tunnel %q has no public endpoint; set one so clients know where to connect", t.Name)
	}
	c := Client{Name: p.Name, DNS: t.DNS, MTU: t.MTU, ServerName: t.Name, ServerPublicKey: t.PublicKey,
		Endpoint: t.Endpoint, Keepalive: p.Keepalive, Preshared: p.PresharedRef != ""}
	// The client's own addresses are the host routes it is allowed to use.
	for _, a := range p.AllowedIPs {
		if ip, n, err := net.ParseCIDR(a); err == nil {
			if ones, bits := n.Mask.Size(); ones == bits {
				c.Addresses = append(c.Addresses, ip.String()+fmt.Sprintf("/%d", bits))
			}
		}
	}
	if len(c.Addresses) == 0 {
		return Client{}, fmt.Errorf("peer %q has no single address among its allowed IPs to use as its own", p.Name)
	}
	c.AllowedIPs = []string{"0.0.0.0/0", "::/0"}
	if !p.FullTunnel {
		c.AllowedIPs = nil
		for _, a := range t.Addresses {
			if _, n, err := net.ParseCIDR(a); err == nil {
				c.AllowedIPs = append(c.AllowedIPs, n.String())
			}
		}
		// What the user may reach (#145), then the tunnel's static
		// networks, if it has any.
		seen := map[string]bool{}
		for _, a := range c.AllowedIPs {
			seen[a] = true
		}
		for _, a := range append(UserRoutes(st, p, t), prefixes(t.ClientRoutes)...) {
			if !seen[a] {
				seen[a] = true
				c.AllowedIPs = append(c.AllowedIPs, a)
			}
		}
	}
	return c, nil
}

// ClientConfig is the wg-quick file of the peer peerID, with placeholders
// for its keys.
func ClientConfig(st *confstore.State, peerID string) (string, error) {
	c, err := ClientFor(st, peerID)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "[Interface]\n# %s\nPrivateKey = %s\n", c.Name, PrivateKeyPlaceholder)
	fmt.Fprintf(&b, "Address = %s\n", strings.Join(c.Addresses, ", "))
	if len(c.DNS) > 0 {
		fmt.Fprintf(&b, "DNS = %s\n", strings.Join(c.DNS, ", "))
	}
	if c.MTU > 0 {
		fmt.Fprintf(&b, "MTU = %d\n", c.MTU)
	}
	fmt.Fprintf(&b, "\n[Peer]\n# %s\nPublicKey = %s\n", c.ServerName, c.ServerPublicKey)
	if c.Preshared {
		fmt.Fprintf(&b, "PresharedKey = %s\n", PresharedKeyPlaceholder)
	}
	fmt.Fprintf(&b, "AllowedIPs = %s\nEndpoint = %s\n", strings.Join(c.AllowedIPs, ", "), c.Endpoint)
	if c.Keepalive > 0 {
		fmt.Fprintf(&b, "PersistentKeepalive = %d\n", c.Keepalive)
	}
	return b.String(), nil
}

// deviceActive: the paired phone exists and is not disabled.
func deviceActive(st *confstore.State, id string) bool {
	e, ok := st.Get(model.KindMobileDevice, id)
	return ok && !e.(*model.MobileDevice).Disabled
}
