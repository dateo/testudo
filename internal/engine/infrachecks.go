package engine

import (
	"context"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netcheck"
)

// Checks against Testudo (network devices ADR N8): what the devices report
// set against this node's model, run when asked (the device pages, the
// Network devices overview).

// errorWindow is how far back an error rate looks.
const errorWindow = 15 * time.Minute

// InfraFindings runs the checks; device narrows them to one device.
func (e *Engine) InfraFindings(ctx context.Context, device string) ([]netcheck.Finding, error) {
	if e.store == nil || e.conf.store == nil {
		return []netcheck.Finding{}, nil
	}
	devs, err := e.store.InfraDevices(ctx)
	if err != nil {
		return nil, err
	}
	st := e.conf.store.Current()
	in := e.checkInput(st, devs)
	out := []netcheck.Finding{}
	for _, f := range netcheck.Run(in) {
		if device == "" || f.Device == device {
			out = append(out, f)
		}
	}
	return out, nil
}

// checkInput gathers what the checks read.
func (e *Engine) checkInput(st *confstore.State, devs []infra.Device) netcheck.Input {
	m := infra.Build(devs)
	in := netcheck.Input{Devices: devs, Map: m, Roles: infra.Roles(devs, m), Now: time.Now()}
	for _, d := range devs {
		if d.Profile == "local" {
			in.Self = d.ID
		}
	}
	site, node := e.locate(st)
	zoneOf := map[string]string{} // interface device -> zone name
	for _, o := range st.List(model.KindInterface) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		i := o.(*model.Interface)
		zone := ""
		if z, ok := st.Get(model.KindZone, i.Zone.ID); ok && i.Zone.ID != "" {
			zone = z.GetMeta().Name
		}
		zoneOf[i.Device] = zone
		ti := netcheck.TInterface{Device: i.Device, Zone: zone}
		for _, a := range i.Addresses {
			if p, err := netip.ParsePrefix(a); err == nil {
				ti.Networks = append(ti.Networks, p.Masked())
			}
		}
		in.Interfaces = append(in.Interfaces, ti)
	}
	for _, o := range st.List(model.KindVLAN) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		v := o.(*model.VLAN)
		parent := ""
		if p, ok := st.Get(model.KindInterface, v.Parent.ID); ok {
			parent = p.(*model.Interface).Device
		}
		in.VLANs = append(in.VLANs, netcheck.TVLAN{Port: parent, VID: v.VID, Device: v.Device, Zone: zoneOf[v.Device]})
		for i := range in.Interfaces {
			if in.Interfaces[i].Device == v.Device {
				in.Interfaces[i].VLAN = v.VID
			}
		}
	}
	for _, o := range st.List(model.KindHost) {
		h := o.(*model.Host)
		th := netcheck.THost{ID: h.ID, Name: h.Name, MAC: infra.NormMAC(h.MAC)}
		for _, a := range h.Addresses {
			if ad, err := netip.ParseAddr(a); err == nil {
				th.Addresses = append(th.Addresses, ad)
			}
		}
		in.Hosts = append(in.Hosts, th)
	}
	for _, o := range st.List(model.KindFirmwareBaseline) {
		b := o.(*model.FirmwareBaseline)
		nb := netcheck.Baseline{Vendor: b.Vendor, Models: b.Models, MinimumVersion: b.MinimumVersion}
		if t, err := time.Parse("2006-01-02", b.EndOfSupport); err == nil {
			nb.EndOfSupport = t
		}
		in.Baselines = append(in.Baselines, nb)
	}
	for _, o := range st.List(model.KindCheckException) {
		c := o.(*model.CheckException)
		ex := netcheck.Exception{ID: c.ID, Check: c.Check, Subject: c.Subject, Reason: c.Reason}
		if c.Until != nil {
			ex.Until = *c.Until
		}
		in.Exceptions = append(in.Exceptions, ex)
	}
	for _, s := range e.Controllers() {
		for _, ap := range s.APs {
			for _, w := range ap.WLANs {
				if w.VLAN > 0 {
					in.WLANs = append(in.WLANs, netcheck.WLAN{AP: ap.Name, SSID: w.SSID, VLAN: w.VLAN})
				}
			}
		}
	}
	e.infra.mu.Lock()
	in.Moves = append(in.Moves, e.infra.moves...)
	in.ErrorRate = map[string]map[int]float64{}
	for k, c := range e.infra.counters {
		dev, idx, ok := strings.Cut(k, "|")
		if !ok || c.old.at.IsZero() {
			continue
		}
		frames := float64((c.inPkts + c.outPkts) - (c.old.inPkts + c.old.outPkts))
		errs := float64(c.errs - c.old.errs)
		if frames <= 0 || errs < 0 {
			continue
		}
		if in.ErrorRate[dev] == nil {
			in.ErrorRate[dev] = map[int]float64{}
		}
		if n, err := strconv.Atoi(idx); err == nil {
			in.ErrorRate[dev][n] = errs / frames
		}
	}
	e.infra.mu.Unlock()
	return in
}

// noteMoves keeps the last day's MAC moves for the checks.
func (e *Engine) noteMoves(moves []netcheck.Move, now time.Time) {
	e.infra.mu.Lock()
	defer e.infra.mu.Unlock()
	kept := e.infra.moves[:0]
	for _, m := range e.infra.moves {
		if now.Sub(m.At) < 24*time.Hour {
			kept = append(kept, m)
		}
	}
	e.infra.moves = append(kept, moves...)
}
