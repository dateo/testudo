//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/beevik/etree"
	"github.com/crewjam/saml"
	"github.com/crewjam/saml/samlsp"
	"github.com/jimlambrt/gldap"
	dsig "github.com/russellhaering/goxmldsig"
	"layeh.com/radius"
	"layeh.com/radius/rfc2865"

	"github.com/noahzmr/testudo/internal/testnet"
)

// TestDirectoryLoginEndToEnd: the console takes logins from an LDAPS
// directory, a RADIUS server and a SAML identity provider named in the
// model; the directory's group gives the role through a model group's
// claim; a wrong password and a user without a mapped group get nothing,
// and a SAML answer is good once.
func TestDirectoryLoginEndToEnd(t *testing.T) {
	bin := os.Getenv("TESTUDO_E2E_BIN")
	if bin == "" {
		t.Skip("TESTUDO_E2E_BIN is not set")
	}
	if testnet.Isolate(t) {
		return
	}
	testnet.Must(t, exec.Command("ip", "link", "set", "lo", "up").Run())

	// The directory: alice in fw-ops; bob in nothing mapped.
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, _ := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	kb, _ := x509.MarshalECPrivateKey(key)
	cert, _ := tls.X509KeyPair(caPEM, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}))
	passwords := map[string]string{"cn=svc,dc=ex": "svc-pass", "uid=alice,ou=people,dc=ex": "alice-pass", "uid=bob,ou=people,dc=ex": "bob-pass"}
	ls, _ := gldap.NewServer()
	mux, _ := gldap.NewMux()
	mux.Bind(func(w *gldap.ResponseWriter, r *gldap.Request) {
		resp := r.NewBindResponse(gldap.WithResponseCode(gldap.ResultInvalidCredentials))
		if m, err := r.GetSimpleBindMessage(); err == nil && string(m.Password) != "" && passwords[m.UserName] == string(m.Password) {
			resp.SetResultCode(gldap.ResultSuccess)
		}
		w.Write(resp)
	})
	mux.Search(func(w *gldap.ResponseWriter, r *gldap.Request) {
		if m, err := r.GetSearchMessage(); err == nil {
			for _, u := range []string{"alice", "bob"} {
				if strings.Contains(m.Filter, "(uid="+u+")") {
					groups := map[string][]string{"alice": {"cn=fw-ops,ou=groups,dc=ex"}, "bob": {"cn=sales,ou=groups,dc=ex"}}[u]
					w.Write(r.NewSearchResponseEntry("uid="+u+",ou=people,dc=ex", gldap.WithAttributes(map[string][]string{"memberOf": groups})))
				}
			}
		}
		w.Write(r.NewSearchDoneResponse())
	})
	ls.Router(mux)
	go ls.Run("127.0.0.1:10636", gldap.WithTLSConfig(&tls.Config{Certificates: []tls.Certificate{cert}}))
	defer ls.Stop()
	// The RADIUS server: carol, in fw-ops by Filter-Id.
	pc, _ := net.ListenPacket("udp", "127.0.0.1:11812")
	rs := radius.PacketServer{SecretSource: radius.StaticSecretSource([]byte("radius-secret")),
		Handler: radius.HandlerFunc(func(w radius.ResponseWriter, r *radius.Request) {
			code := radius.CodeAccessReject
			if rfc2865.UserName_GetString(r.Packet) == "carol" && rfc2865.UserPassword_GetString(r.Packet) == "carol-pass" {
				code = radius.CodeAccessAccept
			}
			resp := r.Response(code)
			if code == radius.CodeAccessAccept {
				rfc2865.FilterID_AddString(resp, "fw-ops")
			}
			w.Write(resp)
		})}
	go rs.Serve(pc)
	defer rs.Shutdown(context.Background())

	dir := t.TempDir()
	var stderr bytes.Buffer
	cmd := exec.Command(bin, "web", "--listen", "127.0.0.1:18087", "--storage", dir, "--db", filepath.Join(dir, "testudo.db"))
	cmd.Env = append(os.Environ(), "HOME="+dir)
	cmd.Stderr = &stderr
	testnet.Must(t, cmd.Start())
	defer func() {
		cmd.Process.Signal(os.Interrupt)
		cmd.Wait()
		if t.Failed() {
			t.Logf("daemon stderr:\n%s", stderr.String())
		}
	}()
	var pw string
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline) && pw == ""; time.Sleep(100 * time.Millisecond) {
		if m := regexp.MustCompile(`password: (\S+)`).FindStringSubmatch(stderr.String()); m != nil {
			if c, err := net.DialTimeout("tcp", "127.0.0.1:18087", time.Second); err == nil {
				c.Close()
				pw = m[1]
			}
		}
	}
	if pw == "" {
		t.Fatal("the daemon did not come up")
	}
	const base = "http://127.0.0.1:18087"
	login := func(user, pass string) (*http.Client, int) {
		jar, _ := cookiejar.New(nil)
		hc := &http.Client{Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := hc.PostForm(base+"/login", url.Values{"username": {user}, "password": {pass}})
		testnet.Must(t, err)
		res.Body.Close()
		return hc, res.StatusCode
	}
	admin, status := login("testudo", pw)
	if status != http.StatusSeeOther {
		t.Fatalf("admin login: %d", status)
	}
	call := func(method, path string, body any) map[string]any {
		t.Helper()
		js, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, base+path, bytes.NewReader(js))
		req.Header.Set("Content-Type", "application/json")
		res, err := admin.Do(req)
		testnet.Must(t, err)
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		var out map[string]any
		json.Unmarshal(raw, &out)
		if res.StatusCode/100 != 2 {
			t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, raw)
		}
		if res.Header.Get("Testudo-Pending") != "" {
			req, _ := http.NewRequest("POST", base+"/api/v1/apply/confirm", nil)
			r2, _ := admin.Do(req)
			r2.Body.Close()
		}
		return out
	}
	var roles []map[string]any
	req, _ := http.NewRequest("GET", base+"/api/v1/roles", nil)
	res, _ := admin.Do(req)
	json.NewDecoder(res.Body).Decode(&roles)
	res.Body.Close()
	operator := ""
	for _, r := range roles {
		if r["name"] == "operator" {
			operator = r["id"].(string)
		}
	}
	call("POST", "/api/v1/groups", map[string]any{"name": "fw-ops", "claim": "fw-ops", "roles": []string{operator}})
	// The directories' secrets are credentials, written once and never
	// read back; the logins below only work if they reach the directories.
	bind := call("POST", "/api/v1/credentials", map[string]any{"name": "corp-bind", "type": "password", "value": "svc-pass"})["id"]
	shared := call("POST", "/api/v1/credentials", map[string]any{"name": "nps-secret", "type": "psk", "value": "radius-secret"})["id"]
	call("POST", "/api/v1/ldap-directories", map[string]any{"name": "corp", "enabled": true, "url": "ldaps://127.0.0.1:10636",
		"ca": string(caPEM), "bind_dn": "cn=svc,dc=ex", "credential": bind, "user_base": "ou=people,dc=ex", "user_filter": "(uid={user})"})
	call("POST", "/api/v1/radius-servers", map[string]any{"name": "nps", "enabled": true, "order": 10, "servers": []string{"127.0.0.1:11812"},
		"credential": shared})
	// The bind credential's test binds as the service account.
	if out := call("POST", "/api/v1/credentials/"+bind.(string)+"/test", nil); !strings.Contains(fmt.Sprint(out["results"]), "ok:true") {
		t.Errorf("the bind credential's test: %v", out)
	}

	for _, tc := range []struct {
		user, pass string
		want       int
		source     string
	}{
		{"alice", "alice-pass", http.StatusSeeOther, "ldap"},
		{"carol", "carol-pass", http.StatusSeeOther, "radius"},
		{"alice", "wrong", http.StatusUnauthorized, ""},
		{"bob", "bob-pass", http.StatusForbidden, ""},
	} {
		hc, status := login(tc.user, tc.pass)
		if status != tc.want {
			t.Errorf("%s with %q: %d, want %d", tc.user, tc.pass, status, tc.want)
			continue
		}
		if tc.source == "" {
			continue
		}
		res, err := hc.Get(base + "/api/me")
		testnet.Must(t, err)
		var me map[string]any
		json.NewDecoder(res.Body).Decode(&me)
		res.Body.Close()
		if me["source"] != tc.source || me["role"] != "operator" {
			t.Errorf("%s: %v", tc.user, me)
		}
	}

	// SAML: the provider vouches for dave, in fw-ops.
	idpKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	itmpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "idp"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	ider, _ := x509.CreateCertificate(rand.Reader, itmpl, itmpl, &idpKey.PublicKey, idpKey)
	idpCert, _ := x509.ParseCertificate(ider)
	imeta, _ := url.Parse("https://idp.example/metadata")
	isso, _ := url.Parse("https://idp.example/sso")
	islo, _ := url.Parse("https://idp.example/slo")
	idp := &saml.IdentityProvider{Key: idpKey, Certificate: idpCert, MetadataURL: *imeta, SSOURL: *isso, LogoutURL: *islo,
		SessionProvider: samlSession{&saml.Session{ID: "s1", CreateTime: time.Now(), ExpireTime: time.Now().Add(time.Hour),
			NameID: "dave@example.com", UserName: "dave", Groups: []string{"fw-ops"}}}}
	idpMD, _ := xml.Marshal(idp.Metadata())
	provider := call("POST", "/api/v1/saml-providers", map[string]any{"name": "corp-sso", "enabled": true, "console_url": base,
		"idp_metadata": string(idpMD), "username_attribute": "uid", "groups_attribute": "eduPersonAffiliation"})
	res, err := admin.Get(base + "/auth/saml/metadata")
	testnet.Must(t, err)
	spMD, _ := io.ReadAll(res.Body)
	res.Body.Close()
	ed, err := samlsp.ParseMetadata(spMD)
	if err != nil {
		t.Fatalf("the console's metadata: %v %s", err, spMD)
	}
	idp.ServiceProviderProvider = samlSPs{ed}
	page, _ := admin.Get(base + "/login")
	body, _ := io.ReadAll(page.Body)
	page.Body.Close()
	if !strings.Contains(string(body), "Continue with corp-sso") {
		t.Error("the login page does not offer the SAML provider")
	}
	jar, _ := cookiejar.New(nil)
	browser := &http.Client{Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err = browser.Get(base + "/auth/saml/login")
	testnet.Must(t, err)
	res.Body.Close()
	if res.StatusCode != http.StatusFound {
		t.Fatalf("saml login: %d", res.StatusCode)
	}
	rec := httptest.NewRecorder()
	idp.ServeSSO(rec, httptest.NewRequest("GET", res.Header.Get("Location"), nil))
	form := url.Values{}
	for _, m := range regexp.MustCompile(`name="(SAMLResponse|RelayState)" value="([^"]*)"`).FindAllStringSubmatch(rec.Body.String(), -1) {
		form.Set(m[1], html.UnescapeString(m[2]))
	}
	acs := func() int {
		req, _ := http.NewRequest("POST", base+"/auth/saml/acs", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", "https://idp.example")
		res, err := browser.Do(req)
		testnet.Must(t, err)
		res.Body.Close()
		return res.StatusCode
	}
	if status := acs(); status != http.StatusSeeOther {
		t.Fatalf("saml answer: %d", status)
	}
	res, err = browser.Get(base + "/api/me")
	testnet.Must(t, err)
	var me map[string]any
	json.NewDecoder(res.Body).Decode(&me)
	res.Body.Close()
	if me["source"] != "saml" || me["role"] != "operator" || me["user"] != "dave" {
		t.Errorf("saml: %v", me)
	}
	if status := acs(); status != http.StatusBadRequest {
		t.Errorf("a replayed answer: %d", status)
	}
	signIn := func() *http.Client {
		t.Helper()
		jar, _ := cookiejar.New(nil)
		b := &http.Client{Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := b.Get(base + "/auth/saml/login")
		testnet.Must(t, err)
		res.Body.Close()
		rec := httptest.NewRecorder()
		idp.ServeSSO(rec, httptest.NewRequest("GET", res.Header.Get("Location"), nil))
		f := url.Values{}
		for _, m := range regexp.MustCompile(`name="(SAMLResponse|RelayState)" value="([^"]*)"`).FindAllStringSubmatch(rec.Body.String(), -1) {
			f.Set(m[1], html.UnescapeString(m[2]))
		}
		req, _ := http.NewRequest("POST", base+"/auth/saml/acs", strings.NewReader(f.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err = b.Do(req)
		testnet.Must(t, err)
		res.Body.Close()
		if res.StatusCode != http.StatusSeeOther {
			t.Fatalf("saml login: %d", res.StatusCode)
		}
		return b
	}
	meStatus := func(b *http.Client) int {
		res, err := b.Get(base + "/api/me")
		testnet.Must(t, err)
		res.Body.Close()
		return res.StatusCode
	}

	// Single logout started by the provider: its signed request ends the
	// session, and the browser goes back to the provider with the answer.
	idpSender := &saml.ServiceProvider{EntityID: imeta.String(), Key: idpKey, Certificate: idpCert,
		SignatureMethod: "http://www.w3.org/2001/04/xmldsig-more#rsa-sha256",
		IDPMetadata: &saml.EntityDescriptor{IDPSSODescriptors: []saml.IDPSSODescriptor{{SSODescriptor: saml.SSODescriptor{
			SingleLogoutServices: []saml.Endpoint{{Binding: saml.HTTPPostBinding, Location: base + "/auth/saml/slo"}}}}}}}
	dave := signIn()
	sloPage, err := idpSender.MakePostLogoutRequest("dave@example.com", "r1")
	testnet.Must(t, err)
	slo := url.Values{}
	for _, m := range regexp.MustCompile(`name="(SAMLRequest|RelayState)" value="([^"]*)"`).FindAllStringSubmatch(string(sloPage), -1) {
		slo.Set(m[1], html.UnescapeString(m[2]))
	}
	req, _ = http.NewRequest("POST", base+"/auth/saml/slo", strings.NewReader(slo.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err = dave.Do(req)
	testnet.Must(t, err)
	res.Body.Close()
	if res.StatusCode != http.StatusFound || !strings.HasPrefix(res.Header.Get("Location"), "https://idp.example/slo?SAMLResponse=") {
		t.Errorf("logout request from the provider: %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	if st := meStatus(dave); st != http.StatusUnauthorized {
		t.Errorf("the session lives on after the provider's logout: %d", st)
	}
	// Forged by another key: refused, sessions stay.
	dave = signIn()
	otherKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	forger := *idpSender
	forger.Key = otherKey
	sloPage, _ = forger.MakePostLogoutRequest("dave@example.com", "")
	slo = url.Values{}
	for _, m := range regexp.MustCompile(`name="(SAMLRequest)" value="([^"]*)"`).FindAllStringSubmatch(string(sloPage), -1) {
		slo.Set(m[1], html.UnescapeString(m[2]))
	}
	res, err = http.PostForm(base+"/auth/saml/slo", slo)
	testnet.Must(t, err)
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest || meStatus(dave) != http.StatusOK {
		t.Errorf("a forged logout request: %d", res.StatusCode)
	}
	// Logout in the console goes on to the provider.
	req, _ = http.NewRequest("POST", base+"/api/logout", nil)
	req.Header.Set("Origin", base)
	res, err = dave.Do(req)
	testnet.Must(t, err)
	var out map[string]string
	json.NewDecoder(res.Body).Decode(&out)
	res.Body.Close()
	if !strings.HasPrefix(out["logout_url"], "https://idp.example/slo?SAMLRequest=") {
		t.Errorf("logout in the console: %v", out)
	}

	// Metadata from an address, signed by the federation's key: logins go
	// on, and the node keeps a copy.
	fedKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	ftmpl := &x509.Certificate{SerialNumber: big.NewInt(3), Subject: pkix.Name{CommonName: "federation"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	fder, _ := x509.CreateCertificate(rand.Reader, ftmpl, ftmpl, &fedKey.PublicKey, fedKey)
	doc := etree.NewDocument()
	testnet.Must(t, doc.ReadFromBytes(idpMD))
	signedRoot, err := dsig.NewDefaultSigningContext(dsig.TLSCertKeyStore(tls.Certificate{Certificate: [][]byte{fder}, PrivateKey: fedKey})).SignEnveloped(doc.Root())
	testnet.Must(t, err)
	doc.SetRoot(signedRoot)
	signedMD, _ := doc.WriteToBytes()
	mdSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(signedMD) }))
	defer mdSrv.Close()
	pid := provider["id"].(string)
	var cur map[string]any
	res, err = admin.Get(base + "/api/v1/saml-providers/" + pid)
	testnet.Must(t, err)
	json.NewDecoder(res.Body).Decode(&cur)
	res.Body.Close()
	cur["idp_metadata"] = ""
	cur["idp_metadata_url"] = mdSrv.URL + "/metadata"
	cur["idp_metadata_signer"] = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: fder}))
	js, _ := json.Marshal(cur)
	req, _ = http.NewRequest("PUT", base+"/api/v1/saml-providers/"+pid, bytes.NewReader(js))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("If-Match", fmt.Sprint(cur["version"]))
	res, err = admin.Do(req)
	testnet.Must(t, err)
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode/100 != 2 {
		t.Fatalf("metadata from an address: %d %s", res.StatusCode, raw)
	}
	if res.Header.Get("Testudo-Pending") != "" {
		req, _ := http.NewRequest("POST", base+"/api/v1/apply/confirm", nil)
		r2, _ := admin.Do(req)
		r2.Body.Close()
	}
	signIn()
	if _, err := os.Stat(filepath.Join(dir, "config", "saml-metadata-"+pid+".xml")); err != nil {
		t.Errorf("no copy of the fetched metadata: %v", err)
	}
}

type samlSPs struct{ md *saml.EntityDescriptor }

func (p samlSPs) GetServiceProvider(*http.Request, string) (*saml.EntityDescriptor, error) {
	return p.md, nil
}

type samlSession struct{ s *saml.Session }

func (p samlSession) GetSession(http.ResponseWriter, *http.Request, *saml.IdpAuthnRequest) *saml.Session {
	return p.s
}
