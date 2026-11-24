package engine

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/harender"
	"github.com/noahzmr/testudo/internal/lanid"
	"github.com/noahzmr/testudo/internal/lbrender"
	"github.com/noahzmr/testudo/internal/logstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/nac"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/pki"
	"github.com/noahzmr/testudo/internal/radbuild"
	"github.com/noahzmr/testudo/internal/radstage"
)

// Network access (docs/design/nac/adr-nac.md): FreeRADIUS is configured by
// the nac stage and asks the decision API here, over a UNIX socket, for
// every request. The plan is compiled once per model change.

type nacState struct {
	stage *radstage.Stage
	plan  atomic.Pointer[nac.Plan]

	mu sync.Mutex
	// sessions are the decisions in force, by MAC: what accounting reports
	// are attributed to, and what the console shows (R6: run-time
	// records, not the model).
	sessions map[string]nacSession
}

type nacSession struct {
	Request  nac.Request  `json:"request"`
	Decision nac.Decision `json:"decision"`
	At       time.Time    `json:"at"`
	Addr     string       `json:"addr,omitempty"`
}

// newNACStage builds the stage with this node's secrets, certificates and
// addresses.
func (e *Engine) newNACStage() *radstage.Stage {
	c := &e.conf
	s := &radstage.Stage{Locate: e.locate, Listen: e.nacListen,
		Secret: e.credentialValue,
		ServerCert: func(id string) (string, string, error) {
			st := c.store.Current()
			o, ok := st.Get(model.KindCertificate, id)
			if !ok {
				return "", "", fmt.Errorf("certificate %s does not exist", id)
			}
			cert := o.(*model.Certificate)
			if cert.Source == "acme" {
				chain, err1 := c.secrets.Get(lbrender.ACMECertRef(id))
				key, err2 := c.secrets.Get(lbrender.ACMEKeyRef(id))
				if err1 != nil || err2 != nil {
					return "", "", fmt.Errorf("certificate %s has not been issued yet", cert.Name)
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
		chain, err := (pki.CA{Secrets: e.conf.secrets, Name: ca.Authority}).Certificate()
		if err != nil {
			return "", "", fmt.Errorf("the appliance's authority %s: %w", ca.Authority, err)
		}
		return string(chain), "", nil
	default:
		return ca.ChainPEM, e.nacCRL(ca.ID), nil
	}
}

// nacCRL is the last CRL fetched for an authority (empty until the CRL
// fetcher has one).
func (e *Engine) nacCRL(string) string { return "" }

// nacListen are the addresses RADIUS is taken on: the pair's shared
// addresses, so only the active node answers (R6); every address on a
// node outside a pair.
func (e *Engine) nacListen(st *confstore.State) []string {
	site, node := e.locate(st)
	res, err := harender.Render(st, harender.Options{SiteID: site, NodeID: node})
	if err != nil || !res.Enabled || len(res.VirtualIPs) == 0 {
		return []string{"*"}
	}
	var out []string
	for _, v := range res.VirtualIPs {
		if p, err := netip.ParsePrefix(v); err == nil {
			out = append(out, p.Addr().String())
		}
	}
	return out
}

// startNAC keeps the plan current and serves the decision API while the
// FreeRADIUS directory exists (the package is installed).
func (e *Engine) startNAC(ctx context.Context) {
	if e.conf.store == nil || e.nac.stage == nil {
		return
	}
	e.nac.sessions = map[string]nacSession{}
	e.compileNAC()
	changes, cancel := e.conf.store.Subscribe(16)
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		defer cancel()
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-changes:
				e.compileNAC()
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
	api := &nac.API{Plan: e.nac.plan.Load, Env: e.nacEnv(), Record: e.nacRecord, Account: e.nacAccount}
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
}

// nacEnv is what decisions read from the node.
func (e *Engine) nacEnv() nac.Env {
	return nac.Env{
		Groups: func(user string) ([]string, bool) {
			// Testudo's groups of the user (its own and those mapped at
			// sign-in); the directory's come with the directory step.
			st := e.conf.store.Current()
			for _, o := range st.List(model.KindUser) {
				u := o.(*model.User)
				if !strings.EqualFold(u.Username, user) {
					continue
				}
				var out []string
				for _, g := range u.Groups {
					if x, ok := st.Get(model.KindGroup, g.ID); ok {
						out = append(out, x.GetMeta().Name)
					}
				}
				return out, false
			}
			return nil, false
		},
		Issuer: e.nacIssuer,
	}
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
		e.nac.sessions[r.MAC] = nacSession{Request: r, Decision: d, At: time.Now()}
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
		e.nac.mu.Lock()
		s, ok := e.nac.sessions[a.MAC]
		e.nac.mu.Unlock()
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
	}
	nas := a.Client
	if nas == "" && a.NASAddr.IsValid() {
		nas = a.NASAddr.String()
	}
	e.lan.acct.Map = e.lan.m
	e.lan.acct.Apply(context.Background(), lanid.Report{Status: a.Status, User: user, Addrs: addrs, NAS: nas,
		Session: a.SessionID, Interval: a.Interval, Groups: groups, Source: source}, ttl, nil)
	return nil
}

// NACSessions are the sessions in force here, newest first.
func (e *Engine) NACSessions() []nacSession {
	e.nac.mu.Lock()
	out := make([]nacSession, 0, len(e.nac.sessions))
	for _, s := range e.nac.sessions {
		out = append(out, s)
	}
	e.nac.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}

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
