package wifiprofile

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"errors"
	"io"
	"math/big"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// chain is a leaf for radius.example.com and the authority that signed
// it, in PEM, and the authority's DER.
func chain(t *testing.T) (string, []byte) {
	t.Helper()
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Testudo local authority"},
		NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	leafKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "radius.example.com"},
		DNSNames: []string{"radius.example.com"}, NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour)}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	pem.Encode(&b, &pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
	pem.Encode(&b, &pem.Block{Type: "CERTIFICATE", Bytes: caDER})
	return b.String(), caDER
}

type fixture struct {
	t     *testing.T
	store *confstore.Store
	node  string
}

func (f *fixture) create(e model.Entity, scope model.Scope) model.Entity {
	f.t.Helper()
	e.GetMeta().Scope = scope
	out, err := f.store.Create(context.Background(), "t", e)
	if err != nil {
		f.t.Fatal(err)
	}
	return out
}

func setup(t *testing.T, ttls bool) (*fixture, string, string, []byte) {
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	f := &fixture{t: t, store: store}
	site := f.create(&model.Site{Meta: model.Meta{Name: "hq"}}, model.ScopeGlobal).GetMeta().ID
	f.node = f.create(&model.ClusterNode{Meta: model.Meta{Name: "fw1"}, Site: model.Ref[model.Site]{ID: site}, Hostname: "fw1", Address: "10.255.0.1"},
		model.ScopeGlobal).GetMeta().ID
	pemChain, caDER := chain(t)
	cert := f.create(&model.Certificate{Meta: model.Meta{Name: "radius-server"}, Source: "internal_ca", Domains: []string{"Radius.example.com"},
		ChainPEM: pemChain}, model.ScopeGlobal).GetMeta().ID
	f.create(&model.NACSettings{Meta: model.Meta{Name: "network-access"}, Enabled: true, TTLS: ttls, MAB: true,
		Server: model.Ref[model.Certificate]{ID: cert}}, model.ScopeGlobal)
	scope := model.NodeScope(f.node)
	radio := f.create(&model.WiFiRadio{Meta: model.Meta{Name: "radio0"}, Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 6, Country: "DE"}, scope).GetMeta().ID
	sec := f.create(&model.Credential{Meta: model.Meta{Name: "ap-radius"}, Type: "psk", ValueSet: true}, scope).GetMeta().ID
	client := f.create(&model.RADIUSClient{Meta: model.Meta{Name: "this-ap"}, Enabled: true, Addresses: []string{"127.0.0.1"},
		Secret: model.Ref[model.Credential]{ID: sec}, Vendor: "hostapd", CoA: true}, model.ScopeGlobal).GetMeta().ID
	corp := f.create(&model.WiFiNetwork{Meta: model.Meta{Name: "corp"}, Enabled: true, Radio: model.Ref[model.WiFiRadio]{ID: radio},
		SSID: "Corp & Co <HQ>", Security: "wpa2-enterprise", RADIUS: model.Ref[model.RADIUSClient]{ID: client}}, scope).GetMeta().ID
	psk := f.create(&model.WiFiNetwork{Meta: model.Meta{Name: "office"}, Enabled: true, Radio: model.Ref[model.WiFiRadio]{ID: radio},
		SSID: "Office", Security: "wpa2-wpa3", Credential: model.Ref[model.Credential]{ID: sec}}, scope).GetMeta().ID
	return f, corp, psk, caDER
}

// TestAppleProfile: the profile joins the network with EAP-TTLS and PAP
// inside, trusts exactly the RADIUS certificate's names anchored in its
// authority, holds no secret, and is well-formed.
func TestAppleProfile(t *testing.T) {
	f, corp, _, caDER := setup(t, true)
	p, err := Apple(f.store.Current(), corp)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(p.Data)
	if p.Name != "Corp-Co-HQ.mobileconfig" {
		t.Errorf("file name %q", p.Name)
	}
	dec := xml.NewDecoder(bytes.NewReader(p.Data))
	dec.Strict = true
	for {
		if _, err := dec.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("not well-formed: %v\n%s", err, doc)
		}
	}
	for _, want := range []string{"<string>com.apple.wifi.managed</string>", "<string>Corp &amp; Co &lt;HQ&gt;</string>",
		"<key>TTLSInnerAuthentication</key>\n\t\t\t\t<string>PAP</string>", "<integer>21</integer>",
		"<string>radius.example.com</string>", "<key>EncryptionType</key>\n\t\t\t<string>WPA2</string>", "<string>com.apple.security.root</string>"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the profile lacks %q:\n%s", want, doc)
		}
	}
	for _, no := range []string{"Password", "UserName", "PEAP", "<integer>25</integer>"} {
		if strings.Contains(doc, "<key>"+no+"</key>") || strings.Contains(doc, no+"<") {
			t.Errorf("the profile holds %s", no)
		}
	}
	data := regexp.MustCompile(`<data>([^<]+)</data>`).FindStringSubmatch(doc)
	if der, _ := base64.StdEncoding.DecodeString(data[1]); !bytes.Equal(der, caDER) {
		t.Error("the anchor is not the authority of the server certificate")
	}
	// The same network gives the same profile identity, so a newer one replaces it.
	again, _ := Apple(f.store.Current(), corp)
	if string(again.Data) != doc {
		t.Error("the profile is not stable")
	}
}

func TestAppleProfileRefusals(t *testing.T) {
	f, corp, psk, _ := setup(t, false)
	if _, err := Apple(f.store.Current(), psk); !errors.Is(err, ErrNotEnterprise) {
		t.Errorf("a network with a passphrase: %v", err)
	}
	if _, err := Apple(f.store.Current(), corp); err == nil || !strings.Contains(err.Error(), "EAP-TTLS") {
		t.Errorf("without account sign-in: %v", err)
	}
	if _, err := Apple(f.store.Current(), "nope"); err == nil {
		t.Error("an unknown network")
	}
}
