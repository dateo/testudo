package confapi

import "testing"

// Routes that answered anyone signed in, whatever they held: a user who
// may read only the firewall learns nothing about credentials, and one who
// may change nothing makes no change sets (need-to-know).
func TestNarrowUsersGetNoCredentialStatusOrChangeSets(t *testing.T) {
	r := newRig(t)
	if res := r.do("fwonly", "GET", "/api/v1/credentials/status", nil); res.status != 403 {
		t.Errorf("credential status for firewall:read: %d, want 403", res.status)
	}
	if res := r.do("viewer", "GET", "/api/v1/credentials/status", nil); res.status != 200 {
		t.Errorf("credential status for a reader of everything: %d", res.status)
	}
	for _, u := range []string{"viewer", "fwonly"} {
		if res := r.do(u, "POST", "/api/v1/changesets", `{"name": "x"}`); res.status != 403 {
			t.Errorf("%s makes a change set: %d, want 403", u, res.status)
		}
	}
	if res := r.do("bob", "POST", "/api/v1/changesets", `{"name": "x"}`); res.status != 201 {
		t.Errorf("a firewall writer makes a change set: %d %s", res.status, res.body)
	}
}

// The audit and identity logs are for administrators and auditors; a
// reader of everything does not see who signed in or changed what. Testing
// a name takes the diagnose action.
func TestAuditIsForAdminsAndAuditors(t *testing.T) {
	cases := map[string][]string{
		"admin":     {"*:write"},
		"auditor":   RolePermissions("auditor"),
		"sysadmin":  {"*:read", "system:write"},
		"viewer":    {"*:read"},
		"sysreader": {"system:read"},
		"operator":  RolePermissions("operator"),
		"approver":  RolePermissions("approver"),
		"iam":       {"*:read", "iam:write"},
		"scoped":    {"*:view.personal@site:00000000-0000-4000-8000-000000000001"},
	}
	want := map[string]bool{"admin": true, "auditor": true, "sysadmin": true}
	for name, perms := range cases {
		if got := mayReadAudit(Identity{Name: name, Permissions: perms}); got != want[name] {
			t.Errorf("%s reads the audit log: %v, want %v", name, got, want[name])
		}
	}
	r := newContractRig(t)
	users["t-auditor"] = Identity{Name: "t-auditor", Permissions: RolePermissions("auditor")}
	t.Cleanup(func() { delete(users, "t-auditor") })
	for _, path := range []string{"/api/v1/audit", "/api/v1/logs?category=audit", "/api/v1/logs?category=identity"} {
		if res := r.do("viewer", "GET", path, nil); res.status != 403 {
			t.Errorf("viewer %s: %d, want 403", path, res.status)
		}
		if res := r.do("t-auditor", "GET", path, nil); res.status == 403 {
			t.Errorf("auditor %s: 403 (%s)", path, res.body)
		}
	}
	if res := r.do("viewer", "GET", "/api/v1/logs?category=system", nil); res.status == 403 {
		t.Errorf("viewer system log: 403")
	}
	for u, want := range map[string]int{"viewer": 403, "fwonly": 403, "bob": 200, "admin": 200} {
		res := r.do(u, "POST", "/api/v1/settings/effective/test", `{"name": "example.org"}`)
		if (res.status == 403) != (want == 403) {
			t.Errorf("%s tests a name: %d", u, res.status)
		}
	}
}

// whoami says what the console hides: the audit log and the tests that
// make the node reach out.
func TestWhoamiSaysWhatTheConsoleHides(t *testing.T) {
	r := newRig(t)
	for u, want := range map[string][2]bool{"admin": {true, true}, "viewer": {false, false}, "bob": {false, true}} {
		can, _ := r.do(u, "GET", "/api/v1/whoami", nil).json(t)["can"].(map[string]any)
		if can["audit"] != want[0] || can["diagnose"] != want[1] {
			t.Errorf("%s: can %v, want audit %v diagnose %v", u, can, want[0], want[1])
		}
	}
}
