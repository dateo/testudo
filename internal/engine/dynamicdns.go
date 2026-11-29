package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"path/filepath"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/ddns"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/health"
	"github.com/noahzmr/testudo/internal/model"
)

// Dynamic DNS (docs/decisions/0035-dynamic-dns.md, DD2): an engine loop,
// not a kernel stage. Every minute it looks at the address of each
// enabled entry and updates the provider when the address changed, the
// refresh is due, or the entry or its credential changed; the state is
// kept in SQLite (dynamic_dns_state). On an HA pair only the node that
// holds the pair's addresses updates (as ACME, ADR 0019).

// ddnsSubsystem is the name of the subsystem in System › Health.
const ddnsSubsystem = "dynamic-dns"

// ddnsPresetsFile is the node's own list of dyndns2 presets, read in
// place of the list that ships.
func (e *Engine) ddnsPresetsFile() string {
	return filepath.Join(e.cfg.StorageDir, "dynamic-dns-presets.json")
}

// DynamicDNSPresets are the dyndns2 presets of this node.
func (e *Engine) DynamicDNSPresets() ([]ddns.Preset, error) { return ddns.Presets(e.ddnsPresetsFile()) }

// newDDNSRunner wires the runner to this node.
func (e *Engine) newDDNSRunner() *ddns.Runner {
	cl := ddns.DefaultClient("")
	return ddns.NewRunner(ddns.Env{
		Holder:  e.ddnsHolder,
		Address: e.ddnsAddress,
		Secret:  e.ddnsSecret,
		Send:    cl.Update,
		Load: func(ctx context.Context) (map[string]ddns.State, error) {
			out := map[string]ddns.State{}
			if e.store == nil {
				return out, nil
			}
			raw, err := e.store.DynamicDNSStates(ctx)
			if err != nil {
				return nil, err
			}
			for id, b := range raw {
				var st ddns.State
				if json.Unmarshal(b, &st) == nil {
					out[id] = st
				}
			}
			return out, nil
		},
		Save: func(ctx context.Context, id string, st ddns.State) error {
			if e.store == nil {
				return nil
			}
			b, _ := json.Marshal(st)
			return e.store.SaveDynamicDNSState(ctx, id, b)
		},
		Delete: func(ctx context.Context, id string) error {
			if e.store == nil {
				return nil
			}
			return e.store.DeleteDynamicDNSState(ctx, id)
		},
		Audit: func(ctx context.Context, actor string, x *model.DynamicDNS, old, now ddns.Addrs, a ddns.Answer) {
			args, _ := json.Marshal(map[string]any{"entry": x.Name, "id": x.ID, "provider": x.Provider, "names": x.Hostnames,
				"old": old.String(), "new": now.String(), "answer": a.Text, "class": a.Class})
			var err error
			if !a.Class.OK() {
				err = fmt.Errorf("%s: %s", a.Class, a.Text)
			}
			e.auditOp(ctx, actor, "dynamic_dns.update", string(args), err)
		},
		Alert: func(sev, msg string) {
			if e.bus != nil {
				e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: ddnsSubsystem,
					Payload: events.AnomalyPayload{Severity: sev, Message: msg}})
			}
		},
	})
}

// ddnsHolder says whether this node updates: outside an HA pair always,
// in an enabled pair only the node that holds its addresses.
func (e *Engine) ddnsHolder(*model.DynamicDNS) (bool, string) {
	if pair, active := e.pairRole(e.conf.store.Current()); pair && !active {
		return false, "the HA partner holds the addresses and updates the names"
	}
	return true, ""
}

// ddnsAddress is the address an entry publishes now: the interface's own
// (as netops lists the devices) or the lookup's.
func (e *Engine) ddnsAddress(ctx context.Context, x *model.DynamicDNS) (ddns.Addrs, string, error) {
	if x.AddressFrom == "lookup" {
		var a ddns.Addrs
		var errs []error
		if x.Family != "ipv6" {
			v4, err := ddns.Lookup(ctx, x.LookupURL, "tcp4", 15*time.Second)
			a.V4 = v4
			if err != nil {
				errs = append(errs, fmt.Errorf("IPv4 lookup: %w", err))
			}
		}
		if x.Family == "ipv6" || x.Family == "both" {
			v6, err := ddns.Lookup(ctx, x.LookupURL, "tcp6", 15*time.Second)
			a.V6 = v6
			if err != nil {
				errs = append(errs, fmt.Errorf("IPv6 lookup: %w", err))
			}
		}
		a = a.Family(x.Family)
		if a.Empty() && len(errs) > 0 {
			return a, "", errs[0]
		}
		var warn string
		if ddns.IsCGNAT(a.V4) {
			warn = "the lookup answers a carrier-grade NAT address: the line cannot be reached from outside"
		}
		return a, warn, nil
	}
	dev, err := e.ddnsDevice(x)
	if err != nil {
		return ddns.Addrs{}, "", err
	}
	cidrs, err := e.deviceAddrs(dev)
	if err != nil {
		return ddns.Addrs{}, "", err
	}
	a, warn := ddns.FromInterface(cidrs, x.Family)
	return a, warn, nil
}

// ddnsDevice is the kernel device of an entry's interface.
func (e *Engine) ddnsDevice(x *model.DynamicDNS) (string, error) {
	o, ok := e.conf.store.Current().Get(model.KindInterface, x.Interface.ID)
	if !ok {
		return "", fmt.Errorf("the interface of the entry does not exist")
	}
	return o.(*model.Interface).Device, nil
}

// deviceAddrs are a device's addresses in CIDR form, as netops lists them
// (the standard library's view when there is no netops).
func (e *Engine) deviceAddrs(dev string) ([]string, error) {
	if e.netops != nil {
		ifs, err := e.netops.ListIfaces()
		if err != nil {
			return nil, err
		}
		for _, i := range ifs {
			if i.Name == dev {
				return i.Addrs, nil
			}
		}
		return nil, fmt.Errorf("the device %s is not on this node", dev)
	}
	ifc, err := net.InterfaceByName(dev)
	if err != nil {
		return nil, fmt.Errorf("the device %s is not on this node", dev)
	}
	addrs, err := ifc.Addrs()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(addrs))
	for _, a := range addrs {
		out = append(out, a.String())
	}
	return out, nil
}

// ddnsSecret is the entry's credential: its user name and value, and a
// fingerprint of the credential object (when and by whom the value was
// set), so a new value resumes a stopped entry.
func (e *Engine) ddnsSecret(x *model.DynamicDNS) (string, string, string, error) {
	st := e.conf.store.Current()
	o, ok := st.Get(model.KindCredential, x.Credential.ID)
	if !ok {
		return "", "", "", fmt.Errorf("the credential of the entry does not exist")
	}
	c := o.(*model.Credential)
	v, err := e.credentialBytes(c.ID)
	if err != nil {
		return "", "", "", fmt.Errorf("the credential %s has no value on this node", c.Name)
	}
	b, _ := json.Marshal(c)
	return c.Username, string(v), string(b), nil
}

// ddnsEntries are the entries that apply to this node, with their
// overrides.
func (e *Engine) ddnsEntries(st *confstore.State) []*model.DynamicDNS {
	site, node := e.locate(st)
	var out []*model.DynamicDNS
	for _, o := range st.List(model.KindDynamicDNS) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			continue
		}
		out = append(out, eff.(*model.DynamicDNS))
	}
	return out
}

// dynamicDNSLoop runs the runner every minute, and at once after a change
// of the model.
func (e *Engine) dynamicDNSLoop(ctx context.Context) {
	changes, cancel := e.conf.store.Subscribe(16)
	defer cancel()
	tick := time.NewTicker(ddns.Every)
	defer tick.Stop()
	for {
		entries := e.ddnsEntries(e.conf.store.Current())
		if len(entries) > 0 || len(e.conf.ddns.Status()) > 0 {
			e.conf.ddns.Tick(ctx, entries)
			e.ddnsHealth()
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case _, ok := <-changes:
			if !ok {
				return
			}
		}
	}
}

// ddnsHealth reports the subsystem in System › Health; it appears once
// there is an entry.
func (e *Engine) ddnsHealth() {
	ok, msg, any := e.conf.ddns.Health()
	if !any {
		return
	}
	if ok {
		e.MarkSubsystem(ddnsSubsystem, false, health.StateOK, "", "")
		return
	}
	e.MarkSubsystem(ddnsSubsystem, false, health.StateDegraded, msg, "")
}

// DynamicDNSStatus is each entry's state on this node, by id.
func (e *Engine) DynamicDNSStatus() map[string]ddns.Status {
	if e.conf.ddns == nil {
		return nil
	}
	return e.conf.ddns.Status()
}

// DynamicDNSUpdateNow updates an entry at once ("Update now"); actor is
// who asked, for the audit.
func (e *Engine) DynamicDNSUpdateNow(ctx context.Context, id, actor string) (ddns.Status, error) {
	if e.conf.ddns == nil || e.conf.store == nil {
		return ddns.Status{}, fmt.Errorf("the configuration model is not running")
	}
	for _, x := range e.ddnsEntries(e.conf.store.Current()) {
		if x.ID == id {
			st, err := e.conf.ddns.UpdateNow(ctx, x, actor)
			e.ddnsHealth()
			if err != nil {
				log.Printf("dynamic dns: update now of %s: %v", x.Name, err)
			}
			return st, err
		}
	}
	return ddns.Status{}, fmt.Errorf("the entry does not apply to this node")
}

// proxyCredential is a credential's user name and value for the proxy's
// DNS-01 environment (ADR 0035, DD6).
func (e *Engine) proxyCredential(id string) (string, string, error) {
	o, ok := e.conf.store.Current().Get(model.KindCredential, id)
	if !ok {
		return "", "", fmt.Errorf("the credential does not exist")
	}
	c := o.(*model.Credential)
	v, err := e.credentialBytes(id)
	if err != nil {
		return "", "", fmt.Errorf("the credential %s has no value on this node", c.Name)
	}
	return c.Username, string(v), nil
}
