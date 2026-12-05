package web

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/dirauth"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/localauth"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
)

// One way to prove an account, for the console and the captive portal
// (docs/decisions/0038-portal-sign-in.md): the sources in the console's
// order. A local user of the model signs in with the password Testudo
// keeps; every other name is asked of the directories (LDAP, RADIUS,
// TACACS+), then of the host's PAM stack. What the proven login may do,
// and whether it needs Testudo's one-time code, is identity.Resolve's.

var (
	// errCodeNeeded: the password was right and the source wants a
	// one-time code with it (a local user's, or the host's PAM).
	errCodeNeeded = errors.New("a one-time code is needed")
	// errHostLogin: the host's PAM stack could not be asked.
	errHostLogin = errors.New("the host's sign-in is not reachable")
)

// proof is a proven first factor.
type proof struct {
	Login identity.Login
	// Directory names the directory that accepted the password.
	Directory string
	// Local is the local user, when the account is one; CodeProven says
	// the user's one-time code was checked with the password.
	Local      *model.User
	CodeProven bool
	// PAMCode says the host's PAM stack wants the code with the password
	// (it cannot be asked in a second step).
	PAMCode bool
	// Detail is what the host said about an account it refuses.
	Detail string
}

// proveAccount checks a username and password, and code when the caller
// has one. It returns errCodeNeeded with the proof so far when a code is
// missing, localauth.ErrInvalid when no source accepts the password,
// localauth.ErrDisabled for a disabled local user, errHostLogin when the
// host's PAM stack is unreachable.
func (s *Server) proveAccount(ctx context.Context, st *confstore.State, user, pass, code, from string) (proof, error) {
	if user == "" || pass == "" {
		return proof{}, localauth.ErrInvalid
	}
	if u := localauth.Find(st, user); u != nil {
		pr := proof{Login: identity.Login{Source: identity.SourceLocal, Username: user}, Local: u}
		_, err := localauth.Authenticate(st, s.Engine.LocalSecrets(), user, pass, code, time.Now())
		switch {
		case errors.Is(err, localauth.ErrTOTPRequired):
			return pr, errCodeNeeded
		case err != nil:
			return pr, err
		}
		pr.CodeProven = code != ""
		return pr, nil
	}
	if login, dir, ok := s.proveDirectories(ctx, st, user, pass); ok {
		return proof{Login: login, Directory: dir}, nil
	}
	if !netops.PAMAvailable() {
		return proof{}, localauth.ErrInvalid
	}
	res, err := s.Engine.PAMLogin(user, pass, code, from)
	if err != nil {
		log.Printf("sign-in: host: %v", err)
		return proof{}, errHostLogin
	}
	if !res.OK {
		switch res.Reason {
		case netops.PAMNeedCode:
			return proof{PAMCode: true, Login: identity.Login{Source: identity.SourcePAM, Username: user}}, errCodeNeeded
		case netops.PAMAccount:
			return proof{Detail: res.Detail}, localauth.ErrDisabled
		}
		return proof{}, localauth.ErrInvalid
	}
	return proof{Login: identity.Login{Source: identity.SourcePAM, Username: res.User, Groups: res.Groups}, CodeProven: code != ""}, nil
}

// proveDirectories asks the directories in their order; the first that
// accepts the password names the login's groups.
func (s *Server) proveDirectories(ctx context.Context, st *confstore.State, user, pass string) (identity.Login, string, bool) {
	dirs := s.directories(st)
	if len(dirs) == 0 {
		return identity.Login{}, "", false
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	for _, d := range dirs {
		groups, err := d.auth(ctx, user, pass)
		if errors.Is(err, dirauth.ErrInvalid) {
			continue
		}
		if err != nil {
			log.Printf("sign-in: directory %s: %v", d.name, err)
			continue
		}
		return identity.Login{Source: d.source, Username: user, Groups: groups}, d.name, true
	}
	return identity.Login{}, "", false
}

// errNetworkFactor: the account needs a second factor, which a network
// sign-in (802.1X) cannot ask for.
var errNetworkFactor = errors.New("the account needs a second factor, which a network sign-in cannot ask for")

// networkPassword proves a password inside a TTLS tunnel (WPA-Enterprise
// on the node's Wi-Fi or a switch's port): the same sources as the
// console's. An account that needs a one-time code is refused, since
// 802.1X has no step to ask for it; such accounts use certificates
// (EAP-TLS). So is a disabled one. What the session gets is the policy's
// decision afterwards (docs/decisions/0037-wifi-access-point.md W12).
func (s *Server) networkPassword(ctx context.Context, user, pass string) error {
	st := s.modelState()
	if st == nil {
		return localauth.ErrInvalid
	}
	pr, err := s.proveAccount(ctx, st, user, pass, "", "802.1X")
	switch {
	case errors.Is(err, errCodeNeeded):
		return errNetworkFactor
	case err != nil:
		return err
	}
	p, err := identity.Resolve(st, pr.Login)
	if err != nil && !errors.Is(err, identity.ErrNoRole) {
		return err
	}
	if p.NeedsMFA {
		return errNetworkFactor
	}
	return nil
}
