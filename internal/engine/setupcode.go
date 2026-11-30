package engine

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"log"
	"math/big"
	"strings"
	"sync"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/identity"
	"github.com/noahzmr/testudo/internal/localauth"
	"github.com/noahzmr/testudo/internal/model"
)

// The setup code (--first-admin=code, the appliance): a node with no local
// user makes no administrator on its first start. It keeps a one-time code
// in its secret store instead; the console on its screen shows the code
// (over the control socket), and whoever types it on the login page makes
// the first administrator with their own name and password. The code is
// never logged and never leaves the node otherwise.

// FirstAdminCode is the --first-admin mode of the setup code.
const FirstAdminCode = "code"

// setupCodeEntry is the code's entry in the secret store.
const setupCodeEntry = "setup-code"

// setupAlphabet has no characters a screen or a hand confuses (0/O, 1/I).
const setupAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

var (
	// ErrSetupDone: the node has its administrator; the code is spent.
	ErrSetupDone = errors.New("this node is set up already: sign in")
	// ErrSetupCode: the code typed is not the node's.
	ErrSetupCode = errors.New("the setup code is not right")
)

var setupMu sync.Mutex

// newSetupCode makes a code of 12 characters (60 bits), as XXXX-XXXX-XXXX.
func newSetupCode() (string, error) {
	var b strings.Builder
	max := big.NewInt(int64(len(setupAlphabet)))
	for i := range 12 {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(setupAlphabet[n.Int64()])
	}
	return b.String(), nil
}

// normalizeSetupCode takes a code as people type it: any case, with or
// without dashes and spaces.
func normalizeSetupCode(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '-' || r == ' ' || r == '\t':
			return -1
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		}
		return r
	}, s)
}

// ensureSetupCode keeps a setup code until the node has an administrator;
// a restart keeps the same one, so the console and a note on paper agree.
func (e *Engine) ensureSetupCode() {
	sec := e.conf.secrets.Local()
	if sec.Has(setupCodeEntry) {
		return
	}
	code, err := newSetupCode()
	if err == nil {
		err = sec.Put(setupCodeEntry, []byte(code))
	}
	if err != nil {
		log.Printf("config: setup code: %v", err)
		return
	}
	log.Printf("config: no administrator yet: open the console in a browser and sign in with the setup code shown on this node's screen")
}

// hasLocalUser reports whether the model has a local user.
func hasLocalUser(st *confstore.State) bool {
	for _, obj := range st.List(model.KindUser) {
		if obj.(*model.User).Source == "local" {
			return true
		}
	}
	return false
}

// SetupCode is the node's setup code while it waits for its first
// administrator; ok is false once it has one (the code is then removed).
// For the console over the control socket only.
func (e *Engine) SetupCode() (code string, ok bool) {
	if e.cfg.FirstAdmin != FirstAdminCode || e.conf.store == nil || e.conf.secrets.Dir == "" {
		return "", false
	}
	sec := e.conf.secrets.Local()
	if hasLocalUser(e.conf.store.Current()) {
		// An administrator was made another way (the console's new
		// password, testudo user passwd): the code is spent.
		_ = sec.Delete(setupCodeEntry)
		return "", false
	}
	raw, err := sec.Get(setupCodeEntry)
	if err != nil {
		return "", false
	}
	return string(raw), true
}

// SetupPending reports whether the node waits for its first administrator
// by setup code: the login page then asks for the code.
func (e *Engine) SetupPending() bool {
	_, ok := e.SetupCode()
	return ok
}

// ClaimSetup makes the first administrator with the setup code: the name
// and password are the claimant's own. The code is spent with it.
func (e *Engine) ClaimSetup(ctx context.Context, code, username, password string) (*model.User, error) {
	setupMu.Lock()
	defer setupMu.Unlock()
	want, ok := e.SetupCode()
	if !ok {
		return nil, ErrSetupDone
	}
	if subtle.ConstantTimeCompare([]byte(normalizeSetupCode(code)), []byte(normalizeSetupCode(want))) != 1 {
		return nil, ErrSetupCode
	}
	if !objName.MatchString(username) {
		return nil, errors.New("a user name: letters, digits, dot, dash, underscore; up to 63 characters")
	}
	st := e.conf.store.Current()
	u := &model.User{Meta: model.Meta{ID: confstore.NewID(), Name: username, Description: "First administrator (setup code)"},
		Username: username, Source: "local", Roles: roleRefs(st, identity.RoleAdmin)}
	if len(u.Roles) == 0 {
		return nil, errors.New("the model has no admin role yet; try again in a moment")
	}
	if err := localauth.SetPassword(e.conf.secrets, u.ID, password); err != nil {
		return nil, err
	}
	if err := e.systemCreate(ctx, "first administrator (setup code)", u); err != nil {
		localauth.Forget(e.conf.secrets, u.ID)
		return nil, err
	}
	_ = e.conf.secrets.Local().Delete(setupCodeEntry)
	return u, nil
}
