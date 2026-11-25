package engine

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/pki"
)

// Enrolment over EST (RFC 7030, docs/design/nac/adr-nac.md R11): a device
// makes its key and sends a request with a one-time code an admin made for
// its endpoint; Testudo's authority signs it (or the external authority's
// EST service does, through Testudo) and the endpoint is bound to the
// certificate. Codes are kept in the secret store by their hash.

type enrolCode struct {
	Endpoint  string    `json:"endpoint"`
	CN        string    `json:"cn"`
	Authority string    `json:"authority"` // certificate_authority id; empty: Testudo's
	Expires   time.Time `json:"expires"`
	By        string    `json:"by"`
}

func enrolEntry(code string) string {
	h := sha256.Sum256([]byte(strings.TrimSpace(code)))
	return "nac-enrol-" + hex.EncodeToString(h[:12])
}

// ErrEnrolCode is a code that is unknown, used or expired.
var ErrEnrolCode = errors.New("the enrolment code is unknown, used or expired")

// NACEnrolmentCode makes a one-time code for an endpoint (shown once).
func (e *Engine) NACEnrolmentCode(endpointID, cn, authorityID string, valid time.Duration, actor string) (string, time.Time, error) {
	if valid <= 0 || valid > 30*24*time.Hour {
		valid = 7 * 24 * time.Hour
	}
	st := e.conf.store.Current()
	o, ok := st.Get(model.KindNACEndpoint, endpointID)
	if !ok {
		return "", time.Time{}, fmt.Errorf("no endpoint %s", endpointID)
	}
	if cn == "" {
		cn = o.GetMeta().Name
	}
	if authorityID != "" {
		if _, ok := st.Get(model.KindCertificateAuthority, authorityID); !ok {
			return "", time.Time{}, fmt.Errorf("no certificate authority %s", authorityID)
		}
	}
	b := make([]byte, 15)
	rand.Read(b)
	code := strings.ToUpper(base64.RawStdEncoding.EncodeToString(b))
	code = strings.NewReplacer("+", "X", "/", "Y").Replace(code)
	exp := time.Now().Add(valid).UTC()
	raw, _ := json.Marshal(enrolCode{Endpoint: endpointID, CN: cn, Authority: authorityID, Expires: exp, By: actor})
	if err := e.conf.secrets.Put(enrolEntry(code), raw); err != nil {
		return "", time.Time{}, err
	}
	e.Audit(actor, "nac.enrolment.code", fmt.Sprintf(`{"endpoint":%q,"cn":%q,"expires":%q}`, o.GetMeta().Name, cn, exp.Format(time.RFC3339)), nil)
	return code, exp, nil
}

// NACCACerts are the certificates of Testudo's authority, as EST's
// cacerts answers them (PKCS#7 certs-only, DER).
func (e *Engine) NACCACerts() ([]byte, error) {
	caPEM, err := (pki.CA{Secrets: e.conf.secrets, Name: e.nacAuthorityName()}).Certificate()
	if err != nil {
		return nil, err
	}
	b, _ := pem.Decode(caPEM)
	return pki.CertsOnly(b.Bytes)
}

// takeEnrolCode spends a one-time code: gone before the signing, so a
// second try cannot race it.
func (e *Engine) takeEnrolCode(code string) (enrolCode, error) {
	entry := enrolEntry(code)
	raw, err := e.conf.secrets.Get(entry)
	if err != nil {
		return enrolCode{}, ErrEnrolCode
	}
	var c enrolCode
	if json.Unmarshal(raw, &c) != nil || time.Now().After(c.Expires) {
		e.conf.secrets.Delete(entry)
		return enrolCode{}, ErrEnrolCode
	}
	if err := e.conf.secrets.Delete(entry); err != nil {
		return enrolCode{}, err
	}
	return c, nil
}

// enrolSign signs a request (DER) for a spent code with Testudo's
// authority and binds the endpoint; the certificate in DER.
func (e *Engine) enrolSign(ctx context.Context, c enrolCode, csrDER []byte, actor string) ([]byte, error) {
	csrPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: csrDER}))
	issued, err := e.NACIssueClient(ctx, csrPEM, c.CN, c.Endpoint, actor)
	if err != nil && issued.Serial == "" {
		return nil, err
	}
	b, _ := pem.Decode([]byte(issued.ChainPEM))
	if b == nil {
		return nil, errors.New("the signed certificate is not PEM")
	}
	return b.Bytes, nil
}

// NACEnrol answers EST's simpleenroll: the code (the Basic password) and
// the request (PKCS#10, DER); the answer is PKCS#7 certs-only (DER).
func (e *Engine) NACEnrol(ctx context.Context, code string, csrDER []byte) ([]byte, error) {
	c, err := e.takeEnrolCode(code)
	if err != nil {
		return nil, err
	}
	actor := "est:" + c.By
	if c.Authority != "" {
		if o, ok := e.conf.store.Current().Get(model.KindCertificateAuthority, c.Authority); ok {
			if ca := o.(*model.CertificateAuthority); ca.Source == "external" {
				return e.estProxy(ctx, ca, csrDER, actor)
			}
		}
	}
	der, err := e.enrolSign(ctx, c, csrDER, actor)
	if err != nil {
		return nil, err
	}
	return pki.CertsOnly(der)
}

// estProxy hands an enrolment to an external authority's EST service
// (its simpleenroll, with its account) and returns its answer (R11).
func (e *Engine) estProxy(ctx context.Context, ca *model.CertificateAuthority, csrDER []byte, actor string) ([]byte, error) {
	if ca.ESTURL == "" {
		return nil, fmt.Errorf("%s has no EST service", ca.Name)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	body := base64.StdEncoding.EncodeToString(csrDER)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(ca.ESTURL, "/")+"/simpleenroll", bytes.NewBufferString(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/pkcs10")
	req.Header.Set("Content-Transfer-Encoding", "base64")
	if ca.ESTCredential.ID != "" {
		if token, auth, err := e.credentialAuth(e.conf.store.Current(), ca.ESTCredential); err == nil {
			switch auth.Kind {
			case "basic":
				req.SetBasicAuth(auth.User, token)
			case "header":
				req.Header.Set(auth.Header, token)
			default:
				req.Header.Set("Authorization", "Bearer "+token)
			}
		}
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.Audit(actor, "nac.enrolment.proxy", fmt.Sprintf(`{"authority":%q}`, ca.Name), err)
		return nil, err
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		err := fmt.Errorf("%s's EST service: %s", ca.Name, res.Status)
		e.Audit(actor, "nac.enrolment.proxy", fmt.Sprintf(`{"authority":%q}`, ca.Name), err)
		return nil, err
	}
	der, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(out)), ""))
	if err != nil {
		return nil, fmt.Errorf("%s's EST service answered no base64 PKCS#7", ca.Name)
	}
	e.Audit(actor, "nac.enrolment.proxy", fmt.Sprintf(`{"authority":%q}`, ca.Name), nil)
	return der, nil
}
