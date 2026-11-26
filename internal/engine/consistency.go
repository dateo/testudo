package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/health"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netcheck"
)

// The consistency checker (ADR I5 of docs/integration/adr-journeys.md):
// where the model disagrees with itself or with what the network shows,
// as findings with fixes. It runs on demand and every five minutes, and
// System › Health says how many are open.

const consistencyEvery = 5 * time.Minute

// ConsistencyFindings runs the consistency checks.
func (e *Engine) ConsistencyFindings(ctx context.Context) ([]netcheck.Finding, error) {
	if e.conf.store == nil {
		return []netcheck.Finding{}, nil
	}
	st := e.conf.store.Current()
	in := consistencyInput(st)
	in.Now = time.Now()
	if inv := e.Inventory(); inv != nil {
		for _, d := range inv.Snapshot() {
			in.Devices = append(in.Devices, netcheck.DeviceFact{Addresses: d.Addresses, MAC: d.MAC, LastSeen: d.LastSeen})
		}
	}
	if v, err := e.DHCPLeases(ctx); err == nil {
		if ls, ok := v.([]LeaseView); ok {
			for _, l := range ls {
				if l.Active && l.HWAddress != "" {
					in.Leases = append(in.Leases, netcheck.LeaseFact{Address: l.Address, MAC: l.HWAddress})
				}
			}
		}
	}
	out := netcheck.Consistency(in)
	if out == nil {
		out = []netcheck.Finding{}
	}
	return out, nil
}

// consistencyInput is what the model says, for the checks.
func consistencyInput(st *confstore.State) netcheck.ModelInput {
	var in netcheck.ModelInput
	hosts := map[string]*model.Host{}
	byMAC := map[string]*model.Host{}
	for _, o := range st.List(model.KindHost) {
		h := o.(*model.Host)
		hosts[h.ID] = h
		if h.MAC != "" {
			byMAC[strings.ToLower(h.MAC)] = h
		}
		f := netcheck.HostFact{ID: h.ID, Name: h.Name, Version: h.Version, MAC: h.MAC, Created: h.CreatedAt}
		for _, a := range h.Addresses {
			if ip, err := netip.ParseAddr(a); err == nil {
				f.Addresses = append(f.Addresses, ip.Unmap().String())
			}
		}
		in.Hosts = append(in.Hosts, f)
	}
	for _, o := range st.List(model.KindDNSRecord) {
		r := o.(*model.DNSRecord)
		in.Records = append(in.Records, netcheck.RecordFact{ID: r.ID, Name: r.Name, FQDN: r.Host, Type: r.Type, Version: r.Version,
			Values: st.RecordValues(r), TargetHost: r.Target.ID})
	}
	in.LinkRecord = func(recordID, hostID string) []byte {
		o, ok := st.Get(model.KindDNSRecord, recordID)
		if !ok {
			return nil
		}
		r := o.(*model.DNSRecord)
		r.Target, r.Value = model.Ref[model.Host]{ID: hostID}, ""
		b, _ := json.Marshal(r)
		return b
	}
	for _, o := range st.List(model.KindDHCPScope) {
		sc := o.(*model.DHCPScope)
		_, subnet, _ := net.ParseCIDR(sc.Subnet)
		for i, x := range sc.Reservations {
			f, _ := st.FollowReservation(x, subnet)
			rf := netcheck.ReservationFact{ScopeID: sc.ID, ScopeName: sc.Name, ScopeVersion: sc.Version, Index: i,
				Address: f.Address, MAC: f.MAC, Host: x.HostRef.ID}
			// The fix of a copy: the reservation refers to its host.
			if h := byMAC[strings.ToLower(x.MAC)]; x.HostRef.ID == "" && h != nil {
				c := *sc
				c.Reservations = append([]model.DHCPReservation(nil), sc.Reservations...)
				c.Reservations[i] = model.DHCPReservation{HostRef: model.Ref[model.Host]{ID: h.ID}, Hostname: x.Hostname}
				rf.LinkObject, _ = json.Marshal(&c)
			}
			in.Reservations = append(in.Reservations, rf)
		}
	}
	for _, o := range st.List(model.KindNACEndpoint) {
		ep := o.(*model.NACEndpoint)
		if ep.Host.ID == "" {
			continue
		}
		f := netcheck.EndpointFact{ID: ep.ID, Name: ep.Name, MAC: ep.MAC, Host: ep.Host.ID, Version: ep.Version}
		if h := hosts[ep.Host.ID]; h != nil && h.MAC != "" {
			c := *ep
			c.MAC = strings.ToLower(h.MAC)
			f.FixObject, _ = json.Marshal(&c)
		}
		in.Endpoints = append(in.Endpoints, f)
	}
	for _, u := range st.InterfacesByName() {
		k, _ := model.Lookup(string(u.Kind))
		in.ByName = append(in.ByName, netcheck.RefFact{Kind: string(u.Kind), Plural: k.Plural, ID: u.ID, Name: u.Name})
	}
	for _, o := range st.List(model.KindCheckException) {
		c := o.(*model.CheckException)
		ex := netcheck.Exception{ID: c.ID, Check: c.Check, Subject: c.Subject, Reason: c.Reason}
		if c.Until != nil {
			ex.Until = *c.Until
		}
		in.Exceptions = append(in.Exceptions, ex)
	}
	return in
}

// consistencyLoop reports the open findings in System › Health.
func (e *Engine) consistencyLoop(ctx context.Context) {
	t := time.NewTicker(consistencyEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		fs, err := e.ConsistencyFindings(ctx)
		if err != nil {
			continue
		}
		open := 0
		for _, f := range fs {
			if f.Intended == nil && f.Severity != netcheck.Info {
				open++
			}
		}
		const name = "model consistency"
		if open == 0 {
			e.MarkSubsystem(name, false, health.StateOK, "", "")
			continue
		}
		e.MarkSubsystem(name, false, health.StateDegraded, fmt.Sprintf("%d findings where the model disagrees with itself or the network", open),
			"See Objects › Hosts & groups › Consistency")
	}
}
