package engine

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confapply"
	"github.com/noahzmr/testudo/internal/localauth"
	"github.com/noahzmr/testudo/internal/model"
)

// setupEngine is an engine with a model, its apply engine and the
// built-in roles, in --first-admin mode.
func setupEngine(t *testing.T, mode string) *Engine {
	t.Helper()
	e := credEngine(t)
	t.Cleanup(func() { e.conf.store.Close() })
	ap, err := confapply.New(e.conf.store, confapply.Options{Dir: filepath.Join(t.TempDir(), "apply")})
	if err != nil {
		t.Fatal(err)
	}
	e.conf.apply = ap
	e.cfg.FirstAdmin = mode
	e.cfg.StorageDir = t.TempDir()
	e.seedRoles(context.Background())
	return e
}

func localUsers(e *Engine) []*model.User {
	var out []*model.User
	for _, o := range e.conf.store.Current().List(model.KindUser) {
		if u := o.(*model.User); u.Source == "local" {
			out = append(out, u)
		}
	}
	return out
}

// In code mode the first start makes no user, only a code; a restart
// keeps the same code; the password mode is unchanged.
func TestSetupCodeFirstStart(t *testing.T) {
	ctx := context.Background()
	e := setupEngine(t, FirstAdminCode)
	e.prepareLocalUsers(ctx)
	code, ok := e.SetupCode()
	if !ok || !regexp.MustCompile(`^[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}$`).MatchString(code) {
		t.Fatalf("code %q %v", code, ok)
	}
	if len(localUsers(e)) != 0 || e.FirstRunPassword() != "" || !e.SetupPending() {
		t.Fatal("code mode made a user or a password")
	}
	e.prepareLocalUsers(ctx)
	if again, _ := e.SetupCode(); again != code {
		t.Fatalf("a restart changed the code: %s -> %s", code, again)
	}

	p := setupEngine(t, "password")
	p.prepareLocalUsers(ctx)
	if len(localUsers(p)) != 1 || p.FirstRunPassword() == "" || p.SetupPending() {
		t.Fatal("password mode changed")
	}
}

// The code makes the first administrator with the claimant's name and
// password, once; a wrong code or a weak password makes nothing.
func TestClaimSetup(t *testing.T) {
	ctx := context.Background()
	e := setupEngine(t, FirstAdminCode)
	e.prepareLocalUsers(ctx)
	code, _ := e.SetupCode()

	if _, err := e.ClaimSetup(ctx, "AAAA-BBBB-CCCC", "olivia", "a long enough password"); !errors.Is(err, ErrSetupCode) {
		t.Fatalf("wrong code: %v", err)
	}
	if _, err := e.ClaimSetup(ctx, code, "olivia", "short"); err == nil {
		t.Fatal("short password accepted")
	}
	if _, err := e.ClaimSetup(ctx, code, "no spaces", "a long enough password"); err == nil {
		t.Fatal("bad name accepted")
	}
	if len(localUsers(e)) != 0 || !e.SetupPending() {
		t.Fatal("a refused claim made something")
	}
	// As people type it: lower case, spaces for dashes.
	typed := strings.ToLower(strings.ReplaceAll(code, "-", " "))
	u, err := e.ClaimSetup(ctx, typed, "olivia", "a long enough password")
	if err != nil {
		t.Fatal(err)
	}
	users := localUsers(e)
	if len(users) != 1 || users[0].Username != "olivia" || len(users[0].Roles) != 1 || users[0].ID != u.ID {
		t.Fatalf("users %+v", users)
	}
	if _, err := localauth.Authenticate(e.conf.store.Current(), e.conf.secrets, "olivia", "a long enough password", "", time.Now()); err != nil {
		t.Fatalf("the new administrator cannot sign in: %v", err)
	}
	if e.SetupPending() || e.conf.secrets.Has(setupCodeEntry) {
		t.Fatal("the code was not spent")
	}
	if _, err := e.ClaimSetup(ctx, code, "mallory", "a long enough password"); !errors.Is(err, ErrSetupDone) {
		t.Fatalf("second claim: %v", err)
	}
}

// An administrator made another way (the console, testudo user passwd)
// spends the code.
func TestSetupCodeSpentByOtherAdmin(t *testing.T) {
	ctx := context.Background()
	e := setupEngine(t, FirstAdminCode)
	e.prepareLocalUsers(ctx)
	u := &model.User{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000aa", Name: "testudo"}, Username: "testudo", Source: "local",
		Roles: roleRefs(e.conf.store.Current(), "admin")}
	if err := e.systemCreate(ctx, "test", u); err != nil {
		t.Fatal(err)
	}
	if e.SetupPending() || e.conf.secrets.Has(setupCodeEntry) {
		t.Fatal("still pending after an administrator was made")
	}
}
