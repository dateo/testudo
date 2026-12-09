package web

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/model/schema"
	"github.com/dateo/testudo/internal/storage"
)

// mobileServer is a console with HTTPS, a role and the user alice.
func mobileServer(t *testing.T) (*Server, *model.User) {
	t.Helper()
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "testudo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	cfg := config.Default()
	cfg.StorageDir = dir
	eng := engine.New(cfg, db, config.NewSettingsStore(filepath.Join(dir, "settings.json")), nil)
	if eng.ConfigStore() == nil {
		t.Skip("the model store did not open")
	}
	s := New(eng, "127.0.0.1:0")
	if err := s.buildMux(); err != nil {
		t.Fatal(err)
	}
	s.TLS = TLSConfig{Auto: true, Dir: t.TempDir()}
	st := s.Engine.ConfigStore()
	ctx := context.Background()
	role, err := st.Create(ctx, "test", &model.Role{Meta: model.Meta{Name: "readers"}, Permissions: []string{"access:read"}})
	if err != nil {
		t.Fatal(err)
	}
	u, err := st.Create(ctx, "test", &model.User{Meta: model.Meta{Name: "alice"}, Username: "alice", Source: "local",
		Roles: []model.Ref[model.Role]{{ID: role.GetMeta().ID}}})
	if err != nil {
		t.Fatal(err)
	}
	return s, u.(*model.User)
}

// aliceSession is a cookie session of alice, as her sign-in makes it.
func aliceSession(t *testing.T, s *Server, method, path string, body any) *http.Request {
	t.Helper()
	login := identity.Login{Source: "local", Username: "alice"}
	p, err := identity.Resolve(s.modelState(), login)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.beginSession(w, &sessionRecord{user: p.Name, role: p.LegacyRole(), principal: p, login: &login, expiresAt: time.Now().Add(time.Hour)})
	r := jsonReq(method, path, body)
	for _, c := range w.Result().Cookies() {
		r.AddCookie(c)
	}
	r.Header.Set("Origin", "http://"+r.Host)
	return r
}

func jsonReq(method, path string, body any) *http.Request {
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(b))
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	return r
}

func do(t *testing.T, s *Server, r *http.Request, out any) int {
	t.Helper()
	w := httptest.NewRecorder()
	s.mux.ServeHTTP(w, r)
	if w.Code >= 300 {
		t.Logf("%s %s: %d %s", r.Method, r.URL.Path, w.Code, strings.TrimSpace(w.Body.String()))
	}
	if out != nil && w.Code < 300 {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatalf("%s %s: %v: %s", r.Method, r.URL.Path, err, w.Body)
		}
	}
	return w.Code
}

type phone struct {
	key *ecdsa.PrivateKey
	id  string
}

func (p *phone) pub(t *testing.T) string {
	der, err := x509.MarshalPKIXPublicKey(&p.key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(der)
}

func (p *phone) sign(t *testing.T, at time.Time) map[string]any {
	sum := sha256.Sum256(MobileTokenMessage(p.id, at.Unix()))
	sig, err := ecdsa.SignASN1(rand.Reader, p.key, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{"device_id": p.id, "time": at.Unix(), "signature": base64.StdEncoding.EncodeToString(sig)}
}

func bearer(method, path, tok string) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	return r
}

// TestMobilePairing: a signed-in user makes a code, a phone claims it once
// with its key, gets tokens for signatures of that key, reaches the app's
// routes and nothing else, and is signed out when it is disabled or
// unpaired (ADR 0042).
func TestMobilePairing(t *testing.T) {
	s, alice := mobileServer(t)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ph := &phone{key: key}

	var code struct {
		Code, Server, URI string
		Pins              []string
	}
	if c := do(t, s, aliceSession(t, s, "POST", "/api/v1/me/devices/pair", map[string]any{}), &code); c != 201 {
		t.Fatalf("pair code: %d", c)
	}
	if code.Code == "" || len(code.Pins) == 0 || !strings.HasPrefix(code.URI, "testudo://pair?") || !strings.Contains(code.URI, "pin=") {
		t.Fatalf("pair code: %+v", code)
	}

	// A wrong key or code pairs nothing.
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": code.Code, "platform": "ios", "public_key": "bm90IGEga2V5"}), nil); c != 400 {
		t.Fatalf("bad key: %d", c)
	}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": "nope", "platform": "ios", "public_key": ph.pub(t)}), nil); c != 404 {
		t.Fatalf("bad code: %d", c)
	}
	var paired struct {
		DeviceID string `json:"device_id"`
		User     string
	}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": code.Code, "name": "alice-iphone", "platform": "ios", "public_key": ph.pub(t)}), &paired); c != 201 {
		t.Fatalf("pair: %d", c)
	}
	ph.id = paired.DeviceID
	obj, ok := s.modelState().Get(model.KindMobileDevice, ph.id)
	if !ok || obj.(*model.MobileDevice).User.ID != alice.ID {
		t.Fatalf("the device object: %+v", obj)
	}
	// The same phone again (it gave up waiting) gets the same device;
	// another key gets nothing, and the code stays this phone's.
	var again struct {
		DeviceID string `json:"device_id"`
		User     string
	}
	for i := 0; i < loginMaxFailures+1; i++ { // a retry is no failed attempt
		if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": code.Code, "platform": "ios", "public_key": ph.pub(t)}), &again); c != 201 || again != paired {
			t.Fatalf("the same phone again: %d %+v", c, again)
		}
	}
	thief, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": code.Code, "platform": "ios", "public_key": (&phone{key: thief}).pub(t)}), nil); c != 404 {
		t.Fatalf("another key: %d", c)
	}
	if n := len(s.modelState().List(model.KindMobileDevice)); n != 1 {
		t.Fatalf("devices: %d, want 1", n)
	}

	// Tokens: a fresh signature of its key, once.
	now := time.Now()
	signed := ph.sign(t, now)
	var tok struct{ Token string }
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/token", signed), &tok); c != 200 || !strings.HasPrefix(tok.Token, mobileTokenPrefix) {
		t.Fatalf("token: %d %q", c, tok.Token)
	}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/token", signed), nil); c != 401 {
		t.Fatalf("replayed signature: %d", c)
	}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/token", ph.sign(t, now.Add(-5*time.Minute))), nil); c != 401 {
		t.Fatalf("old signature: %d", c)
	}
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/token", (&phone{key: other, id: ph.id}).sign(t, now)), nil); c != 401 {
		t.Fatalf("another key: %d", c)
	}

	// The token reaches the app's routes as alice.
	var me struct {
		Name    string
		UserID  string `json:"user_id"`
		Device  string
		Devices []mobileDeviceView
	}
	if c := do(t, s, bearer("GET", "/api/v1/me", tok.Token), &me); c != 200 || me.Name != "alice" || me.UserID != alice.ID || me.Device != ph.id || len(me.Devices) != 1 || !me.Devices[0].Current {
		t.Fatalf("me: %d %+v", c, me)
	}
	// Nothing else of the console: not the configuration API, not the
	// console's own /api/me, not as a cookie.
	for _, path := range []string{"/api/v1/users", "/api/me", "/api/pam"} {
		if c := do(t, s, bearer("GET", path, tok.Token), nil); c != 401 {
			t.Errorf("a device token on %s: %d, want 401", path, c)
		}
	}
	cookie := httptest.NewRequest("GET", "/api/v1/me", nil)
	cookie.AddCookie(&http.Cookie{Name: sessionCookieName, Value: strings.TrimPrefix(tok.Token, mobileTokenPrefix)})
	if c := do(t, s, cookie, nil); c != 401 {
		t.Fatalf("a device token as a cookie: %d", c)
	}
	// A console session is no device token.
	w := httptest.NewRecorder()
	s.beginSession(w, &sessionRecord{user: "alice", expiresAt: time.Now().Add(time.Hour)})
	if c := do(t, s, bearer("GET", "/api/v1/me", mobileTokenPrefix+w.Result().Cookies()[0].Value), nil); c != 401 {
		t.Fatalf("a console session as a device token: %d", c)
	}
	// The access routes take it (without a running access manager: 503,
	// not 401).
	for _, r := range []*http.Request{bearer("GET", "/api/v1/me/access/requestable", tok.Token), bearer("GET", "/api/v1/me/access/grants", tok.Token)} {
		if c := do(t, s, r, nil); c != http.StatusServiceUnavailable {
			t.Errorf("a device token on %s: %d, want 503", r.URL.Path, c)
		}
	}
	// Standing access is read from the model, so it answers without one
	// (#146: the app's "Always available" card).
	if c := do(t, s, bearer("GET", "/api/v1/me/access/standing", tok.Token), nil); c != 200 {
		t.Errorf("a device token on standing access: %d, want 200", c)
	}
	// A phone cannot pair another phone.
	pr := bearer("POST", "/api/v1/me/devices/pair", tok.Token)
	if c := do(t, s, pr, nil); c != 401 {
		t.Fatalf("a phone pairing a phone: %d", c)
	}

	// Disabled: signed out at once, and no new token.
	dev := obj.(*model.MobileDevice)
	dev.Disabled = true
	if _, err := s.Engine.ConfigStore().Update(context.Background(), "test", dev, dev.Version); err != nil {
		t.Fatal(err)
	}
	if c := do(t, s, bearer("GET", "/api/v1/me", tok.Token), nil); c != 401 {
		t.Fatalf("a disabled device's token: %d", c)
	}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/token", ph.sign(t, time.Now().Add(time.Second))), nil); c != 401 {
		t.Fatalf("a disabled device got a token: %d", c)
	}
}

// TestMobileUnpair: a user unpairs their own phone, not another's, and the
// phone's sessions end.
func TestMobileUnpair(t *testing.T) {
	s, _ := mobileServer(t)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ph := &phone{key: key}
	var code struct{ Code string }
	do(t, s, aliceSession(t, s, "POST", "/api/v1/me/devices/pair", map[string]any{}), &code)
	var paired struct {
		DeviceID string `json:"device_id"`
	}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": code.Code, "platform": "ios", "public_key": ph.pub(t)}), &paired); c != 201 {
		t.Fatalf("pair: %d", c)
	}
	ph.id = paired.DeviceID
	var tok struct{ Token string }
	do(t, s, jsonReq("POST", "/api/v1/mobile/token", ph.sign(t, time.Now())), &tok)

	// Bob has a session too, and no such phone.
	if _, err := s.Engine.ConfigStore().Create(context.Background(), "test", &model.User{Meta: model.Meta{Name: "bob"}, Username: "bob", Source: "local"}); err != nil {
		t.Fatal(err)
	}
	bob := identity.Login{Source: "local", Username: "bob"}
	w := httptest.NewRecorder()
	s.beginSession(w, &sessionRecord{user: "bob", principal: identity.Principal{Name: "bob", Permissions: []string{"*:write"}}, login: &bob, expiresAt: time.Now().Add(time.Hour)})
	r := httptest.NewRequest("DELETE", "/api/v1/me/devices/"+ph.id, nil)
	r.AddCookie(w.Result().Cookies()[0])
	r.Header.Set("Origin", "http://"+r.Host)
	if c := do(t, s, r, nil); c != 404 {
		t.Fatalf("bob unpairing alice's phone: %d", c)
	}

	if c := do(t, s, bearer("DELETE", "/api/v1/me/devices/"+ph.id, tok.Token), nil); c != 204 {
		t.Fatalf("unpair from the phone itself: %d", c)
	}
	if _, ok := s.modelState().Get(model.KindMobileDevice, ph.id); ok {
		t.Fatal("the device is still there")
	}
	if c := do(t, s, bearer("GET", "/api/v1/me", tok.Token), nil); c != 401 {
		t.Fatalf("an unpaired phone's token: %d", c)
	}
}

// TestMobilePairNeedsHTTPS: a phone pins the console's certificate, so
// there is nothing to pair without one.
func TestMobilePairNeedsHTTPS(t *testing.T) {
	s, _ := mobileServer(t)
	s.TLS = TLSConfig{}
	if c := do(t, s, aliceSession(t, s, "POST", "/api/v1/me/devices/pair", map[string]any{}), nil); c != http.StatusConflict {
		t.Fatalf("pairing without HTTPS: %d", c)
	}
}

// TestConsoleRoutesInOpenAPI: what openapi.json says the console serves
// (x-served-by), it serves; every route a device token reaches is
// described there, since the app's client is generated from it; and every
// route it describes for a device token (security deviceToken) takes one
// (#146: the app called standing access and got 401).
func TestConsoleRoutesInOpenAPI(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(schema.OpenAPIJSON, &doc); err != nil {
		t.Fatal(err)
	}
	described, forDevice := map[string]bool{}, map[string]bool{}
	for path, ops := range doc.Paths {
		for method, raw := range ops {
			var op struct {
				ServedBy string                `json:"x-served-by"`
				Security []map[string][]string `json:"security"`
			}
			_ = json.Unmarshal(raw, &op)
			if op.ServedBy == "console" {
				described[strings.ToUpper(method)+" "+path] = true
			}
			for _, sec := range op.Security {
				if _, ok := sec["deviceToken"]; ok {
					forDevice[strings.ToUpper(method)+" "+path] = true
				}
			}
		}
	}
	for r := range described {
		_, needs := routeNeeds[r]
		_, public := publicRoutes[r]
		if !needs && !public {
			t.Errorf("openapi.json says the console serves %q; it does not", r)
		}
	}
	for r := range deviceRoutes {
		if !described[r] {
			t.Errorf("a device reaches %q, which openapi.json does not describe", r)
		}
	}
	for r := range forDevice {
		if !deviceRoutes[r] {
			t.Errorf("openapi.json says a device token reaches %q; deviceRoutes does not let it", r)
		}
	}
	if len(described) == 0 {
		t.Fatal("no console routes in openapi.json")
	}
}

// TestMobilePairFailedApplyKeepsCode: a claim whose device the model
// refuses leaves the code usable, for that phone or another (#135).
func TestMobilePairFailedApplyKeepsCode(t *testing.T) {
	s, _ := mobileServer(t)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ph := &phone{key: key}
	var code struct{ Code string }
	if c := do(t, s, aliceSession(t, s, "POST", "/api/v1/me/devices/pair", map[string]any{}), &code); c != 201 {
		t.Fatalf("pair code: %d", c)
	}
	// The model takes ios and android only.
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": code.Code, "platform": "symbian", "public_key": ph.pub(t)}), nil); c != 422 {
		t.Fatalf("a device the model refuses: %d", c)
	}
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	var paired struct {
		DeviceID string `json:"device_id"`
	}
	if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": code.Code, "platform": "ios", "public_key": (&phone{key: other}).pub(t)}), &paired); c != 201 || paired.DeviceID == "" {
		t.Fatalf("the code after a failed apply: %d", c)
	}

	// A claim whose apply has not finished: the same phone is told to try
	// again, which is no failed attempt.
	code2 := newSessionID()
	_ = s.shared.put(pairKey(code2), mobilePairDoc{User: "alice", Expires: time.Now().Add(time.Minute),
		Claim: &mobileClaim{PublicKey: ph.pub(t), DeviceID: "not-yet"}})
	for i := 0; i < loginMaxFailures+1; i++ {
		if c := do(t, s, jsonReq("POST", "/api/v1/mobile/pair", map[string]any{"code": code2, "platform": "ios", "public_key": ph.pub(t)}), nil); c != 409 {
			t.Fatalf("a claim still being applied: %d", c)
		}
	}
}
