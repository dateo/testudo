// Package nac is Testudo's network access control (docs/development/design-system/nac/
// adr-nac.md): what one node's FreeRADIUS is configured with, and how a
// request is decided. Plan compiles the model once per change; the
// renderer input and the decision API both read it.
package nac

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// Plan is the model as one node needs it for network access.
type Plan struct {
	Site, Node string
	// Settings are the node's effective settings: the node's object, else
	// the site's, else the global one; nil when there is none.
	Settings *model.NACSettings
	// Clients that apply here, enabled, by name.
	Clients []*model.RADIUSClient
	// Scopes that apply here, most specific first.
	Scopes []*model.NACScope
	// Policies that apply here, enabled, in order (first match wins).
	Policies []*model.NACPolicy
	Roles    map[string]*model.NACRole
	// Endpoints by MAC (lower case, colon separated).
	Endpoints map[string]*model.NACEndpoint
	CAs       map[string]*model.CertificateAuthority
	// ZoneVLANs are the VLANs of each zone on the site's nodes.
	ZoneVLANs map[string][]ZoneVLAN
	// UserNames and GroupNames name the users and groups policies refer to.
	UserNames  map[string]string
	GroupNames map[string]string
	// Names name the other objects conditions refer to (hosts, host
	// groups, device kinds, sites), for "Why this role".
	Names map[string]string
	// Findings are problems the plan has (an ambiguous role VLAN, two
	// scopes on the same ports); they are shown, the plan still applies.
	Findings []Finding
}

// ZoneVLAN is one VLAN a zone has on a node of the site.
type ZoneVLAN struct {
	VID    int    `json:"vid"`
	Device string `json:"device"`
	Node   string `json:"node"`
}

// Finding is something about the plan a person should look at.
type Finding struct {
	Kind    model.Kind `json:"kind"`
	ID      string     `json:"id"`
	Message string     `json:"message"`
}

// Enabled says whether FreeRADIUS runs on this node: some client applies
// here (accounting-only clients need it too, R9).
func (p *Plan) Enabled() bool { return len(p.Clients) > 0 }

// AccessEnabled says whether access requests are decided here.
func (p *Plan) AccessEnabled() bool { return p.Settings != nil && p.Settings.Enabled }

// FailMode is the effective fail mode (R4).
func (p *Plan) FailMode() string { return p.Settings.EffectiveFailMode() }

// Compile builds the plan for one node.
func Compile(st *confstore.State, site, node string) (*Plan, error) {
	p := &Plan{Site: site, Node: node, Roles: map[string]*model.NACRole{},
		Endpoints: map[string]*model.NACEndpoint{}, CAs: map[string]*model.CertificateAuthority{},
		ZoneVLANs: map[string][]ZoneVLAN{}, UserNames: map[string]string{}, GroupNames: map[string]string{}, Names: map[string]string{}}
	for _, k := range []model.Kind{model.KindHost, model.KindHostGroup, model.KindDeviceClass, model.KindSite} {
		for _, e := range st.List(k) {
			p.Names[e.GetMeta().ID] = e.GetMeta().Name
		}
	}
	for _, e := range st.List(model.KindUser) {
		p.UserNames[e.GetMeta().ID] = e.(*model.User).Username
	}
	for _, e := range st.List(model.KindGroup) {
		p.GroupNames[e.GetMeta().ID] = e.GetMeta().Name
	}
	effective := func(e model.Entity) (model.Entity, bool) {
		if !model.AppliesTo(e, site, node) {
			return nil, false
		}
		out, _, err := model.Effective(e, site, node)
		if err != nil {
			return nil, false
		}
		return out, true
	}
	// Settings: the most specific scope wins.
	rank := map[string]int{"global": 0, "site": 1, "node": 2}
	best := -1
	for _, e := range st.List(model.KindNACSettings) {
		x, ok := effective(e)
		if !ok {
			continue
		}
		if r := rank[e.GetMeta().Scope.Level()]; r > best {
			best, p.Settings = r, x.(*model.NACSettings)
		}
	}
	for _, e := range st.List(model.KindRADIUSClient) {
		if x, ok := effective(e); ok && x.(*model.RADIUSClient).Enabled {
			p.Clients = append(p.Clients, x.(*model.RADIUSClient))
		}
	}
	for _, e := range st.List(model.KindNACRole) {
		r := e.(*model.NACRole)
		p.Roles[r.ID] = r
	}
	for _, e := range st.List(model.KindNACEndpoint) {
		ep := e.(*model.NACEndpoint)
		p.Endpoints[NormalizeMAC(ep.MAC)] = ep
	}
	for _, e := range st.List(model.KindCertificateAuthority) {
		c := e.(*model.CertificateAuthority)
		p.CAs[c.ID] = c
	}
	for _, e := range st.List(model.KindNACPolicy) {
		if x, ok := effective(e); ok && x.(*model.NACPolicy).Enabled {
			p.Policies = append(p.Policies, x.(*model.NACPolicy))
		}
	}
	sort.SliceStable(p.Policies, func(i, j int) bool {
		if p.Policies[i].Sequence != p.Policies[j].Sequence {
			return p.Policies[i].Sequence < p.Policies[j].Sequence
		}
		return p.Policies[i].Name < p.Policies[j].Name
	})
	for _, e := range st.List(model.KindNACScope) {
		x, ok := effective(e)
		if !ok {
			continue
		}
		s := x.(*model.NACScope)
		if s.Applies == "site" && s.Site.ID != site {
			continue
		}
		p.Scopes = append(p.Scopes, s)
	}
	sort.SliceStable(p.Scopes, func(i, j int) bool {
		a, b := Specificity(p.Scopes[i].Applies), Specificity(p.Scopes[j].Applies)
		if a != b {
			return a > b
		}
		return p.Scopes[i].Name < p.Scopes[j].Name
	})
	p.zoneVLANs(st)
	p.check()
	p.checkRemediation(st)
	return p, nil
}

// checkRemediation: quarantined devices see why and what to do on a
// captive portal of the quarantine role's zone ("remediation page only");
// without one they see nothing.
func (p *Plan) checkRemediation(st *confstore.State) {
	q := p.builtin("quarantine")
	if q == nil || !p.AccessEnabled() {
		return
	}
	for _, o := range st.List(model.KindCaptivePortal) {
		if cp := o.(*model.CaptivePortal); cp.Enabled {
			for _, z := range cp.Zones {
				if z.ID == q.Zone.ID {
					return
				}
			}
		}
	}
	p.Findings = append(p.Findings, Finding{Kind: model.KindNACRole, ID: q.ID,
		Message: "quarantined devices see no page: add the zone " + p.name(q.Zone.ID) + " to a captive portal, which then shows them why and what to do"})
}

// Specificity orders scopes: ports, switch, Wi-Fi network, zone, site.
func Specificity(applies string) int {
	switch applies {
	case "ports":
		return 4
	case "switch":
		return 3
	case "ssid":
		return 2
	case "zone":
		return 1
	}
	return 0
}

// zoneVLANs finds each zone's VLANs on the nodes of the site: a vlan
// object's device is in the zone its interface object names.
func (p *Plan) zoneVLANs(st *confstore.State) {
	siteNodes := map[string]bool{p.Node: true}
	for _, e := range st.List(model.KindClusterNode) {
		if n := e.(*model.ClusterNode); n.Site.ID == p.Site && p.Site != "" {
			siteNodes[n.ID] = true
		}
	}
	nodeOf := func(e model.Entity) string {
		s := e.GetMeta().Scope
		if s.Level() == "node" {
			return s.Target()
		}
		return ""
	}
	zoneOf := map[string]string{} // node|device -> zone id
	for _, e := range st.List(model.KindInterface) {
		i := e.(*model.Interface)
		if i.Zone.ID != "" {
			zoneOf[nodeOf(e)+"|"+i.Device] = i.Zone.ID
		}
	}
	for _, e := range st.List(model.KindVLAN) {
		v := e.(*model.VLAN)
		n := nodeOf(e)
		if n != "" && !siteNodes[n] {
			continue
		}
		z := zoneOf[n+"|"+v.Device]
		if z == "" {
			z = zoneOf["|"+v.Device]
		}
		if z == "" {
			continue
		}
		p.ZoneVLANs[z] = append(p.ZoneVLANs[z], ZoneVLAN{VID: v.VID, Device: v.Device, Node: n})
	}
	for z := range p.ZoneVLANs {
		vs := p.ZoneVLANs[z]
		sort.Slice(vs, func(i, j int) bool { return vs[i].VID < vs[j].VID })
	}
}

// RoleVLAN resolves the VLAN a role hands out on a client (R3a): the
// role's choice for that client, else for the site, else the zone's only
// VLAN on the site among those the switch carries (carried nil: unknown,
// every VLAN counts). Zero and a reason when it cannot be decided.
func (p *Plan) RoleVLAN(role *model.NACRole, clientID string, carried []int) (int, string) {
	for _, c := range role.VLANs {
		if c.Client.ID != "" && c.Client.ID == clientID {
			return c.VID, ""
		}
	}
	for _, c := range role.VLANs {
		if c.Client.ID == "" && (c.Site.ID == "" || c.Site.ID == p.Site) {
			return c.VID, ""
		}
	}
	seen := map[int]bool{}
	var cands []int
	for _, v := range p.ZoneVLANs[role.Zone.ID] {
		if seen[v.VID] {
			continue
		}
		seen[v.VID] = true
		if carried == nil || containsInt(carried, v.VID) {
			cands = append(cands, v.VID)
		}
	}
	switch len(cands) {
	case 1:
		return cands[0], ""
	case 0:
		return 0, fmt.Sprintf("role %s: its zone has no VLAN on this site that the switch carries", role.Name)
	}
	return 0, fmt.Sprintf("role %s: its zone has VLANs %s here; choose one", role.Name, joinInts(cands))
}

func containsInt(xs []int, x int) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func joinInts(xs []int) string {
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = fmt.Sprint(x)
	}
	return strings.Join(s, " and ")
}

// check records the plan's findings.
func (p *Plan) check() {
	// Roles whose VLAN cannot be decided without switch data.
	ids := make([]string, 0, len(p.Roles))
	for id := range p.Roles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		r := p.Roles[id]
		for _, c := range p.Clients {
			if c.AccountingOnly {
				continue
			}
			if _, why := p.RoleVLAN(r, c.ID, nil); why != "" {
				p.Findings = append(p.Findings, Finding{Kind: model.KindNACRole, ID: r.ID, Message: why + " (on " + c.Name + ")"})
			}
		}
	}
	// Two scopes of the same kind on the same thing: the lower mode
	// applies (R5).
	key := func(s *model.NACScope) string {
		switch s.Applies {
		case "site":
			return "site|" + s.Site.ID
		case "zone":
			return "zone|" + s.Zone.ID
		case "ssid":
			return "ssid|" + s.SSID
		case "switch":
			return "switch|" + s.Client.ID
		}
		return "ports|" + s.Client.ID + "|" + s.Ports
	}
	byKey := map[string]*model.NACScope{}
	for _, s := range p.Scopes {
		k := key(s)
		if o, ok := byKey[k]; ok {
			p.Findings = append(p.Findings, Finding{Kind: model.KindNACScope, ID: s.ID,
				Message: fmt.Sprintf("scopes %s and %s cover the same %s; the lower mode applies", o.Name, s.Name, s.Applies)})
			continue
		}
		byKey[k] = s
	}
}

// Digest identifies everything a decision depends on, so a change to a
// policy, role, scope or mode changes the stage's artifact and starts the
// confirmation countdown (R4, ADR 0017).
func (p *Plan) Digest() string {
	// Endpoints are left out: registration and quarantine change no
	// rendered file (the quarantine list is a run-time file) and need no
	// countdown.
	raw, _ := json.Marshal(struct {
		Settings  *model.NACSettings
		Clients   []*model.RADIUSClient
		Scopes    []*model.NACScope
		Policies  []*model.NACPolicy
		Roles     map[string]*model.NACRole
		CAs       map[string]*model.CertificateAuthority
		ZoneVLANs map[string][]ZoneVLAN
	}{p.Settings, p.Clients, p.Scopes, p.Policies, p.Roles, p.CAs, p.ZoneVLANs})
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}

// NormalizeMAC writes a hardware address as aa:bb:cc:dd:ee:ff, whatever
// form it came in; empty when it is none.
func NormalizeMAC(s string) string {
	var hexs []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f':
			hexs = append(hexs, c)
		case c >= 'A' && c <= 'F':
			hexs = append(hexs, c+'a'-'A')
		case c == ':' || c == '-' || c == '.':
		default:
			return ""
		}
	}
	if len(hexs) != 12 {
		return ""
	}
	var b strings.Builder
	for i := 0; i < 12; i += 2 {
		if i > 0 {
			b.WriteByte(':')
		}
		b.Write(hexs[i : i+2])
	}
	return b.String()
}
