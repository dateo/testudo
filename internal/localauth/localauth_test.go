package localauth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/secrets"
)

func setup(t *testing.T) (*confstore.State, secrets.Store, *model.User) {
	t.Helper()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	role, err := s.Create(context.Background(), "a", &model.Role{Meta: model.Meta{Name: "admin"}, Permissions: []string{"*:write"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []*model.User{
		{Meta: model.Meta{Name: "alice"}, Username: "alice", Source: "local", Roles: []model.Ref[model.Role]{{ID: role.GetMeta().ID}}},
		{Meta: model.Meta{Name: "alice-host"}, Username: "bob", Source: "host"},
	} {
		if _, err := s.Create(context.Background(), "a", u); err != nil {
			t.Fatal(err)
		}
	}
	u := Find(s.Current(), "alice")
	if u == nil || Find(s.Current(), "bob") != nil {
		t.Fatal("Find returns only local users by name")
	}
	return s.Current(), secrets.Store{Dir: t.TempDir()}, u
}

func TestPasswordAndCode(t *testing.T) {
	st, sec, u := setup(t)
	now := time.Now()
	if _, err := Authenticate(st, sec, "alice", "anything", "", now); !errors.Is(err, ErrInvalid) {
		t.Errorf("without a password set: %v", err)
	}
	if err := SetPassword(sec, u.ID, "short"); err == nil {
		t.Error("a short password was accepted")
	}
	if err := SetPassword(sec, u.ID, "correct horse battery"); err != nil {
		t.Fatal(err)
	}
	if _, err := Authenticate(st, sec, "alice", "correct horse battery", "", now); err != nil {
		t.Errorf("right password: %v", err)
	}
	for _, tc := range []struct{ name, pw string }{{"alice", "wrong"}, {"nobody", "correct horse battery"}, {"bob", "correct horse battery"}} {
		if _, err := Authenticate(st, sec, tc.name, tc.pw, "", now); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s/%s: %v", tc.name, tc.pw, err)
		}
	}
	if _, err := EnrollTOTP(sec, u, "Testudo"); err != nil {
		t.Fatal(err)
	}
	if !MFAEnrolled(sec, u.ID) {
		t.Fatal("not enrolled")
	}
	if _, err := Authenticate(st, sec, "alice", "correct horse battery", "", now); !errors.Is(err, ErrTOTPRequired) {
		t.Errorf("no code: %v", err)
	}
	secret, _ := sec.Get(TOTPEntry(u.ID))
	code, _ := auth.TOTPCode(string(secret), now)
	if _, err := Authenticate(st, sec, "alice", "correct horse battery", code, now); err != nil {
		t.Errorf("right code: %v", err)
	}
	if _, err := Authenticate(st, sec, "alice", "correct horse battery", "000000", now); !errors.Is(err, ErrInvalid) && code != "000000" {
		t.Errorf("wrong code: %v", err)
	}
	if err := DisableTOTP(sec, u.ID); err != nil || MFAEnrolled(sec, u.ID) {
		t.Errorf("disable: %v", err)
	}
	Forget(sec, u.ID)
	if HasPassword(sec, u.ID) {
		t.Error("secrets left after Forget")
	}
}

func TestDisabledUser(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u, err := s.Create(context.Background(), "a", &model.User{Meta: model.Meta{Name: "carol"}, Username: "carol", Source: "local", Disabled: true})
	if err != nil {
		t.Fatal(err)
	}
	sec := secrets.Store{Dir: t.TempDir()}
	_ = SetPassword(sec, u.GetMeta().ID, "correct horse battery")
	if _, err := Authenticate(s.Current(), sec, "carol", "correct horse battery", "", time.Now()); !errors.Is(err, ErrDisabled) {
		t.Errorf("disabled, right password: %v", err)
	}
	if _, err := Authenticate(s.Current(), sec, "carol", "wrong password", "", time.Now()); !errors.Is(err, ErrInvalid) {
		t.Errorf("disabled, wrong password: %v", err)
	}
	if err := SetHash(sec, "x", "not-a-hash"); err == nil {
		t.Error("a non-bcrypt hash was accepted")
	}
}

func TestNewPassword(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		p, err := NewPassword()
		if err != nil || len(p) != 16 || seen[p] {
			t.Fatalf("%q %v", p, err)
		}
		seen[p] = true
	}
}

// A second factor of another source is kept by source and who it says the
// user is: the same entry for the sign-in and for the user object an
// administrator resets it on, whatever the case of the name.
func TestExternalTOTPEntry(t *testing.T) {
	_, sec, alice := setup(t)
	e := ExternalTOTPEntry("ldap", "", "Dirk")
	if !secrets.ValidName(e) || len(e) > 63 {
		t.Fatalf("entry %q is not a valid secret name", e)
	}
	if e != ExternalTOTPEntry("ldap", "", "dirk") || e == ExternalTOTPEntry("radius", "", "dirk") {
		t.Fatal("the entry must be per source and not per case of the name")
	}
	if got := UserTOTPEntry(&model.User{Username: "dirk", Source: "ldap"}); got != e {
		t.Fatalf("a user object's entry %q is not the sign-in's %q", got, e)
	}
	sso := ExternalTOTPEntry("oidc", "sub-1", "olga")
	if sso != UserTOTPEntry(&model.User{Username: "renamed", Source: "oidc", Subject: "sub-1"}) {
		t.Fatal("a single sign-on's entry follows its subject, not its name")
	}
	if UserTOTPEntry(alice) != TOTPEntry(alice.ID) {
		t.Fatal("a local user's entry is by id")
	}
	secret, uri, err := NewTOTP("Testudo", "dirk")
	if err != nil || secret == "" || uri == "" {
		t.Fatalf("NewTOTP: %v", err)
	}
	if sec.Has(e) {
		t.Fatal("NewTOTP must not store the secret")
	}
	if err := sec.Put(e, []byte(secret)); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	code, err := auth.TOTPCode(secret, now)
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyEntry(sec, e, code[:3]+" "+code[3:], now) {
		t.Fatal("a code as the sign-in page shows it (123 456) is the code")
	}
	if !VerifyEntry(sec, e, code, now) || VerifyEntry(sec, e, "000000", now) && code != "000000" {
		t.Fatal("VerifyEntry checks the code against the entry's secret")
	}
	if err := DisableEntry(sec, e); err != nil || sec.Has(e) {
		t.Fatalf("DisableEntry: %v", err)
	}
}
