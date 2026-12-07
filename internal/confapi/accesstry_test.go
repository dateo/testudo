package confapi

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/posture"
	"github.com/dateo/testudo/internal/secrets"
)

// TestAccessTry (ADR 0043): the editor's Try it runs an unsaved workflow
// for a person: an OIDC user skips the guarded second factor (standing),
// a local one is left with it, a person the who step does not name fails
// there; the caller needs access_policy:view.
func TestAccessTry(t *testing.T) {
	r := newRig(t)
	olga := r.mustCreate("admin", "users", map[string]any{"name": "olga", "username": "olga", "source": "oidc"})["id"].(string)
	lars := r.mustCreate("admin", "users", map[string]any{"name": "lars", "username": "lars", "source": "local"})["id"].(string)
	steps := []map[string]any{
		{"type": "who", "users": []string{olga, lars}},
		{"type": "second_factor", "when": map[string]any{"signed_in_through": []string{"local", "ldap"}}},
		{"type": "grant", "max_duration": "4h"},
	}
	try := func(user, as string) map[string]any {
		t.Helper()
		res := r.do(as, "POST", "/api/v1/access-policies/try", map[string]any{"steps": steps, "user": user})
		if res.status != 200 {
			t.Fatalf("try %s: %d %s", user, res.status, res.body)
		}
		return res.json(t)
	}
	if o := try(olga, "viewer"); o["standing"] != true || o["path"] != "who, second_factor skipped (signed in through oidc), grant" {
		t.Errorf("OIDC user: %v", o)
	}
	if o := try(lars, "viewer"); o["standing"] != false || o["path"] != "who, second_factor pending, grant" {
		t.Errorf("local user: %v", o)
	}
	steps[0]["users"] = []string{olga}
	if o := try(lars, "viewer"); o["named"] != false || o["path"] != "who fail (not named by users, groups or everyone)" {
		t.Errorf("not named: %v", o)
	}
	if res := r.do("fwonly", "POST", "/api/v1/access-policies/try", map[string]any{"steps": steps, "user": olga}); res.status != 403 {
		t.Errorf("without access_policy:view: %d", res.status)
	}
	if res := r.do("viewer", "POST", "/api/v1/access-policies/try", map[string]any{"steps": steps}); res.status != 400 {
		t.Errorf("without a user: %d", res.status)
	}
}

// TestAccessTryDevice (ADR 0043): Try it judges a device step by the
// person's phones as they reported last: an outdated OS fails it with
// the reason, an updated one passes.
func TestAccessTryDevice(t *testing.T) {
	r := newRig(t)
	sec := secrets.Store{Dir: t.TempDir()}
	r.api.LocalSecrets = sec
	olga := r.mustCreate("admin", "users", map[string]any{"name": "olga", "username": "olga", "source": "oidc"})["id"].(string)
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	dev, err := r.store.Create(context.Background(), "admin", &model.MobileDevice{Meta: model.Meta{Name: "olga-phone"},
		User: model.Ref[model.User]{ID: olga}, Platform: "ios", PublicKey: base64.StdEncoding.EncodeToString(der)})
	if err != nil {
		t.Fatal(err)
	}
	phone := dev.GetMeta().ID
	steps := []map[string]any{
		{"type": "who", "users": []string{olga}},
		{"type": "device", "os": "ios", "min_os_version": "17.4"},
		{"type": "grant", "max_duration": "4h"},
	}
	try := func() map[string]any {
		t.Helper()
		res := r.do("viewer", "POST", "/api/v1/access-policies/try", map[string]any{"steps": steps, "user": olga})
		if res.status != 200 {
			t.Fatalf("try: %d %s", res.status, res.body)
		}
		return res.json(t)
	}
	if o := try(); o["path"] != "who, device fail (no paired device has reported its posture)" {
		t.Errorf("no report: %v", o["path"])
	}
	report := func(ver string) {
		if err := posture.Write(sec, model.DevicePosture{Device: phone, OS: "ios", OSVersion: ver, ReportedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	report("16.7")
	if o := try(); o["path"] != "who, device fail (ios 16.7 is older than 17.4)" || o["standing"] != false {
		t.Errorf("outdated: %v", o)
	}
	report("17.5")
	if o := try(); o["path"] != "who, device, grant" || o["standing"] != true {
		t.Errorf("updated: %v", o)
	}
}
