package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/lanid"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/posture"
	"github.com/dateo/testudo/internal/storage"
)

// Privileged access over the model: the access manager (internal/pam)
// decides about requests; what can be reached, who may ask and which peers
// a user has come from the model (accessCatalog), and an active grant is an
// access_grant object of the model (modelGrants), which every member's
// packet filter renders.

// accessCatalog reads resources, policies and peers from the model.
type accessCatalog struct{ e *Engine }

func (c accessCatalog) state() *confstore.State {
	if c.e.conf.store == nil {
		return nil
	}
	return c.e.conf.store.Current()
}

// pamResource translates a resource of the model.
func (c accessCatalog) pamResource(st *confstore.State, r *model.AccessResource) storage.PAMResource {
	out := storage.PAMResource{ID: r.ID, Name: r.Name, Login: r.Login, Gateway: r.Gateway.ID, Template: r.Template}
	switch r.Type {
	case "ssh":
		out.Kind = pam.KindSSH
	case "rdp":
		out.Kind = pam.KindRDP
	case "https":
		out.Kind = pam.KindHTTPS
	default:
		out.Kind = pam.KindL3
	}
	out.CIDR = r.Target
	if r.Type == "https" {
		// Reached through the proxy: no flows of the peers to cut off or
		// record; the proxy refuses the next request when the grant ends.
		out.CIDR = ""
	}
	// A resource reached by a virtual address is reached, recorded and
	// cut off at that address (ADR 0036, DA2); the IPv4 one while a
	// resource has one network.
	if r.EffectiveReach() == model.ReachVirtual && len(r.VirtualAddresses) > 0 {
		out.CIDR = r.VirtualAddresses[0]
	}
	if ip := net.ParseIP(out.CIDR); ip != nil {
		if ip.To4() != nil {
			out.CIDR += "/32"
		} else {
			out.CIDR += "/128"
		}
	}
	if len(r.Targets) > 0 && r.Type == "network" {
		var elems map[string][]string
		if len(r.TargetRefs()) > 0 {
			elems = c.e.runtimeElements(st)
		}
		out.More = resourceTargets(st, r, elems)
	}
	if r.Protocol != "any" {
		out.Proto = r.Protocol
	}
	if lo, hi, ok := strings.Cut(r.Ports, "-"); r.Ports != "" {
		l, _ := strconv.Atoi(lo)
		out.PortLo = uint16(l)
		if ok {
			h, _ := strconv.Atoi(hi)
			out.PortHi = uint16(h)
		}
	}
	return out
}

func (c accessCatalog) Resource(id string) (storage.PAMResource, bool) {
	st := c.state()
	if st == nil {
		return storage.PAMResource{}, false
	}
	obj, ok := st.Get(model.KindAccessResource, id)
	if !ok {
		return storage.PAMResource{}, false
	}
	return c.pamResource(st, obj.(*model.AccessResource)), true
}

func (c accessCatalog) Resources() []storage.PAMResource {
	st := c.state()
	if st == nil {
		return nil
	}
	var out []storage.PAMResource
	for _, obj := range st.List(model.KindAccessResource) {
		out = append(out, c.pamResource(st, obj.(*model.AccessResource)))
	}
	return out
}

// resourceTargets are a resource's more targets as addresses and networks
// (ADR 0041): typed ones as they are, hosts, host groups and aliases by
// their static content and what their run-time sets hold now.
func resourceTargets(st *confstore.State, r *model.AccessResource, elems map[string][]string) []string {
	var out []string
	seen := map[string]bool{}
	var walk func(id string)
	walk = func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		out = append(out, elems[id]...)
		if obj, ok := st.Get(model.KindHost, id); ok {
			out = append(out, obj.(*model.Host).Addresses...)
			return
		}
		if obj, ok := st.Get(model.KindHostGroup, id); ok {
			for _, m := range obj.(*model.HostGroup).Members {
				walk(m.ID)
			}
			return
		}
		if obj, ok := st.Get(model.KindAlias, id); ok {
			a := obj.(*model.Alias)
			if a.Type == "host" || a.Type == "network" {
				out = append(out, a.Entries...)
			}
			for _, m := range a.Members {
				walk(m.ID)
			}
		}
	}
	for _, id := range r.TargetRefs() {
		walk(id)
	}
	out = append(out, r.TargetNets()...)
	var cidrs []string
	have := map[string]bool{}
	for _, a := range out {
		c := hostPrefix(a)
		if c != "" && !have[c] {
			have[c] = true
			cidrs = append(cidrs, c)
		}
	}
	sort.Strings(cidrs)
	return cidrs
}

// hostPrefix is an address or network in CIDR form, or "".
func hostPrefix(a string) string {
	if p, err := netip.ParsePrefix(a); err == nil {
		return p.Masked().String()
	}
	if ad, err := netip.ParseAddr(a); err == nil {
		return netip.PrefixFrom(ad, ad.BitLen()).String()
	}
	return ""
}

// requestable lists the policies access may be asked for under: those
// whose workflow leaves a second factor or an approval for a person of at
// least one identity source (ADR 0043). For the others it is a standing
// rule of the packet filter, with nothing to ask for.
func requestable(st *confstore.State) []*model.AccessPolicy {
	var out []*model.AccessPolicy
	for _, obj := range st.List(model.KindAccessPolicy) {
		p := obj.(*model.AccessPolicy)
		for _, src := range model.IdentitySources {
			if ev := p.Evaluate(model.AccessFacts{Source: src}); ev.Admitted() && !ev.Standing() {
				out = append(out, p)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// pamPolicy is a policy as the access manager sees it, for a person whose
// evaluation ev is; without one, the terms its strictest path asks.
func pamPolicy(p *model.AccessPolicy, ev *model.Evaluation) storage.PAMPolicy {
	d, _ := time.ParseDuration(p.MaxDuration())
	subject := "users and groups of the policy"
	if _, _, everyone := p.Who(); everyone {
		subject = "everyone"
	}
	out := storage.PAMPolicy{ID: p.ID, Name: p.Name, Subject: subject, ResourceID: p.Resource.ID, MaxTTL: int64(d.Seconds())}
	if ev != nil {
		out.RequiresApproval, out.RequiresMFA, out.Path = ev.NeedsApproval, ev.NeedsMFA, ev.Path()
		return out
	}
	for _, src := range model.IdentitySources {
		e := p.Evaluate(model.AccessFacts{Source: src})
		out.RequiresApproval = out.RequiresApproval || e.NeedsApproval
		out.RequiresMFA = out.RequiresMFA || e.NeedsMFA
	}
	return out
}

// modelUser finds the model's user with a user name.
func modelUser(st *confstore.State, name string) *model.User {
	for _, obj := range st.List(model.KindUser) {
		if u := obj.(*model.User); u.Username == name {
			return u
		}
	}
	return nil
}

func (c accessCatalog) Policies(subj pam.Subject, resourceID string) []storage.PAMPolicy {
	st := c.state()
	if st == nil {
		return nil
	}
	u := modelUser(st, subj.Name)
	groups := map[string]bool{}
	if u != nil {
		if u.Disabled {
			return nil
		}
		for _, g := range u.Groups {
			groups[g.ID] = true
		}
	}
	var out []storage.PAMPolicy
	for _, p := range requestable(st) {
		var userID, source string
		if u != nil {
			userID, source = u.ID, u.Source
		}
		if p.Resource.ID != resourceID || !p.Names(userID, func(g string) bool { return groups[g] }) {
			continue
		}
		// The person's own path through the workflow: a guard may spare
		// them a step, a signed-in-through step may stop them, and so may
		// a device step none of their phones meets now or a time step
		// outside its window (ADR 0043).
		facts := model.AccessFacts{Source: source, Now: time.Now(), Calendars: model.CalendarsOf(st)}
		if p.DeviceStep() != nil {
			facts.Devices = posture.OfUser(c.e.conf.secrets, st, userID)
		}
		if ev := p.Evaluate(facts); ev.Admitted() && !ev.Standing() {
			out = append(out, pamPolicy(p, &ev))
		}
	}
	return out
}

func (c accessCatalog) AllPolicies() []storage.PAMPolicy {
	st := c.state()
	if st == nil {
		return nil
	}
	var out []storage.PAMPolicy
	for _, p := range requestable(st) {
		out = append(out, pamPolicy(p, nil))
	}
	return out
}

// PeerIPs are the addresses a user's grant under a policy is used from:
// their WireGuard peers' own addresses; for a policy used from zones (ADR
// 0041) the addresses Testudo ties to the user now (802.1X and RADIUS
// accounting, the captive portal, and the peers), and fromZones is set.
func (c accessCatalog) PeerIPs(user, policyID string) (ips []string, fromZones bool) {
	st := c.state()
	if st == nil {
		return nil, false
	}
	u := modelUser(st, user)
	if u == nil {
		return nil, false
	}
	if obj, ok := st.Get(model.KindAccessPolicy, policyID); ok && policyID != "" && len(obj.(*model.AccessPolicy).FromZones()) > 0 {
		var mapped []lanid.Entry
		if c.e.lan.m != nil {
			mapped = c.e.lan.m.List()
		}
		seen := map[string]bool{}
		for _, b := range lanid.Build(st, mapped).Bindings {
			if a := hostPrefix(b.Address); b.UserID == u.ID && !b.Disabled && a != "" && !seen[a] {
				seen[a] = true
				ips = append(ips, a)
			}
		}
		sort.Strings(ips)
		return ips, true
	}
	for _, obj := range st.List(model.KindWGPeer) {
		p := obj.(*model.WGPeer)
		if !p.Enabled || p.User.ID != u.ID {
			continue
		}
		for _, a := range p.AllowedIPs {
			if _, n, err := net.ParseCIDR(a); err == nil {
				if ones, bits := n.Mask.Size(); ones == bits {
					ips = append(ips, a)
				}
			}
		}
	}
	return ips, false
}

// Exclusivity is the access policies' one at a time (ADR 0045).
func (c accessCatalog) Exclusivity() model.Exclusivity {
	st := c.state()
	if st == nil {
		return model.Exclusivity{}
	}
	return model.ExclusivityOf(policiesOf(st))
}

func (c accessCatalog) PeerUsers() map[string]string {
	st := c.state()
	out := map[string]string{}
	if st == nil {
		return out
	}
	for _, obj := range st.List(model.KindWGPeer) {
		p := obj.(*model.WGPeer)
		if u, ok := st.Get(model.KindUser, p.User.ID); ok && p.User.ID != "" {
			out[p.PublicKey] = u.(*model.User).Username
		}
	}
	return out
}

// modelGrants makes grants objects of the model.
type modelGrants struct{ e *Engine }

func (m modelGrants) Grant(ctx context.Context, g storage.PAMGrant) error {
	st := m.e.conf.store.Current()
	u := modelUser(st, g.User)
	if u == nil {
		return fmt.Errorf("%s is not a user of the model", g.User)
	}
	obj := &model.AccessGrant{Meta: model.Meta{ID: confstore.NewID(), Name: g.ID, Description: "Access for " + g.User},
		Resource: model.Ref[model.AccessResource]{ID: g.ResourceID}, User: model.Ref[model.User]{ID: u.ID},
		Reason: g.Justification, ApprovedBy: g.ApprovedBy, BreakGlass: g.BreakGlass, Request: g.ID}
	setGrantTime(obj, g)
	if _, ok := st.Get(model.KindAccessPolicy, g.PolicyID); ok {
		obj.Policy = model.Ref[model.AccessPolicy]{ID: g.PolicyID}
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		return err
	}
	return m.e.systemChange(ctx, "access grant "+g.ID, []confstore.Op{{Type: confstore.OpCreate, Kind: model.KindAccessGrant, ID: obj.ID, Object: raw}})
}

// setGrantTime gives a model grant the request's length and, once it has
// come into force, its start and end; one that waits has none (ADR 0045).
func setGrantTime(obj *model.AccessGrant, g storage.PAMGrant) {
	d := time.Duration(g.TTL) * time.Second
	if d <= 0 && !g.StartsAt.IsZero() {
		d = g.EndsAt.Sub(g.StartsAt)
	}
	if d > 0 {
		obj.Duration = d.String()
	}
	if !g.EndsAt.IsZero() {
		start, ends := g.StartsAt.UTC(), g.EndsAt.UTC()
		obj.Started, obj.Ends = &start, &ends
	}
}

// Start moves the start and end of a grant that waited and came into
// force into its model grant.
func (m modelGrants) Start(ctx context.Context, g storage.PAMGrant) error {
	for _, obj := range m.e.conf.store.Current().List(model.KindAccessGrant) {
		cur := obj.(*model.AccessGrant)
		if cur.Request != g.ID {
			continue
		}
		c := *cur
		setGrantTime(&c, g)
		raw, err := json.Marshal(&c)
		if err != nil {
			return err
		}
		return m.e.systemChange(ctx, "access grant "+g.ID+" comes into force",
			[]confstore.Op{{Type: confstore.OpUpdate, Kind: model.KindAccessGrant, ID: c.ID, IfMatch: c.Version, Object: raw}})
	}
	return nil
}

func (m modelGrants) Ungrant(ctx context.Context, request string) error {
	for _, obj := range m.e.conf.store.Current().List(model.KindAccessGrant) {
		if g := obj.(*model.AccessGrant); g.Request == request || g.ID == request {
			return m.e.systemChange(ctx, "end of access grant "+request,
				[]confstore.Op{{Type: confstore.OpDelete, Kind: model.KindAccessGrant, ID: g.ID, IfMatch: g.Version}})
		}
	}
	return nil
}

// systemChange applies and confirms ops as the system, here when this node
// may decide, or through the leader. A change waiting for confirmation
// delays it a little; then it gives up and the caller tries again later.
func (e *Engine) systemChange(ctx context.Context, reason string, ops []confstore.Op) error {
	for attempt := 0; ; attempt++ {
		err := e.systemChangeOnce(ctx, reason, ops)
		if (errors.Is(err, confapply.ErrPending) || errors.Is(err, confapply.ErrNotLeader)) && attempt < 5 {
			select {
			case <-ctx.Done():
				return err
			case <-time.After(2 * time.Second):
			}
			continue
		}
		return err
	}
}

func (e *Engine) systemChangeOnce(ctx context.Context, reason string, ops []confstore.Op) error {
	if e.conf.apply == nil {
		return errors.New("the configuration model is unavailable")
	}
	if _, forward := e.ClusterWritable(); !forward {
		_, err := e.conf.apply.ApplyConfirmed(ctx, "system", reason, ops)
		return err
	}
	// Through the leader, as the system, allowed to write what the ops
	// touch (access grants; users a sign-in registers).
	perms := map[string]bool{}
	for _, op := range ops {
		if info, ok := model.Lookup(string(op.Kind)); ok {
			area, _, _ := strings.Cut(info.Menu, "/")
			perms[area+":write"] = true
		}
	}
	list := make([]string, 0, len(perms))
	for p := range perms {
		list = append(list, p)
	}
	id, _ := json.Marshal(map[string]any{"name": "system", "system": true, "permissions": list})
	send := func(method, path string, body []byte, ifMatch int64) error {
		req := httptest.NewRequest(method, path, bytes.NewReader(body)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		if ifMatch > 0 {
			req.Header.Set("If-Match", fmt.Sprintf(`"%d"`, ifMatch))
		}
		rec := httptest.NewRecorder()
		e.cluster.mgr.Forward(rec, req, string(id))
		switch {
		case rec.Code == http.StatusLocked:
			return confapply.ErrPending
		case rec.Code >= 300:
			return fmt.Errorf("the leader refused %s %s: %d %s", method, path, rec.Code, strings.TrimSpace(rec.Body.String()))
		}
		return nil
	}
	for _, op := range ops {
		info, ok := model.Lookup(string(op.Kind))
		if !ok {
			return fmt.Errorf("unknown kind %s", op.Kind)
		}
		var err error
		switch op.Type {
		case confstore.OpCreate:
			err = send("POST", "/api/v1/"+info.Plural, op.Object, 0)
		case confstore.OpUpdate:
			err = send("PUT", "/api/v1/"+info.Plural+"/"+op.ID, op.Object, op.IfMatch)
		case confstore.OpDelete:
			err = send("DELETE", "/api/v1/"+info.Plural+"/"+op.ID, nil, op.IfMatch)
		}
		if err != nil {
			return err
		}
		if err := send("POST", "/api/v1/apply/confirm", nil, 0); err != nil {
			return err
		}
	}
	return nil
}

// grantGrace is how long after its end a grant may stay before the leader
// removes it: the member that gave it normally does that on time, with its
// capture and brokered session.
const grantGrace = 30 * time.Second

// grantLoop removes the grants whose time is up when the member that gave
// them did not (it may be down), and on every member cuts the connections
// of grants that disappear.
func (e *Engine) grantLoop(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	type seen struct {
		peers   []string
		targets []string
	}
	known := map[string]seen{}
	pausedKnown := map[string]string{} // user -> their grant in force that pauses standing access
	var pruned time.Time
	broken := map[string]int64{}
	var configBroken int64
	var configChecked time.Time
	var gates gateWatch
	var mdmAsked time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if e.conf.store == nil {
			continue
		}
		// Every member keeps its own copy of the configuration log.
		if time.Since(configChecked) > time.Hour {
			configBroken = e.checkConfigChain(configBroken)
			configChecked = time.Now()
		}
		if time.Since(pruned) > time.Hour && e.LeadsCluster() && e.conf.secrets.Dir != "" {
			if n := pruneRequests(e.conf.secrets, time.Now()); n > 0 {
				log.Printf("access: %d ended request(s) left the shared store", n)
			}
			if e.store != nil {
				broken = e.reportBrokenChains(ctx, broken)
			}
			pruned = time.Now()
		}
		// The leader asks the MDMs again about every phone that reports a
		// serial number (ADR 0044).
		if time.Since(mdmAsked) > mdmRefresh && e.LeadsCluster() {
			mdmAsked = time.Now()
			go e.refreshMDM(ctx)
		}
		st := e.conf.store.Current()
		cat := accessCatalog{e}
		now := time.Now()
		current := map[string]seen{}
		var overdue []confstore.Op
		// A grant that waits for another one (a policy's one at a time,
		// ADR 0045) counts as gone: its connections are cut as well. One
		// that comes into force without an end gets it now, from its
		// length: its clock starts here, not when it was made.
		grants := grantsOf(st)
		inForce := model.GrantsInForce(grants, policiesOf(st))
		var starts []confstore.Op
		for _, g := range grants {
			u, _ := st.Get(model.KindUser, g.User.ID)
			res, ok := cat.Resource(g.Resource.ID)
			if u != nil && ok && inForce[g.ID] {
				peers, _ := cat.PeerIPs(u.(*model.User).Username, g.Policy.ID)
				current[g.ID] = seen{peers: peers, targets: res.Targets()}
			}
			if inForce[g.ID] && g.Ends == nil {
				if op, ok := startGrantOp(g, now); ok {
					starts = append(starts, op)
				}
			}
			if g.Ends != nil && now.After(g.Ends.Add(grantGrace)) {
				overdue = append(overdue, confstore.Op{Type: confstore.OpDelete, Kind: model.KindAccessGrant, ID: g.ID, IfMatch: g.Version})
			}
		}
		if len(starts) > 0 && e.LeadsCluster() {
			if err := e.systemChange(ctx, "access grants come into force", starts); err != nil {
				log.Printf("access: starting grants that came into force: %v", err)
			}
		}
		for id, s := range known {
			if _, still := current[id]; !still {
				if n := e.killGrantFlows(s.peers, s.targets); n > 0 {
					log.Printf("access: grant %s ended or waits for another one; %d connection(s) cut", id, n)
				}
			}
		}
		known = current
		// A grant to a resource that pauses standing access comes into
		// force (ADR 0045): the packet filter no longer renders its user's
		// standing access, and its live connections are cut here.
		paused := map[string]string{}
		for userID, g := range standingPausedBy(st) {
			paused[userID] = g.ID
			if pausedKnown[userID] == g.ID {
				continue
			}
			for _, s := range standingReach(st, cat, userID, g.Resource.ID) {
				if n := e.killGrantFlows(s.peers, s.targets); n > 0 {
					log.Printf("access: a grant that pauses standing access is in force; %d connection(s) of standing access cut", n)
				}
			}
		}
		pausedKnown = paused
		// Device and time steps are judged again on every tick (ADR
		// 0043): reports age out, phones fall below the step and windows
		// close while access lasts.
		e.watchGates(ctx, st, cat, &gates, now)
		if len(overdue) > 0 && e.LeadsCluster() {
			if err := e.systemChange(ctx, "access grants past their end", overdue); err != nil {
				log.Printf("access: removing grants past their end: %v", err)
			}
		}
	}
}

// startGrantOp gives a grant that came into force without an end its
// start and end (ADR 0045); false when it has no length to end by.
func startGrantOp(g *model.AccessGrant, now time.Time) (confstore.Op, bool) {
	d := g.Length()
	if d <= 0 {
		return confstore.Op{}, false
	}
	c := *g
	start, ends := now.UTC(), now.UTC().Add(d)
	c.Started, c.Ends = &start, &ends
	raw, err := json.Marshal(&c)
	if err != nil {
		return confstore.Op{}, false
	}
	return confstore.Op{Type: confstore.OpUpdate, Kind: model.KindAccessGrant, ID: g.ID, IfMatch: g.Version, Object: raw}, true
}

// standingReach is what a user's standing access reaches, but the
// resource except: per policy, the addresses it is used from and its
// targets.
func standingReach(st *confstore.State, cat accessCatalog, userID, except string) []struct{ peers, targets []string } {
	obj, ok := st.Get(model.KindUser, userID)
	if !ok {
		return nil
	}
	u := obj.(*model.User)
	groups := map[string]bool{}
	for _, g := range u.Groups {
		groups[g.ID] = true
	}
	var out []struct{ peers, targets []string }
	for _, e := range st.List(model.KindAccessPolicy) {
		p := e.(*model.AccessPolicy)
		if p.Resource.ID == except || !p.StandingFor(u.Source) || !p.Names(u.ID, func(g string) bool { return groups[g] }) {
			continue
		}
		res, ok := cat.Resource(p.Resource.ID)
		if !ok {
			continue
		}
		peers, _ := cat.PeerIPs(u.Username, p.ID)
		out = append(out, struct{ peers, targets []string }{peers, res.Targets()})
	}
	return out
}

// killGrantFlows cuts the tracked connections from the peers to the
// resource.
func (e *Engine) killGrantFlows(peers []string, targets []string) int {
	if e.netops == nil || len(peers) == 0 {
		return 0
	}
	var srcs []string
	from := map[string]bool{}
	for _, p := range peers {
		if ip, _, err := net.ParseCIDR(p); err == nil {
			srcs = append(srcs, ip.String())
			from[ip.String()] = true
		}
	}
	n := 0
	for _, target := range targets {
		_, dst, err := net.ParseCIDR(target)
		if err != nil {
			continue
		}
		res, err := e.netops.ListConntrackQuery(netops.ConntrackQuery{SrcIPs: srcs, DstCIDR: dst.String()})
		if err != nil {
			continue
		}
		for _, f := range res.Flows {
			if from[f.OrigSrc] && dst.Contains(net.ParseIP(f.OrigDst)) {
				if e.netops.FlushConntrack(f) == nil {
					n++
				}
			}
		}
	}
	return n
}

// migratePAMCatalog moves the resources and policies the access manager
// kept in its database, and its peer bindings, into the model, once:
// what the model has by name already is left as it is.
func (e *Engine) migratePAMCatalog(ctx context.Context) {
	if e.store == nil || e.conf.store == nil {
		return
	}
	resources, _ := e.store.ListPAMResources(ctx)
	policies, _ := e.store.ListPAMPolicies(ctx)
	bindings, _ := e.store.WGPeerUsers(ctx)
	if len(resources) == 0 && len(policies) == 0 && len(bindings) == 0 {
		return
	}
	st := e.conf.store.Current()
	byName := map[model.Kind]map[string]string{}
	for _, k := range []model.Kind{model.KindAccessResource, model.KindAccessPolicy} {
		byName[k] = map[string]string{}
		for _, obj := range st.List(k) {
			byName[k][obj.GetMeta().Name] = obj.GetMeta().ID
		}
	}
	var ops []confstore.Op
	add := func(e model.Entity) {
		raw, _ := json.Marshal(e)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: raw})
	}
	resID := map[string]string{} // old id -> model id
	for _, r := range resources {
		name := safeObjName(r.Name)
		if id, ok := byName[model.KindAccessResource][name]; ok {
			resID[r.ID] = id
			continue
		}
		m := &model.AccessResource{Meta: model.Meta{ID: confstore.NewID(), Name: name, Description: "Moved from the access manager"},
			Type: "network", Target: strings.TrimSuffix(strings.TrimSuffix(r.CIDR, "/32"), "/128"), Protocol: "any",
			Login: r.Login, Template: r.Template} // as it was: pauses no standing access, cuts no sessions
		switch r.Kind {
		case pam.KindSSH:
			m.Type = "ssh"
		case pam.KindRDP:
			m.Type = "rdp"
		}
		if r.Proto != "" {
			m.Protocol = r.Proto
		}
		if r.PortLo != 0 {
			m.Ports = strconv.Itoa(int(r.PortLo))
			if r.PortHi > r.PortLo {
				m.Ports += "-" + strconv.Itoa(int(r.PortHi))
			}
		}
		resID[r.ID] = m.ID
		add(m)
	}
	polID := map[string]string{} // old id -> model id
	for _, p := range policies {
		name := safeObjName(p.Name)
		if id, ok := byName[model.KindAccessPolicy][name]; ok {
			polID[p.ID] = id
			continue
		}
		if resID[p.ResourceID] == "" {
			continue
		}
		who := model.AccessStep{Type: model.StepWho}
		kind, value, _ := strings.Cut(p.Subject, ":")
		switch {
		case kind == "user" && modelUser(st, value) != nil:
			who.Users = []model.Ref[model.User]{{ID: modelUser(st, value).ID}}
		case kind == "role" && value == "viewer":
			who.Everyone = true
		default:
			log.Printf("access: policy %q (%s) has no counterpart in the model; give it users or groups there", p.Name, p.Subject)
			continue
		}
		steps := []model.AccessStep{who}
		if p.RequiresMFA {
			steps = append(steps, model.AccessStep{Type: model.StepSecondFactor})
		}
		if p.RequiresApproval || !p.RequiresMFA {
			// Asked for before; asking stays the way to get it.
			steps = append(steps, model.AccessStep{Type: model.StepApproval})
		}
		steps = append(steps, model.AccessStep{Type: model.StepGrant, MaxDuration: fmt.Sprintf("%ds", max(p.MaxTTL, 60))})
		m := &model.AccessPolicy{Meta: model.Meta{ID: confstore.NewID(), Name: name, Description: "Moved from the access manager"},
			Resource: model.Ref[model.AccessResource]{ID: resID[p.ResourceID]}, Steps: steps}
		polID[p.ID] = m.ID
		add(m)
	}
	// Grants that were active when the access manager still wrote firewall
	// rules become grants of the model, so they last until their end.
	ops = append(ops, activeGrantOps(st, mustList(e.store.ListPAMGrants(ctx, []string{pam.StateActive}, 1000)), resID, polID, time.Now())...)
	for _, obj := range st.List(model.KindWGPeer) {
		p := obj.(*model.WGPeer)
		if p.User.ID != "" {
			continue
		}
		if u := modelUser(st, bindings[p.PublicKey]); u != nil {
			c := *p
			c.User = model.Ref[model.User]{ID: u.ID}
			raw, _ := json.Marshal(&c)
			ops = append(ops, confstore.Op{Type: confstore.OpUpdate, Kind: model.KindWGPeer, ID: p.ID, Object: raw, IfMatch: p.Version})
		}
	}
	if len(ops) == 0 {
		return
	}
	if err := e.systemChange(ctx, "access resources, policies and active grants moved into the model", ops); err != nil {
		log.Printf("access: moving resources and policies into the model: %v", err)
		return
	}
	log.Printf("access: moved %d object(s) of the access manager into the model", len(ops))
}

func safeObjName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-._")
	if out == "" {
		out = "resource"
	}
	if len(out) > 63 {
		out = out[:63]
	}
	return out
}

func mustList(gs []storage.PAMGrant, err error) []storage.PAMGrant {
	if err != nil {
		log.Printf("access: active grants not read: %v", err)
		return nil
	}
	return gs
}

// activeGrantOps returns the model grants for active requests of the access
// manager that have none yet. resID and polID map the manager's ids to the
// model's.
func activeGrantOps(st *confstore.State, active []storage.PAMGrant, resID, polID map[string]string, now time.Time) []confstore.Op {
	have := map[string]bool{}
	for _, obj := range st.List(model.KindAccessGrant) {
		have[obj.(*model.AccessGrant).Request] = true
	}
	var ops []confstore.Op
	for _, g := range active {
		if have[g.ID] || (!g.EndsAt.IsZero() && !g.EndsAt.After(now)) {
			continue
		}
		res := resID[g.ResourceID]
		if res == "" {
			if _, ok := st.Get(model.KindAccessResource, g.ResourceID); ok {
				res = g.ResourceID
			}
		}
		u := modelUser(st, g.User)
		if res == "" || u == nil {
			log.Printf("access: active grant %s of %s has no resource or user in the model and ends now", g.ID, g.User)
			continue
		}
		obj := &model.AccessGrant{Meta: model.Meta{ID: confstore.NewID(), Name: g.ID, Description: "Access for " + g.User},
			Resource: model.Ref[model.AccessResource]{ID: res}, User: model.Ref[model.User]{ID: u.ID},
			Reason: g.Justification, ApprovedBy: g.ApprovedBy, BreakGlass: g.BreakGlass, Request: g.ID}
		setGrantTime(obj, g)
		if id := polID[g.PolicyID]; id != "" {
			obj.Policy = model.Ref[model.AccessPolicy]{ID: id}
		}
		raw, _ := json.Marshal(obj)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindAccessGrant, ID: obj.ID, Object: raw})
	}
	return ops
}

// reportBrokenChains checks every member's access-log chain and raises an
// alert for each one that broke since the last check. was is what the last
// check found; the result is what this one did.
func (e *Engine) reportBrokenChains(ctx context.Context, was map[string]int64) map[string]int64 {
	now := map[string]int64{}
	for _, c := range e.accessStore().Chains(ctx) {
		if c.BrokenAt == 0 {
			continue
		}
		now[c.Member] = c.BrokenAt
		if was[c.Member] != c.BrokenAt {
			e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "pam",
				Payload: events.AnomalyPayload{Severity: string(events.SevError),
					Message: fmt.Sprintf("access log of %s was changed: its hash chain breaks at row %d", c.Member, c.BrokenAt)}})
		}
	}
	return now
}

// checkConfigChain checks the hash chain of this member's configuration
// log and raises an alert when it broke since the last check.
func (e *Engine) checkConfigChain(was int64) int64 {
	if e.conf.store == nil {
		return was
	}
	_, broken, err := e.conf.store.Verify()
	if err != nil || broken == 0 || broken == was {
		return broken
	}
	e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "config",
		Payload: events.AnomalyPayload{Severity: string(events.SevCritical),
			Message: fmt.Sprintf("the configuration log was changed: its hash chain breaks at record %d", broken)}})
	return broken
}
