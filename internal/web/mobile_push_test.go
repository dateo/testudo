package web

import (
	"context"
	"encoding/json"
	"github.com/dateo/testudo/internal/push"
	"github.com/dateo/testudo/internal/pushrelay"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/model"
)

// TestMobilePushRegistration: a phone registers its APNs token while push
// is on; the node registers itself with the push relay, trades the token
// for a handle and keeps only the handle, in the secret store; a console
// session cannot register, and unpairing drops the registration (ADR
// 0042, M2).
func TestMobilePushRegistration(t *testing.T) {
	s, _ := mobileServer(t)
	relay, err := pushrelay.New(t.TempDir(), &fakeSender{gone: map[string]bool{}}, pushrelay.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	hs := httptest.NewServer(relay.Handler())
	defer hs.Close()
	s.push.config = func() (string, bool, error) {
		if !s.Engine.Settings().Snapshot().MobilePushEnabled {
			return "", false, nil
		}
		return hs.URL, true, nil
	}
	ph, tok := pairedPhone(t, s, "alice-phone")
	apns := strings.Repeat("ab", 32)
	body := map[string]any{"apns_token": apns, "environment": "sandbox"}
	path := "/api/v1/me/devices/current/push"

	var me struct {
		PushAvailable  bool  `json:"push_available"`
		PushRegistered *bool `json:"push_registered"`
	}
	if c := do(t, s, bearer("GET", "/api/v1/me", tok), &me); c != 200 || me.PushAvailable || me.PushRegistered == nil || *me.PushRegistered {
		t.Fatalf("me with push off: %d %+v", c, me)
	}
	// Off on this node: 409, the app polls.
	if c := do(t, s, bearerJSON("PUT", path, tok, body), nil); c != 409 {
		t.Fatalf("registering with push off: %d", c)
	}
	if err := s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobilePushEnabled = true }); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string]map[string]any{
		"not hex":         {"apns_token": "zz" + apns[2:], "environment": "sandbox"},
		"short":           {"apns_token": "abcd", "environment": "sandbox"},
		"bad environment": {"apns_token": apns, "environment": "staging"},
	} {
		if c := do(t, s, bearerJSON("PUT", path, tok, b), nil); c != 400 {
			t.Errorf("%s: %d, want 400", name, c)
		}
	}
	// A console session has no phone to register.
	if c := do(t, s, aliceSession(t, s, "PUT", path, body), nil); c != 403 {
		t.Fatalf("a console session registering: %d", c)
	}

	if c := do(t, s, bearerJSON("PUT", path, tok, body), nil); c != 204 {
		t.Fatalf("register: %d", c)
	}
	raw, err := s.Engine.LocalSecrets().Get(mobilePushEntry + ph.id)
	if err != nil {
		t.Fatal(err)
	}
	var doc mobilePushDoc
	if err := json.Unmarshal(raw, &doc); err != nil || doc.Handle == "" || strings.Contains(string(raw), apns) {
		t.Fatalf("the secret: %s %v", raw, err)
	}
	if !s.Engine.LocalSecrets().Has(pushRelayEntry) {
		t.Fatal("the node kept no registration with the relay")
	}
	// The relay takes the handle.
	if res := s.pushConfigured(context.Background()).Send(context.Background(), push.Device{Token: doc.Handle}, ""); !res.OK {
		t.Fatalf("a push through the relay: %+v", res)
	}
	// Not in the model.
	for _, k := range model.Kinds() {
		for _, o := range s.modelState().List(k.Kind) {
			if b, _ := json.Marshal(o); strings.Contains(string(b), apns) {
				t.Fatalf("the APNs token is in the model: %s", b)
			}
		}
	}
	if c := do(t, s, bearer("GET", "/api/v1/me", tok), &me); c != 200 || !me.PushAvailable || !*me.PushRegistered {
		t.Fatalf("me after registering: %d %+v", c, me)
	}

	// Unregister works with push off, and twice.
	if err := s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobilePushEnabled = false }); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if c := do(t, s, bearer("DELETE", path, tok), nil); c != 204 {
			t.Fatalf("unregister %d: %d", i, c)
		}
	}
	if s.Engine.LocalSecrets().Has(mobilePushEntry + ph.id) {
		t.Fatal("still registered")
	}

	// Unpairing drops a registration.
	_ = s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobilePushEnabled = true })
	if c := do(t, s, bearerJSON("PUT", path, tok, body), nil); c != 204 {
		t.Fatalf("register again: %d", c)
	}
	if c := do(t, s, bearer("DELETE", "/api/v1/me/devices/"+ph.id, tok), nil); c != 204 {
		t.Fatalf("unpair: %d", c)
	}
	if s.Engine.LocalSecrets().Has(mobilePushEntry + ph.id) {
		t.Fatal("an unpaired phone is still registered for push")
	}
}
