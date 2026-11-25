package engine

import (
	"context"
	"log"
	"net/netip"
	"reflect"
	"slices"
	"sort"

	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/nac"
)

// Zone scopes and the VLANs a switch carries come from the switches'
// polls (docs/design/nac/adr-nac.md R3a and zone scopes): each RADIUS
// client's switch is found among the polled devices, and its ports' access
// VLANs and its VLANs are kept here for decisions and FreeRADIUS's
// fallback table. A change goes to FreeRADIUS as a run-time file.

// nacSwitch is what a client's switch reported in its last poll.
func (e *Engine) nacSwitch(clientID string) (nac.SwitchData, bool) {
	m := e.nac.switches.Load()
	if m == nil {
		return nac.SwitchData{}, false
	}
	sw, ok := (*m)[clientID]
	return sw, ok
}

// nacPolled tells the network access loop that a switch's configuration
// was read.
func (e *Engine) nacPolled() {
	select {
	case e.nac.polled <- struct{}{}:
	default:
	}
}

// refreshNACSwitches rebuilds the index from the newest polls and, when it
// changed, hands FreeRADIUS the new zone ports.
func (e *Engine) refreshNACSwitches(ctx context.Context) {
	p := e.nac.plan.Load()
	if p == nil || e.store == nil {
		return
	}
	devs, err := e.InfraDevices(ctx)
	if err != nil {
		log.Printf("network access: switch data: %v", err)
		return
	}
	st := e.conf.store.Current()
	idx := nacSwitchIndex(func(id string) *model.NetworkDevice {
		if o, ok := st.Get(model.KindNetworkDevice, id); ok {
			return o.(*model.NetworkDevice)
		}
		return nil
	}, p.Clients, devs)
	old := e.nac.switches.Swap(&idx)
	if old != nil && reflect.DeepEqual(*old, idx) {
		return
	}
	if e.nac.stage != nil {
		if err := e.nac.stage.Refresh(ctx, st); err != nil {
			log.Printf("network access: %v", err)
		}
	}
}

// nacSwitchIndex finds each client's switch: the network device the
// client names (by its LLDP chassis id or address), else the polled device
// that has an address of the client's.
func nacSwitchIndex(netdev func(id string) *model.NetworkDevice, clients []*model.RADIUSClient, devs []infra.Device) map[string]nac.SwitchData {
	sort.Slice(devs, func(i, j int) bool { return devs[i].ID < devs[j].ID })
	out := map[string]nac.SwitchData{}
	for _, c := range clients {
		if d := nacDeviceOf(netdev, c, devs); d != nil {
			out[c.ID] = switchData(d)
		}
	}
	return out
}

func nacDeviceOf(netdev func(id string) *model.NetworkDevice, c *model.RADIUSClient, devs []infra.Device) *infra.Device {
	if c.Device.ID != "" {
		if nd := netdev(c.Device.ID); nd != nil {
			for i := range devs {
				d := &devs[i]
				if (nd.Match != "" && (d.ID == nd.Match || d.ChassisID == nd.Match)) || d.Address == nd.Address {
					return d
				}
			}
		}
	}
	has := func(s string) bool {
		a, err := netip.ParseAddr(s)
		if err != nil {
			return false
		}
		for _, pf := range c.Prefixes() {
			if pf.Contains(a.Unmap()) {
				return true
			}
		}
		return false
	}
	for i := range devs {
		d := &devs[i]
		if d.Profile == "local" {
			continue // Testudo itself
		}
		if has(d.Address) {
			return d
		}
		for _, a := range d.Addresses {
			if pf, err := netip.ParsePrefix(a.Address); err == nil && has(pf.Addr().String()) {
				return d
			}
		}
	}
	return nil
}

// switchData is a device's ports with their access VLAN and the VLANs it
// has.
func switchData(d *infra.Device) nac.SwitchData {
	var sw nac.SwitchData
	carried := map[int]bool{}
	for _, v := range d.VLANs {
		if v.ID > 0 {
			carried[v.ID] = true
		}
	}
	fromPorts := len(carried) == 0
	for _, p := range d.Ports {
		var names []string
		for _, n := range []string{p.Name, p.Descr, p.Alias} {
			if n != "" && !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
		if len(names) == 0 {
			continue
		}
		vid := p.PVID
		if vid == 0 && len(p.Untagged) == 1 {
			vid = p.Untagged[0]
		}
		sw.Ports = append(sw.Ports, nac.SwitchPort{Names: names, VID: vid})
		if fromPorts {
			for _, v := range append(append([]int{p.PVID}, p.Untagged...), p.Tagged...) {
				if v > 0 {
					carried[v] = true
				}
			}
		}
	}
	for v := range carried {
		sw.Carried = append(sw.Carried, v)
	}
	sort.Ints(sw.Carried)
	return sw
}
