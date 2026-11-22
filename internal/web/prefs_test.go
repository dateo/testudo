package web

import (
	"encoding/json"
	"testing"
)

// Preferences live in the replicated secret store: what one member saves,
// another reads, and users do not see each other's.
func TestPreferencesFollowTheUserAcrossMembers(t *testing.T) {
	dir := t.TempDir()
	a, b := prefStore{member(dir).shared}, prefStore{member(dir).shared}
	if err := a.SavePrefs("alice@example.com", map[string]json.RawMessage{"table:alias": json.RawMessage(`{"hidden":["scope"]}`)}); err != nil {
		t.Fatal(err)
	}
	if got := string(b.LoadPrefs("alice@example.com")["table:alias"]); got != `{"hidden":["scope"]}` {
		t.Errorf("other member: %q", got)
	}
	if got := b.LoadPrefs("bob"); len(got) != 0 {
		t.Errorf("bob: %v", got)
	}
	if n := prefsName("alice@example.com"); len(n) > 63 || n == prefsName("bob") {
		t.Errorf("entry name %q", n)
	}
}
