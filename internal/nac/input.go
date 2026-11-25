package nac

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/radrender"
)

// Deps are what the plan needs from the node to become FreeRADIUS input.
type Deps struct {
	Prefix, ConfDir, StateDir, LogDir, Decision string
	// Listen: the addresses RADIUS is taken on ("*" or the pair's shared
	// addresses; R6).
	Listen []string
	// Secret reads a credential's value.
	Secret func(credID string) (string, error)
	// ServerCert reads a certificate's chain and private key.
	ServerCert func(certID string) (chain, key string, err error)
	// Authority reads an authority's chain and current CRL (PEM); the CRL
	// may be empty.
	Authority func(ca *model.CertificateAuthority) (chain, crl string, err error)
	// Switch is what a client's switch reported (zone scopes in the
	// fallback; a run-time file, so its changes need no commit).
	Switch func(clientID string) (SwitchData, bool)
}

// Input is the renderer input for this node. Quarantined MACs are left
// out: they are a run-time file (QuarantineFile).
func (p *Plan) Input(d Deps) (radrender.Input, error) {
	in := radrender.Input{Prefix: d.Prefix, ConfDir: d.ConfDir, StateDir: d.StateDir, LogDir: d.LogDir,
		Decision: d.Decision, Listen: d.Listen, FailMode: p.FailMode()}
	extra := map[int]bool{}
	for _, c := range p.Clients {
		secret, err := d.Secret(c.Secret.ID)
		if err != nil || secret == "" {
			return in, fmt.Errorf("RADIUS client %s: its shared secret has no value on this node", c.Name)
		}
		rc := radrender.Client{Name: c.Name, Prefixes: c.Prefixes(), Secret: secret, Vendor: c.Vendor,
			AccountingOnly: c.AccountingOnly || !p.AccessEnabled(), RadSec: c.RadSec}
		in.Clients = append(in.Clients, rc)
		if c.AccountingPort != 0 && c.AccountingPort != 1813 {
			extra[c.AccountingPort] = true
		}
		if c.RadSec {
			in.RadSecPort = 2083
		}
	}
	for port := range extra {
		in.ExtraAcctPorts = append(in.ExtraAcctPorts, port)
	}
	sort.Ints(in.ExtraAcctPorts)
	if !p.AccessEnabled() {
		return in, nil
	}
	s := p.Settings
	in.Methods = radrender.Methods{EAPTLS: s.EAPTLS, PEAP: s.PEAP, TTLS: s.TTLS, MAB: s.MAB}
	in.TLS.MinVersion = s.TLSMin
	if in.Methods.EAP() {
		// EAP waits for what it needs (a certificate ACME has not issued
		// yet, one made by the same change): MAB and the rest go on, a
		// finding says why, and the stage renders again when it arrives.
		var chain, key string
		err := fmt.Errorf("no server certificate is set (Settings › Certificates)")
		if s.Server.ID != "" {
			chain, key, err = d.ServerCert(s.Server.ID)
		}
		if err != nil {
			p.waitEAP(s, "EAP waits for its server certificate: "+err.Error())
			in.Methods.EAPTLS, in.Methods.PEAP, in.Methods.TTLS = false, false, false
		} else {
			in.TLS.ServerChainPEM, in.TLS.ServerKeyPEM = chain, key
		}
	}
	if in.Methods.EAPTLS {
		for _, ref := range s.TrustedCAs {
			ca := p.CAs[ref.ID]
			if ca == nil {
				continue
			}
			chain, crl, err := d.Authority(ca)
			if err != nil {
				p.waitEAP(s, "authority "+ca.Name+" is left out: "+err.Error())
				continue
			}
			in.TLS.Authorities = append(in.TLS.Authorities, radrender.Authority{Name: ca.Name, ChainPEM: chain, CRLPEM: crl,
				CRL: ca.Source == "testudo" || len(ca.CRLURLs) > 0 || HasCRLPoint(chain)})
			in.TLS.OCSP = in.TLS.OCSP || ca.OCSP
		}
		if len(in.TLS.Authorities) == 0 {
			p.waitEAP(s, "EAP-TLS waits for an authority to trust for client certificates")
			in.Methods.EAPTLS = false
		}
	}
	if in.FailMode == radrender.FailDefaults {
		in.Fallback = p.fallback(d)
	}
	return in, nil
}

// waitEAP notes on the settings why EAP (or part of it) is not offered
// yet; once per message.
func (p *Plan) waitEAP(s *model.NACSettings, msg string) {
	for _, f := range p.Findings {
		if f.ID == s.ID && f.Message == msg {
			return
		}
	}
	p.Findings = append(p.Findings, Finding{Kind: model.KindNACSettings, ID: s.ID, Message: msg})
}

// builtin finds the built-in role (registration, quarantine).
func (p *Plan) builtin(kind string) *model.NACRole {
	ids := make([]string, 0, len(p.Roles))
	for id := range p.Roles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if p.Roles[id].Builtin == kind {
			return p.Roles[id]
		}
	}
	return nil
}

// ReplyFor is a role's reply on one client.
func (p *Plan) ReplyFor(role *model.NACRole, c *model.RADIUSClient, carried []int) (Reply, string) {
	vid, why := p.RoleVLAN(role, c.ID, carried)
	r := Reply{VLAN: vid, Filter: role.Filter}
	session := role.Session
	if session == "" && p.Settings != nil {
		session = p.Settings.Reauth
	}
	if session == "" {
		session = "8h"
	}
	if d, err := time.ParseDuration(session); err == nil {
		r.Session = int(d.Seconds())
	}
	if d, err := time.ParseDuration(role.Idle); err == nil && role.Idle != "" {
		r.Idle = int(d.Seconds())
	}
	return r, why
}

// rendered is a role as the fallback table hands it out.
func (p *Plan) rendered(role *model.NACRole, d Deps) *radrender.Reply {
	if role == nil {
		return nil
	}
	out := &radrender.Reply{Role: role.Name, PerClient: map[string][]radrender.Attr{}}
	for _, c := range p.Clients {
		if c.AccountingOnly {
			continue
		}
		// The VLANs the switch carries stay unknown here: they would make
		// the artifact follow every poll, and a change wait for a
		// confirmation nobody made. Decisions take them (Env.Switch).
		r, why := p.ReplyFor(role, c, nil)
		if why != "" {
			r.VLAN = 0 // no VLAN: the port keeps its own
		}
		out.PerClient[c.Name] = r.Attrs(c.Vendor)
	}
	return out
}

func (p *Plan) fallback(d Deps) radrender.Fallback {
	f := radrender.Fallback{Quarantine: p.rendered(p.builtin("quarantine"), d),
		Registration: p.rendered(p.builtin("registration"), d)}
	clientName := map[string]string{}
	for _, c := range p.Clients {
		clientName[c.ID] = c.Name
	}
	for _, s := range p.Scopes {
		fs := radrender.FallbackScope{Name: s.Name, Mode: s.Mode, Default: p.rendered(p.Roles[s.Default.ID], d)}
		switch s.Applies {
		case "zone":
			// The ports whose access VLAN is in the zone, from the
			// switches' last polls: a run-time file, the scope's
			// condition names it.
			fs.Zone = true
			p.zonePorts(&f, s, d)
		case "ssid":
			fs.SSID = s.SSID
		case "switch", "ports":
			n, ok := clientName[s.Client.ID]
			if !ok {
				continue
			}
			fs.Clients = []string{n}
			if s.Applies == "ports" {
				fs.Ports = ExpandPorts(s.Ports)
				if len(fs.Ports) == 0 {
					continue
				}
			}
		}
		f.Scopes = append(f.Scopes, fs)
	}
	if p.Settings.DefaultMode != "" && p.Settings.DefaultMode != model.NACOff {
		f.Scopes = append(f.Scopes, radrender.FallbackScope{Name: "where no scope applies", Mode: p.Settings.DefaultMode})
	}
	return f
}

// zonePorts adds the ports of a zone scope to the fallback's port table:
// every name a port goes by, on every client whose switch is polled; a
// port a more specific zone scope took stays with it.
func (p *Plan) zonePorts(f *radrender.Fallback, s *model.NACScope, d Deps) {
	if d.Switch == nil {
		return
	}
	for _, c := range p.Clients {
		if c.AccountingOnly {
			continue
		}
		sw, ok := d.Switch(c.ID)
		if !ok {
			continue
		}
		for _, port := range sw.Ports {
			if !p.ZoneHas(s.Zone.ID, port.VID) {
				continue
			}
			for _, n := range port.Names {
				key := c.Name + "|" + n
				if _, taken := f.ZonePorts[key]; taken {
					continue
				}
				if f.ZonePorts == nil {
					f.ZonePorts = map[string]string{}
				}
				f.ZonePorts[key] = s.Name
			}
		}
	}
}

// HasCRLPoint says whether a certificate of the chain names a CRL
// distribution point.
func HasCRLPoint(chainPEM string) bool {
	for _, c := range ParseChain(chainPEM) {
		if len(c.CRLDistributionPoints) > 0 {
			return true
		}
	}
	return false
}

// ParseChain reads the certificates of a PEM chain; what is not one is
// skipped.
func ParseChain(chainPEM string) []*x509.Certificate {
	var out []*x509.Certificate
	rest := []byte(chainPEM)
	for {
		var b *pem.Block
		b, rest = pem.Decode(rest)
		if b == nil {
			return out
		}
		if c, err := x509.ParseCertificate(b.Bytes); err == nil {
			out = append(out, c)
		}
	}
}

// Quarantined are the MACs in quarantine, for the run-time fallback file.
func (p *Plan) Quarantined() []string {
	var out []string
	for mac, e := range p.Endpoints {
		if e.Quarantined {
			out = append(out, mac)
		}
	}
	sort.Strings(out)
	return out
}

var rangeRe = regexp.MustCompile(`^(.*?)(\d+)-(.*?)(\d+)$`)

// ExpandPorts reads a port list such as "Gi1/0/1-24, Gi1/0/48" or
// "1:1-1:48" into port names; at most 4096.
func ExpandPorts(s string) []string {
	var out []string
	for _, item := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		m := rangeRe.FindStringSubmatch(item)
		if m == nil || (m[3] != "" && m[3] != m[1]) {
			out = append(out, item)
			continue
		}
		lo, _ := strconv.Atoi(m[2])
		hi, _ := strconv.Atoi(m[4])
		if hi < lo || hi-lo > 4096 {
			out = append(out, item)
			continue
		}
		for i := lo; i <= hi && len(out) < 4096; i++ {
			out = append(out, m[1]+strconv.Itoa(i))
		}
	}
	return out
}

// ClientFor finds the client a request came from.
func (p *Plan) ClientFor(addr netip.Addr, shortname string) *model.RADIUSClient {
	for _, c := range p.Clients {
		if shortname != "" && c.Name == shortname {
			return c
		}
	}
	for _, c := range p.Clients {
		for _, pf := range c.Prefixes() {
			if pf.Contains(addr) {
				return c
			}
		}
	}
	return nil
}
