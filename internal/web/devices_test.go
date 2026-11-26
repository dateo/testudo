package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/secrets"
)

func TestDeviceDetailNeedsDiscoveryAndHidesPersonalData(t *testing.T) {
	// The route needs view on discovery.
	s := &Server{sessions: map[string]*sessionRecord{}, shared: &shared{sec: secrets.Store{Dir: t.TempDir()}}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/devices/{id}", s.protect(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	for perms, want := range map[string]int{"firewall:read": 403, "discovery:read": 204} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, signedIn(t, s, "GET", "/api/devices/x", perms))
		if w.Code != want {
			t.Errorf("%s: %d, want %d", perms, w.Code, want)
		}
	}

	// Who uses the device is personal.
	inv := discovery.NewInventory()
	inv.Observe(discovery.Device{IP: "192.168.1.50", MAC: "3C:52:82:11:22:33", OSHint: "Windows", Source: "dhcp_fp"})
	inv.Observe(discovery.Device{MAC: "3C:52:82:11:22:33", User: "alice", NACIdentity: "alice", NACRole: "staff", Switch: "sw1", SwitchPort: "Gi1/0/7", Source: "nac"})
	hidden, ok := deviceDetailOf(inv, "192.168.1.50", false)
	if !ok || hidden.User != "" || hidden.NACIdentity != "" || !hidden.PersonalHidden || hidden.NACRole != "staff" || hidden.SwitchPort != "Gi1/0/7" {
		t.Fatalf("without view.personal: %+v", hidden)
	}
	for _, e := range hidden.Evidence {
		if discovery.PersonalAttr(e.Attr) {
			t.Fatalf("personal evidence shown: %+v", e)
		}
	}
	if _, ok := hidden.Provenance[discovery.AttrUser]; ok {
		t.Fatal("the user's provenance is shown")
	}
	shown, _ := deviceDetailOf(inv, discovery.DeviceIDForMAC("3c:52:82:11:22:33"), true)
	if shown.User != "alice" || shown.PersonalHidden || shown.OS != "Windows" || shown.Provenance["os"].Source != "dhcp_fp" {
		t.Fatalf("with view.personal: %+v", shown)
	}
	if _, ok := deviceDetailOf(inv, "10.9.9.9", true); ok {
		t.Fatal("an unknown address found a device")
	}
}
