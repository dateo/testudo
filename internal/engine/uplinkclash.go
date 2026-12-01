package engine

import (
	"context"
	"net/netip"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/uplink"
)

// uplinkClashEvery is how often the uplinks' addresses are compared with
// the other interfaces'.
const uplinkClashEvery = 30 * time.Second

// uplinkClashLoop warns when an interface that takes its address by DHCP
// (an uplink behind a home router) got one in the same network as another
// interface of this node: a router in front that uses the LAN's network
// (many do: 192.168.1.0/24). Nothing gets through then; the warning says
// which address to give the LAN instead. Once per clash, again after it
// went away and came back.
func (e *Engine) uplinkClashLoop(ctx context.Context) {
	tick := time.NewTicker(uplinkClashEvery)
	defer tick.Stop()
	seen := map[string]bool{}
	for {
		if e.conf.store != nil && e.bus != nil {
			if ifs, err := e.netops.ListIfaces(); err == nil {
				st := e.conf.store.Current()
				site, node := e.locate(st)
				now := map[string]bool{}
				for _, msg := range uplinkClashMessages(st, site, node, ifs) {
					now[msg] = true
					if !seen[msg] {
						e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "uplink",
							Payload: events.AnomalyPayload{Severity: string(events.SevWarn), Message: msg}})
					}
				}
				seen = now
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// uplinkClashMessages are the warnings for this node's DHCP interfaces
// whose kernel addresses clash with the addresses of its other enabled
// interfaces (the model's, else the kernel's).
func uplinkClashMessages(st *confstore.State, site, node string, kernel []netops.IfaceInfo) []string {
	addrs := map[string][]netip.Prefix{}
	for _, k := range kernel {
		for _, a := range k.Addrs {
			if p, err := netip.ParsePrefix(a); err == nil {
				addrs[k.Name] = append(addrs[k.Name], p)
			}
		}
	}
	uplinks, others := map[string][]netip.Prefix{}, map[string][]netip.Prefix{}
	for _, o := range st.List(model.KindInterface) {
		i := o.(*model.Interface)
		if !i.Enabled || i.Device == "" || !model.AppliesTo(i, site, node) {
			continue
		}
		if i.DHCP {
			uplinks[i.Device] = addrs[i.Device]
			continue
		}
		for _, a := range i.Addresses {
			if p, err := netip.ParsePrefix(a); err == nil {
				others[i.Device] = append(others[i.Device], p)
			}
		}
		if len(i.Addresses) == 0 {
			others[i.Device] = addrs[i.Device]
		}
	}
	var taken []netip.Prefix
	for _, m := range []map[string][]netip.Prefix{uplinks, others} {
		for _, ps := range m {
			taken = append(taken, ps...)
		}
	}
	var out []string
	for _, c := range uplink.Clashes(uplinks, others) {
		msg := c.String() + ": nothing gets through"
		if s := uplink.SuggestLAN(taken); s.IsValid() {
			msg += "; give " + c.Iface + " another network, such as " + s.String() + " (on the box's screen: key a)"
		}
		out = append(out, msg)
	}
	return out
}
