package engine

import (
	"context"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/svcstage"
)

// What the rest of Testudo knows about devices becomes evidence in the
// inventory (docs/integration/adr-journeys.md, step 3.3): the DHCP
// server's leases, NAC's RADIUS requests, the identity map and where the
// switches learned each MAC. The packets clients send come in through
// discovery.DHCPListener; LLDP and SNMP observe on their own.

const evidenceFeedEvery = time.Minute

func (e *Engine) feedEvidenceLoop(ctx context.Context) {
	t := time.NewTicker(evidenceFeedEvery)
	defer t.Stop()
	for {
		e.feedEvidence(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (e *Engine) feedEvidence(ctx context.Context) {
	if e.inventory == nil {
		return
	}
	for _, d := range e.leaseEvidence(ctx) {
		e.inventory.Observe(d)
	}
	for _, d := range e.nacEvidence() {
		e.inventory.Observe(d)
	}
	for _, d := range e.identityEvidence() {
		e.inventory.Observe(d)
	}
	for _, d := range e.switchEvidence(ctx) {
		e.inventory.Observe(d)
	}
}

// leaseEvidence: an active lease is the DHCP server's word for a MAC's
// address, the name it asked for and its client ID.
func (e *Engine) leaseEvidence(ctx context.Context) []discovery.Device {
	if e.conf.services == nil {
		return nil
	}
	res := e.conf.services.Applied()
	if res == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	leases, err := e.serviceLeases(ctx, res)
	if err != nil {
		return nil
	}
	return leasesAsEvidence(leases, time.Now())
}

func leasesAsEvidence(leases []svcstage.Lease, now time.Time) []discovery.Device {
	var out []discovery.Device
	for _, l := range leases {
		if !l.Active(now) || l.HWAddress == "" {
			continue
		}
		id := l.ClientID
		if l.V6 {
			id = l.DUID
		}
		out = append(out, discovery.Device{IP: l.Address, MAC: strings.ToUpper(l.HWAddress), Hostname: l.Hostname, ClientID: id, Source: "dhcp", Reporter: "kea", NotLive: true})
	}
	return out
}

// nacEvidence: a RADIUS request says who authenticated on which switch
// port, and the role NAC gave them.
func (e *Engine) nacEvidence() []discovery.Device { return nacAsEvidence(e.nacAllSessions()) }

func nacAsEvidence(sessions []nacSession) []discovery.Device {
	var out []discovery.Device
	for _, s := range sessions {
		r := s.Request
		if r.MAC == "" {
			continue
		}
		identity := r.Inner
		if identity == "" && r.EAPType != "" {
			identity = r.User
		}
		if identity == "" {
			identity = r.Cert.CN
		}
		d := discovery.Device{MAC: strings.ToUpper(r.MAC), IP: s.Addr, NACIdentity: identity, NACRole: s.Decision.Role,
			Switch: r.Client, SwitchPort: r.Port, Source: "nac", Reporter: s.From, NotLive: true}
		// 802.1X names a person; MAB (no EAP) names only the MAC.
		if r.EAPType != "" {
			d.User = identity
		}
		out = append(out, d)
	}
	return out
}

// identityEvidence: the identity map binds addresses on the LAN to the
// users signed in there (RADIUS accounting, the portal, directories).
func (e *Engine) identityEvidence() []discovery.Device {
	if e.lan.m == nil {
		return nil
	}
	var out []discovery.Device
	for _, x := range e.lan.m.List() {
		if x.User == "" || x.Ended {
			continue
		}
		out = append(out, discovery.Device{IP: x.Address, User: x.User, Source: "identity", Reporter: x.NAS, NotLive: true})
	}
	return out
}

// switchEvidence: the edge port each known MAC was learned on, from the
// switches' tables (prompt 9).
func (e *Engine) switchEvidence(ctx context.Context) []discovery.Device {
	if e.store == nil {
		return nil
	}
	devs, err := e.store.InfraDevices(ctx)
	if err != nil || len(devs) == 0 {
		return nil
	}
	self := ""
	for _, d := range devs {
		if d.Profile == "local" {
			self = d.ID
		}
	}
	m := infra.Build(devs)
	roles := infra.Roles(devs, m)
	var out []discovery.Device
	for _, d := range e.inventory.Snapshot() {
		if d.MAC == "" {
			continue
		}
		loc, ok := infra.Locate(devs, m, roles, d.MAC, self)
		if !ok || loc.Port == "" {
			continue
		}
		name := loc.Name
		if name == "" {
			name = loc.Device
		}
		out = append(out, discovery.Device{MAC: d.MAC, Switch: name, SwitchPort: loc.Port, VLAN: loc.VLAN, Source: "mac_table", Reporter: loc.Device, NotLive: true})
	}
	return out
}
