// Package wifiprofile builds what devices need to join an Enterprise Wi-Fi
// network of the model (docs/decisions/0037-wifi-access-point.md W13, W14).
//
// Apple devices joined by hand offer only PEAP and EAP-TTLS with MSCHAPv2
// inside; network access checks passwords with EAP-TTLS and PAP inside
// (PEAP stays off), so an iPhone, iPad or Mac needs a profile that says
// so (Apple). A device set up at a captive portal gets a certificate of
// its own instead, for EAP-TLS (AppleTLS, PKCS12): that signs in accounts
// without a password the network could check, such as single sign-on or
// a second factor. Every profile names the network, the server names of
// the RADIUS certificate and the certificate that anchors it: the device
// trusts exactly that server.
package wifiprofile

import (
	"crypto"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/nac"
	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

// ContentType is what an Apple device installs a profile from.
const ContentType = "application/x-apple-aspen-config"

// ErrNotEnterprise is a network whose devices join with a passphrase.
var ErrNotEnterprise = errors.New("the network has a passphrase: devices join it without a profile")

// Profile is a profile ready to download.
type Profile struct {
	Name string // file name, ending in .mobileconfig
	Data []byte
}

// Identity is a device's certificate and key, for EAP-TLS.
type Identity struct {
	Username string
	Key      crypto.Signer
	Cert     *x509.Certificate
	CAs      []*x509.Certificate // the chain that issued Cert
}

// Server is what a device trusts the network's RADIUS server by.
type Server struct {
	Network  *model.WiFiNetwork
	Settings *model.NACSettings
	Name     string   // the server certificate object's name
	Names    []string // the names the device accepts, lower case
	Anchor   []byte   // DER of the certificate it is anchored in
}

// ServerOf finds the network and how its devices trust the RADIUS server.
func ServerOf(st *confstore.State, id string) (Server, error) {
	e, ok := st.Get(model.KindWiFiNetwork, id)
	if !ok {
		return Server{}, fmt.Errorf("no Wi-Fi network %s", id)
	}
	n := e.(*model.WiFiNetwork)
	if !n.Enterprise() {
		return Server{}, ErrNotEnterprise
	}
	s, err := SettingsOf(st, n)
	if err != nil {
		return Server{}, err
	}
	ce, ok := st.Get(model.KindCertificate, s.Server.ID)
	if s.Server.ID == "" || !ok {
		return Server{}, errors.New("network access has no server certificate yet")
	}
	cert := ce.(*model.Certificate)
	anchor := lastCert(cert.ChainPEM)
	if anchor == nil {
		return Server{}, fmt.Errorf("the server certificate %s is not issued yet", cert.Name)
	}
	out := Server{Network: n, Settings: s, Name: cert.Name, Anchor: anchor}
	for _, d := range cert.Domains {
		out.Names = append(out.Names, strings.ToLower(d))
	}
	return out, nil
}

// Apple builds the password profile of the Enterprise network id
// (EAP-TTLS with PAP inside). It holds no secret: the device asks for the
// user name and password when the profile is installed.
func Apple(st *confstore.State, id string) (Profile, error) {
	srv, err := ServerOf(st, id)
	if err != nil {
		return Profile{}, err
	}
	if !srv.Settings.TTLS {
		return Profile{}, errors.New("account sign-in (EAP-TTLS) is off in network access: devices get a certificate at the captive portal instead")
	}
	return build(srv, id, nil, "Joins "+srv.Network.SSID+" with your account. The device asks for your user name and password."), nil
}

// AppleTLS builds the profile of a device set up at a captive portal: its
// certificate and key (in PKCS#12, with the password that opens it) and
// EAP-TLS. It holds the device's key: it is handed out once and kept
// nowhere.
func AppleTLS(st *confstore.State, id string, ident Identity) (Profile, error) {
	srv, err := ServerOf(st, id)
	if err != nil {
		return Profile{}, err
	}
	p12, pass, err := PKCS12(ident)
	if err != nil {
		return Profile{}, err
	}
	return build(srv, id, &tlsPart{ident: ident, p12: p12, pass: pass},
		"Joins "+srv.Network.SSID+" as "+ident.Username+" with a certificate for this device."), nil
}

// PKCS12 packs a device's key and certificate with its chain, under a
// random password. The older encryption (3DES) is what every phone opens.
func PKCS12(ident Identity) ([]byte, string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return nil, "", err
	}
	pass := base64.RawURLEncoding.EncodeToString(b)
	data, err := pkcs12.LegacyDES.Encode(ident.Key, ident.Cert, ident.CAs, pass)
	if err != nil {
		return nil, "", fmt.Errorf("the device certificate could not be packed: %w", err)
	}
	return data, pass, nil
}

type tlsPart struct {
	ident Identity
	p12   []byte
	pass  string
}

func build(srv Server, id string, tls *tlsPart, desc string) Profile {
	n := srv.Network
	enc := "WPA2"
	if n.Security == "wpa3-enterprise" {
		enc = "WPA3"
	}
	root, wifi, top := uuid(id, "anchor"), uuid(id, "wifi"), uuid(id, "profile")
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>PayloadContent</key>
	<array>
		<dict>
`)
	kv(&b, 3, "PayloadType", "com.apple.security.root")
	kv(&b, 3, "PayloadIdentifier", "net.dateo.testudo.wifi."+id+".anchor")
	kv(&b, 3, "PayloadUUID", root)
	kv(&b, 3, "PayloadVersion", 1)
	kv(&b, 3, "PayloadDisplayName", "Network access server ("+srv.Name+")")
	kv(&b, 3, "PayloadCertificateFileName", srv.Name+".cer")
	data(&b, 3, "PayloadContent", srv.Anchor)
	b.WriteString("\t\t</dict>\n")
	var ident string
	if tls != nil {
		// A fresh identity per device: installing it replaces the profile
		// of the same network, its old certificate with it.
		ident = randomUUID()
		b.WriteString("\t\t<dict>\n")
		kv(&b, 3, "PayloadType", "com.apple.security.pkcs12")
		kv(&b, 3, "PayloadIdentifier", "net.dateo.testudo.wifi."+id+".identity")
		kv(&b, 3, "PayloadUUID", ident)
		kv(&b, 3, "PayloadVersion", 1)
		kv(&b, 3, "PayloadDisplayName", "Device certificate ("+tls.ident.Username+")")
		kv(&b, 3, "PayloadCertificateFileName", fileName(tls.ident.Username)+".p12")
		kv(&b, 3, "Password", tls.pass)
		data(&b, 3, "PayloadContent", tls.p12)
		b.WriteString("\t\t</dict>\n")
	}
	b.WriteString("\t\t<dict>\n")
	kv(&b, 3, "PayloadType", "com.apple.wifi.managed")
	kv(&b, 3, "PayloadIdentifier", "net.dateo.testudo.wifi."+id+".network")
	kv(&b, 3, "PayloadUUID", wifi)
	kv(&b, 3, "PayloadVersion", 1)
	kv(&b, 3, "PayloadDisplayName", "Wi-Fi "+n.SSID)
	kv(&b, 3, "SSID_STR", n.SSID)
	kv(&b, 3, "HIDDEN_NETWORK", false)
	kv(&b, 3, "AutoJoin", true)
	kv(&b, 3, "EncryptionType", enc)
	b.WriteString("\t\t\t<key>EAPClientConfiguration</key>\n\t\t\t<dict>\n")
	if tls != nil {
		b.WriteString("\t\t\t\t<key>AcceptEAPTypes</key>\n\t\t\t\t<array>\n\t\t\t\t\t<integer>13</integer>\n\t\t\t\t</array>\n")
		kv(&b, 4, "UserName", tls.ident.Username)
	} else {
		b.WriteString("\t\t\t\t<key>AcceptEAPTypes</key>\n\t\t\t\t<array>\n\t\t\t\t\t<integer>21</integer>\n\t\t\t\t</array>\n")
		kv(&b, 4, "TTLSInnerAuthentication", "PAP")
	}
	kv(&b, 4, "TLSMinimumVersion", "1.2")
	b.WriteString("\t\t\t\t<key>TLSTrustedServerNames</key>\n\t\t\t\t<array>\n")
	for _, name := range srv.Names {
		fmt.Fprintf(&b, "\t\t\t\t\t<string>%s</string>\n", esc(name))
	}
	b.WriteString("\t\t\t\t</array>\n\t\t\t</dict>\n")
	if tls != nil {
		kv(&b, 3, "PayloadCertificateUUID", ident)
	}
	b.WriteString("\t\t\t<key>PayloadCertificateAnchorUUID</key>\n\t\t\t<array>\n")
	fmt.Fprintf(&b, "\t\t\t\t<string>%s</string>\n\t\t\t</array>\n", root)
	b.WriteString("\t\t</dict>\n\t</array>\n")
	kv(&b, 1, "PayloadType", "Configuration")
	kv(&b, 1, "PayloadIdentifier", "net.dateo.testudo.wifi."+id)
	kv(&b, 1, "PayloadUUID", top)
	kv(&b, 1, "PayloadVersion", 1)
	kv(&b, 1, "PayloadDisplayName", "Wi-Fi "+n.SSID)
	kv(&b, 1, "PayloadDescription", desc)
	kv(&b, 1, "PayloadOrganization", "Testudo")
	kv(&b, 1, "PayloadRemovalDisallowed", false)
	b.WriteString("</dict>\n</plist>\n")
	return Profile{Name: fileName(n.SSID) + ".mobileconfig", Data: []byte(b.String())}
}

// SettingsOf is the network access settings that apply on the network's
// node (the narrowest, as network access chooses them).
func SettingsOf(st *confstore.State, n *model.WiFiNetwork) (*model.NACSettings, error) {
	node, site := "", ""
	if n.Scope.Level() == "node" {
		node = n.Scope.Target()
		if e, ok := st.Get(model.KindClusterNode, node); ok {
			site = e.(*model.ClusterNode).Site.ID
		}
	}
	p, err := nac.Compile(st, site, node)
	if err != nil {
		return nil, err
	}
	if !p.AccessEnabled() {
		return nil, errors.New("network access is not set up on the network's node")
	}
	return p.Settings, nil
}

// lastCert is the DER of the chain's last certificate: the authority (or
// the top intermediate of a public chain) the device anchors trust in.
func lastCert(chain string) []byte {
	var last []byte
	rest := []byte(chain)
	for {
		var blk *pem.Block
		blk, rest = pem.Decode(rest)
		if blk == nil {
			return last
		}
		if blk.Type == "CERTIFICATE" {
			last = blk.Bytes
		}
	}
}

// uuid is a stable UUID per network and payload, so installing a newer
// profile of the same network replaces the old one.
func uuid(id, what string) string {
	h := sha256.Sum256([]byte("testudo-wifi-profile/" + id + "/" + what))
	return format(h[:16])
}

func randomUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return format(b)
}

func format(h []byte) string {
	h[6] = h[6]&0x0f | 0x50
	h[8] = h[8]&0x3f | 0x80
	return strings.ToUpper(fmt.Sprintf("%x-%x-%x-%x-%x", h[0:4], h[4:6], h[6:8], h[8:10], h[10:16]))
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func fileName(s string) string {
	s = strings.Trim(unsafeName.ReplaceAllString(s, "-"), "-.")
	if s == "" {
		s = "wifi"
	}
	return s
}

func kv(b *strings.Builder, depth int, key string, v any) {
	ind := strings.Repeat("\t", depth)
	fmt.Fprintf(b, "%s<key>%s</key>\n", ind, esc(key))
	switch x := v.(type) {
	case bool:
		fmt.Fprintf(b, "%s<%t/>\n", ind, x)
	case int:
		fmt.Fprintf(b, "%s<integer>%d</integer>\n", ind, x)
	default:
		fmt.Fprintf(b, "%s<string>%s</string>\n", ind, esc(fmt.Sprint(x)))
	}
}

func data(b *strings.Builder, depth int, key string, v []byte) {
	ind := strings.Repeat("\t", depth)
	fmt.Fprintf(b, "%s<key>%s</key>\n%s<data>%s</data>\n", ind, esc(key), ind, base64.StdEncoding.EncodeToString(v))
}

func esc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
