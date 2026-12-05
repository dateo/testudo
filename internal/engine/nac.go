package engine

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/dirauth"
	"github.com/dateo/testudo/internal/health"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/lanid"
	"github.com/dateo/testudo/internal/lbrender"
	"github.com/dateo/testudo/internal/logstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/nac"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/radbuild"
	"github.com/dateo/testudo/internal/radstage"
)

// Network access (docs/decisions/0026-nac.md): FreeRADIUS is configured by
// the nac stage and asks the decision API here, over a UNIX socket, for
// every request. The plan is compiled once per model change.

type nacState struct {
	stage *radstage.Stage
	// password proves a user's password inside a TTLS tunnel: the
	// console's sign-in path, set by the web server (SetNACPassword).
	password atomic.Pointer[func(ctx context.Context, user, password string) error]
	crls     nacCRLs
	plan     atomic.Pointer[nac.Plan]
	// dir keeps the directory's answers about users' groups; dirKey is
	// the directories it answered for.
	dir    nac.DirCache
	dirKey string
	// switches is each RADIUS client's switch as last polled (by client
	// id); polled says a switch's configuration was read.
	switches atomic.Pointer[map[string]nac.SwitchData]
	polled   chan struct{}
	// checks are the quarantine page's requests for a check.
	checks nacChecks

	mu sync.Mutex
	// sessions are the decisions in force, by MAC: what accounting reports
	// are attributed to, and what the console shows (R6: run-time
	// records, not the model).
	sessions map[string]nacSession
	// partner are the sessions the HA partner decided (R6).
	partner map[string]nacSession
	// clientDirs are the caches of the directories RADIUS clients name for
	// accounting (by directory id).
	clientDirs map[string]*nac.DirCache
	// changed is the last change of authorization a re-evaluation sent and
	// the switch acknowledged, by MAC: a change re-evaluates when it applies
	// and again when it is confirmed, and the second must not disconnect
	// the same session again.
	changed map[string]nacChanged
}

type nacChanged struct {
	Session time.Time // the session's decision
	Want    string    // what the re-evaluation wanted
	At      time.Time
}

type nacSession struct {
	Request  nac.Request  `json:"request"`
	Decision nac.Decision `json:"decision"`
	At       time.Time    `json:"at"`
	Addr     string       `json:"addr,omitempty"`
	// Seen is the last decision or accounting report; From names the HA
	// partner that decided it (empty: this node).
	Seen time.Time `json:"seen"`
	From string    `json:"from,omitempty"`
	// AcctID is the switch's Acct-Session-Id from the session's Start or
	// interim reports: a Stop with another one ends an earlier session of
	// the same MAC, not this one.
	AcctID string `json:"acct_session_id,omitempty"`
}

// newNACStage builds the stage with this node's secrets, certificates and
// addresses.
func (e *Engine) newNACStage() *radstage.Stage {
	c := &e.conf
	s := &radstage.Stage{Locate: e.locate, Listen: e.nacListen, Switch: e.nacSwitch,
		Secret: e.credentialValue,
		ServerCert: func(st *confstore.State, id string) (string, string, error) {
			o, ok := st.Get(model.KindCertificate, id)
			if !ok {
				return "", "", fmt.Errorf("certificate %s does not exist", id)
			}
			cert := o.(*model.Certificate)
			if cert.Source == "acme" {
				chain, err1 := c.secrets.Get(lbrender.ACMECertRef(id))
				key, err2 := c.secrets.Get(lbrender.ACMEKeyRef(id))
				if err1 != nil || err2 != nil {
					return "", "", fmt.Errorf("certificate %s has not been issued yet (the load balancer's proxy orders it: it needs an HTTPS service, and HTTP on port 80 for the HTTP-01 challenge)", cert.Name)
				}
				return string(chain), string(key), nil
			}
			if cert.ChainPEM == "" || cert.KeyRef == "" {
				return "", "", fmt.Errorf("certificate %s has no key on this node", cert.Name)
			}
			key, err := c.secrets.Get(cert.KeyRef)
			if err != nil {
				return "", "", fmt.Errorf("certificate %s: its key is not on this node", cert.Name)
			}
			return cert.ChainPEM, string(key), nil
		},
		Authority: e.nacAuthority,
	}
	if e.netops != nil {
		s.Runner = e.netops
	}
	return s
}

// nacAuthority is an authority's chain and its current CRL.
func (e *Engine) nacAuthority(ca *model.CertificateAuthority) (string, string, error) {
	switch ca.Source {
	case "testudo":
		chain, err := (e.ca(ca.Authority)).Certificate()
		if err != nil {
			return "", "", fmt.Errorf("the appliance's authority %s: %w", ca.Authority, err)
		}
		return string(chain), e.nacOwnCRL(ca.Authority), nil
	default:
		return ca.ChainPEM, e.nacCRLFor(ca.ID), nil
	}
}

// nacListen are the addresses RADIUS is taken on.
func (e *Engine) nacListen(*confstore.State) []string {
	// Every address (R6): the firewall admits RADIUS only to the pair's
	// shared addresses, which only the active node has. Listening on them
	// instead made the standby's FreeRADIUS exit (it cannot bind an address
	// it does not have) and left it down after a failover until Testudo
	// restarted it; replies leave from the address a request came to.
	return []string{"*"}
}

// startNAC keeps the plan current and serves the decision API while the
// FreeRADIUS directory exists (the package is installed).
func (e *Engine) startNAC(ctx context.Context) {
	if e.conf.store == nil || e.nac.stage == nil {
		return
	}
	e.nac.sessions = map[string]nacSession{}
	e.loadNACSessions(time.Now())
	e.nac.dir.Lookup = e.nacDirLookup
	e.nac.polled = make(chan struct{}, 1)
	e.compileNAC()
	e.refreshNACSwitches(ctx)
	changes, cancel := e.conf.store.Subscribe(16)
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		defer cancel()
		tick := time.NewTicker(30 * time.Second)
		defer tick.Stop()
		// Sessions go to the HA partner within seconds of a change, and
		// all of them every two minutes (R6).
		hand := time.NewTicker(5 * time.Second)
		defer hand.Stop()
		var sent, saved string
		lastForce := time.Now()
		e.makeNACAuthorities()
		if e.refreshCRLs(ctx) {
			e.nac.stage.Refresh(ctx, e.conf.store.Current())
		}
		for {
			select {
			case <-ctx.Done():
				e.saveNACSessions(&saved, true)
				return
			case <-hand.C:
				force := time.Since(lastForce) > 2*time.Minute
				if force {
					lastForce = time.Now()
				}
				e.sendNACSessions(ctx, &sent, force)
				e.saveNACSessions(&saved, force)
			case <-tick.C:
				e.makeNACAuthorities()
				e.dropDeviceCertsOfGoneUsers(ctx)
				e.expireNACSessions(time.Now())
				e.reportNACHealth()
				// CRLs that are due, a certificate ACME issued since the
				// last apply: FreeRADIUS gets them without a commit.
				e.refreshCRLs(ctx)
				if err := e.nac.stage.Refresh(ctx, e.conf.store.Current()); err != nil {
					log.Printf("network access: %v", err)
				}
			case <-e.nac.polled:
				// A switch's ports or VLANs may have changed: zone scopes
				// and the VLANs it carries.
				e.refreshNACSwitches(ctx)
			case ev := <-changes:
				e.compileNAC()
				e.refreshNACSwitches(ctx)
				e.deviceCertsChanged(ctx, ev)
				endpoints := ev.Resync
				for _, c := range ev.Changes {
					endpoints = endpoints || c.Kind == model.KindNACEndpoint
				}
				if endpoints {
					// Quarantine and registration: the fallback table, no
					// commit, and the sessions they change re-authenticate.
					if err := e.nac.stage.Refresh(ctx, e.conf.store.Current()); err != nil {
						log.Printf("network access: %v", err)
					}
					go e.nacReevaluate(ctx, "system", "quarantine or registration changed")
				}
			}
		}
	}()
	sock := e.nac.stage.DecisionSocket()
	api := &nac.API{Plan: e.nac.plan.Load, Env: e.nacEnv(), Record: e.nacRecord, Account: e.nacAccount, Cert: e.nacCertCheck,
		Password: e.nacPassword}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		for ctx.Err() == nil {
			// The directory is the package's (or the first apply's): until
			// it exists there is no FreeRADIUS to answer.
			if _, err := os.Stat(filepath.Dir(sock)); err != nil {
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
				}
				continue
			}
			if err := api.Listen(ctx, sock); err != nil {
				log.Printf("network access: decision API: %v", err)
				select {
				case <-ctx.Done():
				case <-time.After(5 * time.Second):
				}
			}
		}
	}()
}

func (e *Engine) compileNAC() {
	st := e.conf.store.Current()
	site, node := e.locate(st)
	p, err := nac.Compile(st, site, node)
	if err != nil {
		log.Printf("network access: %v", err)
		return
	}
	e.nac.plan.Store(p)
	if k := nacDirKey(st); k != e.nac.dirKey {
		e.nac.dirKey = k
		e.nac.dir.Forget()
		e.nac.mu.Lock()
		e.nac.clientDirs = nil
		e.nac.mu.Unlock()
	}
}

// nacEnv is what decisions read from the node.
func (e *Engine) nacEnv() nac.Env {
	return nac.Env{
		Groups: e.nacGroups,
		Issuer: e.nacIssuer,
		HostOf: e.nacHostOf,
		Switch: e.nacSwitch,
	}
}

// nacGroups are the names of a user's Testudo groups: the model's (its
// own and those mapped at sign-in) and those the directory's groups map to,
// with the groups they are in. stale: the directory could not be asked and
// its last answer is older than the site allows.
func (e *Engine) nacGroups(user string) ([]string, bool) {
	staleAfter := 24 * time.Hour
	if p := e.nac.plan.Load(); p != nil && p.Settings != nil && p.Settings.StaleGroups != "" {
		if d, err := time.ParseDuration(p.Settings.StaleGroups); err == nil && d > 0 {
			staleAfter = d
		}
	}
	raw, stale := e.nac.dir.Groups(user, staleAfter)
	st := e.conf.store.Current()
	var ids []string
	for _, o := range st.List(model.KindUser) {
		if u := o.(*model.User); strings.EqualFold(u.Username, user) {
			ids = append(ids, identity.UserGroups(st, u)...)
		}
	}
	for _, o := range st.List(model.KindGroup) {
		g := o.(*model.Group)
		for _, v := range raw {
			if g.Maps(identity.SourceLDAP, v) {
				ids = append(ids, g.ID)
				break
			}
		}
	}
	var out []string
	for _, id := range identity.ExpandGroups(st, ids) {
		if x, ok := st.Get(model.KindGroup, id); ok {
			out = append(out, x.GetMeta().Name)
		}
	}
	sort.Strings(out)
	return out, stale
}

// nacDirLookup asks the enabled LDAP directories in their order (as a
// console sign-in does) which groups a user is in; the first that knows
// the user answers.
func (e *Engine) nacDirLookup(ctx context.Context, user string) ([]string, error) {
	var lastErr error
	for _, d := range e.nacDirectories() {
		l := dirauth.FromModel(d)
		l.Resolver = e.Resolver()
		gs, err := l.Groups(ctx, user)
		switch {
		case err == nil:
			return gs, nil
		case errors.Is(err, dirauth.ErrInvalid):
		default:
			lastErr = fmt.Errorf("%s: %w", d.Name, err)
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, nac.ErrUnknownUser
}

// nacDirectories are the enabled LDAP directories with their service
// accounts' passwords, in order.
func (e *Engine) nacDirectories() []*model.LDAPDirectory {
	var out []*model.LDAPDirectory
	for _, o := range e.SecretState().List(model.KindLDAPDirectory) {
		if d := o.(*model.LDAPDirectory); d.Enabled {
			out = append(out, d)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// nacDirKey changes when a directory does: the cached answers go.
func nacDirKey(st *confstore.State) string {
	var b strings.Builder
	for _, o := range st.List(model.KindLDAPDirectory) {
		m := o.GetMeta()
		fmt.Fprintf(&b, "%s@%d;", m.ID, m.Version)
	}
	return b.String()
}

// nacHostOf are the hosts with a MAC and every host group they are in,
// directly or through other groups: what a policy's host condition names.
func (e *Engine) nacHostOf(mac string) []string {
	st := e.conf.store.Current()
	var out []string
	in := map[string]bool{}
	for _, o := range st.List(model.KindHost) {
		h := o.(*model.Host)
		if h.MAC != "" && nac.NormalizeMAC(h.MAC) == mac {
			out = append(out, h.ID)
			in[h.ID] = true
		}
	}
	if len(out) == 0 {
		return nil
	}
	groups := st.List(model.KindHostGroup)
	for changed := true; changed; {
		changed = false
		for _, o := range groups {
			g := o.(*model.HostGroup)
			if in[g.ID] {
				continue
			}
			for _, m := range g.Members {
				if in[m.ID] {
					in[g.ID], changed = true, true
					out = append(out, g.ID)
					break
				}
			}
		}
	}
	return out
}

// nacIssuer says whether a certificate's issuer (FreeRADIUS's one-line DN,
// "/C=DE/O=Example/CN=Issuing CA") is one of an authority's certificates.
func (e *Engine) nacIssuer(ca *model.CertificateAuthority, dn string) bool {
	chain, _, err := e.nacAuthority(ca)
	if err != nil {
		return false
	}
	want := parseOneline(dn)
	rest := []byte(chain)
	for {
		var b *pem.Block
		b, rest = pem.Decode(rest)
		if b == nil {
			return false
		}
		c, err := x509.ParseCertificate(b.Bytes)
		if err != nil {
			continue
		}
		if want["CN"] == c.Subject.CommonName && sameList(want["O"], c.Subject.Organization) {
			return true
		}
	}
}

func parseOneline(dn string) map[string]string {
	out := map[string]string{}
	for _, part := range strings.Split(strings.TrimPrefix(dn, "/"), "/") {
		if k, v, ok := strings.Cut(part, "="); ok {
			if _, seen := out[k]; !seen {
				out[k] = v
			}
		}
	}
	return out
}

func sameList(one string, list []string) bool {
	if one == "" {
		return len(list) == 0
	}
	return len(list) > 0 && list[0] == one
}

// nacRecord keeps a decision: the session it starts and the log.
func (e *Engine) nacRecord(r nac.Request, d nac.Decision) {
	if r.MAC != "" && d.Accept {
		e.nac.mu.Lock()
		now := time.Now()
		e.nac.sessions[r.MAC] = nacSession{Request: r, Decision: d, At: now, Seen: now}
		e.nac.mu.Unlock()
	}
	if e.logs == nil {
		return
	}
	action := "accept"
	if !d.Accept {
		action = "reject"
	}
	msg := d.Reason
	if d.Role != "" {
		msg = fmt.Sprintf("role %s (VLAN %d)", d.Role, d.VLAN)
		if d.Reason != "" {
			msg += "; " + d.Reason
		}
	}
	e.logs.Add(logstore.Record{Time: time.Now(), Category: "nac", Source: "freeradius", Action: action,
		Src: d.MAC, RuleID: d.PolicyID, Rule: d.Policy, InIface: d.Client + " " + d.Port, Message: msg,
		Extra: map[string]any{"method": d.Method, "identity": d.Identity, "mode": d.Mode, "scope": d.Scope,
			"would_have": d.WouldHave, "role": d.Role, "vlan": d.VLAN, "evaluated": d.Evaluated}})
}

var errNoPlan = errors.New("network access is not compiled yet")

// nacAccount takes an accounting report into the identity map (R8, R9).
func (e *Engine) nacAccount(a nac.Accounting) error {
	p := e.nac.plan.Load()
	if p == nil {
		return errNoPlan
	}
	if e.lan.m == nil {
		return nil
	}
	c := p.ClientFor(a.NASAddr, a.Client)
	if c != nil {
		e.nacSeen(a.Status, a.MAC, a.SessionID, c.Name) // a session lives while it is reported
	}
	source := lanid.SourceRADIUS
	var ttl time.Duration
	var groups []string
	if c != nil {
		if c.SessionTimeout != "" {
			ttl, _ = time.ParseDuration(c.SessionTimeout)
		}
		switch c.GroupAttribute {
		case "Class":
			groups = a.Class
		case "Filter-Id":
			groups = a.FilterID
		}
		if !c.AccountingOnly && p.AccessEnabled() {
			source = lanid.Source8021X
			if a.MAC != "" && nac.NormalizeMAC(a.User) == a.MAC {
				source = lanid.SourceMAB
			}
		}
	}
	user := a.User
	if source != lanid.SourceRADIUS {
		// The user the decision found (a certificate's UPN, the inner
		// identity), not the outer one.
		s, ok := e.nacSessionOf(a.MAC)
		if ok && s.Decision.Identity != "" {
			user = s.Decision.Identity
		}
		if source == lanid.SourceMAB {
			return nil // a device, not a user: nothing for user rules
		}
	}
	var addrs []string
	if a.Framed.IsValid() && !a.Framed.IsUnspecified() {
		addrs = append(addrs, a.Framed.String())
	} else if source != lanid.SourceRADIUS {
		// Wired 802.1X rarely reports the address: the neighbour table
		// knows it once the device talks (R8).
		addrs = e.nacAddrsOf(a.MAC)
	}
	nas := a.Client
	if nas == "" && a.NASAddr.IsValid() {
		nas = a.NASAddr.String()
	}
	e.lan.acct.Map = e.lan.m
	e.lan.acct.Apply(context.Background(), lanid.Report{Status: a.Status, User: user, Addrs: addrs, NAS: nas,
		Session: a.SessionID, Interval: a.Interval, Groups: groups, Source: source}, ttl, e.nacAcctLookup(c, source))
	return nil
}

// nacAcctLookup finds the groups of a user whose report carries none:
// the client's own directory (accounting only, R9), or for a session
// network access decided the directories decisions ask. Both go through a
// cache that answers within the decision API's second.
func (e *Engine) nacAcctLookup(c *model.RADIUSClient, source string) func(context.Context, string) ([]string, error) {
	var cache *nac.DirCache
	switch {
	case c != nil && c.Directory.ID != "":
		cache = e.nacClientDir(c.Directory.ID)
	case source != lanid.SourceRADIUS:
		cache = &e.nac.dir
	default:
		return nil
	}
	return func(_ context.Context, user string) ([]string, error) {
		gs, stale := cache.Groups(user, 24*time.Hour)
		if stale {
			return nil, errors.New("the directory gave no answer in time")
		}
		return gs, nil
	}
}

// nacClientDir is the cache of one directory a RADIUS client names.
func (e *Engine) nacClientDir(id string) *nac.DirCache {
	e.nac.mu.Lock()
	defer e.nac.mu.Unlock()
	if c := e.nac.clientDirs[id]; c != nil {
		return c
	}
	if e.nac.clientDirs == nil {
		e.nac.clientDirs = map[string]*nac.DirCache{}
	}
	c := &nac.DirCache{Lookup: func(ctx context.Context, user string) ([]string, error) {
		o, ok := e.SecretState().Get(model.KindLDAPDirectory, id)
		if !ok {
			return nil, nac.ErrUnknownUser
		}
		l := dirauth.FromModel(o.(*model.LDAPDirectory))
		l.Resolver = e.Resolver()
		gs, err := l.Groups(ctx, user)
		if errors.Is(err, dirauth.ErrInvalid) {
			return nil, nac.ErrUnknownUser
		}
		return gs, err
	}}
	e.nac.clientDirs[id] = c
	return c
}

// NACSessions are the sessions in force here (this node's and its HA
// partner's), newest first.
func (e *Engine) NACSessions() []nacSession { return e.nacAllSessions() }

// NACEngine is FreeRADIUS on this node, for System › Health and the
// network access settings (Engine panel of the draft).
func (e *Engine) NACEngine() map[string]any {
	out := map[string]any{"version": radbuild.Prefix}
	if m, ok := radbuild.Expected("ubuntu-24.04"); ok {
		out["version"] = "FreeRADIUS " + m.Version
	}
	build := "ok"
	if err := radbuild.Verify(radbuild.Prefix); err != nil {
		build = err.Error()
	}
	out["build"] = build
	state := "unavailable"
	if e.netops != nil {
		if s, err := e.netops.DaemonStateOf(netops.DaemonRequest{Name: "radiusd", Mode: netops.DaemonStatus,
			ConfigFile: "/var/lib/testudo-radius/active/radiusd.conf", RunDir: radstage.RunDir}); err == nil {
			state = s
		}
	}
	out["state"] = state
	if p := e.nac.plan.Load(); p != nil {
		out["enabled"] = p.Enabled()
		out["access"] = p.AccessEnabled()
		out["fail_mode"] = p.FailMode()
		out["clients"] = len(p.Clients)
		out["findings"] = p.Findings
	}
	role := "single"
	if e.conf.store != nil {
		if ha := e.haRuntime(); ha != nil {
			role, _ = ha["role"].(string)
		}
	}
	out["ha_role"] = role
	return out
}

// NACPlan is the compiled plan, nil before the first compile.
func (e *Engine) NACPlan() *nac.Plan { return e.nac.plan.Load() }

// NACSessionsAll are the sessions with their request and decision, for
// the overview (exported view of nacSession).
func (e *Engine) NACSessionsAll() []NACSessionView {
	var out []NACSessionView
	for _, s := range e.NACSessions() {
		out = append(out, NACSessionView{Request: s.Request, Decision: s.Decision, At: s.At})
	}
	return out
}

// NACSessionView is a session as other packages see it.
type NACSessionView struct {
	Request  nac.Request
	Decision nac.Decision
	At       time.Time
}

// reportNACHealth puts FreeRADIUS into System › Health while some RADIUS
// client applies here: failed when the build is not Testudo's or the
// daemon does not run, with its HA role (Active, Standby) as the hint.
func (e *Engine) reportNACHealth() {
	p := e.nac.plan.Load()
	if p == nil || !p.Enabled() {
		return
	}
	eng := e.NACEngine()
	const name = "network access (FreeRADIUS)"
	role, _ := eng["ha_role"].(string)
	hint := map[string]string{"active": "Active: answers on the pair's shared address", "standby": "Standby: the active node answers"}[role]
	switch {
	case eng["build"] != "ok":
		e.MarkSubsystem(name, false, health.StateFailed, fmt.Sprint(eng["build"]), "Install the testudo-freeradius package of this release")
	case eng["state"] != "running" && eng["state"] != "unavailable":
		e.MarkSubsystem(name, false, health.StateFailed, fmt.Sprintf("FreeRADIUS is %v", eng["state"]), "See /var/log/testudo-radius/radius.log")
	default:
		e.MarkSubsystem(name, false, health.StateOK, "", hint)
	}
	// PEAP needs winbind on this node; EAP-TLS and MAB work without it.
	const peapName = "network access: PEAP (winbind)"
	if p.Settings == nil || !p.Settings.PEAP {
		// A problem reported while PEAP was on does not outlive it.
		if _, seen := e.sup.Registry().Get(peapName); seen {
			e.MarkSubsystem(peapName, false, health.StateOK, "", "PEAP is off")
		}
		return
	}
	_, err := os.Stat("/run/systemd/system")
	if pr := (nac.PEAPHost{Systemd: err == nil}).Check(); pr.Problem != "" {
		e.MarkSubsystem(peapName, false, health.StateDegraded, pr.Problem, pr.Fix)
	} else {
		e.MarkSubsystem(peapName, false, health.StateOK, "", "ntlm_auth reaches winbind")
	}
}

// nacMACOf is the MAC behind an address in this node's neighbour table.
func (e *Engine) nacMACOf(addr string) string {
	if e.netops == nil {
		return ""
	}
	ns, err := e.netops.ListNeighbours()
	if err != nil {
		return ""
	}
	for _, n := range ns {
		if n.IP == addr && n.MAC != "" {
			return nac.NormalizeMAC(n.MAC)
		}
	}
	return ""
}

// nacAddrsOf are the addresses a MAC has in this node's neighbour table:
// what an 802.1X session without Framed-IP-Address is known by (R8).
func (e *Engine) nacAddrsOf(mac string) []string {
	if e.netops == nil || mac == "" {
		return nil
	}
	ns, err := e.netops.ListNeighbours()
	if err != nil {
		return nil
	}
	var out []string
	for _, n := range ns {
		if nac.NormalizeMAC(n.MAC) == mac && n.IP != "" && n.State != "FAILED" && n.State != "INCOMPLETE" {
			out = append(out, n.IP)
		}
	}
	return out
}

// nacRegister registers the device behind addr when network access sent
// it to registration and it signed in at the captive portal: its endpoint
// says by whom and until when, and the change re-authenticates it into
// its role (R3, registration needs no countdown).
func (e *Engine) nacRegister(addr, by string, until time.Time) {
	mac := e.nacMACOf(addr)
	if mac == "" || e.conf.store == nil {
		return
	}
	s, ok := e.nacSessionOf(mac)
	if !ok || s.Decision.Result != "registration" {
		return
	}
	st := e.conf.store.Current()
	now := time.Now().UTC()
	var op confstore.Op
	if p := e.nac.plan.Load(); p != nil {
		if ep, ok := p.Endpoints[mac]; ok {
			cur, ok := st.Get(model.KindNACEndpoint, ep.ID)
			if !ok {
				return
			}
			x := cur.(*model.NACEndpoint)
			x.RegisteredBy, x.RegisteredAt, x.RegisteredTo = by, &now, &until
			raw, _ := json.Marshal(x)
			op = confstore.Op{Type: confstore.OpUpdate, Kind: model.KindNACEndpoint, ID: x.ID, Object: raw, IfMatch: x.Version}
		}
	}
	if op.Kind == "" {
		x := &model.NACEndpoint{Meta: model.Meta{ID: uuid.NewString(), Name: "ep-" + strings.ReplaceAll(mac, ":", ""), Scope: model.ScopeGlobal},
			MAC: mac, RegisteredBy: by, RegisteredAt: &now, RegisteredTo: &until}
		raw, _ := json.Marshal(x)
		op = confstore.Op{Type: confstore.OpCreate, Kind: model.KindNACEndpoint, ID: x.ID, Object: raw}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := e.systemChange(ctx, "network access: "+mac+" registered at the captive portal by "+by, []confstore.Op{op}); err != nil {
		log.Printf("network access: registering %s: %v", mac, err)
	}
}

// SetNACPassword sets how a password inside a TTLS tunnel is proven: the
// same sources as the console's sign-in (docs/decisions/0037-wifi-access-point.md W12).
func (e *Engine) SetNACPassword(f func(ctx context.Context, user, password string) error) {
	e.nac.password.Store(&f)
}

// errNoPasswordCheck: no sign-in path is set (no web server on this node).
var errNoPasswordCheck = errors.New("network access: no password check on this node")

func (e *Engine) nacPassword(ctx context.Context, user, password string) error {
	f := e.nac.password.Load()
	if f == nil {
		return errNoPasswordCheck
	}
	return (*f)(ctx, user, password)
}
