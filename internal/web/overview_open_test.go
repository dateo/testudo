package web

import (
	"testing"

	"github.com/dateo/testudo/internal/identity"
)

// The console learns which overviews a session may open, so it asks for
// none it would be refused (#155, #162).
func TestOpenOverviewsFollowTheRole(t *testing.T) {
	s, _ := mobileServer(t)
	desk := &sessionRecord{principal: identity.Principal{Permissions: []string{"access.voucher_batch:view", "access.voucher_batch:create"}}}
	open := s.openOverviews(desk)
	if len(open) != len(overviewAreas) {
		t.Fatalf("every listed overview is named: %v", open)
	}
	for area, ok := range open {
		if ok {
			t.Errorf("a voucher clerk may open the %s overview", area)
		}
	}
	reader := &sessionRecord{principal: identity.Principal{Permissions: identity.BuiltinRoles[identity.RoleReadOnly]}}
	for area, ok := range s.openOverviews(reader) {
		if !ok {
			t.Errorf("read-only may not open the %s overview", area)
		}
	}
}
