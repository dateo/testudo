package samlauth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/xml"
	"html"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/crewjam/saml"
	"github.com/crewjam/saml/samlsp"
)

func keyPair(t *testing.T, cn string) (*rsa.PrivateKey, *x509.Certificate) {
	t.Helper()
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: cn},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	return key, cert
}

type spProvider struct{ md *saml.EntityDescriptor }

func (p spProvider) GetServiceProvider(*http.Request, string) (*saml.EntityDescriptor, error) {
	return p.md, nil
}

type sessions struct{ s *saml.Session }

func (p sessions) GetSession(http.ResponseWriter, *http.Request, *saml.IdpAuthnRequest) *saml.Session {
	return p.s
}

// idp is an identity provider that vouches for alice.
func idp(t *testing.T) *saml.IdentityProvider {
	key, cert := keyPair(t, "idp")
	meta, _ := url.Parse("https://idp.example/metadata")
	sso, _ := url.Parse("https://idp.example/sso")
	return &saml.IdentityProvider{Key: key, Certificate: cert, MetadataURL: *meta, SSOURL: *sso,
		SessionProvider: sessions{&saml.Session{ID: "s1", CreateTime: time.Now(), ExpireTime: time.Now().Add(time.Hour),
			Index: "idx-1", NameID: "alice@example.com", UserName: "alice", Groups: []string{"fw-admins", "staff"}}}}
}

// login runs the browser's part: to the provider and back with its form.
func login(t *testing.T, p *saml.IdentityProvider, to string) url.Values {
	t.Helper()
	w := httptest.NewRecorder()
	p.ServeSSO(w, httptest.NewRequest("GET", to, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("the provider answered %d: %s", w.Code, w.Body)
	}
	form := url.Values{}
	for _, m := range regexp.MustCompile(`name="(SAMLResponse|RelayState)" value="([^"]*)"`).FindAllStringSubmatch(w.Body.String(), -1) {
		form.Set(m[1], html.UnescapeString(m[2]))
	}
	if form.Get("SAMLResponse") == "" {
		t.Fatalf("no response in %s", w.Body)
	}
	return form
}

func post(form url.Values) *http.Request {
	r := httptest.NewRequest("POST", "https://fw.example"+ACSPath, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

func TestSignOn(t *testing.T) {
	p := idp(t)
	md, _ := xml.Marshal(p.Metadata())
	spKey, spCert := keyPair(t, "fw")
	sp, err := New(Config{BaseURL: "https://fw.example/", IdPMetadata: md, UsernameAttribute: "uid",
		GroupsAttribute: "eduPersonAffiliation", Key: spKey, Certificate: spCert})
	if err != nil {
		t.Fatal(err)
	}
	own, err := sp.Metadata()
	if err != nil {
		t.Fatal(err)
	}
	ed, err := samlsp.ParseMetadata(own)
	if err != nil {
		t.Fatal(err)
	}
	p.ServiceProviderProvider = spProvider{ed}
	if !strings.Contains(string(own), "https://fw.example/auth/saml/acs") {
		t.Errorf("the metadata lacks the consumer service: %s", own)
	}

	id, to, err := sp.Start("r1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(to, "Signature=") {
		t.Errorf("the request is not signed: %s", to)
	}
	form := login(t, p, to)
	if form.Get("RelayState") != "r1" {
		t.Errorf("relay state %q", form.Get("RelayState"))
	}
	who, err := sp.Finish(post(form), id)
	if err != nil {
		t.Fatal(err)
	}
	if who.Username != "alice" || who.Subject != "alice@example.com" || !slices.Contains(who.Groups, "fw-admins") || who.SessionIndex != "idx-1" {
		t.Errorf("identity %+v", who)
	}
	// The answer is good for the request it answers only.
	if _, err := sp.Finish(post(form), "id-other"); err == nil {
		t.Error("an answer to another request was accepted")
	}
	if _, err := sp.Finish(post(form), ""); err == nil {
		t.Error("an unsolicited answer was accepted")
	}
	// With a key of its own the console gets the assertion encrypted.
	if raw, _ := base64.StdEncoding.DecodeString(form.Get("SAMLResponse")); !strings.Contains(string(raw), "EncryptedAssertion") {
		t.Error("the assertion was not encrypted to the console")
	}
	// Another provider's answer fails too.
	other := idp(t)
	other.MetadataURL = p.MetadataURL
	other.ServiceProviderProvider = p.ServiceProviderProvider
	id2, to2, _ := sp.Start("")
	if _, err := sp.Finish(post(login(t, other, to2)), id2); err == nil {
		t.Error("an answer signed by an unknown key was accepted")
	}
}

func TestDefaults(t *testing.T) {
	p := idp(t)
	md, _ := xml.Marshal(p.Metadata())
	sp, err := New(Config{BaseURL: "https://fw.example", IdPMetadata: md})
	if err != nil {
		t.Fatal(err)
	}
	own, _ := sp.Metadata()
	ed, _ := samlsp.ParseMetadata(own)
	p.ServiceProviderProvider = spProvider{ed}
	id, to, _ := sp.Start("")
	who, err := sp.Finish(post(login(t, p, to)), id)
	if err != nil {
		t.Fatal(err)
	}
	// Without attributes named, the NameID is the user.
	if who.Username != "alice@example.com" {
		t.Errorf("identity %+v", who)
	}
	// A changed answer fails its signature.
	id, to, _ = sp.Start("")
	form := login(t, p, to)
	raw, _ := base64.StdEncoding.DecodeString(form.Get("SAMLResponse"))
	if !strings.Contains(string(raw), ">staff<") {
		t.Fatalf("no group in %s", raw)
	}
	bad := url.Values{"SAMLResponse": {base64.StdEncoding.EncodeToString([]byte(strings.Replace(string(raw), ">staff<", ">fw-admins<", 1)))}}
	if _, err := sp.Finish(post(bad), id); err == nil {
		t.Error("a changed answer was accepted")
	}
	for _, bad := range []Config{{BaseURL: "fw", IdPMetadata: md}, {BaseURL: "https://fw.example"}, {BaseURL: "https://fw.example", IdPMetadata: []byte("<x/>")}} {
		if _, err := New(bad); err == nil {
			t.Errorf("%+v was accepted", bad)
		}
	}
}
