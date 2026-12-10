package web

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/samlauth"
)

// SAML single sign-on. The identity provider posts its answer from its own
// site, so the browser sends no SameSite cookie with it: the request a
// login started is found by its RelayState, kept here, and is good once.

type samlFlow struct {
	requestID string
	next      string
	created   time.Time
}

type samlState struct {
	mu  sync.Mutex
	sp  *samlauth.SP
	key string // provider and certificate versions the SP was built for
	// others are the service providers answered at other addresses (the
	// captive portals'), by provider, versions and address.
	others map[string]*samlauth.SP
	flows  map[string]samlFlow
	// logouts are the logout requests the console sent and still expects
	// an answer to, with when.
	logouts map[string]time.Time
	// fetched is the provider's metadata taken from its address.
	fetched *fetchedMetadata
}

// samlSession is what a SAML login leaves in the session: whom the
// provider's logout names.
type samlSession struct {
	nameID, sessionIndex string
}

// fetchedMetadata is the provider's signed metadata as last fetched.
type fetchedMetadata struct {
	source string // address and signer it came from
	body   []byte
	until  time.Time
	at     time.Time
}

// metadataRefresh is how often metadata from an address is fetched again.
const metadataRefresh = 24 * time.Hour

// samlProvider returns the enabled provider object, or nil.
func (s *Server) samlProvider() *model.SAMLProvider {
	st := s.modelState()
	if st == nil {
		return nil
	}
	for _, e := range st.List(model.KindSAMLProvider) {
		if p := e.(*model.SAMLProvider); p.Enabled {
			return p
		}
	}
	return nil
}

// samlSP builds the service provider for the enabled provider object, again
// when it or its certificate changes.
func (s *Server) samlSP() (*samlauth.SP, error) { return s.samlSPAt("") }

// samlSPAt is the service provider answered at base instead of the
// console's address: the captive portal's (ADR 0038). It keeps the
// console's entity ID, so the provider knows it as the same application
// with one more address for its answers.
func (s *Server) samlSPAt(base string) (*samlauth.SP, error) {
	p := s.samlProvider()
	if p == nil {
		return nil, errors.New("no SAML identity provider is configured")
	}
	cfg := samlauth.Config{BaseURL: p.ConsoleURL, EntityID: p.EntityID, IdPMetadata: []byte(p.IdPMetadata),
		UsernameAttribute: p.UsernameAttribute, GroupsAttribute: p.GroupsAttribute}
	if base != "" {
		if cfg.EntityID == "" {
			cfg.EntityID = strings.TrimRight(p.ConsoleURL, "/") + samlauth.MetadataPath
		}
		cfg.BaseURL = base
	}
	key := fmt.Sprintf("%s/%d/%s", p.ID, p.Version, base)
	if p.IdPMetadataURL != "" {
		md, err := s.samlMetadata(p)
		if err != nil {
			return nil, err
		}
		cfg.IdPMetadata = md.body
		key += "/" + md.at.String()
	}
	var cert *model.Certificate
	if !p.Certificate.IsZero() {
		e, ok := s.modelState().Get(model.KindCertificate, p.Certificate.ID)
		if !ok {
			return nil, errors.New("the SAML provider's certificate is gone")
		}
		cert = e.(*model.Certificate)
		key += fmt.Sprintf("/%s/%d", cert.ID, cert.Version)
	}
	o := &s.saml
	o.mu.Lock()
	defer o.mu.Unlock()
	if base == "" && o.sp != nil && o.key == key {
		return o.sp, nil
	}
	if base != "" && o.others[key] != nil {
		return o.others[key], nil
	}
	if cert != nil {
		if cert.ChainPEM == "" || cert.KeyRef == "" {
			return nil, fmt.Errorf("the certificate %s has no chain and key on this node", cert.Name)
		}
		keyPEM, err := s.Engine.Secret(cert.KeyRef)
		if err != nil {
			return nil, fmt.Errorf("the certificate's key is not on this node: %w", err)
		}
		if cfg.Key, cfg.Certificate, err = samlauth.ParseKeyPair([]byte(cert.ChainPEM), keyPEM); err != nil {
			return nil, err
		}
	}
	sp, err := samlauth.New(cfg)
	if err != nil {
		return nil, err
	}
	if base != "" {
		if o.others == nil || len(o.others) > 16 {
			o.others = map[string]*samlauth.SP{}
		}
		o.others[key] = sp
		return sp, nil
	}
	o.sp, o.key = sp, key
	return sp, nil
}

// samlMetadata returns the provider's metadata from its address: as last
// fetched while it is less than a day old, otherwise fetched again. The
// last good copy is kept on the node (it survives a restart) and stays in
// use while the address cannot be reached and the copy has not expired.
func (s *Server) samlMetadata(p *model.SAMLProvider) (*fetchedMetadata, error) {
	signer, err := samlauth.ParseCertificate([]byte(p.IdPMetadataSigner))
	if err != nil {
		return nil, fmt.Errorf("the metadata signing certificate: %w", err)
	}
	source := p.IdPMetadataURL + "|" + p.IdPMetadataSigner
	o := &s.saml
	o.mu.Lock()
	have := o.fetched
	o.mu.Unlock()
	path := s.samlMetadataPath(p.ID)
	if (have == nil || have.source != source) && path != "" {
		// The copy kept on the node, checked again.
		if raw, err := os.ReadFile(path); err == nil {
			if body, until, err := samlauth.VerifyMetadata(raw, signer, time.Now()); err == nil {
				fi, _ := os.Stat(path)
				have = &fetchedMetadata{source: source, body: body, until: until, at: fi.ModTime()}
			}
		}
	}
	if have != nil && have.source == source && time.Since(have.at) < metadataRefresh {
		return s.keepMetadata(have, "", nil), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	body, until, err := samlauth.FetchMetadata(ctx, &http.Client{Timeout: 30 * time.Second}, p.IdPMetadataURL, signer)
	if err != nil {
		if have != nil && have.source == source && (have.until.IsZero() || time.Now().Before(have.until)) {
			log.Printf("saml: %v; the copy of %s stays in use", err, have.at.Format(time.RFC3339))
			return s.keepMetadata(have, "", nil), nil
		}
		return nil, err
	}
	return s.keepMetadata(&fetchedMetadata{source: source, body: body, until: until, at: time.Now()}, path, body), nil
}

// keepMetadata makes md the current copy, and writes it to path.
func (s *Server) keepMetadata(md *fetchedMetadata, path string, body []byte) *fetchedMetadata {
	if path != "" {
		if err := os.WriteFile(path+".tmp", body, 0o600); err == nil {
			_ = os.Rename(path+".tmp", path)
		}
	}
	o := &s.saml
	o.mu.Lock()
	o.fetched = md
	o.mu.Unlock()
	return md
}

func (s *Server) samlMetadataPath(id string) string {
	if s.Engine == nil || s.Engine.Config().StorageDir == "" {
		return ""
	}
	return filepath.Join(s.Engine.Config().StorageDir, "config", "saml-metadata-"+id+".xml")
}

// handleSAMLLogin sends the browser to the identity provider.
func (s *Server) handleSAMLLogin(w http.ResponseWriter, r *http.Request) {
	sp, err := s.samlSP()
	if err != nil {
		log.Printf("saml: %v", err)
		s.loginError(w, http.StatusBadGateway, "Single sign-on is not available. Local accounts still work.")
		return
	}
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	relay := base64.RawURLEncoding.EncodeToString(b)
	id, to, err := sp.Start(relay)
	if err != nil {
		log.Printf("saml: %v", err)
		s.loginError(w, http.StatusBadGateway, "Single sign-on is not available. Local accounts still work.")
		return
	}
	o := &s.saml
	o.mu.Lock()
	if o.flows == nil {
		o.flows = map[string]samlFlow{}
	}
	for k, f := range o.flows {
		if time.Since(f.created) > oidcFlowTTL {
			delete(o.flows, k)
		}
	}
	full := len(o.flows) >= oidcMaxFlows
	if !full {
		o.flows[relay] = samlFlow{requestID: id, next: s.afterLogin(w, r), created: time.Now()}
	}
	o.mu.Unlock()
	if full {
		http.Error(w, "too many logins in progress; try again in a moment", http.StatusServiceUnavailable)
		return
	}
	http.Redirect(w, r, to, http.StatusFound)
}

// handleSAMLACS takes the identity provider's answer.
func (s *Server) handleSAMLACS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	relay := r.FormValue("RelayState")
	o := &s.saml
	o.mu.Lock()
	flow, ok := o.flows[relay]
	delete(o.flows, relay) // an answer is good once
	o.mu.Unlock()
	if !ok || time.Since(flow.created) > oidcFlowTTL {
		s.loginError(w, http.StatusBadRequest, "That login attempt is unknown or too old. Start again.")
		return
	}
	sp, err := s.samlSP()
	if err != nil {
		s.loginError(w, http.StatusBadGateway, "Single sign-on is not available. Local accounts still work.")
		return
	}
	id, err := sp.Finish(r, flow.requestID)
	if err != nil {
		log.Printf("saml: %v", err)
		s.Engine.Audit("", "login", fmt.Sprintf(`{"source":"saml","result":"denied","from":%q}`, clientIP(r)), err)
		s.loginError(w, http.StatusUnauthorized, "The login could not be verified.")
		return
	}
	login := identity.Login{Source: identity.SourceSAML, Username: id.Username, Subject: id.Subject, Groups: id.Groups}
	p, err := identity.Resolve(s.modelState(), login)
	// A proven single sign-on registers the person as a remote user (ADR
	// I1), with the groups its claims map to, console role or not.
	if !errors.Is(err, identity.ErrDisabled) {
		s.Engine.RegisterSignIn(login)
	}
	if err == nil && !consoleAccess(p) {
		err = errNoConsole
	}
	if err != nil {
		s.Engine.Audit(id.Username, "login", fmt.Sprintf(`{"source":"saml","result":"denied","subject":%q,"from":%q}`, id.Subject, clientIP(r)), err)
		msg := "You are registered as a remote user. An administrator can now give you devices and access; the console needs a role."
		switch {
		case errors.Is(err, identity.ErrDisabled):
			msg = "Your account is disabled."
		case errors.Is(err, errNoConsole):
			msg = msgNoConsole
		}
		s.loginError(w, http.StatusForbidden, msg)
		return
	}
	if !s.secondFactor(w, r, &sessionRecord{user: p.Name, role: p.LegacyRole(), principal: p, login: &login,
		saml: &samlSession{nameID: id.Subject, sessionIndex: id.SessionIndex}}, flow.next, false) {
		return
	}
	s.Engine.Audit(p.Name, "login", fmt.Sprintf(`{"source":"saml","subject":%q,"role":%q,"from":%q}`, id.Subject, p.LegacyRole(), clientIP(r)), nil)
	http.Redirect(w, r, flow.next, http.StatusSeeOther)
}

// samlLogoutURL starts the logout at the identity provider for a session
// that began there, or returns "" (no such session, or the provider offers
// no single logout).
func (s *Server) samlLogoutURL(rec *sessionRecord) string {
	if rec == nil || rec.saml == nil {
		return ""
	}
	sp, err := s.samlSP()
	if err != nil {
		return ""
	}
	id, to, ok, err := sp.LogoutURL(rec.saml.nameID, rec.saml.sessionIndex, "")
	if err != nil {
		log.Printf("saml: logout: %v", err)
		return ""
	}
	if !ok {
		return ""
	}
	o := &s.saml
	o.mu.Lock()
	if o.logouts == nil {
		o.logouts = map[string]time.Time{}
	}
	for k, at := range o.logouts {
		if time.Since(at) > oidcFlowTTL {
			delete(o.logouts, k)
		}
	}
	if len(o.logouts) < oidcMaxFlows {
		o.logouts[id] = time.Now()
	}
	o.mu.Unlock()
	return to
}

// handleSAMLSLO takes the identity provider's single logout: a request to
// end the sessions of a user it logged out elsewhere, which is answered,
// or its answer to a logout the console started.
func (s *Server) handleSAMLSLO(w http.ResponseWriter, r *http.Request) {
	sp, err := s.samlSP()
	if err != nil {
		http.Error(w, "single sign-on is not configured", http.StatusNotFound)
		return
	}
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		_ = r.ParseForm()
	}
	if r.FormValue("SAMLResponse") != "" {
		o := &s.saml
		o.mu.Lock()
		ids := make([]string, 0, len(o.logouts))
		for id := range o.logouts {
			ids = append(ids, id)
		}
		o.mu.Unlock()
		if err := sp.ParseLogoutResponse(r, ids); err != nil {
			log.Printf("saml: logout answer: %v", err)
		}
		// The console's own session ended before the browser left.
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	req, err := sp.ParseLogoutRequest(r)
	if err != nil {
		log.Printf("saml: logout request: %v", err)
		s.Engine.Audit("", "logout", fmt.Sprintf(`{"source":"saml","result":"refused","from":%q}`, clientIP(r)), err)
		http.Error(w, "the logout request could not be verified", http.StatusBadRequest)
		return
	}
	n := s.dropSessions(func(rec *sessionRecord) bool {
		if rec.saml == nil || rec.saml.nameID != req.NameID {
			return false
		}
		return len(req.Sessions) == 0 || slices.Contains(req.Sessions, rec.saml.sessionIndex)
	})
	s.Engine.Audit(req.NameID, "logout", fmt.Sprintf(`{"source":"saml","initiator":"provider","sessions":%d,"from":%q}`, n, clientIP(r)), nil)
	to, err := sp.AnswerLogout(req.ID, r.FormValue("RelayState"))
	if err != nil {
		// The provider offers no redirect for answers: the sessions ended
		// all the same.
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, to, http.StatusFound)
}

// handleSAMLMetadata is the console's metadata, for the identity provider.
func (s *Server) handleSAMLMetadata(w http.ResponseWriter, r *http.Request) {
	sp, err := s.samlSP()
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	md, err := sp.Metadata()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/samlmetadata+xml")
	_, _ = w.Write(md)
}
