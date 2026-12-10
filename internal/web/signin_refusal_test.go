package web

import (
	"fmt"
	"testing"

	"github.com/dateo/testudo/internal/identity"
)

// An account with only the VPN role is not told it has no role (#158).
func TestSignInRefusalSaysWhatTheAccountIsFor(t *testing.T) {
	vpn := identity.Principal{Permissions: identity.BuiltinRoles[identity.RoleVPNUser]}
	if consoleAccess(vpn) {
		t.Fatal("vpn-user opens the console")
	}
	for err, want := range map[error]string{
		errNoConsole:                            msgNoConsole,
		fmt.Errorf("resolve: %w", errNoConsole): msgNoConsole,
		identity.ErrNoRole:                      msgNoRole,
		identity.ErrDisabled:                    msgDisabled,
	} {
		if got := refusalMessage(err); got != want {
			t.Errorf("%v: %q, want %q", err, got, want)
		}
	}
}
