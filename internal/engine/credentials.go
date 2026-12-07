package engine

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/dirauth"
	"github.com/dateo/testudo/internal/integrations/guacamole"
	"github.com/dateo/testudo/internal/intel"
	"github.com/dateo/testudo/internal/mailer"
	"github.com/dateo/testudo/internal/model"
)

// Credentials (ADR 0007): the values live in the secret store as
// cred-<id>; nothing here returns one to an interface.

func credName(id string) string { return "cred-" + id }

// ReplaceCredential writes a credential's value and returns how to put the
// old one back (when the model change that records it is refused).
func (e *Engine) ReplaceCredential(id string, value []byte) (func(), error) {
	name := credName(id)
	old, oldErr := e.conf.secrets.Get(name)
	if err := e.conf.secrets.Put(name, value); err != nil {
		return nil, err
	}
	return func() {
		if oldErr == nil {
			_ = e.conf.secrets.Put(name, old)
		} else {
			_ = e.conf.secrets.Delete(name)
		}
	}, nil
}

// credentialValue reads a credential's value for a consumer on the node.
func (e *Engine) credentialValue(id string) (string, error) {
	v, err := e.conf.secrets.Get(credName(id))
	if err != nil {
		return "", fmt.Errorf("credential %s has no value on this node", id)
	}
	return string(v), nil
}

// credentialAuth is a credential as an HTTP source presents it, for a
// source that fetches with it now.
func (e *Engine) credentialAuth(st *confstore.State, ref model.Ref[model.Credential]) (string, intel.Auth, error) {
	tok, auth, err := e.authOf(st, ref)
	if err == nil {
		e.conf.creds.use(ref.ID)
	}
	return tok, auth, err
}

// authOf is a credential as an HTTP source presents it.
func (e *Engine) authOf(st *confstore.State, ref model.Ref[model.Credential]) (string, intel.Auth, error) {
	o, ok := st.Get(model.KindCredential, ref.ID)
	if !ok {
		return "", intel.Auth{}, fmt.Errorf("credential %s does not exist", ref.ID)
	}
	c := o.(*model.Credential)
	if c.Expires != "" {
		if t, err := time.Parse("2006-01-02", c.Expires); err == nil && time.Now().After(t.Add(24*time.Hour)) {
			return "", intel.Auth{}, fmt.Errorf("credential %s expired on %s", c.Name, c.Expires)
		}
	}
	v, err := e.credentialValue(c.ID)
	if err != nil {
		return "", intel.Auth{}, err
	}
	return v, intel.Auth{Kind: c.Type, Header: c.Header, Param: c.Param, User: c.Username}, nil
}

// sourcesWithCredentials fills the tokens of intel sources from their
// credentials; a source whose credential cannot be read is left out, with
// the reason logged once per change of it.
func (e *Engine) sourcesWithCredentials(st *confstore.State) []intel.Source {
	byID := map[string]*model.IntelSource{}
	for _, o := range st.List(model.KindIntelSource) {
		byID[o.GetMeta().ID] = o.(*model.IntelSource)
	}
	var out []intel.Source
	for _, src := range intelSources(st) {
		if m := byID[src.ID]; m != nil && m.Credential.ID != "" {
			tok, auth, err := e.credentialAuth(st, m.Credential)
			if err != nil {
				e.credLog("intel source "+src.Name, err)
				continue
			}
			src.Token, src.Auth = tok, auth
		}
		out = append(out, src)
	}
	return out
}

var credLogged = struct {
	sync.Mutex
	m map[string]string
}{m: map[string]string{}}

func (e *Engine) credLog(what string, err error) {
	credLogged.Lock()
	defer credLogged.Unlock()
	if credLogged.m[what] != err.Error() {
		credLogged.m[what] = err.Error()
		log.Printf("credentials: %s: %v", what, err)
	}
}

// DeleteCredential removes a credential's value.
func (e *Engine) DeleteCredential(id string) error {
	if err := e.conf.secrets.Delete(credName(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// credentialIDs lists the credentials of the model.
func credentialIDs(st *confstore.State) map[string]bool {
	ids := map[string]bool{}
	for _, o := range st.List(model.KindCredential) {
		ids[o.GetMeta().ID] = true
	}
	return ids
}

// TestCredential tries a credential the way one object that uses it does:
// a source fetches its first bytes, a directory or a mail server takes a
// login, a RADIUS or TACACS+ server answers with the shared secret, a fence
// device reports the power state. A secret that only a peer checks when a
// session comes up cannot be tried from here; the answer says where to look.
func (e *Engine) TestCredential(ctx context.Context, credID string, user model.Entity) error {
	st := e.conf.store.Current()
	switch u := user.(type) {
	case *model.IntelSource:
		return e.fetchWith(ctx, st, credID, u.URL)
	case *model.IPSRuleSource:
		return e.fetchWith(ctx, st, credID, u.URL)
	}
	// The other users take the value in the field the credential stands in for.
	value, err := e.credentialValue(credID)
	if err != nil {
		return err
	}
	field := ""
	for _, m := range model.MovedSecretsOf(user.Kind()) {
		if r := m.Ref(user); r != nil && r.ID == credID {
			if p := m.Inline(user); p != nil {
				*p, field = value, m.Credential
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	switch u := user.(type) {
	case *model.LDAPDirectory:
		// The service account binds with the value.
		l := dirauth.FromModel(u)
		l.Resolver = e.Resolver()
		return l.CheckBind(ctx)
	case *model.RADIUSServer:
		return dirauth.RADIUS{Servers: u.Servers, Secret: u.Secret, NASIdentifier: u.NASIdentifier, Resolver: e.Resolver()}.CheckSecret(ctx)
	case *model.TACACSServer:
		if u.TLS {
			return errors.New("over TLS the shared secret is not used; the certificates are checked at login")
		}
		return dirauth.TACACS{Servers: u.Servers, Secret: u.Secret, Service: u.Service, Resolver: e.Resolver()}.CheckSecret(ctx)
	case *model.FenceDevice:
		_, err := fenceDevice(u).Status(ctx)
		return err
	case *model.CaptivePortal:
		if u.SMTPServer == "" || u.SMTPUser == "" {
			return errors.New("the portal names no mail server and user to log in with")
		}
		return mailer.Check(u.SMTPServer, u.SMTPUser, u.SMTPPassword)
	case *model.NodeSettings:
		if field == "guacamole_credential" {
			if u.GuacamoleURL == "" || u.GuacamoleAPIUser == "" {
				return errors.New("the settings name no Guacamole URL and API user to log in with")
			}
			return (&guacamole.Client{BaseURL: u.GuacamoleURL, Username: u.GuacamoleAPIUser, Password: value}).CheckLogin(ctx)
		}
		return errors.New("cannot be tried from here: the key is used at its next update or report, and a failure shows in Alerts")
	case *model.BGPNeighbor:
		return errors.New("cannot be tried from here: the peer checks the password when the session comes up; see the session state under Routing")
	case *model.IPsecTunnel:
		return errors.New("cannot be tried from here: the peer checks the key when the tunnel negotiates; see the tunnel's state")
	case *model.PPPoE:
		return errors.New("cannot be tried from here: the provider checks the password when the link dials; see the link's state")
	case *model.SNMPUser:
		return errors.New("cannot be tried from here: this node's SNMP agent answers with it; ask the agent as this user from a manager")
	case *model.MDMConnection:
		return e.testMDM(ctx, u)
	case *model.RADIUSAccounting:
		return errors.New("cannot be tried from here: switches sign their accounting with it; with a wrong secret this node drops their packets and learns no users from them")
	}
	return fmt.Errorf("a %s cannot be tested from here yet", user.Kind())
}

// fetchWith fetches the first bytes of a source with the credential.
func (e *Engine) fetchWith(ctx context.Context, st *confstore.State, credID, url string) error {
	tok, auth, err := e.authOf(st, model.Ref[model.Credential]{ID: credID})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	d := intel.Download{URL: url, Token: tok, Auth: auth, Dir: os.TempDir(), Client: &http.Client{Timeout: 20 * time.Second}, Agent: "testudo-test"}
	got, err := intel.Fetch(ctx, d)
	if err != nil {
		return err
	}
	got.Close()
	return nil
}

// credentialLoop removes the value of a credential when the credential
// leaves the model (deleted, or its creation rolled back). It acts only on
// credentials it saw: a value written ahead of the change that creates its
// credential, here or on another member, is left alone.
func (e *Engine) credentialLoop(ctx context.Context) {
	changes, cancel := e.conf.store.Subscribe(16)
	defer cancel()
	seen := credentialIDs(e.conf.store.Current())
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	e.credentialExpiry(e.conf.store.Current(), time.Now())
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			e.credentialExpiry(e.conf.store.Current(), time.Now())
			continue
		case _, ok := <-changes:
			if !ok {
				return
			}
			now := credentialIDs(e.conf.store.Current())
			for id := range seen {
				if !now[id] {
					if err := e.DeleteCredential(id); err != nil {
						log.Printf("credentials: the value of %s stays: %v", id, err)
					}
				}
			}
			seen = now
			e.credentialExpiry(e.conf.store.Current(), time.Now())
		}
	}
}

// SecretState is the model with every moved secret filled in from its
// credential, for this node's renderers and integrations only (ADR 0007).
func (e *Engine) SecretState() *confstore.State {
	return e.conf.store.Current().WithSecrets(e.credentialBytes)
}

// FillSecrets is st with its moved secrets filled in, for an integration
// that signs in somewhere with them (a directory, a mail server).
func (e *Engine) FillSecrets(st *confstore.State) *confstore.State {
	return st.WithSecrets(e.credentialBytes)
}

// credentialBytes reads a value for a renderer or an integration that
// uses it now.
func (e *Engine) credentialBytes(id string) ([]byte, error) {
	v, err := e.conf.secrets.Get(credName(id))
	if err == nil {
		e.conf.creds.use(id)
	}
	return v, err
}

// secretStage renders a stage from the state with its secrets filled in;
// everything else is the stage's own.
type secretStage struct {
	confapply.Stage
	fill func(*confstore.State) *confstore.State
}

func (s secretStage) Render(st *confstore.State) ([]byte, error) { return s.Stage.Render(s.fill(st)) }

// Kinds are the wrapped stage's (ADR 0013).
func (s secretStage) Kinds() []model.Kind {
	if kr, ok := s.Stage.(confapply.KindReader); ok {
		return kr.Kinds()
	}
	return nil
}

// secretRedactor keeps a stage's redaction of what a person is shown.
type secretRedactor struct {
	secretStage
	confapply.Redactor
}

func withSecrets(st confapply.Stage, fill func(*confstore.State) *confstore.State) confapply.Stage {
	s := secretStage{Stage: st, fill: fill}
	if r, ok := st.(confapply.Redactor); ok {
		return secretRedactor{secretStage: s, Redactor: r}
	}
	return s
}

// CredentialAuth is a credential as an HTTP client presents it, for a
// consumer outside the engine (the morning summary's mail and webhook).
func (e *Engine) CredentialAuth(ref model.Ref[model.Credential]) (string, intel.Auth, error) {
	if e.conf.store == nil {
		return "", intel.Auth{}, fmt.Errorf("the configuration model is not running")
	}
	return e.credentialAuth(e.conf.store.Current(), ref)
}

// scanCommunity is the active scan's SNMPv2c community: the node settings'
// opt-in, else the node's own configuration; empty is no SNMP (network
// devices ADR N2).
func (e *Engine) scanCommunity() string {
	if ns := e.NodeSettings(); ns != nil && ns.ScanSNMPCommunity.ID != "" {
		v, err := e.credentialValue(ns.ScanSNMPCommunity.ID)
		if err != nil {
			e.credLog("scan community", err)
			return ""
		}
		e.conf.creds.use(ns.ScanSNMPCommunity.ID)
		return v
	}
	return e.cfg.SNMPCommunity
}
