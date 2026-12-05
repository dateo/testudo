package web

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/localauth"
	"github.com/dateo/testudo/internal/model"
)

// The captive portal's account sign-in (docs/decisions/0038-portal-sign-in.md):
// the same sources and rules as the console's (proveAccount and
// identity.Resolve), the second factor included. What the portal decides
// itself is who may go online: anyone with an account, or the members of
// its groups; no console role is needed.

var (
	errPortalAccount = errors.New("That account cannot sign in here.")
	errPortalFactor  = errors.New("This account needs a second factor that is not set up yet. Set it up in the console from another network, then sign in here.")
	errPortalCode    = errors.New("That code is not right. Enter the current code from the app.")
	errPortalStep    = errors.New("The sign-in took too long. Start again.")
)

const (
	portalStepTTL   = 5 * time.Minute
	portalStepTries = 5
)

// portalStep is a sign-in waiting for its one-time code: for the device
// that proved the password, a few minutes, a few tries.
type portalStep struct {
	addr, portal string
	login        identity.Login
	localID      string // a local user's id: the code is the user's own
	expires      time.Time
	tries        int
}

type portalSteps struct {
	mu sync.Mutex
	m  map[string]*portalStep
}

func (ps *portalSteps) start(st portalStep, now time.Time) string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	tok := hex.EncodeToString(b)
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.m == nil {
		ps.m = map[string]*portalStep{}
	}
	for k, v := range ps.m {
		if now.After(v.expires) {
			delete(ps.m, k)
		}
	}
	st.expires = now.Add(portalStepTTL)
	ps.m[tok] = &st
	return tok
}

// take returns the step of tok for the device and portal, counting a try;
// a step that is used up or late is gone.
func (ps *portalSteps) take(tok, addr, portal string, now time.Time) (*portalStep, bool) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	st, ok := ps.m[tok]
	if !ok || st.addr != addr || st.portal != portal || now.After(st.expires) || st.tries >= portalStepTries {
		delete(ps.m, tok)
		return nil, false
	}
	st.tries++
	return st, true
}

func (ps *portalSteps) end(tok string) {
	ps.mu.Lock()
	delete(ps.m, tok)
	ps.mu.Unlock()
}

// portalLogin is the account form: the password, and the code with it for
// the host's PAM stack.
func (s *Server) portalLogin(ctx context.Context, p *model.CaptivePortal, st *confstore.State, user, pass, code, addr string, v *portalView) (string, time.Time, error) {
	pr, err := s.proveAccount(ctx, st, strings.TrimSpace(user), pass, code, addr)
	v.Username = strings.TrimSpace(user)
	switch {
	case errors.Is(err, errCodeNeeded) && pr.PAMCode:
		v.PAMCode = true
		return "", time.Now(), errors.New("Enter the one-time code from your app with the password.")
	case errors.Is(err, errCodeNeeded) && pr.Local != nil:
		v.CodeToken = s.portals.steps.start(portalStep{addr: addr, portal: p.ID, login: pr.Login, localID: pr.Local.ID}, time.Now())
		return "", time.Now(), nil
	case errors.Is(err, errHostLogin):
		return "", time.Now(), errors.New("The sign-in service is not reachable. Ask the staff.")
	case err != nil:
		return "", time.Now(), errPortalAccount
	}
	return s.portalAdmit(p, st, pr.Login, pr.CodeProven, addr, v)
}

// portalCode is the code step.
func (s *Server) portalCode(p *model.CaptivePortal, st *confstore.State, tok, code, addr string, v *portalView) (string, time.Time, error) {
	now := time.Now()
	step, ok := s.portals.steps.take(tok, addr, p.ID, now)
	if !ok {
		return "", now, errPortalStep
	}
	sec := s.Engine.LocalSecrets()
	var good bool
	if step.localID != "" {
		good = localauth.VerifyCode(sec, step.localID, code, now)
	} else {
		good = localauth.VerifyEntry(sec, factorEntry(st, step.login), code, now)
	}
	if !good {
		v.CodeToken = tok
		return "", now, errPortalCode
	}
	s.portals.steps.end(tok)
	return s.portalAdmit(p, st, step.login, true, addr, v)
}

// portalAdmit decides whether a proven login goes online: not disabled, in
// the portal's groups when it names some, and with its second factor when
// the sign-in settings or a role ask for one.
func (s *Server) portalAdmit(p *model.CaptivePortal, st *confstore.State, login identity.Login, codeProven bool, addr string, v *portalView) (string, time.Time, error) {
	now := time.Now()
	pr, err := identity.Resolve(st, login)
	if err != nil && !errors.Is(err, identity.ErrNoRole) {
		return "", now, errPortalAccount
	}
	if !portalGroupsAdmit(st, p, pr, login) {
		return "", now, errPortalAccount
	}
	if pr.NeedsMFA && !codeProven {
		if !s.hasFactor(&login) {
			return "", now, errPortalFactor
		}
		v.CodeToken = s.portals.steps.start(portalStep{addr: addr, portal: p.ID, login: login}, now)
		return "", now, nil
	}
	name := pr.Name
	if name == "" {
		name = login.Username
	}
	return name, now.Add(portalDuration(p)), nil
}

// portalGroupsAdmit: no groups named admits every account; else one of
// the login's groups (the model's, mapped and nested, or a name its
// source reports) must be among them.
func portalGroupsAdmit(st *confstore.State, p *model.CaptivePortal, pr identity.Principal, login identity.Login) bool {
	if len(p.DirectoryGroups) == 0 {
		return true
	}
	for _, ref := range p.DirectoryGroups {
		for _, id := range pr.Groups {
			if id == ref.ID {
				return true
			}
		}
		o, ok := st.Get(model.KindGroup, ref.ID)
		if !ok {
			continue
		}
		g := o.(*model.Group)
		for _, n := range login.Groups {
			if strings.EqualFold(n, g.Name) || g.Maps("portal", n) {
				return true
			}
		}
	}
	return false
}
