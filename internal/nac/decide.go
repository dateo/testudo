package nac

import (
	"fmt"
	"net/netip"
	"path"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/radrender"
)

// Request is an access request as FreeRADIUS hands it over.
type Request struct {
	Client  string     `json:"client"` // Testudo-Client: the client's name
	NASAddr netip.Addr `json:"nas_addr"`
	User    string     `json:"user,omitempty"`     // User-Name (outer identity)
	Inner   string     `json:"inner,omitempty"`    // Testudo-Inner-User (PEAP, TTLS)
	MAC     string     `json:"mac,omitempty"`      // Testudo-MAC, normalised
	Port    string     `json:"port,omitempty"`     // NAS-Port-Id
	SSID    string     `json:"ssid,omitempty"`     // from Called-Station-Id ("…:SSID")
	EAPType string     `json:"eap_type,omitempty"` // EAP-Type: TLS, PEAP, TTLS; empty for MAB
	Cert    Cert       `json:"cert"`
	Time    time.Time  `json:"time"`
}

// Cert is the client certificate's fields FreeRADIUS reports.
type Cert struct {
	CN        string `json:"cn,omitempty"`
	Issuer    string `json:"issuer,omitempty"`
	Serial    string `json:"serial,omitempty"`
	UPN       string `json:"upn,omitempty"`
	DNS       string `json:"dns,omitempty"`
	Email     string `json:"email,omitempty"`
	IssuerCN  string `json:"-"`
	IssuerDNs string `json:"-"`
}

// Method is the request's method as policies name it.
func (r Request) Method() string {
	switch strings.ToUpper(r.EAPType) {
	case "TLS", "EAP-TLS":
		return "eap-tls"
	case "PEAP":
		return "peap"
	case "TTLS", "EAP-TTLS":
		return "ttls"
	case "":
		return "mab"
	}
	return strings.ToLower(r.EAPType)
}

// Identity is who the request is: the certificate's UPN, e-mail or CN for
// EAP-TLS, the inner identity in a tunnel, nobody for MAB.
func (r Request) Identity() string {
	switch r.Method() {
	case "eap-tls":
		for _, s := range []string{r.Cert.UPN, r.Cert.Email, r.Cert.CN, r.User} {
			if s != "" {
				return s
			}
		}
	case "peap", "ttls":
		if r.Inner != "" {
			return r.Inner
		}
		return r.User
	}
	return ""
}

// Env is what the decision needs from the node beyond the plan.
type Env struct {
	// Groups are a user's groups (Testudo's and the directory's, cached);
	// stale says the directory answer is older than allowed.
	Groups func(user string) (groups []string, stale bool)
	// HostOf finds the host and host groups a MAC belongs to (by id).
	HostOf func(mac string) []string
	// Issuer says whether a certificate (its issuer DN) comes from an
	// authority.
	Issuer func(ca *model.CertificateAuthority, issuerDN string) bool
	// Switch is what a client's switch reported: its ports' access VLANs
	// (zone scopes) and the VLANs it carries (a role's VLAN, R3a); false
	// when it is not polled.
	Switch func(clientID string) (SwitchData, bool)
}

// Condition is one condition of a policy as it was evaluated: for "Why
// this role".
type Condition struct {
	Name string `json:"name"`
	Want string `json:"want"`
	Met  bool   `json:"met"`
}

// Evaluated is one policy as it was evaluated.
type Evaluated struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Sequence   int         `json:"sequence"`
	Matched    bool        `json:"matched"`
	Conditions []Condition `json:"conditions"`
}

// Decision is the answer to one request, with how it was reached.
type Decision struct {
	Accept bool   `json:"accept"`
	Result string `json:"result"` // role, reject, registration, quarantine, off
	Role   string `json:"role,omitempty"`
	RoleID string `json:"role_id,omitempty"`
	Mode   string `json:"mode"`
	Scope  string `json:"scope,omitempty"`
	// WouldHave is, in Monitor, what Enforce would have done.
	WouldHave string           `json:"would_have,omitempty"`
	Policy    string           `json:"policy,omitempty"`
	PolicyID  string           `json:"policy_id,omitempty"`
	Reason    string           `json:"reason,omitempty"`
	Method    string           `json:"method"`
	Identity  string           `json:"identity,omitempty"`
	MAC       string           `json:"mac,omitempty"`
	Client    string           `json:"client,omitempty"`
	Port      string           `json:"port,omitempty"`
	SSID      string           `json:"ssid,omitempty"`
	VLAN      int              `json:"vlan,omitempty"`
	Attrs     []radrender.Attr `json:"attrs,omitempty"`
	Evaluated []Evaluated      `json:"evaluated,omitempty"`
}

// ScopeFor is the scope a request falls in, and its mode. Of two scopes
// of the same specificity that both match, the lower mode applies (R5).
func (p *Plan) ScopeFor(r Request, c *model.RADIUSClient, env Env) (*model.NACScope, string) {
	var found *model.NACScope
	for _, s := range p.Scopes {
		if found != nil && Specificity(s.Applies) < Specificity(found.Applies) {
			break
		}
		if !p.scopeMatches(s, r, c, env) {
			continue
		}
		if found == nil || model.NACModeRank(s.Mode) < model.NACModeRank(found.Mode) {
			found = s
		}
	}
	if found != nil {
		return found, found.Mode
	}
	mode := model.NACOff
	if p.Settings != nil && p.Settings.DefaultMode != "" {
		mode = p.Settings.DefaultMode
	}
	return nil, mode
}

func (p *Plan) scopeMatches(s *model.NACScope, r Request, c *model.RADIUSClient, env Env) bool {
	switch s.Applies {
	case "site":
		return s.Site.ID == p.Site
	case "ssid":
		return r.SSID != "" && r.SSID == s.SSID
	case "switch":
		return c != nil && s.Client.ID == c.ID
	case "ports":
		return c != nil && s.Client.ID == c.ID && containsFold(ExpandPorts(s.Ports), r.Port)
	case "zone":
		if c == nil || env.Switch == nil || r.Port == "" {
			return false
		}
		sw, ok := env.Switch(c.ID)
		if !ok {
			return false
		}
		port := sw.Find(r.Port)
		return port != nil && p.ZoneHas(s.Zone.ID, port.VID)
	}
	return false
}

func containsFold(xs []string, x string) bool {
	for _, y := range xs {
		if strings.EqualFold(y, x) {
			return true
		}
	}
	return false
}

// Decide answers one request.
func (p *Plan) Decide(r Request, env Env) Decision {
	if r.Time.IsZero() {
		r.Time = time.Now()
	}
	d := Decision{Method: r.Method(), Identity: r.Identity(), MAC: r.MAC, Client: r.Client, Port: r.Port, SSID: r.SSID}
	c := p.ClientFor(r.NASAddr, r.Client)
	if c == nil {
		d.Result, d.Reason = "reject", "the request comes from no RADIUS client Testudo knows"
		return d
	}
	if c.AccountingOnly {
		d.Result, d.Reason = "reject", "this client only reports accounting"
		return d
	}
	if !p.AccessEnabled() {
		d.Result, d.Reason = "reject", "network access is not enabled here"
		return d
	}
	if !p.methodAllowed(d.Method) {
		d.Result, d.Reason = "reject", d.Method+" is not enabled"
		return d
	}
	scope, mode := p.ScopeFor(r, c, env)
	d.Mode = mode
	if scope != nil {
		d.Scope = scope.Name
	}
	if mode == model.NACOff {
		d.Accept, d.Result, d.Reason = true, "off", "network access is off here: allowed without checks"
		return d
	}
	result, role, policy, why := p.evaluate(r, c, env, &d)
	if policy != nil {
		d.Policy, d.PolicyID = policy.Name, policy.ID
	}
	if mode == model.NACMonitor {
		d.WouldHave = result
		if role != nil {
			d.WouldHave = "role " + role.Name
		}
		d.Accept, d.Result = true, "monitor"
		d.Reason = "Monitor: allowed; Enforce would have given " + d.WouldHave
		if why != "" {
			d.Reason += " (" + why + ")"
		}
		if scope != nil && scope.Default.ID != "" {
			p.give(&d, p.Roles[scope.Default.ID], c, env)
		}
		return d
	}
	d.Result, d.Reason = result, why
	switch result {
	case "reject":
		return d
	case "registration", "quarantine":
		role = p.builtin(result)
		if role == nil {
			d.Result, d.Reason = "reject", "there is no "+result+" role"
			return d
		}
	}
	d.Accept = p.give(&d, role, c, env)
	return d
}

// give puts a role's reply into the decision; false when its VLAN cannot
// be decided on this client (the request is then refused: handing out the
// port's own VLAN instead would let it into the wrong network).
func (p *Plan) give(d *Decision, role *model.NACRole, c *model.RADIUSClient, env Env) bool {
	if role == nil {
		return true
	}
	var carried []int
	if env.Switch != nil {
		if sw, ok := env.Switch(c.ID); ok {
			carried = sw.Carried
		}
	}
	reply, why := p.ReplyFor(role, c, carried)
	if why != "" {
		d.Accept, d.Result, d.Reason = false, "reject", why
		return false
	}
	d.Role, d.RoleID, d.VLAN = role.Name, role.ID, reply.VLAN
	d.Attrs = reply.Attrs(c.Vendor)
	return true
}

func (p *Plan) methodAllowed(m string) bool {
	s := p.Settings
	switch m {
	case "eap-tls":
		return s.EAPTLS
	case "peap":
		return s.PEAP
	case "ttls":
		return s.TTLS
	case "mab":
		return s.MAB
	}
	return false
}

// evaluate runs the policies, first match wins.
func (p *Plan) evaluate(r Request, c *model.RADIUSClient, env Env, d *Decision) (string, *model.NACRole, *model.NACPolicy, string) {
	for _, pol := range p.Policies {
		ev := Evaluated{ID: pol.ID, Name: pol.Name, Sequence: pol.Sequence}
		ok, stale := p.conditions(pol.When, r, c, env, &ev)
		ev.Matched = ok
		d.Evaluated = append(d.Evaluated, ev)
		if stale {
			return "reject", nil, pol, "the directory could not be asked and the last answer is too old"
		}
		if !ok {
			continue
		}
		switch pol.Result {
		case "role":
			role := p.Roles[pol.Role.ID]
			if role == nil {
				return "reject", nil, pol, "policy " + pol.Name + " names a role that does not exist"
			}
			return "role", role, pol, ""
		default:
			return pol.Result, nil, pol, ""
		}
	}
	return "reject", nil, nil, "no policy matched"
}

// conditions evaluates every set condition; stale reports that the group
// condition could not be decided while every other one is met: only then
// does the directory's answer decide.
func (p *Plan) conditions(w model.NACCondition, r Request, c *model.RADIUSClient, env Env, ev *Evaluated) (bool, bool) {
	all, others := true, true
	add := func(name, want string, met bool) {
		ev.Conditions = append(ev.Conditions, Condition{Name: name, Want: want, Met: met})
		all = all && met
		if name != "group" {
			others = others && met
		}
	}
	if len(w.Methods) > 0 {
		add("method", strings.Join(w.Methods, " or "), contains(w.Methods, r.Method()))
	}
	ident := r.Identity()
	if len(w.Users) > 0 {
		names := p.userNames(w.Users)
		add("user", strings.Join(names, " or "), ident != "" && containsFold(names, userPart(ident)))
	}
	stale := false
	if len(w.Groups) > 0 {
		names := p.groupNames(w.Groups)
		met := false
		if ident != "" && env.Groups != nil {
			gs, st := env.Groups(userPart(ident))
			stale = st
			for _, g := range gs {
				met = met || containsFold(names, g)
			}
		}
		add("group", strings.Join(names, " or "), met)
	}
	if len(w.Issuers) > 0 {
		met := false
		var names []string
		for _, ref := range w.Issuers {
			if ca := p.CAs[ref.ID]; ca != nil {
				names = append(names, ca.Name)
				met = met || (r.Cert.Issuer != "" && env.Issuer != nil && env.Issuer(ca, r.Cert.Issuer))
			}
		}
		add("certificate issued by", strings.Join(names, " or "), met)
	}
	if w.CertName != "" {
		met := false
		for _, n := range []string{r.Cert.CN, r.Cert.UPN, r.Cert.DNS, r.Cert.Email} {
			if n != "" {
				ok, _ := path.Match(strings.ToLower(w.CertName), strings.ToLower(n))
				met = met || ok
			}
		}
		add("certificate name", w.CertName, met)
	}
	if w.Template != "" {
		// FreeRADIUS does not report the template extension.
		add("certificate template", w.Template+" (not reported by FreeRADIUS)", false)
	}
	ep := p.Endpoints[r.MAC]
	if len(w.Hosts) > 0 {
		met := false
		if env.HostOf != nil && r.MAC != "" {
			have := env.HostOf(r.MAC)
			for _, h := range w.Hosts {
				met = met || contains(have, h.ID)
			}
		}
		if ep != nil && ep.Host.ID != "" {
			for _, h := range w.Hosts {
				met = met || h.ID == ep.Host.ID
			}
		}
		var names []string
		for _, h := range w.Hosts {
			names = append(names, p.name(h.ID))
		}
		add("host", strings.Join(names, " or "), met)
	}
	if len(w.DeviceKind) > 0 {
		met := false
		for _, k := range w.DeviceKind {
			met = met || (ep != nil && ep.DeviceKind.ID == k.ID)
		}
		var names []string
		for _, k := range w.DeviceKind {
			names = append(names, p.name(k.ID))
		}
		add("device kind", strings.Join(names, " or "), met)
	}
	if len(w.OUIs) > 0 {
		met := false
		for _, o := range w.OUIs {
			met = met || (r.MAC != "" && strings.HasPrefix(r.MAC, strings.ToLower(o)))
		}
		add("vendor prefix", strings.Join(w.OUIs, " or "), met)
	}
	if w.State != "" {
		state := "unknown"
		switch {
		case ep != nil && ep.Quarantined:
			state = "quarantined"
		case ep != nil && ep.Registered(r.Time):
			state = "registered"
		}
		add("endpoint is", w.State, state == w.State)
	}
	if len(w.Clients) > 0 {
		met := false
		for _, x := range w.Clients {
			met = met || x.ID == c.ID
		}
		var names []string
		for _, x := range w.Clients {
			for _, cl := range p.Clients {
				if cl.ID == x.ID {
					names = append(names, cl.Name)
				}
			}
		}
		add("switch or access point", strings.Join(names, " or "), met)
	}
	if w.Ports != "" {
		add("port", w.Ports, containsFold(ExpandPorts(w.Ports), r.Port))
	}
	if len(w.SSIDs) > 0 {
		add("Wi-Fi network", strings.Join(w.SSIDs, " or "), contains(w.SSIDs, r.SSID))
	}
	if len(w.Sites) > 0 {
		met := false
		for _, s := range w.Sites {
			met = met || s.ID == p.Site
		}
		var names []string
		for _, s := range w.Sites {
			names = append(names, p.name(s.ID))
		}
		add("site", strings.Join(names, " or "), met)
	}
	if w.Schedule != "" {
		ok, err := InSchedule(w.Schedule, r.Time)
		add("schedule", w.Schedule, err == nil && ok)
	}
	return all, stale && others
}

// name is an object's name for "Why this role", its ID when unknown.
func (p *Plan) name(id string) string {
	if n, ok := p.Names[id]; ok {
		return n
	}
	return id
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// userPart drops a realm: j.schmidt@corp.example → j.schmidt; CORP\j.schmidt
// → j.schmidt.
// UsesGroups says whether a policy has a group condition (a directory
// lookup is worth starting early).
func (p *Plan) UsesGroups() bool {
	for _, pol := range p.Policies {
		if len(pol.When.Groups) > 0 {
			return true
		}
	}
	return false
}

// UserPart is the user a group lookup asks about: without DOMAIN\ and
// @realm.
func UserPart(s string) string { return userPart(s) }

func userPart(s string) string {
	if i := strings.LastIndex(s, `\`); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.Index(s, "@"); i >= 0 {
		s = s[:i]
	}
	return s
}

func (p *Plan) userNames(refs []model.Ref[model.User]) []string {
	var out []string
	for _, r := range refs {
		if n, ok := p.UserNames[r.ID]; ok {
			out = append(out, n)
		}
	}
	return out
}

func (p *Plan) groupNames(refs []model.Ref[model.Group]) []string {
	var out []string
	for _, r := range refs {
		if n, ok := p.GroupNames[r.ID]; ok {
			out = append(out, n)
		}
	}
	return out
}

var weekdays = map[string]time.Weekday{"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6}

// InSchedule reads "Mon-Fri 07:00-19:00", "Sat,Sun", "08:00-12:00" and
// says whether t is in it (local time).
func InSchedule(s string, t time.Time) (bool, error) {
	days, hours := "", ""
	for _, f := range strings.Fields(s) {
		if strings.Contains(f, ":") {
			hours = f
		} else {
			days = f
		}
	}
	if days != "" {
		in := false
		for _, part := range strings.Split(strings.ToLower(days), ",") {
			a, b, isRange := strings.Cut(part, "-")
			da, ok1 := weekdays[a]
			if !ok1 {
				return false, fmt.Errorf("schedule %q: day %q", s, a)
			}
			if !isRange {
				in = in || t.Weekday() == da
				continue
			}
			db, ok2 := weekdays[b]
			if !ok2 {
				return false, fmt.Errorf("schedule %q: day %q", s, b)
			}
			for d := da; ; d = (d + 1) % 7 {
				if t.Weekday() == d {
					in = true
				}
				if d == db {
					break
				}
			}
		}
		if !in {
			return false, nil
		}
	}
	if hours != "" {
		a, b, ok := strings.Cut(hours, "-")
		from, err1 := time.Parse("15:04", a)
		to, err2 := time.Parse("15:04", b)
		if !ok || err1 != nil || err2 != nil {
			return false, fmt.Errorf("schedule %q: hours %q", s, hours)
		}
		m := t.Hour()*60 + t.Minute()
		fm, tm := from.Hour()*60+from.Minute(), to.Hour()*60+to.Minute()
		if fm <= tm {
			return m >= fm && m < tm, nil
		}
		return m >= fm || m < tm, nil // across midnight
	}
	return true, nil
}
