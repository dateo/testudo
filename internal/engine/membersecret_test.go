package engine

import (
	"testing"

	"github.com/dateo/testudo/internal/localauth"
)

// What a member that does not lead may change once it exists: what it
// writes for the people who use it, never the cluster's keys and
// credentials (GHSA-7fc2-j2m6-3r6q).
func TestMemberSecret(t *testing.T) {
	for _, name := range []string{"session-abc", "access-t-1", "access-g-1", "mobile-pair-d", "mobile-push-d", "prefs-u",
		"nac-enrol-00ff", "ssh-hc-1a", "portal-voucher-used-b-1", "lookups-n1",
		localauth.PasswordEntry("u1"), localauth.TOTPEntry("u1"), localauth.ExternalTOTPEntry("ldap", "", "alice")} {
		if !memberSecret(name) {
			t.Errorf("a member may not change %s", name)
		}
	}
	for _, name := range []string{"cluster-ca-key", "cluster-key", "internal-ca-key", "internal-ca-cert", "cred-1",
		"portal-voucher-key", "wifi-ft-g1", "setup-code", "user-u1-other", "mfa-x"} {
		if memberSecret(name) {
			t.Errorf("a member may change %s", name)
		}
	}
}
