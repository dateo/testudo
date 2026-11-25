package engine

import (
	"context"
	"crypto"
	"crypto/x509"
	"errors"
	"fmt"

	"github.com/smallstep/pkcs7"
	"github.com/smallstep/scep"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/pki"
)

// SCEP (RFC 8894) for network access (docs/design/nac/adr-nac.md R11):
// devices that speak SCEP (Intune, MDMs, network gear) enrol with the
// one-time code as the challenge password. Testudo's authority signs; its
// registration authority (RSA) decrypts the requests and signs the answers.

// NACSCEPCaps are the capabilities GetCACaps answers.
const NACSCEPCaps = "Renewal\nSHA-256\nSHA-1\nAES\nDES3\nPOSTPKIOperation\nSCEPStandard\n"

// NACSCEPCACert answers GetCACert: the registration authority and the
// authority, PKCS#7 certs-only (DER).
func (e *Engine) NACSCEPCACert() ([]byte, error) {
	ca := pki.CA{Secrets: e.conf.secrets, Name: e.nacAuthorityName()}
	ra, _, err := ca.RA()
	if err != nil {
		return nil, err
	}
	caCert, err := ca.CACert()
	if err != nil {
		return nil, err
	}
	return pki.CertsOnly(ra.Raw, caCert.Raw)
}

// NACSCEP answers a PKIOperation: a signed and encrypted request with the
// challenge password; the answer is a CertRep, success with the signed
// certificate or a failure with its reason (DER).
func (e *Engine) NACSCEP(ctx context.Context, body []byte) ([]byte, error) {
	ca := pki.CA{Secrets: e.conf.secrets, Name: e.nacAuthorityName()}
	ra, raKey, err := ca.RA()
	if err != nil {
		return nil, err
	}
	// The request carries the device's own (often self-signed) certificate:
	// it is what the request is verified with and the answer encrypted to.
	msg, err := scep.ParsePKIMessage(body)
	if err != nil {
		return nil, err
	}
	if err := msg.DecryptPKIEnvelope(ra, raKey); err != nil {
		return nil, err
	}
	fail := func(info scep.FailInfo) ([]byte, error) {
		rep, err := msg.Fail(ra, raKey, info)
		if err != nil {
			return nil, err
		}
		return rep.Raw, nil
	}
	if msg.MessageType != scep.PKCSReq && msg.MessageType != scep.RenewalReq {
		return fail(scep.BadRequest)
	}
	if msg.CSRReqMessage == nil || msg.CSRReqMessage.CSR == nil {
		return fail(scep.BadRequest)
	}
	c, err := e.takeEnrolCode(msg.CSRReqMessage.ChallengePassword)
	if errors.Is(err, ErrEnrolCode) {
		e.Audit("scep", "nac.enrolment.scep", `{"result":"unknown, used or expired code"}`, err)
		return fail(scep.BadRequest)
	}
	if err != nil {
		return nil, err
	}
	cert, err := e.scepSign(ctx, c, msg.CSRReqMessage.CSR.Raw)
	if err != nil {
		e.Audit("scep:"+c.By, "nac.enrolment.scep", `{"result":"not signed"}`, err)
		return fail(scep.BadRequest)
	}
	rep, err := msg.Success(ra, raKey, cert)
	if err != nil {
		return nil, err
	}
	return rep.Raw, nil
}

// scepSign signs with Testudo's authority, or hands the request to the
// external authority's EST service when the code was made for one.
func (e *Engine) scepSign(ctx context.Context, c enrolCode, csrDER []byte) (*x509.Certificate, error) {
	actor := "scep:" + c.By
	if c.Authority != "" {
		if o, ok := e.conf.store.Current().Get(model.KindCertificateAuthority, c.Authority); ok {
			if ca := o.(*model.CertificateAuthority); ca.Source == "external" {
				der, err := e.estProxy(ctx, ca, csrDER, actor)
				if err != nil {
					return nil, err
				}
				// The answer may carry the chain: the certificate is the one
				// with the request's key.
				csr, err := x509.ParseCertificateRequest(csrDER)
				if err != nil {
					return nil, err
				}
				if p7, err := pkcs7.Parse(der); err == nil {
					for _, cert := range p7.Certificates {
						if k, ok := cert.PublicKey.(interface{ Equal(crypto.PublicKey) bool }); ok && k.Equal(csr.PublicKey) {
							return cert, nil
						}
					}
				}
				return nil, fmt.Errorf("%s's EST service answered no certificate for the request", ca.Name)
			}
		}
	}
	der, err := e.enrolSign(ctx, c, csrDER, actor)
	if err != nil {
		return nil, err
	}
	return x509.ParseCertificate(der)
}
