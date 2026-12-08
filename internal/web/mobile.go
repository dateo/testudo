package web

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/posture"
	"github.com/dateo/testudo/internal/storage"
)

// Paired phones (ADR 0042, docs/decisions/0042-ios-app.md).
//
// Pairing: a signed-in console session asks for a pairing code (POST
// /api/v1/me/devices/pair) and shows it as a QR code with the server's
// address and the SHA-256 pins of its TLS certificate chain. The app reads
// it, makes a key in the phone's Secure Enclave and claims the code with
// the public half (POST /api/v1/mobile/pair). That makes a mobile_device
// object for the user who asked, acting as them. The code is good once,
// for five minutes, on every member (it is kept in the replicated secret
// store). The human proved who they are at the console's sign-in; the
// phone proves it is the paired phone with its key from then on.
//
// Tokens: the app signs "testudo-mobile-token\n<device id>\n<unix time>"
// with its key (ECDSA P-256, SHA-256, ASN.1) and gets a device token
// (POST /api/v1/mobile/token) for fifteen minutes, sent as
// "Authorization: Bearer tmd_…". It is a session of the replicated store,
// tied to the device: good as a bearer token only, and over as soon as the
// device is disabled or deleted. A copied token is worth minutes.

const (
	mobilePairEntry   = "mobile-pair-"
	mobileLoginEntry  = "mobile-login-"
	mobileTokenPrefix = "tmd_"
	mobilePairTTL     = 5 * time.Minute
	mobileTokenTTL    = 15 * time.Minute
	mobileClockSkew   = 2 * time.Minute
	mobileSignContext = "testudo-mobile-token"
	mobileDecideCtx   = "testudo-mobile-decision"
)

// mobilePairDoc is a waiting pairing code, by the hash of the code.
type mobilePairDoc struct {
	User    string         `json:"user"`
	UserID  string         `json:"user_id"`
	Login   identity.Login `json:"login"`
	Expires time.Time      `json:"expires"`
}

// mobileLoginDoc is what a paired device acts as: the login of the session
// that paired it, worked out against the model at every token.
type mobileLoginDoc struct {
	User  string         `json:"user"`
	Login identity.Login `json:"login"`
}

// mobileReplays remembers the signatures this member took, so one cannot
// be used twice while its time is good.
type mobileReplays struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func (m *mobileReplays) first(key string, now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seen == nil {
		m.seen = map[string]time.Time{}
	}
	for k, t := range m.seen {
		if now.Sub(t) > 2*mobileClockSkew {
			delete(m.seen, k)
		}
	}
	if _, dup := m.seen[key]; dup {
		return false
	}
	m.seen[key] = now
	return true
}

func pairKey(code string) string {
	sum := sha256.Sum256([]byte(code))
	return mobilePairEntry + hex.EncodeToString(sum[:16]) // entry names are short
}

// MobileTokenMessage is what a device signs for a token.
func MobileTokenMessage(deviceID string, unix int64) []byte {
	return []byte(mobileSignContext + "\n" + deviceID + "\n" + strconv.FormatInt(unix, 10))
}

// MobileDecisionMessage is what a device signs to approve or deny a
// pending grant: the grant and the decision are part of it, so a signature
// decides that one request that one way, once.
func MobileDecisionMessage(deviceID, grantID, decision string, unix int64) []byte {
	return []byte(mobileDecideCtx + "\n" + deviceID + "\n" + grantID + "\n" + decision + "\n" + strconv.FormatInt(unix, 10))
}

// tlsPins are the SHA-256 of the SubjectPublicKeyInfo of each certificate
// the console serves, base64: the app trusts a chain holding one of them.
func (s *Server) tlsPins() ([]string, error) {
	if !s.TLS.Enabled() {
		return nil, fmt.Errorf("the console does not serve HTTPS: a phone pairs only over HTTPS")
	}
	certFile, _, err := s.TLS.resolve()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(certFile)
	if err != nil {
		return nil, err
	}
	var pins []string
	for {
		var blk *pem.Block
		blk, b = pem.Decode(b)
		if blk == nil {
			break
		}
		if blk.Type != "CERTIFICATE" {
			continue
		}
		c, err := x509.ParseCertificate(blk.Bytes)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(c.RawSubjectPublicKeyInfo)
		pins = append(pins, base64.StdEncoding.EncodeToString(sum[:]))
	}
	if len(pins) == 0 {
		return nil, fmt.Errorf("no certificate in %s", certFile)
	}
	return pins, nil
}

// handleMobilePairStart makes a pairing code for the caller.
func (s *Server) handleMobilePairStart(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	switch {
	case rec == nil || rec.login == nil || rec.device != "":
		// An API token or a phone has no person behind it to pair for.
		http.Error(w, "pair a phone from a signed-in console session", http.StatusConflict)
		return
	case rec.principal.BreakGlass:
		http.Error(w, "a break-glass sign-in cannot pair a phone", http.StatusForbidden)
		return
	}
	u := identity.UserFor(s.modelState(), *rec.login)
	if u == nil {
		http.Error(w, "you have no user object in the model: ask an administrator to make one, then pair the phone", http.StatusConflict)
		return
	}
	pins, err := s.tlsPins()
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	code := newSessionID()
	exp := time.Now().Add(mobilePairTTL)
	if err := s.shared.put(pairKey(code), mobilePairDoc{User: rec.user, UserID: u.ID, Login: *rec.login, Expires: exp}); err != nil {
		writeErr(w, err)
		return
	}
	server := "https://" + r.Host
	q := url.Values{"server": {server}, "code": {code}}
	for _, p := range pins {
		q.Add("pin", p)
	}
	s.Engine.Audit(rec.user, "mobile_pair_code", `{}`, nil)
	writeJSONStatus(w, http.StatusCreated, map[string]any{
		"code": code, "server": server, "pins": pins, "expires_at": exp.UTC().Format(time.RFC3339),
		// What the console shows as a QR code.
		"uri": "testudo://pair?" + q.Encode(),
	})
}

// handleMobilePair is the app claiming a code with its device key.
func (s *Server) handleMobilePair(w http.ResponseWriter, r *http.Request) {
	from := clientIP(r)
	if !s.loginAllowed(from) {
		http.Error(w, "too many attempts; wait a few minutes", http.StatusTooManyRequests)
		return
	}
	var in struct {
		Code      string `json:"code"`
		Name      string `json:"name"`
		Platform  string `json:"platform"`
		PublicKey string `json:"public_key"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if _, err := model.ParseDeviceKey(in.PublicKey); err != nil {
		http.Error(w, "public_key: expected an EC P-256 public key as base64 of its SubjectPublicKeyInfo", http.StatusBadRequest)
		return
	}
	var doc mobilePairDoc
	key := pairKey(in.Code)
	if in.Code == "" || !s.shared.get(key, &doc) || time.Now().After(doc.Expires) {
		s.loginFailed(from)
		http.Error(w, "no such pairing code: a code is good once, for five minutes", http.StatusNotFound)
		return
	}
	// Good once, whatever happens next.
	s.shared.del(key)
	apply := s.Engine.ConfigApply()
	if apply == nil {
		http.Error(w, "the configuration model is not running", http.StatusServiceUnavailable)
		return
	}
	name := in.Name
	if name == "" {
		name = doc.User + "-phone"
	}
	dev := &model.MobileDevice{Meta: model.Meta{ID: confstore.NewID(), Name: name}, User: model.Ref[model.User]{ID: doc.UserID},
		Platform: in.Platform, PublicKey: in.PublicKey}
	js, _ := json.Marshal(dev)
	// A device changes nothing that runs: confirmed right away, as a wall
	// display is. The user who asked for the code is the actor.
	p, err := apply.Apply(r.Context(), doc.User, "Mobile device "+name, []confstore.Op{{Type: confstore.OpCreate, Kind: model.KindMobileDevice, ID: dev.ID, Object: js}})
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if err := confirmOwn(apply, doc.User, p); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.shared.put(mobileLoginEntry+dev.ID, mobileLoginDoc{User: doc.User, Login: doc.Login}); err != nil {
		writeErr(w, err)
		return
	}
	s.Engine.Audit(doc.User, "mobile_paired", fmt.Sprintf(`{"device":%q,"name":%q,"platform":%q}`, dev.ID, name, in.Platform), nil)
	writeJSONStatus(w, http.StatusCreated, map[string]any{"device_id": dev.ID, "user": doc.User})
}

// confirmOwn confirms the change just applied, when it waits: a device
// changes nothing that runs, and is usually committed directly.
func confirmOwn(apply *confapply.Engine, actor string, p confapply.Pending) error {
	if p.Direct {
		return nil
	}
	if err := apply.ConfirmIndex(actor, p.Index); err != nil && !errors.Is(err, confapply.ErrNothingPending) {
		return err
	}
	return nil
}

// mobileDevice is the device of the model, if it may act now.
func (s *Server) mobileDevice(id string) (*model.MobileDevice, bool) {
	st := s.modelState()
	if st == nil {
		return nil, false
	}
	obj, ok := st.Get(model.KindMobileDevice, id)
	if !ok {
		return nil, false
	}
	d := obj.(*model.MobileDevice)
	return d, !d.Disabled
}

// handleMobileToken gives a paired device a token for its signed time.
func (s *Server) handleMobileToken(w http.ResponseWriter, r *http.Request) {
	from := clientIP(r)
	if !s.loginAllowed(from) {
		http.Error(w, "too many attempts; wait a few minutes", http.StatusTooManyRequests)
		return
	}
	var in struct {
		Device    string `json:"device_id"`
		Time      int64  `json:"time"`
		Signature string `json:"signature"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	refuse := func(msg string) {
		s.loginFailed(from)
		http.Error(w, msg, http.StatusUnauthorized)
	}
	dev, ok := s.mobileDevice(in.Device)
	if !ok {
		refuse("no such device, or it is disabled: pair the phone again")
		return
	}
	now := time.Now()
	if d := now.Sub(time.Unix(in.Time, 0)); d > mobileClockSkew || d < -mobileClockSkew {
		refuse("the phone's clock is off by more than two minutes")
		return
	}
	pub, err := model.ParseDeviceKey(dev.PublicKey)
	sig, err2 := base64.StdEncoding.DecodeString(in.Signature)
	if err != nil || err2 != nil {
		refuse("bad signature")
		return
	}
	sum := sha256.Sum256(MobileTokenMessage(dev.ID, in.Time))
	if !ecdsa.VerifyASN1(pub, sum[:], sig) {
		refuse("bad signature")
		return
	}
	if !s.mobileReplay.first(dev.ID+"|"+in.Signature, now) {
		refuse("this signature was used already")
		return
	}
	var ld mobileLoginDoc
	if !s.shared.get(mobileLoginEntry+dev.ID, &ld) {
		refuse("the device's pairing is gone: pair the phone again")
		return
	}
	st := s.modelState()
	// The device acts as the user it was paired for, while that user is
	// who the login is.
	if u := identity.UserFor(st, ld.Login); u == nil || u.ID != dev.User.ID {
		refuse("the device's user is gone")
		return
	}
	p, err := identity.Resolve(st, ld.Login)
	if err != nil || !consoleAccess(p) {
		refuse("the device's user may not sign in")
		return
	}
	login := ld.Login
	rec := &sessionRecord{user: p.Name, role: p.LegacyRole(), principal: p, login: &login, expiresAt: now.Add(mobileTokenTTL), device: dev.ID}
	if st != nil {
		rec.index = st.Index()
	}
	sid := newSessionID()
	if err := s.saveSession(sid, rec); err != nil {
		writeErr(w, err)
		return
	}
	writeJSONResp(w, map[string]any{"token": mobileTokenPrefix + sid, "expires_at": rec.expiresAt.UTC().Format(time.RFC3339),
		"user": p.Name, "permissions": p.Permissions})
}

// deviceSession is the session of a device token, while the token is
// good and its device may act.
func (s *Server) deviceSession(sid string) *sessionRecord {
	rec := s.loadSession(sid)
	if rec == nil || rec.device == "" || time.Now().After(rec.expiresAt) {
		return nil
	}
	if _, ok := s.mobileDevice(rec.device); !ok {
		s.endSession(sid)
		return nil
	}
	if !s.current(sid, rec) {
		return nil
	}
	return rec
}

// myUser is the caller's user object, if there is one.
func (s *Server) myUser(rec *sessionRecord) *model.User {
	if rec == nil || rec.login == nil {
		return nil
	}
	return identity.UserFor(s.modelState(), *rec.login)
}

type mobileDeviceView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
	Disabled bool   `json:"disabled,omitempty"`
	Current  bool   `json:"current,omitempty"`
}

// myDevices are the caller's paired phones.
func (s *Server) myDevices(rec *sessionRecord) []mobileDeviceView {
	out := []mobileDeviceView{}
	u := s.myUser(rec)
	st := s.modelState()
	if u == nil || st == nil {
		return out
	}
	for _, obj := range st.List(model.KindMobileDevice) {
		d := obj.(*model.MobileDevice)
		if d.User.ID == u.ID {
			out = append(out, mobileDeviceView{ID: d.ID, Name: d.Name, Platform: d.Platform, Disabled: d.Disabled, Current: d.ID == rec.device})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Server) handleMyDevices(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	writeJSONResp(w, s.myDevices(rec))
}

// handleMyDeviceDelete unpairs one of the caller's phones.
func (s *Server) handleMyDeviceDelete(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	id := r.PathValue("id")
	u := s.myUser(rec)
	st := s.modelState()
	if u == nil || st == nil {
		http.Error(w, "no such device of yours", http.StatusNotFound)
		return
	}
	obj, ok := st.Get(model.KindMobileDevice, id)
	if !ok || obj.(*model.MobileDevice).User.ID != u.ID {
		http.Error(w, "no such device of yours", http.StatusNotFound)
		return
	}
	apply := s.Engine.ConfigApply()
	if apply == nil {
		http.Error(w, "the configuration model is not running", http.StatusServiceUnavailable)
		return
	}
	// The phone's own VPN peer goes with it, in the same change.
	ops := append(devicePeerOps(st, id), confstore.Op{Type: confstore.OpDelete, Kind: model.KindMobileDevice, ID: id, IfMatch: obj.GetMeta().Version})
	p, err := apply.Apply(r.Context(), rec.user, "Unpair "+obj.GetMeta().Name, ops)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if err := confirmOwn(apply, rec.user, p); err != nil {
		writeErr(w, err)
		return
	}
	s.shared.del(mobileLoginEntry + id)
	s.forgetPush(id)
	posture.Forget(s.Engine.LocalSecrets(), id)
	s.dropSessions(func(x *sessionRecord) bool { return x.device == id })
	w.WriteHeader(http.StatusNoContent)
}

// handleMeV1 is the caller: who they are, what they may do, their phones
// and their grants (ADR 0042).
func (s *Server) handleMeV1(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	out := map[string]any{
		"name": rec.user, "source": rec.principal.Source, "permissions": rec.principal.Permissions,
		"can_request": rec.role.AtLeast(auth.RoleOperator), "can_approve": rec.role.CanApprove(),
		"device": rec.device, "devices": s.myDevices(rec), "expires_at": rec.expiresAt.UTC().Format(time.RFC3339),
		"push_available": s.pushAvailable(), "vpn_available": s.mobileVPNAvailable(),
	}
	if rec.device != "" {
		out["push_registered"] = s.pushRegistered(rec.device)
		if st := s.modelState(); st != nil {
			out["vpn_registered"] = devicePeer(st, rec.device) != nil
		}
	}
	if u := s.myUser(rec); u != nil {
		out["user_id"] = u.ID
	}
	if m := s.accessManager(); m != nil {
		out["grants"] = s.myGrants(r, m)
	}
	writeJSONResp(w, out)
}

// grantView is a grant with what the caller can do with it now. A grant
// that waits for another one (ADR 0045) says why and for what, and has no
// start or end yet: its time starts when it comes into force.
type grantView struct {
	storage.PAMGrant
	Resource string `json:"resource_name"`
	Waiting  bool   `json:"waiting,omitempty"`
	// WaitReason says why it waits; WaitsFor is the grant in its way
	// and WaitsForResource that grant's resource.
	WaitReason       string     `json:"wait_reason,omitempty"`
	WaitsFor         string     `json:"waits_for,omitempty"`
	WaitsForResource string     `json:"waits_for_resource,omitempty"`
	StartsAt         *time.Time `json:"starts_at,omitempty"`
	EndsAt           *time.Time `json:"ends_at,omitempty"`
	LaunchURL        string     `json:"launch_url,omitempty"`
}

// myGrants are the caller's own grants, newest first.
func (s *Server) myGrants(r *http.Request, m *pam.Manager) []grantView {
	out := []grantView{}
	ov, err := m.Overview(r.Context())
	if err != nil {
		return out
	}
	subj := s.subjectFrom(r)
	names := map[string]string{}
	for _, res := range ov.Resources {
		names[res.ID] = res.Name
	}
	waiting := m.Waiting(ov.Grants)
	byID := map[string]storage.PAMGrant{}
	for _, g := range ov.Grants {
		byID[g.ID] = g
	}
	for _, g := range ov.Grants {
		if g.User != subj.Name {
			continue
		}
		v := grantView{PAMGrant: g, Resource: names[g.ResourceID]}
		if w, ok := waiting[g.ID]; ok {
			other := names[byID[w.For].ResourceID]
			v.Waiting, v.WaitsFor, v.WaitsForResource = true, w.For, other
			v.WaitReason = fmt.Sprintf("Waits while %s is in force: %s lets you hold one of them at a time. Its time starts when it comes into force.", other, w.Policy)
		}
		if !g.StartsAt.IsZero() {
			start, ends := g.StartsAt.UTC(), g.EndsAt.UTC()
			v.StartsAt, v.EndsAt = &start, &ends
		}
		// Recorded flows and the capture are the approvers' business.
		v.PeerIPs, v.CaptureID, v.BrokerRef = nil, "", ""
		if g.State == pam.StateActive && !v.Waiting {
			v.LaunchURL = m.LaunchURL(g)
		}
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].RequestedAt.After(out[j].RequestedAt) })
	return out
}

func (s *Server) handleAccessRequestable(w http.ResponseWriter, r *http.Request) {
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	list := m.Requestable(s.subjectFrom(r))
	if list == nil {
		list = []pam.Requestable{}
	}
	writeJSONResp(w, list)
}

func (s *Server) handleAccessMyGrants(w http.ResponseWriter, r *http.Request) {
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	writeJSONResp(w, s.myGrants(r, m))
}

func (s *Server) handleAccessRequestV1(w http.ResponseWriter, r *http.Request) {
	s.handlePAMRequest(w, r)
}

func (s *Server) handleAccessRevokeV1(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Reason string `json:"reason"`
	}
	if r.ContentLength != 0 && !readJSON(w, r, &b) {
		return
	}
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	g, err := m.Revoke(r.Context(), s.subjectFrom(r), r.PathValue("id"), b.Reason)
	if err != nil {
		writePAMErr(w, err)
		return
	}
	writeGrant(w, g)
}

// approvalView is a pending request as an approver's phone shows it.
type approvalView struct {
	ID            string    `json:"id"`
	User          string    `json:"user"`
	ResourceID    string    `json:"resource_id"`
	Resource      string    `json:"resource_name"`
	Justification string    `json:"justification"`
	Ticket        string    `json:"ticket,omitempty"`
	TTL           int64     `json:"ttl_sec"`
	RequestedAt   time.Time `json:"requested_at"`
}

// handleAccessApprovals lists the pending requests the caller may decide,
// oldest first, never their own; empty for a caller who cannot approve.
func (s *Server) handleAccessApprovals(w http.ResponseWriter, r *http.Request) {
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	out, err := decidable(r.Context(), m, s.subjectFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSONResp(w, out)
}

// handleAccessDecide approves or denies a pending grant from a paired
// phone. A token alone is not enough: the device key signs the grant and
// the decision (after Face ID on the phone), so a copied token cannot
// approve anything. The access log names the device.
func (s *Server) handleAccessDecide(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil || rec.device == "" {
		http.Error(w, "decisions here come from a paired phone; approve in the console's Access tab", http.StatusForbidden)
		return
	}
	var in struct {
		Decision  string `json:"decision"`
		Reason    string `json:"reason"`
		Time      int64  `json:"time"`
		Signature string `json:"signature"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Decision != "approve" && in.Decision != "deny" {
		http.Error(w, "decision must be approve or deny", http.StatusBadRequest)
		return
	}
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	dev, ok := s.mobileDevice(rec.device)
	if !ok {
		http.Error(w, "no such device, or it is disabled", http.StatusUnauthorized)
		return
	}
	now := time.Now()
	if d := now.Sub(time.Unix(in.Time, 0)); d > mobileClockSkew || d < -mobileClockSkew {
		http.Error(w, "the phone's clock is off by more than two minutes", http.StatusForbidden)
		return
	}
	id := r.PathValue("id")
	pub, err := model.ParseDeviceKey(dev.PublicKey)
	sig, err2 := base64.StdEncoding.DecodeString(in.Signature)
	sum := sha256.Sum256(MobileDecisionMessage(dev.ID, id, in.Decision, in.Time))
	if err != nil || err2 != nil || !ecdsa.VerifyASN1(pub, sum[:], sig) {
		http.Error(w, "bad signature", http.StatusForbidden)
		return
	}
	if !s.mobileReplay.first(dev.ID+"|"+in.Signature, now) {
		http.Error(w, "this signature was used already", http.StatusForbidden)
		return
	}
	subj := s.subjectFrom(r)
	subj.Device = dev.ID
	var g storage.PAMGrant
	if in.Decision == "approve" {
		g, err = m.Approve(r.Context(), subj, id)
	} else {
		g, err = m.Deny(r.Context(), subj, id, in.Reason)
	}
	if err != nil {
		writePAMErr(w, err)
		return
	}
	writeGrant(w, g)
}

// Push registration (ADR 0042, M2). A phone gives the node its APNs token;
// the token is kept in the node's secret store (replicated to the other
// members), never in the model, the logs or SQLite. The node's push sender
// gives dateo's relay only the token and "something new".

const mobilePushEntry = "mobile-push-" // + device ID

// mobilePushDoc is what the secret store keeps for a phone.
type mobilePushDoc struct {
	Token       string    `json:"apns_token"`
	Environment string    `json:"environment"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// pushAvailable says whether this node lets phones register for push.
func (s *Server) pushAvailable() bool {
	return s.Engine != nil && s.Engine.LocalSecrets() != nil && s.Engine.Settings().Snapshot().MobilePushEnabled
}

func (s *Server) pushRegistered(device string) bool {
	sec := s.Engine.LocalSecrets()
	return sec != nil && sec.Has(mobilePushEntry+device)
}

// forgetPush drops a phone's push registration, if it had one.
func (s *Server) forgetPush(device string) {
	if sec := s.Engine.LocalSecrets(); sec != nil && sec.Has(mobilePushEntry+device) {
		if err := sec.Delete(mobilePushEntry + device); err != nil {
			log.Printf("mobile: dropping the push registration of %s: %v", device, err)
		}
	}
}

// validAPNsToken: APNs device tokens are hex, 32 bytes today; Apple says
// not to rely on the length, so up to 100 bytes are taken.
func validAPNsToken(t string) bool {
	if len(t) < 16 || len(t) > 200 || len(t)%2 != 0 {
		return false
	}
	_, err := hex.DecodeString(t)
	return err == nil
}

// handleMyPushPut registers the calling phone for push notices.
func (s *Server) handleMyPushPut(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	var in struct {
		Token       string `json:"apns_token"`
		Environment string `json:"environment"`
	}
	// readJSON takes POST only; this is a PUT.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	in.Token = strings.ToLower(strings.TrimSpace(in.Token))
	if !validAPNsToken(in.Token) {
		http.Error(w, "apns_token must be the device token in hex", http.StatusBadRequest)
		return
	}
	if in.Environment != "sandbox" && in.Environment != "production" {
		http.Error(w, "environment must be sandbox or production", http.StatusBadRequest)
		return
	}
	if !s.pushAvailable() {
		http.Error(w, "push is off on this node; the app shows what is new when it opens", http.StatusConflict)
		return
	}
	b, _ := json.Marshal(mobilePushDoc{Token: in.Token, Environment: in.Environment, UpdatedAt: time.Now().UTC()})
	if err := s.Engine.LocalSecrets().Put(mobilePushEntry+rec.device, b); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleMyPushDelete ends the calling phone's push registration; it works
// with push off too, so a phone can always clean up.
func (s *Server) handleMyPushDelete(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	s.forgetPush(rec.device)
	w.WriteHeader(http.StatusNoContent)
}
