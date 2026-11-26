package svcrender

import (
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/testutil"
)

// J1-J3 of docs/integration/journeys.md: what DNS and DHCP publish about a
// host follows the host. A DNS record and a DHCP reservation hold the
// host's address and hardware address as copies, so when the host moves
// they keep the old ones. Expected to fail until the journeys are built.
func TestJourneyJ3RecordsFollowTheirHost(t *testing.T) {
	testutil.KnownBroken(t, "J3", func(t testing.TB) {
		// nas was made at 192.168.1.60 with its record and reservation
		// offered from the host form; it then moved to .61 and got a new
		// network card.
		st := lan(t,
			&model.Host{Meta: meta(50, "nas2"), Addresses: []string{"192.168.1.61"}, MAC: "52:54:00:bb:00:02"},
			&model.DNSRecord{Meta: meta(51, "nas2"), Host: "nas2.home.arpa", Type: "A", Value: "192.168.1.60"},
		)
		u := render(t, st, fw1).Files[UnboundConf]
		if !strings.Contains(u, "nas2.home.arpa. 3600 IN A 192.168.1.61") {
			t.Fatalf("nas2's record does not follow the host to .61")
		}
	})
}
