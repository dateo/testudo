package engine

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/guacsession"
	"github.com/dateo/testudo/internal/guacstage"
	"github.com/dateo/testudo/internal/health"
	"github.com/dateo/testudo/internal/integrations/guacamole"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// Remote gateways (docs/decisions/0046-managed-guacd.md): the narrowest
// enabled gateway that applies to this node is the node's; a resource may
// name another. Managed gateways make no per-grant artifact: the console
// tunnels to the node's guacd while the grant is in force. External ones
// copy a connection in their Guacamole per grant.

// Grant refs a broker hands back: managedRef marks a managed session,
// externalRef "ext:<gateway>:<connection>". A bare connection ID is an
// external session from before gateways were objects.
const (
	managedRef  = "guacd:"
	externalRef = "ext:"
)

// RemoteGateway is the gateway of a resource on this node: the one it
// names, else the node's; nil while there is none or it is disabled.
func (e *Engine) RemoteGateway(id string) *model.RemoteGateway {
	if e.conf.store == nil {
		return nil
	}
	st := e.conf.store.Current()
	site, node := e.locate(st)
	if id == "" {
		return guacstage.NodeGateway(st, site, node)
	}
	o, ok := st.Get(model.KindRemoteGateway, id)
	if !ok {
		return nil
	}
	eff, _, err := model.Effective(o, site, node)
	if err != nil {
		return nil
	}
	if g := eff.(*model.RemoteGateway); g.Enabled {
		return g
	}
	return nil
}

// guacClient is the REST client of an external gateway, its password read
// from the credential and its certificate checked against the gateway's
// authority when it names one.
func (e *Engine) guacClient(g *model.RemoteGateway, password string) (*guacamole.Client, error) {
	if password == "" {
		v, err := e.credentialValue(g.APICredential.ID)
		if err != nil {
			return nil, fmt.Errorf("gateway %s: %w", g.Name, err)
		}
		password = v
	}
	c := &guacamole.Client{BaseURL: g.URL, Username: g.APIUser, Password: password}
	if g.Trust.ID != "" {
		pool, err := e.trustPool(g.Trust.ID)
		if err != nil {
			return nil, fmt.Errorf("gateway %s: %w", g.Name, err)
		}
		c.HTTP = &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}}
	}
	return c, nil
}

// trustPool is the certificates of an authority of the model.
func (e *Engine) trustPool(caID string) (*x509.CertPool, error) {
	o, ok := e.conf.store.Current().Get(model.KindCertificateAuthority, caID)
	if !ok {
		return nil, errors.New("its trusted authority does not exist")
	}
	ca := o.(*model.CertificateAuthority)
	pem := ca.ChainPEM
	if ca.Source != "external" {
		var err error
		if pem, err = e.authorityPEM(ca.Authority); err != nil {
			return nil, err
		}
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(pem)) {
		return nil, fmt.Errorf("authority %s has no PEM certificate", ca.Name)
	}
	return pool, nil
}

// guacBroker makes the brokered sessions of grants with the resource's
// gateway, read on every call: a change of the gateway takes effect
// without a restart, and brokering is off while there is none.
type guacBroker struct{ e *Engine }

func (e *Engine) guacBroker() pam.Broker { return guacBroker{e} }

func (b guacBroker) Activate(ctx context.Context, g storage.PAMGrant, res storage.PAMResource) (string, error) {
	gw := b.e.RemoteGateway(res.Gateway)
	if gw == nil {
		return "", guacamole.ErrNotConfigured
	}
	if gw.Managed() {
		return managedRef + g.ID, nil
	}
	br, err := b.external(gw)
	if err != nil {
		return "", err
	}
	host := res.CIDR
	if i := strings.IndexByte(host, '/'); i >= 0 {
		host = host[:i]
	}
	id, err := br.Activate(ctx, guacamole.Request{
		GrantID: g.ID, User: g.User, Kind: res.Kind, Host: host, Port: res.PortLo,
		Login: res.Login, TemplateID: res.Template,
	})
	if err != nil {
		return "", err
	}
	return externalRef + gw.ID + ":" + id, nil
}

func (b guacBroker) external(gw *model.RemoteGateway) (*guacamole.Broker, error) {
	c, err := b.e.guacClient(gw, "")
	if err != nil {
		return nil, err
	}
	return &guacamole.Broker{Client: c}, nil
}

// split is the gateway and connection of an external ref; a bare
// connection ID belongs to the node's gateway.
func (b guacBroker) split(ref string) (*model.RemoteGateway, string) {
	if rest, ok := strings.CutPrefix(ref, externalRef); ok {
		gwID, conn, _ := strings.Cut(rest, ":")
		return b.e.RemoteGateway(gwID), conn
	}
	return b.e.RemoteGateway(""), ref
}

func (b guacBroker) Deactivate(ctx context.Context, ref string) error {
	if grant, ok := strings.CutPrefix(ref, managedRef); ok {
		b.e.sessions.CloseGrant(grant, "the grant ended")
		return nil
	}
	gw, conn := b.split(ref)
	if gw == nil || gw.Managed() {
		return nil
	}
	br, err := b.external(gw)
	if err != nil {
		return err
	}
	return br.Deactivate(ctx, conn)
}

// LaunchURL opens the session: the console's session page for a managed
// gateway, the external Guacamole's client for an external one.
func (b guacBroker) LaunchURL(ref string) string {
	if grant, ok := strings.CutPrefix(ref, managedRef); ok {
		return SessionPage(grant)
	}
	gw, conn := b.split(ref)
	if gw == nil || gw.Managed() {
		return ""
	}
	u, err := guacamole.BuildURL(gw.URL, conn, guacamole.LaunchSpec{})
	if err != nil {
		return ""
	}
	return u
}

// SessionPage is where the console opens a managed session of a grant: a
// page of its own, the remote screen filling the window.
func SessionPage(grantID string) string { return "/console/session?grant=" + url.QueryEscape(grantID) }

// migrateLegacyGuacamole makes the remote gateway of a settings.json from
// before the model that named a Guacamole: external, for this node, its
// API password a credential. Settings in the model went through the
// schema's step instead (confstore.GatewayOfSettings).
func (e *Engine) migrateLegacyGuacamole(ctx context.Context) {
	old := e.settings.LegacyGuacamole()
	if old.URL == "" {
		return
	}
	st := e.conf.store.Current()
	_, node := e.locate(st)
	gw := &model.RemoteGateway{Meta: model.Meta{ID: confstore.NewID(), Name: "guacamole", Scope: model.ScopeGlobal,
		Description: "Moved from the Guacamole settings of settings.json"},
		Mode: model.GatewayExternal, URL: old.URL, APIUser: old.APIUser}
	if len(st.List(model.KindRemoteGateway)) > 0 {
		if node == "" {
			return
		}
		gw.Name, gw.Scope = "guacamole-"+node[:8], model.NodeScope(node)
	}
	var ops []confstore.Op
	if old.APIPassword != "" {
		credID := confstore.NewID()
		if err := e.conf.secrets.Put(credName(credID), []byte(old.APIPassword)); err != nil {
			log.Printf("settings: the Guacamole of settings.json stays there for now: %v", err)
			return
		}
		cred := &model.Credential{Meta: model.Meta{ID: credID, Name: gw.Name + "-api", Scope: model.ScopeGlobal,
			Description: "The Guacamole API password, moved from settings.json"}, Type: "password", ValueSet: true}
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindCredential, ID: credID, Object: jsonOf(cred)})
		gw.APICredential = model.Ref[model.Credential]{ID: credID}
	}
	// Without the account it waits, disabled, as brokering was off.
	gw.Enabled = gw.APIUser != "" && !gw.APICredential.IsZero()
	ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: model.KindRemoteGateway, ID: gw.ID, Object: jsonOf(gw)})
	if err := e.systemChange(ctx, "the Guacamole of settings.json becomes a remote gateway (ADR 0046)", ops); err != nil {
		log.Printf("settings: the Guacamole of settings.json stays there for now: %v", err)
		return
	}
	log.Printf("settings: the Guacamole of settings.json is the remote gateway %q", gw.Name)
	if err := e.settings.DropLegacyGuacamole(); err != nil {
		log.Printf("settings: %v", err)
	}
}

// Sessions are the console's open remote sessions on this node.
func (e *Engine) Sessions() *guacsession.Registry { return &e.sessions }

// GatewaySubsystem is the managed gateway's entry in Health.
const GatewaySubsystem = "remote-gateway"

// remoteGatewayLoop reports guacd into Health every 30 s and prunes the
// recordings by the gateway's retention every hour.
func (e *Engine) remoteGatewayLoop(ctx context.Context) {
	if e.conf.guacd == nil {
		return
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		tick := time.NewTicker(30 * time.Second)
		defer tick.Stop()
		var pruned time.Time
		for {
			e.checkGateway(ctx)
			if time.Since(pruned) > time.Hour {
				e.pruneRecordings(time.Now())
				pruned = time.Now()
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()
}

// checkGateway marks the subsystem: OK while guacd runs and answers,
// degraded otherwise; gone while no managed gateway applies.
func (e *Engine) checkGateway(ctx context.Context) {
	name, state, answers, err := e.conf.guacd.Status(ctx)
	if name == "" && err == nil {
		if _, was := e.sup.Registry().Get(GatewaySubsystem); was {
			e.MarkSubsystem(GatewaySubsystem, false, health.StateOK, "", "")
		}
		return
	}
	switch {
	case err != nil:
		e.MarkSubsystem(GatewaySubsystem, false, health.StateDegraded, err.Error(), "")
	case state != "running":
		e.MarkSubsystem(GatewaySubsystem, false, health.StateDegraded, "guacd of the remote gateway "+name+" is "+state, "the stage starts it again at the next drift check")
	case !answers:
		e.MarkSubsystem(GatewaySubsystem, false, health.StateDegraded, "guacd of the remote gateway "+name+" runs but does not answer", "")
	default:
		e.MarkSubsystem(GatewaySubsystem, false, health.StateOK, "", "")
	}
}

// pruneRecordings applies the node's managed gateway's retention.
func (e *Engine) pruneRecordings(now time.Time) {
	g := e.RemoteGateway("")
	if g == nil || !g.Managed() || !g.Recording {
		return
	}
	n, err := guacstage.Prune(guacstage.Recordings, g.RetentionDays, g.RetentionMB, now)
	if err != nil {
		log.Printf("remote gateway: pruning the recordings: %v", err)
	} else if n > 0 {
		log.Printf("remote gateway: %d recording files past the retention of %s deleted", n, g.Name)
	}
}
