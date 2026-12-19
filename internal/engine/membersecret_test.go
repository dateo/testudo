package engine

import (
	"testing"

	"github.com/dateo/testudo/internal/localauth"
	"github.com/dateo/testudo/internal/signins"
)

// What a member that does not lead may write: its own sessions, never a
// sign-in or a credential of the cluster's (GHSA-7fc2-j2m6-3r6q,
// GHSA-fg3q-fv4j-xwrg).
func TestMemberSecret(t *testing.T) {
	k := signins.Key("t")
	type try struct {
		name           string
		exists, remove bool
	}
	may := []try{
		{signins.Name(signins.Session, "fw2", k), false, false},
		{signins.Name(signins.Session, "fw2", k), true, false},
		{signins.Name(signins.Grant, "fw2", k), true, true},
		{signins.Name(signins.Ticket, "fw2", k), false, false},
		// Ending a session the leader made (a logout, access withdrawn).
		{signins.Name(signins.Session, "", k), true, true},
		{"access-r-1", true, false}, {"mobile-push-d", true, false}, {"prefs-u", true, false},
		{"nac-enrol-00ff", true, false}, {"ssh-hc-1a", true, false}, {"portal-voucher-used-b-1", true, false},
		{"lookups-n1", true, false}, {"cred-new", false, false},
	}
	for _, c := range may {
		if !memberSecret("fw2", c.name, c.exists, c.remove) {
			t.Errorf("fw2 may not write %+v", c)
		}
	}
	mayNot := []try{
		{signins.Name(signins.Session, "", k), false, false},
		{signins.Name(signins.Session, "", k), true, false},
		{signins.Name(signins.Session, "fw1", k), false, false},
		{signins.Name(signins.Session, "fw1", k), true, true},
		{"session-n" + signins.Tag("fw2") + "x-" + k, false, false},
		{signins.Name(signins.Ticket, "", k), false, false},
		{signins.Name(signins.Grant, "", k), false, false},
		{"session-abc", false, false}, {"session-" + "abc", true, true},
		{localauth.PasswordEntry("u1"), false, false}, {localauth.PasswordEntry("u1"), true, false},
		{localauth.TOTPEntry("u1"), false, false}, {localauth.TOTPEntry("u1"), true, true},
		{localauth.ExternalTOTPEntry("ldap", "", "alice"), false, false},
		{"mobile-pair-x", false, false}, {"mobile-login-d", true, false}, {"setup-code", false, false},
		{"cred-1", true, false}, {"cred-1", true, true}, {"wifi-ft-g1", true, false},
	}
	for _, c := range mayNot {
		if memberSecret("fw2", c.name, c.exists, c.remove) {
			t.Errorf("fw2 may write %+v", c)
		}
	}
}

// While a member of a build from before ADR 0051 is in the cluster, the
// leader keeps that build's rules, so the member keeps signing people in.
func TestFormerMemberSecret(t *testing.T) {
	for _, name := range []string{"session-0123456789abcdefghijABCDEFGHIJ", "access-g-x", "mobile-login-d", localauth.PasswordEntry("u1")} {
		if !formerMemberSecret(name, true) {
			t.Errorf("a former member may not change %s", name)
		}
	}
	if formerMemberSecret("cred-1", true) || !formerMemberSecret("cred-1", false) {
		t.Error("other secrets: new ones only")
	}
}
