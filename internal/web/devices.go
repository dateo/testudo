package web

import (
	"net/http"
	"time"

	"github.com/noahzmr/testudo/internal/discovery"
)

// deviceDetail is one device with everything said about it: the resolved
// fields, and every evidence entry with its source, time and confidence,
// history included (docs/integration/adr-journeys.md, step 3.4).
type deviceDetail struct {
	deviceView
	// Personal, with view.personal on discovery only.
	User        string `json:"user,omitempty"`
	NACIdentity string `json:"nac_identity,omitempty"`

	ClientID        string               `json:"client_id,omitempty"`
	DHCPFingerprint string               `json:"dhcp_fingerprint,omitempty"`
	DHCPVendorClass string               `json:"dhcp_vendor,omitempty"`
	Certificate     string               `json:"certificate,omitempty"`
	AttachedMACs    []string             `json:"attached_macs,omitempty"`
	Services        []string             `json:"services,omitempty"`
	FirstSeen       string               `json:"first_seen"`
	LastSeen        string               `json:"last_seen"`
	Evidence        []discovery.Evidence `json:"evidence"`
	// Personal says whether personal entries were left out.
	PersonalHidden bool `json:"personal_hidden,omitempty"`
}

// handleDevice answers GET /api/devices/{id}: the ID or one folded into
// it, or an address the device has now.
func (s *Server) handleDevice(w http.ResponseWriter, r *http.Request) {
	inv := s.Engine.Inventory()
	if inv == nil {
		http.Error(w, "no inventory", http.StatusServiceUnavailable)
		return
	}
	out, ok := deviceDetailOf(inv, r.PathValue("id"), s.mayHere(principalOf(r), "view.personal", "discovery"))
	if !ok {
		http.Error(w, "no such device", http.StatusNotFound)
		return
	}
	writeJSONResp(w, out)
}

// deviceDetailOf is a device's detail; personal says whether the caller
// may see who uses it.
func deviceDetailOf(inv *discovery.Inventory, key string, personal bool) (deviceDetail, bool) {
	d, ok := inv.Device(key)
	if !ok {
		d, ok = inv.ByAddress(key)
	}
	if !ok {
		return deviceDetail{}, false
	}
	ev, _ := inv.Evidence(d.ID)
	out := deviceDetail{deviceView: deviceViewOf(d), ClientID: d.ClientID, DHCPFingerprint: d.DHCPFingerprint,
		DHCPVendorClass: d.DHCPVendorClass, Certificate: d.Certificate, AttachedMACs: d.AttachedMACs, Services: d.Services,
		FirstSeen: d.FirstSeen.UTC().Format(time.RFC3339), LastSeen: d.LastSeen.UTC().Format(time.RFC3339),
		Evidence: []discovery.Evidence{}}
	if personal {
		out.User, out.NACIdentity = d.User, d.NACIdentity
		for k, v := range d.Provenance {
			out.Provenance[k] = v
		}
	}
	for _, e := range ev {
		if discovery.PersonalAttr(e.Attr) && !personal {
			out.PersonalHidden = true
			continue
		}
		out.Evidence = append(out.Evidence, e)
	}
	return out, true
}

// suggestionView is a merge suggestion with the devices it names.
type suggestionView struct {
	Devices []deviceView `json:"devices"`
	Reasons []string     `json:"reasons"`
}

// handleDeviceSuggestions answers GET /api/devices/suggestions: devices
// that may be one machine and why (step 3.5).
func (s *Server) handleDeviceSuggestions(w http.ResponseWriter, _ *http.Request) {
	inv := s.Engine.Inventory()
	if inv == nil {
		writeJSONResp(w, []suggestionView{})
		return
	}
	writeJSONResp(w, suggestionsOf(inv))
}

func suggestionsOf(inv *discovery.Inventory) []suggestionView {
	out := []suggestionView{}
	for _, sg := range inv.Suggestions() {
		v := suggestionView{Reasons: sg.Reasons}
		for _, id := range sg.Devices {
			if d, ok := inv.Device(id); ok {
				v.Devices = append(v.Devices, deviceViewOf(d))
			}
		}
		if len(v.Devices) == len(sg.Devices) {
			out = append(out, v)
		}
	}
	return out
}
