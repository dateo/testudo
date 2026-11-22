package samlauth

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/xml"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/beevik/etree"
	"github.com/crewjam/saml"
	dsig "github.com/russellhaering/goxmldsig"
)

const sloURL = "https://fw.example" + SLOPath

// sender speaks for the identity provider p toward the console: it signs
// logout messages with p's key and addresses them to the console.
func sender(p *saml.IdentityProvider) *saml.ServiceProvider {
	return &saml.ServiceProvider{EntityID: p.MetadataURL.String(), Key: p.Key.(crypto.Signer), Certificate: p.Certificate,
		IDPMetadata: &saml.EntityDescriptor{IDPSSODescriptors: []saml.IDPSSODescriptor{{SSODescriptor: saml.SSODescriptor{
			SingleLogoutServices: []saml.Endpoint{{Binding: saml.HTTPRedirectBinding, Location: sloURL}, {Binding: saml.HTTPPostBinding, Location: sloURL}}}}}},
		SignatureMethod: dsig.RSASHA256SignatureMethod}
}

// formOf takes the hidden fields of an auto-posting page.
func formOf(page []byte) url.Values {
	form := url.Values{}
	for _, m := range regexp.MustCompile(`name="(SAMLRequest|SAMLResponse|RelayState)" value="([^"]*)"`).FindAllStringSubmatch(string(page), -1) {
		form.Set(m[1], html.UnescapeString(m[2]))
	}
	return form
}

func postSLO(form url.Values) *http.Request {
	r := httptest.NewRequest("POST", sloURL, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

// inflate reads a message of the HTTP-Redirect binding.
func inflate(t *testing.T, to, param string) string {
	t.Helper()
	u, err := url.Parse(to)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(u.Query().Get(param))
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(flate.NewReader(bytes.NewReader(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestSingleLogout: the console sends a signed logout for a session to the
// provider and takes only the provider's answer to it; it takes a logout
// request only when the provider signed it, and answers it.
func TestSingleLogout(t *testing.T) {
	p := idp(t)
	slo, _ := url.Parse("https://idp.example/slo")
	p.LogoutURL = *slo
	md, _ := xml.Marshal(p.Metadata())
	spKey, spCert := keyPair(t, "fw")
	sp, err := New(Config{BaseURL: "https://fw.example", IdPMetadata: md, Key: spKey, Certificate: spCert})
	if err != nil {
		t.Fatal(err)
	}
	own, _ := sp.Metadata()
	if !strings.Contains(string(own), `SingleLogoutService`) || !strings.Contains(string(own), sloURL) {
		t.Errorf("the console's metadata offers no single logout:\n%s", own)
	}

	// The console starts it.
	id, to, ok, err := sp.LogoutURL("alice@example.com", "idx-1", "r1")
	if err != nil || !ok {
		t.Fatalf("logout: %v %v", ok, err)
	}
	if !strings.HasPrefix(to, "https://idp.example/slo?") || !strings.Contains(to, "Signature=") {
		t.Errorf("logout goes to %s", to)
	}
	if msg := inflate(t, to, "SAMLRequest"); !strings.Contains(msg, "alice@example.com") || !strings.Contains(msg, "idx-1") {
		t.Errorf("logout request %s", msg)
	}
	answer, err := sender(p).MakePostLogoutResponse(id, "r1")
	if err != nil {
		t.Fatal(err)
	}
	if err := sp.ParseLogoutResponse(postSLO(formOf(answer)), []string{id}); err != nil {
		t.Errorf("the provider's answer: %v", err)
	}
	if err := sp.ParseLogoutResponse(postSLO(formOf(answer)), []string{"id-other"}); err == nil {
		t.Error("an answer to another logout was taken")
	}

	// The provider starts it.
	page, err := sender(p).MakePostLogoutRequest("alice@example.com", "r2", saml.WithSessionIndexes("idx-1", "idx-2"))
	if err != nil {
		t.Fatal(err)
	}
	req, err := sp.ParseLogoutRequest(postSLO(formOf(page)))
	if err != nil {
		t.Fatal(err)
	}
	if req.NameID != "alice@example.com" || strings.Join(req.Sessions, ",") != "idx-1,idx-2" {
		t.Errorf("logout request %+v", req)
	}
	back, err := sp.AnswerLogout(req.ID, "r2")
	if err != nil || !strings.HasPrefix(back, "https://idp.example/slo?") || !strings.Contains(inflate(t, back, "SAMLResponse"), req.ID) {
		t.Errorf("answer %s %v", back, err)
	}
	// Signed by another key: refused.
	other := idp(t)
	other.MetadataURL = p.MetadataURL
	forged, _ := sender(other).MakePostLogoutRequest("alice@example.com", "")
	if _, err := sp.ParseLogoutRequest(postSLO(formOf(forged))); err == nil {
		t.Error("a logout request signed by another key was taken")
	}
	// Without single logout at the provider there is nothing to start.
	p.LogoutURL = url.URL{}
	md, _ = xml.Marshal(p.Metadata())
	plain, _ := New(Config{BaseURL: "https://fw.example", IdPMetadata: md})
	if _, _, ok, err := plain.LogoutURL("alice@example.com", "", ""); ok || err != nil {
		t.Errorf("a logout without the provider's endpoint: %v %v", ok, err)
	}
}

// signed returns p's metadata with an enveloped signature by key.
func signed(t *testing.T, p *saml.IdentityProvider, key *rsa.PrivateKey, certDER []byte, until time.Time) []byte {
	t.Helper()
	ed := p.Metadata()
	ed.ValidUntil = until
	raw, _ := xml.Marshal(ed)
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil {
		t.Fatal(err)
	}
	ctx := dsig.NewDefaultSigningContext(dsig.TLSCertKeyStore(tls.Certificate{Certificate: [][]byte{certDER}, PrivateKey: key}))
	el, err := ctx.SignEnveloped(doc.Root())
	if err != nil {
		t.Fatal(err)
	}
	doc.SetRoot(el)
	out, _ := doc.WriteToBytes()
	return out
}

// TestMetadataFromAnAddress: metadata fetched from an address is taken only
// signed by the pinned certificate, unchanged and not expired.
func TestMetadataFromAnAddress(t *testing.T) {
	p := idp(t)
	fedKey, fedCert := keyPair(t, "federation")
	_, otherCert := keyPair(t, "other")
	good := signed(t, p, fedKey, fedCert.Raw, time.Now().Add(48*time.Hour))
	serve := map[string][]byte{
		"/good":     good,
		"/tampered": bytes.Replace(good, []byte("https://idp.example/sso"), []byte("https://evil.example/sso"), 1),
		"/expired":  signed(t, p, fedKey, fedCert.Raw, time.Now().Add(-time.Hour)),
	}
	unsigned, _ := xml.Marshal(p.Metadata())
	serve["/unsigned"] = unsigned
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(serve[r.URL.Path]) }))
	defer srv.Close()
	ctx := context.Background()

	body, until, err := FetchMetadata(ctx, srv.Client(), srv.URL+"/good", fedCert)
	if err != nil {
		t.Fatal(err)
	}
	if until.IsZero() {
		t.Error("validUntil was not read")
	}
	if _, err := New(Config{BaseURL: "https://fw.example", IdPMetadata: body}); err != nil {
		t.Errorf("the fetched metadata does not build a provider: %v", err)
	}
	for path, cert := range map[string]*x509.Certificate{"/good": otherCert, "/tampered": fedCert, "/expired": fedCert, "/unsigned": fedCert} {
		if _, _, err := FetchMetadata(ctx, srv.Client(), srv.URL+path, cert); err == nil {
			t.Errorf("%s was taken", path)
		}
	}
	if _, _, err := FetchMetadata(ctx, srv.Client(), srv.URL+"/good", nil); err == nil {
		t.Error("metadata without a pinned certificate was taken")
	}
}
