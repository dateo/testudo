package engine

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/nac"
	"github.com/dateo/testudo/internal/pki"
	"github.com/dateo/testudo/internal/wifiprofile"
)

// Device onboarding (docs/decisions/0037-wifi-access-point.md W14): a
// person signs in with an account at a captive portal and gets a
// certificate for the device they use, for the portal's Enterprise Wi-Fi
// network. Testudo's network access authority signs it; the device's key
// is made here, handed out once inside the profile and kept nowhere. The
// certificate is a device_certificate object: deleting it revokes the
// certificate, and so does disabling or deleting the user.

// maxDeviceCerts is how many devices one person sets up for one network.
const maxDeviceCerts = 10

// ErrOnboard is a refusal the person at the portal may read.
type ErrOnboard struct{ Msg string }

func (e ErrOnboard) Error() string { return e.Msg }

// OnboardDevice issues a certificate for username's device for the
// Enterprise network of the portal, records it and returns it with its
// key.
func (e *Engine) OnboardDevice(ctx context.Context, portalID, username, device string) (wifiprofile.Identity, *model.WiFiNetwork, error) {
	if e.conf.store == nil {
		return wifiprofile.Identity{}, nil, errors.New("the configuration model is unavailable")
	}
	st := e.conf.store.Current()
	pe, ok := st.Get(model.KindCaptivePortal, portalID)
	if !ok || pe.(*model.CaptivePortal).Onboard.IsZero() {
		return wifiprofile.Identity{}, nil, ErrOnboard{"This network sets up no devices."}
	}
	portal := pe.(*model.CaptivePortal)
	srv, err := wifiprofile.ServerOf(st, portal.Onboard.ID)
	if err != nil {
		log.Printf("onboarding at %s: %v", portal.Name, err)
		return wifiprofile.Identity{}, nil, ErrOnboard{"Devices cannot be set up here yet. Ask the IT team."}
	}
	authority, err := e.onboardAuthority(st, srv.Settings)
	if err != nil {
		log.Printf("onboarding at %s: %v", portal.Name, err)
		return wifiprofile.Identity{}, nil, ErrOnboard{"Devices cannot be set up here yet. Ask the IT team."}
	}
	user := userNamed(st, username)
	if user == nil || user.Disabled {
		return wifiprofile.Identity{}, nil, ErrOnboard{"Your account cannot set up devices here. Ask the IT team."}
	}
	now := time.Now()
	n := 0
	for _, x := range st.List(model.KindDeviceCertificate) {
		dc := x.(*model.DeviceCertificate)
		if dc.User.ID == user.ID && dc.Network.ID == srv.Network.ID && (dc.NotAfter == nil || dc.NotAfter.After(now)) {
			n++
		}
	}
	if n >= maxDeviceCerts {
		return wifiprofile.Identity{}, nil, ErrOnboard{fmt.Sprintf("You have set up %d devices for %s already. Ask the IT team to remove one.", n, srv.Network.SSID)}
	}

	// RSA: what every phone and laptop takes in a PKCS#12.
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return wifiprofile.Identity{}, nil, err
	}
	csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: pkix.Name{CommonName: user.Username}}, key)
	if err != nil {
		return wifiprofile.Identity{}, nil, err
	}
	chainPEM, serial, err := e.ca(authority).SignRequest(csr, user.Username, srv.Network.DeviceCertValidity())
	e.Audit(user.Username, "wifi.device.issue", fmt.Sprintf(`{"portal":%q,"network":%q,"device":%q,"serial":%q}`,
		portal.Name, srv.Network.SSID, device, pki.NormalizeSerial(serial)), err)
	if err != nil {
		return wifiprofile.Identity{}, nil, err
	}
	certs := parseChain(chainPEM)
	if len(certs) == 0 {
		return wifiprofile.Identity{}, nil, errors.New("the authority returned no certificate")
	}
	na := certs[0].NotAfter.UTC()
	dc := &model.DeviceCertificate{Meta: model.Meta{ID: confstore.NewID(), Scope: model.ScopeGlobal,
		Name:   deviceCertName(user.Username, serial),
		Labels: map[string]string{"portal": portal.Name}},
		User: model.Ref[model.User]{ID: user.ID}, Network: model.Ref[model.WiFiNetwork]{ID: srv.Network.ID},
		Portal: model.Ref[model.CaptivePortal]{ID: portal.ID}, Device: clip(device, 64),
		Serial: pki.NormalizeSerial(serial), NotAfter: &na}
	raw, _ := json.Marshal(dc)
	if err := e.systemChange(ctx, "onboarding: a device of "+user.Username+" for "+srv.Network.SSID,
		[]confstore.Op{{Type: confstore.OpCreate, Kind: model.KindDeviceCertificate, ID: dc.ID, Object: raw}}); err != nil {
		// Not recorded: the certificate must not work.
		_ = e.ca(authority).Revoke(serial, "not recorded")
		return wifiprofile.Identity{}, nil, err
	}
	return wifiprofile.Identity{Username: user.Username, Key: key, Cert: certs[0], CAs: certs[1:]}, srv.Network, nil
}

// onboardAuthority is Testudo's authority the network's access settings
// trust for client certificates, with EAP-TLS on: what a device
// certificate needs to sign in.
func (e *Engine) onboardAuthority(st *confstore.State, s *model.NACSettings) (string, error) {
	if !s.EAPTLS {
		return "", errors.New("EAP-TLS is off in network access")
	}
	for _, ref := range s.TrustedCAs {
		if o, ok := st.Get(model.KindCertificateAuthority, ref.ID); ok {
			if ca := o.(*model.CertificateAuthority); ca.Source == "testudo" {
				name := ca.Authority
				if name == "" {
					name = "nac"
				}
				return name, nil
			}
		}
	}
	return "", errors.New("network access trusts none of Testudo's authorities for client certificates")
}

func userNamed(st *confstore.State, name string) *model.User {
	for _, x := range st.List(model.KindUser) {
		if u := x.(*model.User); strings.EqualFold(u.Username, name) {
			return u
		}
	}
	return nil
}

func parseChain(chainPEM []byte) []*x509.Certificate {
	var out []*x509.Certificate
	rest := chainPEM
	for {
		var b *pem.Block
		b, rest = pem.Decode(rest)
		if b == nil {
			return out
		}
		if c, err := x509.ParseCertificate(b.Bytes); err == nil {
			out = append(out, c)
		}
	}
}

func deviceCertName(user, serial string) string {
	s := pki.NormalizeSerial(serial)
	if len(s) > 8 {
		s = s[:8]
	}
	name := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, user)
	return clip(name, 50) + "-" + s
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// deviceCertsChanged revokes the certificates of deleted device
// certificates, and removes those of users who are disabled or gone. Only
// the node that may make shared secrets does it: revocations are in the
// replicated secret store.
func (e *Engine) deviceCertsChanged(ctx context.Context, ev confstore.Event) {
	leader := e.mayMakeSecrets()
	users := false
	// An event names the changes; the record holds what was deleted.
	var rec *confstore.Record
	for _, c := range ev.Changes {
		switch {
		case c.Kind == model.KindDeviceCertificate && c.Type == confstore.OpDelete:
			if rec == nil {
				r, err := e.conf.store.RecordAt(ev.Index)
				if err != nil {
					log.Printf("onboarding: change %d: %v", ev.Index, err)
					return
				}
				rec = &r
			}
			dc := deletedDeviceCert(rec, c.ID)
			if dc == nil {
				log.Printf("onboarding: change %d does not hold device certificate %s", ev.Index, c.Name)
				continue
			}
			if leader {
				e.revokeDeviceCert(ctx, dc, "removed")
			}
			// Every member drops its own sessions on the certificate: a
			// revocation stops the next sign-in, not one in progress.
			go e.dropDeviceSessions(ctx, dc.Serial, !leader)
		case c.Kind == model.KindUser:
			users = true
		}
	}
	if users && leader {
		go e.dropDeviceCertsOfGoneUsers(ctx)
	}
}

// deletedDeviceCert is the device certificate id as a record deleted it.
func deletedDeviceCert(rec *confstore.Record, id string) *model.DeviceCertificate {
	for _, c := range rec.Changes {
		if c.Kind != model.KindDeviceCertificate || c.ID != id || c.Type != confstore.OpDelete {
			continue
		}
		var dc model.DeviceCertificate
		if json.Unmarshal(c.Before, &dc) == nil && dc.Serial != "" {
			return &dc
		}
	}
	return nil
}

// dropDeviceSessions disconnects this node's network access sessions that
// signed in with the certificate serial (a device certificate, or any
// certificate of Testudo's authority that was revoked). A member that did not revoke it
// waits a moment for the revocation to arrive, so the device does not
// sign in again at once.
func (e *Engine) dropDeviceSessions(ctx context.Context, serial string, wait bool) {
	if wait {
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
	s := pki.NormalizeSerial(serial)
	own := map[string]bool{}
	var learnt []string
	for _, ns := range e.NACSessions() {
		if ns.Request.MAC == "" || pki.NormalizeSerial(ns.Request.Cert.Serial) != s {
			continue
		}
		mac := nac.NormalizeMAC(ns.Request.MAC)
		if ns.From != "" {
			learnt = append(learnt, mac)
			continue
		}
		own[mac] = true
		if _, err := e.NACChange(ctx, ns.Request.MAC, nac.CoADisconnect, "system", "its certificate was revoked"); err != nil {
			log.Printf("onboarding: disconnecting %s: %v", ns.Request.MAC, err)
		}
	}
	// A device that signed in on another member may have roamed here with
	// fast roaming, without a session here (ADR 0039, R7).
	for _, mac := range learnt {
		if !own[mac] {
			own[mac] = true
			e.disconnectRoamed(ctx, mac, "its certificate was revoked")
		}
	}
}

func (e *Engine) revokeDeviceCert(ctx context.Context, dc *model.DeviceCertificate, reason string) {
	authority := e.nacAuthorityName()
	if s := e.conf.store; s != nil {
		if st := s.Current(); st != nil {
			if ne, ok := st.Get(model.KindWiFiNetwork, dc.Network.ID); ok {
				if set, err := wifiprofile.SettingsOf(st, ne.(*model.WiFiNetwork)); err == nil {
					if a, err := e.onboardAuthority(st, set); err == nil {
						authority = a
					}
				}
			}
		}
	}
	if r, _ := e.ca(authority).IsRevoked(dc.Serial); r {
		return
	}
	err := e.ca(authority).Revoke(dc.Serial, reason)
	e.Audit("system", "wifi.device.revoke", fmt.Sprintf(`{"name":%q,"serial":%q,"reason":%q}`, dc.Name, dc.Serial, reason), err)
	if err == nil && e.nac.stage != nil && e.conf.store != nil {
		if err := e.nac.stage.Refresh(ctx, e.conf.store.Current()); err != nil {
			log.Printf("network access: %v", err)
		}
	}
}

// dropDeviceCertsOfGoneUsers removes the device certificates of users who
// are disabled or deleted; their removal revokes them.
func (e *Engine) dropDeviceCertsOfGoneUsers(ctx context.Context) {
	if e.conf.store == nil || !e.mayMakeSecrets() {
		return
	}
	st := e.conf.store.Current()
	var ops []confstore.Op
	for _, x := range st.List(model.KindDeviceCertificate) {
		dc := x.(*model.DeviceCertificate)
		if deviceUserGone(st, dc) {
			ops = append(ops, confstore.Op{Type: confstore.OpDelete, Kind: model.KindDeviceCertificate, ID: dc.ID, IfMatch: dc.Version})
		}
	}
	if len(ops) == 0 {
		return
	}
	if err := e.systemChange(ctx, "onboarding: device certificates of disabled or deleted users", ops); err != nil {
		log.Printf("onboarding: %v", err)
	}
}

func deviceUserGone(st *confstore.State, dc *model.DeviceCertificate) bool {
	u, ok := st.Get(model.KindUser, dc.User.ID)
	return !ok || u.(*model.User).Disabled
}

// deviceCertRefused refuses a device certificate whose user is disabled
// or gone during the handshake, at once and on every member, before its
// removal and revocation have gone round.
func deviceCertRefused(st *confstore.State, serial string) string {
	if st == nil || serial == "" {
		return ""
	}
	s := pki.NormalizeSerial(serial)
	for _, x := range st.List(model.KindDeviceCertificate) {
		if dc := x.(*model.DeviceCertificate); dc.Serial == s && deviceUserGone(st, dc) {
			return "the device certificate's user is disabled or deleted"
		}
	}
	return ""
}
