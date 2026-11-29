package web

import "testing"

// TestUpdateNowStaysOnTheMember: "Update now" of a dynamic DNS entry acts
// on this member's runner and address and is never passed on to the
// leader, which may not hold the address (ADR 0035).
func TestUpdateNowStaysOnTheMember(t *testing.T) {
	for path, local := range map[string]bool{
		"/api/v1/dynamic-dns/f5c10328-eb7b-46bc-8130-cf265dba135d/update": true,
		"/api/v1/dynamic-dns/f5c10328-eb7b-46bc-8130-cf265dba135d":        false,
		"/api/v1/dynamic-dns":  false,
		"/api/v1/filter-rules": false,
	} {
		if localOnly(path) != local {
			t.Errorf("localOnly(%s) = %v", path, !local)
		}
	}
}
