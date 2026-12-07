package web

import (
	"crypto/tls"
	"errors"
	"log"
	"net"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// The portal's certificate (docs/decisions/0038-portal-sign-in.md): the
// one it names, or one the local authority issues for its host name and
// the node's addresses in its zones, kept in memory and issued again when
// those change or it nears its end.

type portalCert struct {
	mu    sync.Mutex
	cert  *tls.Certificate
	key   string // what the certificate was made from
	until time.Time
}

func (c *portalCert) get(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cert == nil {
		return nil, errors.New("the portal has no certificate")
	}
	return c.cert, nil
}

// update makes the certificate the portal wants now, when it differs.
func (c *portalCert) update(s *Server, st *confstore.State, p *model.CaptivePortal) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !p.Certificate.IsZero() {
		o, ok := st.Get(model.KindCertificate, p.Certificate.ID)
		if !ok {
			log.Printf("portal %s: its certificate is gone", p.Name)
			return
		}
		cert := o.(*model.Certificate)
		key := "ref:" + cert.ID + "/" + strconv.FormatInt(int64(cert.Version), 10)
		if key == c.key {
			return
		}
		if cert.ChainPEM == "" || cert.KeyRef == "" {
			log.Printf("portal %s: the certificate %s has no chain and key on this node", p.Name, cert.Name)
			return
		}
		keyPEM, err := s.Engine.Secret(cert.KeyRef)
		if err == nil {
			var pair tls.Certificate
			if pair, err = tls.X509KeyPair([]byte(cert.ChainPEM), keyPEM); err == nil {
				c.cert, c.key, c.until = &pair, key, time.Time{}
				return
			}
		}
		log.Printf("portal %s: certificate %s: %v", p.Name, cert.Name, err)
		return
	}
	names := portalNames(s, st, p)
	key := "ca:" + strings.Join(names, ",")
	if key == c.key && time.Until(c.until) > 14*24*time.Hour {
		return
	}
	chain, keyPEM, until, err := s.Engine.IssueEphemeral(names)
	if err == nil {
		var pair tls.Certificate
		if pair, err = tls.X509KeyPair(chain, keyPEM); err == nil {
			c.cert, c.key, c.until = &pair, key, until
			return
		}
	}
	log.Printf("portal %s: issuing its certificate: %v", p.Name, err)
}

// portalNames are what the portal's own certificate names: its host name,
// the node's addresses on the interfaces of its zones and the virtual
// addresses its HA pair keeps there. A guest reaches the portal of a pair
// on the virtual address (it is the zone's gateway), and the portal sends
// the browser on to HTTPS on the address it was asked on.
func portalNames(s *Server, st *confstore.State, p *model.CaptivePortal) []string {
	site, node := s.Engine.NodeLocation(st)
	var here []*model.Interface
	for _, o := range st.List(model.KindInterface) {
		if model.AppliesTo(o, site, node) {
			here = append(here, o.(*model.Interface))
		}
	}
	var pairs []*model.HAPair
	for _, o := range st.List(model.KindHAPair) {
		pair := o.(*model.HAPair)
		if pair.Enabled && model.AppliesTo(pair, site, node) && slices.ContainsFunc(pair.Nodes, func(n model.Ref[model.ClusterNode]) bool { return n.ID == node }) {
			pairs = append(pairs, pair)
		}
	}
	return portalNamesOf(p, here, pairs)
}

// portalNamesOf picks the names from the node's interfaces and the
// virtual addresses of its HA pairs on them.
func portalNamesOf(p *model.CaptivePortal, ifaces []*model.Interface, pairs []*model.HAPair) []string {
	zones := map[string]bool{}
	for _, z := range p.Zones {
		zones[z.ID] = true
	}
	var ips []string
	add := func(cidr string) {
		if ip, _, err := net.ParseCIDR(cidr); err == nil && !slices.Contains(ips, ip.String()) {
			ips = append(ips, ip.String())
		}
	}
	inZone := map[string]bool{}
	for _, i := range ifaces {
		if !i.Enabled || !zones[i.Zone.ID] {
			continue
		}
		inZone[i.ID] = true
		for _, a := range i.Addresses {
			add(a)
		}
	}
	for _, pair := range pairs {
		for _, in := range pair.Instances {
			if inZone[in.Interface.ID] {
				for _, a := range in.VirtualIPs {
					add(a)
				}
			}
		}
	}
	sort.Strings(ips)
	var out []string
	if p.Hostname != "" {
		out = append(out, strings.ToLower(p.Hostname))
	}
	out = append(out, ips...)
	if len(out) == 0 {
		out = []string{"testudo-portal"}
	}
	return out
}
