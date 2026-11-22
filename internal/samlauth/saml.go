// Package samlauth is the console's side of SAML 2.0 single sign-on: a
// service provider that sends the browser to an identity provider (Entra
// ID, AD FS, Keycloak, Okta, Shibboleth...) with a signed or unsigned
// request and accepts the signed answer it posts back.
package samlauth

import (
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/crewjam/saml"
	"github.com/crewjam/saml/samlsp"
)

// Config describes the console as a service provider and the identity
// provider it trusts.
type Config struct {
	// BaseURL is the console's public address (https://fw.example.com);
	// the assertion consumer service is BaseURL/auth/saml/acs and the
	// metadata BaseURL/auth/saml/metadata.
	BaseURL string
	// EntityID names the console at the identity provider; empty uses the
	// metadata URL.
	EntityID string
	// IdPMetadata is the identity provider's metadata (XML). It is kept in
	// the model, so a login never fetches anything from elsewhere.
	IdPMetadata []byte
	// UsernameAttribute names the attribute that holds the user name;
	// empty uses the subject's NameID.
	UsernameAttribute string
	// GroupsAttribute names the attribute that lists the groups; empty
	// looks for the common names (groups, memberOf, Entra ID's claim).
	GroupsAttribute string
	// Key and Certificate sign the requests and decrypt encrypted
	// assertions (an RSA key); both may be nil, and then requests go
	// unsigned and the provider must not encrypt.
	Key         crypto.Signer
	Certificate *x509.Certificate
}

// Paths under BaseURL.
const (
	ACSPath      = "/auth/saml/acs"
	MetadataPath = "/auth/saml/metadata"
	LoginPath    = "/auth/saml/login"
	// SLOPath takes the provider's logout requests and its answers to
	// the console's.
	SLOPath = "/auth/saml/slo"
)

// DefaultGroupAttributes are looked for when Config names none.
var DefaultGroupAttributes = []string{"groups", "Group", "memberOf",
	"http://schemas.microsoft.com/ws/2008/06/identity/claims/groups", "http://schemas.xmlsoap.org/claims/Group"}

// SP is a configured service provider.
type SP struct {
	sp  saml.ServiceProvider
	cfg Config
}

// Identity is who the identity provider vouched for.
type Identity struct {
	Username string
	Subject  string // the NameID
	Groups   []string
	// SessionIndex names the provider's session.
	SessionIndex string
}

// New checks the configuration and builds the service provider.
func New(cfg Config) (*SP, error) {
	base, err := url.Parse(strings.TrimRight(cfg.BaseURL, "/"))
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") {
		return nil, fmt.Errorf("saml: the console's address %q is not a URL", cfg.BaseURL)
	}
	if len(cfg.IdPMetadata) == 0 {
		return nil, errors.New("saml: the identity provider's metadata is missing")
	}
	md, err := samlsp.ParseMetadata(cfg.IdPMetadata)
	if err != nil {
		return nil, fmt.Errorf("saml: the identity provider's metadata: %w", err)
	}
	acs, meta, slo := *base, *base, *base
	acs.Path += ACSPath
	meta.Path += MetadataPath
	slo.Path += SLOPath
	sp := saml.ServiceProvider{EntityID: cfg.EntityID, MetadataURL: meta, AcsURL: acs, SloURL: slo, IDPMetadata: md,
		AuthnNameIDFormat: saml.UnspecifiedNameIDFormat,
		LogoutBindings:    []string{saml.HTTPRedirectBinding, saml.HTTPPostBinding}}
	if cfg.Key != nil {
		if cfg.Certificate == nil {
			return nil, errors.New("saml: a signing key needs its certificate")
		}
		sp.Key, sp.Certificate = cfg.Key, cfg.Certificate
		sp.SignatureMethod = "http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"
		if _, ok := cfg.Key.Public().(*rsa.PublicKey); !ok {
			sp.SignatureMethod = "http://www.w3.org/2001/04/xmldsig-more#ecdsa-sha256"
		}
	}
	if sp.GetSSOBindingLocation(saml.HTTPRedirectBinding) == "" {
		return nil, errors.New("saml: the identity provider offers no HTTP-Redirect single sign-on")
	}
	return &SP{sp: sp, cfg: cfg}, nil
}

// Start returns the request's ID, which the answer must name, and where
// to send the browser. relayState comes back with the answer.
func (s *SP) Start(relayState string) (requestID, to string, err error) {
	req, err := s.sp.MakeAuthenticationRequest(s.sp.GetSSOBindingLocation(saml.HTTPRedirectBinding),
		saml.HTTPRedirectBinding, saml.HTTPPostBinding)
	if err != nil {
		return "", "", err
	}
	u, err := req.Redirect(relayState, &s.sp)
	if err != nil {
		return "", "", err
	}
	return req.ID, u.String(), nil
}

// Finish checks the answer the browser posted: the provider's signature,
// the audience, the time window and that it answers requestID. A response
// the provider sent unasked is refused.
func (s *SP) Finish(r *http.Request, requestID string) (Identity, error) {
	if requestID == "" {
		return Identity{}, errors.New("saml: an answer nobody asked for")
	}
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		return Identity{}, fmt.Errorf("saml: %w", err)
	}
	a, err := s.sp.ParseResponse(r, []string{requestID})
	if err != nil {
		var ie *saml.InvalidResponseError
		if errors.As(err, &ie) {
			err = fmt.Errorf("%w: %v", err, ie.PrivateErr)
		}
		return Identity{}, fmt.Errorf("saml: %w", err)
	}
	return s.identity(a)
}

func (s *SP) identity(a *saml.Assertion) (Identity, error) {
	var id Identity
	if a.Subject != nil && a.Subject.NameID != nil {
		id.Subject = a.Subject.NameID.Value
	}
	for _, st := range a.AuthnStatements {
		if st.SessionIndex != "" {
			id.SessionIndex = st.SessionIndex
		}
	}
	values := func(name string) []string {
		var out []string
		for _, st := range a.AttributeStatements {
			for _, at := range st.Attributes {
				if at.Name != name && at.FriendlyName != name {
					continue
				}
				for _, v := range at.Values {
					if v.Value != "" {
						out = append(out, v.Value)
					}
				}
			}
		}
		return out
	}
	id.Username = id.Subject
	if s.cfg.UsernameAttribute != "" {
		v := values(s.cfg.UsernameAttribute)
		if len(v) == 0 {
			return Identity{}, fmt.Errorf("saml: the answer has no %s", s.cfg.UsernameAttribute)
		}
		id.Username = v[0]
	}
	if id.Username == "" {
		return Identity{}, errors.New("saml: the answer names no user")
	}
	names := DefaultGroupAttributes
	if s.cfg.GroupsAttribute != "" {
		names = []string{s.cfg.GroupsAttribute}
	}
	for _, n := range names {
		id.Groups = append(id.Groups, values(n)...)
	}
	return id, nil
}

// LogoutURL starts a logout at the identity provider for the session of
// nameID (and sessionIndex): the request's ID, which the answer must name,
// and where to send the browser. ok is false when the provider offers no
// HTTP-Redirect single logout.
func (s *SP) LogoutURL(nameID, sessionIndex, relayState string) (requestID, to string, ok bool, err error) {
	at := s.sp.GetSLOBindingLocation(saml.HTTPRedirectBinding)
	if at == "" || nameID == "" {
		return "", "", false, nil
	}
	var opts []saml.LogoutRequestOption
	if sessionIndex != "" {
		opts = append(opts, saml.WithSessionIndex(sessionIndex))
	}
	req, err := s.sp.MakeLogoutRequest(at, nameID, opts...)
	if err != nil {
		return "", "", false, err
	}
	u, err := s.sp.RedirectLogoutRequestURL(req, relayState)
	if err != nil {
		return "", "", false, err
	}
	return req.ID, u.String(), true, nil
}

// LogoutRequest is what the identity provider asked to end.
type LogoutRequest struct {
	ID       string
	NameID   string
	Sessions []string // its session indexes; none means every session of NameID
}

// ParseLogoutRequest checks a logout request the provider sent through the
// browser (HTTP-Redirect or HTTP-POST): its signature, destination and
// time.
func (s *SP) ParseLogoutRequest(r *http.Request) (LogoutRequest, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	req, err := s.sp.ValidateLogoutRequest(r)
	if err != nil {
		var ie *saml.InvalidResponseError
		if errors.As(err, &ie) {
			err = fmt.Errorf("%w: %v", err, ie.PrivateErr)
		}
		return LogoutRequest{}, fmt.Errorf("saml: %w", err)
	}
	out := LogoutRequest{ID: req.ID}
	if req.NameID != nil {
		out.NameID = req.NameID.Value
	}
	if out.NameID == "" {
		return LogoutRequest{}, errors.New("saml: the logout request names nobody")
	}
	for _, si := range req.AllSessionIndexes() {
		if si.Value != "" {
			out.Sessions = append(out.Sessions, si.Value)
		}
	}
	return out, nil
}

// AnswerLogout is where the browser takes the console's answer to the
// provider's logout request.
func (s *SP) AnswerLogout(requestID, relayState string) (string, error) {
	u, err := s.sp.MakeRedirectLogoutResponse(requestID, relayState)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// ParseLogoutResponse checks the provider's answer to a logout the console
// started: it must answer one of requestIDs.
func (s *SP) ParseLogoutResponse(r *http.Request, requestIDs []string) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	if _, err := s.sp.ParseLogoutResponse(r, requestIDs); err != nil {
		var ie *saml.InvalidResponseError
		if errors.As(err, &ie) {
			err = fmt.Errorf("%w: %v", err, ie.PrivateErr)
		}
		return fmt.Errorf("saml: %w", err)
	}
	return nil
}

// Metadata is the console's metadata, for the identity provider.
func (s *SP) Metadata() ([]byte, error) {
	md := s.sp.Metadata()
	// A day is enough: the provider takes it once, by hand or by URL.
	until := time.Now().Add(24 * time.Hour)
	md.ValidUntil = until
	return xml.MarshalIndent(md, "", "  ")
}

// ParseKeyPair reads a PEM certificate chain and its private key.
func ParseKeyPair(chainPEM, keyPEM []byte) (crypto.Signer, *x509.Certificate, error) {
	b, _ := pem.Decode(chainPEM)
	if b == nil {
		return nil, nil, errors.New("saml: no certificate in the chain")
	}
	cert, err := x509.ParseCertificate(b.Bytes)
	if err != nil {
		return nil, nil, err
	}
	kb, _ := pem.Decode(keyPEM)
	if kb == nil {
		return nil, nil, errors.New("saml: no private key")
	}
	var key any
	if key, err = x509.ParsePKCS8PrivateKey(kb.Bytes); err != nil {
		if key, err = x509.ParseECPrivateKey(kb.Bytes); err != nil {
			if key, err = x509.ParsePKCS1PrivateKey(kb.Bytes); err != nil {
				return nil, nil, errors.New("saml: the private key is not PKCS#8, EC or PKCS#1")
			}
		}
	}
	signer, ok := key.(crypto.Signer)
	if !ok {
		return nil, nil, errors.New("saml: the private key cannot sign")
	}
	return signer, cert, nil
}
