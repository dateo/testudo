package web

import (
	"net/http"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/wgrender"
)

// The caller's standing access (#146, ADR 0043): what they reach without
// asking, for the app's "Always available" section.

// standingView is one policy that gives the caller standing access.
type standingView struct {
	PolicyID   string `json:"policy_id"`
	Policy     string `json:"policy"`
	ResourceID string `json:"resource_id"`
	Resource   string `json:"resource"`
	Type       string `json:"type"`
	// Targets are the addresses the client reaches it at; Names its DNS
	// names.
	Targets  []string `json:"targets"`
	Names    []string `json:"names,omitempty"`
	Protocol string   `json:"protocol"`
	Ports    string   `json:"ports,omitempty"`
	// Device is the device step a device must meet, if any; Schedule the
	// time step's window and OpenNow whether it is open now.
	Device   *standingDevice `json:"device,omitempty"`
	Schedule string          `json:"schedule,omitempty"`
	OpenNow  bool            `json:"open_now"`
	// FromZones: used from the devices tied to the caller in these
	// zones, not through the VPN.
	FromZones []string `json:"from_zones,omitempty"`
}

type standingDevice struct {
	OS            string `json:"os,omitempty"`
	MinOSVersion  string `json:"min_os_version,omitempty"`
	ScreenLock    bool   `json:"screen_lock,omitempty"`
	DiskEncrypted bool   `json:"disk_encrypted,omitempty"`
	Managed       bool   `json:"managed,omitempty"`
	RequireMDM    bool   `json:"require_mdm,omitempty"`
	Compliant     bool   `json:"compliant,omitempty"`
	NotJailbroken bool   `json:"not_jailbroken,omitempty"`
}

// standingPause names the grant in force that pauses the standing access.
type standingPause struct {
	GrantID  string `json:"grant_id"`
	Resource string `json:"resource"`
}

type standingAnswer struct {
	Standing []standingView `json:"standing"`
	// PausedBy is set while a grant in force pauses all of it (ADR 0045).
	PausedBy *standingPause `json:"paused_by,omitempty"`
}

// handleMyStandingAccess lists the caller's standing access.
func (s *Server) handleMyStandingAccess(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	st := s.modelState()
	out := standingAnswer{Standing: []standingView{}}
	u := s.myUser(rec)
	if st == nil || u == nil {
		writeJSONResp(w, out)
		return
	}
	var peerGroups []string
	if p := devicePeer(st, rec.device); p != nil {
		for _, g := range p.Groups {
			peerGroups = append(peerGroups, g.ID)
		}
	}
	name := func(k model.Kind, id string) string {
		if e, ok := st.Get(k, id); ok {
			return e.GetMeta().Name
		}
		return id
	}
	now := time.Now()
	for _, pol := range wgrender.StandingPolicies(st, u, peerGroups) {
		e, _ := st.Get(model.KindAccessResource, pol.Resource.ID)
		res := e.(*model.AccessResource)
		v := standingView{PolicyID: pol.ID, Policy: pol.Name, ResourceID: res.ID, Resource: res.Name, Type: res.Type,
			Targets: wgrender.ResourceRoutes(st, res), Names: res.Names, Protocol: res.Protocol, Ports: res.Ports}
		if v.Targets == nil {
			v.Targets = []string{}
		}
		if d := pol.DeviceStep(); d != nil {
			v.Device = &standingDevice{OS: d.OS, MinOSVersion: d.MinOSVersion, ScreenLock: d.ScreenLock, DiskEncrypted: d.DiskEncrypted,
				Managed: d.Managed, RequireMDM: d.RequireMDM, Compliant: d.Compliant, NotJailbroken: d.NotJailbroken}
		}
		if ts := pol.TimeStep(); ts != nil {
			v.Schedule = ts.Window()
		}
		v.OpenNow, _ = pol.OpenAt(now, model.CalendarsOf(st))
		for _, z := range pol.FromZones() {
			v.FromZones = append(v.FromZones, name(model.KindZone, z.ID))
		}
		out.Standing = append(out.Standing, v)
	}
	if g := wgrender.StandingPausedBy(st, u.ID); g != nil {
		id := g.Request // the access manager's grant, as the app knows it
		if id == "" {
			id = g.ID
		}
		out.PausedBy = &standingPause{GrantID: id, Resource: name(model.KindAccessResource, g.Resource.ID)}
	}
	writeJSONResp(w, out)
}
