package engine

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/nac"
	"github.com/dateo/testudo/internal/pki"
)

// Certificates for network access (docs/decisions/0026-nac.md R11): the
// CRLs of the trusted authorities, Testudo's own authority's revocations,
// and the check of each client certificate during the handshake.

type nacCRLs struct {
	mu sync.Mutex
	// byCA is the newest good CRL (PEM) of each external authority, with
	// when it was fetched and when it must be fetched again.
	byCA map[string]crlEntry
	// own is Testudo's authority's CRL, made again when its revocations
	// change or it is a day old.
	own map[string]ownCRL
}

type crlEntry struct {
	PEM     string
	Fetched time.Time
	Next    time.Time
	Err     string
}

type ownCRL struct {
	PEM     string
	At      time.Time
	Revoked int
	// CA is the authority's certificate that signed it: the replicated
	// secret store can bring a cluster's authority in place of the one a
	// node made before it joined, and a CRL of the old one makes
	// FreeRADIUS refuse every client certificate of the new one ("unable
	// to get certificate CRL").
	CA string
}

// nacOwnCRL is the CRL of one of Testudo's authorities, stable between its
// changes (a new CRL on every render would restart FreeRADIUS).
func (e *Engine) nacOwnCRL(name string) string {
	ca := e.ca(name)
	list, err := ca.RevokedList()
	if err != nil {
		return ""
	}
	cert, err := ca.Certificate()
	if err != nil {
		return ""
	}
	c := &e.nac.crls
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.own == nil {
		c.own = map[string]ownCRL{}
	}
	if cur, ok := c.own[name]; ok && cur.Revoked == len(list) && cur.CA == string(cert) && time.Since(cur.At) < 24*time.Hour {
		return cur.PEM
	}
	raw, err := ca.CRL(7 * 24 * time.Hour)
	if err != nil {
		return ""
	}
	c.own[name] = ownCRL{PEM: string(raw), At: time.Now(), Revoked: len(list), CA: string(cert)}
	return string(raw)
}

// nacCRL is the newest good CRL of an external authority.
func (e *Engine) nacCRLFor(id string) string {
	c := &e.nac.crls
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.byCA[id].PEM
}

// crlURLs are where an authority's CRL is: its own list, else the
// distribution points of its certificates.
func crlURLs(ca *model.CertificateAuthority) []string {
	if len(ca.CRLURLs) > 0 {
		return ca.CRLURLs
	}
	var out []string
	for _, c := range nac.ParseChain(ca.ChainPEM) {
		out = append(out, c.CRLDistributionPoints...)
	}
	return out
}

// fetchCRL reads a CRL (DER or PEM) and accepts it only when one of the
// authority's certificates signed it.
func fetchCRL(ctx context.Context, url string, ca *model.CertificateAuthority) (string, time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", time.Time{}, err
	}
	req.Header.Set("User-Agent", "testudo")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", time.Time{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", time.Time{}, fmt.Errorf("%s: %s", url, res.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return "", time.Time{}, err
	}
	der := raw
	if b, _ := pem.Decode(raw); b != nil {
		der = b.Bytes
	}
	crl, err := x509.ParseRevocationList(der)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("%s: not a CRL: %w", url, err)
	}
	signed := false
	for _, c := range nac.ParseChain(ca.ChainPEM) {
		if crl.CheckSignatureFrom(c) == nil {
			signed = true
			break
		}
	}
	if !signed {
		return "", time.Time{}, fmt.Errorf("%s: the CRL is not signed by %s", url, ca.Name)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "X509 CRL", Bytes: der})), crl.NextUpdate, nil
}

// refreshCRLs fetches the CRLs that are due; true when one changed.
func (e *Engine) refreshCRLs(ctx context.Context) bool {
	p := e.nac.plan.Load()
	if p == nil {
		return false
	}
	c := &e.nac.crls
	changed := false
	for id, ca := range p.CAs {
		if ca.Source != "external" {
			continue
		}
		c.mu.Lock()
		cur := c.byCA[id]
		c.mu.Unlock()
		if !cur.Next.IsZero() && time.Now().Before(cur.Next) {
			continue
		}
		every := time.Hour
		if d, err := time.ParseDuration(ca.CRLEvery); err == nil && ca.CRLEvery != "" {
			every = d
		}
		next := time.Now().Add(every)
		var got string
		var errs []string
		for _, u := range crlURLs(ca) {
			pemCRL, nextUpdate, err := fetchCRL(ctx, u, ca)
			if err != nil {
				errs = append(errs, err.Error())
				continue
			}
			got = pemCRL
			if !nextUpdate.IsZero() && nextUpdate.Before(next) {
				next = nextUpdate
			}
			break
		}
		entry := cur
		entry.Next = next
		if got != "" {
			if got != cur.PEM {
				changed = true
			}
			entry.PEM, entry.Fetched, entry.Err = got, time.Now(), ""
		} else if len(errs) > 0 {
			// The last good CRL is kept; Health says it could not be fetched.
			entry.Err = strings.Join(errs, "; ")
			entry.Next = time.Now().Add(5 * time.Minute)
			log.Printf("network access: CRL of %s: %s", ca.Name, entry.Err)
		}
		c.mu.Lock()
		if c.byCA == nil {
			c.byCA = map[string]crlEntry{}
		}
		c.byCA[id] = entry
		c.mu.Unlock()
	}
	return changed
}

// nacCertCheck refuses a client certificate during the handshake: a
// serial Testudo's authority revoked, or a certificate other than the one
// an endpoint is bound to.
func (e *Engine) nacCertCheck(c nac.CertCheck) string {
	p := e.nac.plan.Load()
	if p == nil {
		return ""
	}
	if p.UsesGroups() {
		// The decision comes a few round trips later: its directory answer
		// can be on the way now.
		if id := (nac.Request{EAPType: "TLS", User: c.User, Cert: c.Cert}).Identity(); id != "" {
			e.nac.dir.Prefetch(nac.UserPart(id))
		}
	}
	for _, ca := range p.CAs {
		if ca.Source != "testudo" || !e.nacIssuer(ca, c.Cert.Issuer) {
			continue
		}
		if r, _ := (e.ca(ca.Authority)).IsRevoked(c.Cert.Serial); r {
			return "certificate " + c.Cert.Serial + " is revoked"
		}
	}
	if e.conf.store != nil {
		if why := deviceCertRefused(e.conf.store.Current(), c.Cert.Serial); why != "" {
			return why
		}
	}
	if ep, ok := p.Endpoints[c.MAC]; ok && ep.CertSerial != "" && pki.NormalizeSerial(ep.CertSerial) != pki.NormalizeSerial(c.Cert.Serial) {
		return "the endpoint is bound to another certificate"
	}
	// The other way round: a certificate bound to an endpoint is used from
	// that endpoint only.
	if c.Cert.Serial != "" {
		for mac, ep := range p.Endpoints {
			if ep.CertSerial != "" && pki.NormalizeSerial(ep.CertSerial) == pki.NormalizeSerial(c.Cert.Serial) && mac != c.MAC {
				return "the certificate is bound to " + ep.Name
			}
		}
	}
	return ""
}

// nacAuthorityName is the name of Testudo's authority network access
// issues from: the one a certificate_authority object names, else "nac".
func (e *Engine) nacAuthorityName() string {
	if p := e.nac.plan.Load(); p != nil {
		for _, ca := range p.CAs {
			if ca.Source == "testudo" && ca.Authority != "" {
				return ca.Authority
			}
		}
	}
	return "nac"
}

// NACIssued is a client certificate Testudo's authority signed.
type NACIssued struct {
	ChainPEM string `json:"chain_pem"`
	Serial   string `json:"serial"`
	NotAfter string `json:"not_after"`
}

// NACIssueClient signs a client certificate request (the key stays on the
// device) for cn, valid for a year; with an endpoint the certificate is
// bound to it. Audited.
func (e *Engine) NACIssueClient(ctx context.Context, csrPEM, cn, endpointID, actor string) (NACIssued, error) {
	b, _ := pem.Decode([]byte(csrPEM))
	if b == nil || !strings.Contains(b.Type, "CERTIFICATE REQUEST") {
		return NACIssued{}, fmt.Errorf("not a certificate request in PEM")
	}
	if cn == "" {
		if req, err := x509.ParseCertificateRequest(b.Bytes); err == nil {
			cn = req.Subject.CommonName
		}
	}
	if cn == "" {
		return NACIssued{}, fmt.Errorf("the certificate needs a name (CN)")
	}
	name := e.nacAuthorityName()
	chain, serial, err := (e.ca(name)).SignRequest(b.Bytes, cn, 365*24*time.Hour)
	if err != nil {
		e.Audit(actor, "nac.certificate.issue", fmt.Sprintf(`{"cn":%q}`, cn), err)
		return NACIssued{}, err
	}
	out := NACIssued{ChainPEM: string(chain), Serial: pki.NormalizeSerial(serial)}
	if na, err := pki.NotAfter(string(chain)); err == nil {
		out.NotAfter = na.UTC().Format(time.RFC3339)
	}
	if endpointID != "" {
		if err := e.nacBind(ctx, endpointID, out.Serial); err != nil {
			return out, fmt.Errorf("issued, but not bound to the endpoint: %w", err)
		}
	}
	e.Audit(actor, "nac.certificate.issue", fmt.Sprintf(`{"cn":%q,"serial":%q,"authority":%q,"endpoint":%q}`, cn, out.Serial, name, endpointID), nil)
	return out, nil
}

// nacBind binds an endpoint to a certificate serial of Testudo's authority.
func (e *Engine) nacBind(ctx context.Context, endpointID, serial string) error {
	st := e.conf.store.Current()
	o, ok := st.Get(model.KindNACEndpoint, endpointID)
	if !ok {
		return fmt.Errorf("no endpoint %s", endpointID)
	}
	ep := o.(*model.NACEndpoint)
	ep.CertSerial = serial
	for _, x := range st.List(model.KindCertificateAuthority) {
		if ca := x.(*model.CertificateAuthority); ca.Source == "testudo" && ca.Authority == e.nacAuthorityName() {
			ep.CertIssuer = model.Ref[model.CertificateAuthority]{ID: ca.ID}
		}
	}
	raw, _ := json.Marshal(ep)
	return e.systemChange(ctx, "network access: "+ep.Name+" bound to certificate "+serial,
		[]confstore.Op{{Type: confstore.OpUpdate, Kind: model.KindNACEndpoint, ID: ep.ID, Object: raw, IfMatch: ep.Version}})
}

// NACRevoke revokes a certificate of Testudo's authority: the handshake
// check refuses it at once, and FreeRADIUS gets the new CRL. Audited.
func (e *Engine) NACRevoke(ctx context.Context, serial, reason, actor string) error {
	err := (e.ca(e.nacAuthorityName())).Revoke(serial, reason)
	e.Audit(actor, "nac.certificate.revoke", fmt.Sprintf(`{"serial":%q,"reason":%q}`, pki.NormalizeSerial(serial), reason), err)
	if err != nil {
		return err
	}
	if e.conf.store != nil && e.nac.stage != nil {
		if err := e.nac.stage.Refresh(ctx, e.conf.store.Current()); err != nil {
			log.Printf("network access: %v", err)
		}
	}
	// Sessions signed in with it end now, not at their next sign-in.
	go e.dropDeviceSessions(context.WithoutCancel(ctx), serial, false)
	return nil
}

// NACPublicCRL is the CRL of one of Testudo's authorities for anyone to
// fetch, but only while a certificate_authority object uses it.
func (e *Engine) NACPublicCRL(name string) ([]byte, bool) {
	p := e.nac.plan.Load()
	if p == nil {
		return nil, false
	}
	for _, ca := range p.CAs {
		if ca.Source == "testudo" && ca.Authority == name {
			crl := e.nacOwnCRL(name)
			return []byte(crl), crl != ""
		}
	}
	return nil, false
}

// makeNACAuthorities makes the authorities the model names, here when this
// node may (outside a cluster, or its leader): in a cluster the others only
// wait for them, and the leader's own plan may not use them (network access
// scoped to a site the leader is not in).
func (e *Engine) makeNACAuthorities() {
	if e.conf.store == nil || !e.mayMakeSecrets() {
		return
	}
	st := e.conf.store.Current()
	names := map[string]bool{}
	for _, o := range st.List(model.KindCertificateAuthority) {
		if ca := o.(*model.CertificateAuthority); ca.Source == "testudo" && ca.Authority != "" {
			names[ca.Authority] = true
		}
	}
	if len(st.List(model.KindNACSettings)) > 0 {
		names["nac"] = true // enrolment's authority when no object names one
	}
	for name := range names {
		if _, err := e.ca(name).Certificate(); err != nil {
			log.Printf("network access: the authority %s: %v", name, err)
		}
	}
}
