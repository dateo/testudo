package svcrender

import (
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// J1-J3 of docs/development/testing/journeys.md: what DNS and DHCP publish about a
// host follows the host. The record and the reservation refer to the host
// (ADR I3); nas2 was made at .60 with its record and reservation, then
// moved to .61 and got a new network card.
func TestJourneyJ3RecordsFollowTheirHost(t *testing.T) {
	host := model.Ref[model.Host]{ID: id(50)}
	st := lan(t,
		&model.Host{Meta: meta(50, "nas2"), Addresses: []string{"192.168.1.61", "2001:db8:1::61"}, MAC: "52:54:00:bb:00:02"},
		&model.DNSRecord{Meta: meta(51, "nas2-a"), Host: "nas2.home.arpa", Type: "A", Target: host},
		&model.DNSRecord{Meta: meta(52, "nas2-aaaa"), Host: "nas2.home.arpa", Type: "AAAA", Target: host},
	)
	res := render(t, st, fw1)
	contains(t, "unbound.conf", res.Files[UnboundConf],
		`local-data: 'nas2.home.arpa. 3600 IN A 192.168.1.61'`,
		`local-data: '61.1.168.192.in-addr.arpa. 3600 IN PTR nas2.home.arpa.'`,
		`local-data: 'nas2.home.arpa. 3600 IN AAAA 2001:db8:1::61'`)
	if strings.Contains(res.Files[UnboundConf], "192.168.1.60") {
		t.Error("the old address is still published")
	}
}

func TestReservationFollowsItsHost(t *testing.T) {
	// The host comes first: the scope's reservation refers to it.
	st := lanWith(t, []model.Entity{&model.Host{Meta: meta(60, "printer2"), Addresses: []string{"10.9.9.9", "192.168.1.62"}, MAC: "52:54:00:cc:00:03"}}, func(objs []model.Entity) {
		for _, e := range objs {
			if sc, ok := e.(*model.DHCPScope); ok && sc.Name == "lan4" {
				sc.Reservations = append(sc.Reservations, model.DHCPReservation{HostRef: model.Ref[model.Host]{ID: id(60)}})
			}
		}
	})
	k4 := render(t, st, fw1).Files[Kea4Conf]
	// The host's address inside the subnet, its MAC and its name.
	contains(t, "kea-dhcp4.conf", k4, `"hw-address": "52:54:00:cc:00:03"`, `"ip-address": "192.168.1.62"`, `"hostname": "printer2.home.arpa"`)
}

// J10: an interface renamed in the model (its device) is followed by the
// DHCP scope and the resolver that refer to it by ID: the rendered Kea and
// Unbound use the new device. References by device name (from before
// IDs) are a consistency finding instead (netcheck interface-by-name).
func TestJourneyJ10RenamedInterfaceIsFollowed(t *testing.T) {
	byID := func(device string) func([]model.Entity) {
		return func(objs []model.Entity) {
			for _, e := range objs {
				switch o := e.(type) {
				case *model.Interface:
					o.Device = device
				case *model.DHCPScope:
					o.Interface = model.Ref[model.Interface]{ID: id(10)}
				case *model.RouterAdvert:
					o.Interface = model.Ref[model.Interface]{ID: id(10)}
				case *model.DNSResolver:
					o.Interfaces = []model.Ref[model.Interface]{{ID: id(10)}}
				case *model.NTPService:
					o.Interfaces = []model.Ref[model.Interface]{{ID: id(10)}}
				}
			}
		}
	}
	for _, dev := range []string{"lan", "lan-renamed"} {
		res := render(t, lanWith(t, nil, byID(dev)), fw1)
		contains(t, "kea-dhcp4.conf", res.Files[Kea4Conf], `"interfaces": [ "`+dev+`" ]`)
		if dev != "lan" && strings.Contains(res.Files[Kea4Conf], `"lan"`) {
			t.Errorf("the old device name is still rendered:\n%s", res.Files[Kea4Conf])
		}
	}
}
