package flowattr

import (
	"net/netip"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/bindings"
	"github.com/noahzmr/testudo/internal/flows"
)

// ends resolves a flow's two sides to what was known at its start (§6 of
// docs/development/testing/journeys.md): the device, host and user by ID, the
// switch port and NAC role, a snapshot of the name, and how sure. A
// translated flow's server side is the address the translation leads to:
// an inbound port forward shows the host behind it.
func (x *Index) ends(f flows.FlowStats, a flows.Attrs) *flows.Ends {
	at := f.FirstSeen
	if at.IsZero() {
		at = x.now
	}
	if at.IsZero() {
		at = time.Now()
	}
	e := &flows.Ends{A: x.end(f.Key.A.IP, at), B: x.end(f.Key.B.IP, at)}
	if behind := postDst(a.PostNAT); behind != "" && behind != f.Key.B.IP {
		if b := x.end(behind, at); b.Known() {
			b.Behind = behind
			e.B = b
		}
	}
	if !e.A.Known() && !e.B.Known() {
		return nil
	}
	return e
}

// end resolves one address.
func (x *Index) end(addr string, at time.Time) flows.End {
	ip, err := netip.ParseAddr(addr)
	if err != nil {
		return flows.End{Quality: bindings.Unknown}
	}
	addr = ip.Unmap().String()
	e := flows.End{Quality: bindings.Unknown}
	if x.resolve != nil {
		r := x.resolve(addr, at)
		e = flows.End{DeviceID: r.DeviceID, HostID: r.HostID, User: r.User, MAC: r.MAC, Quality: r.Quality}
	}
	// The model's hosts answer for their addresses even without history.
	if h := x.hosts[addr]; h != nil && e.HostID == "" {
		e.HostID = h.ID
		if e.Quality == bindings.Unknown || e.Quality == "" {
			e.Quality = bindings.Exact
		}
	}
	if h := x.hosts[addr]; h != nil && h.ID == e.HostID {
		e.Name = h.Name
	}
	if e.DeviceID != "" && x.device != nil {
		name, sw, port, role := x.device(e.DeviceID)
		e.Switch, e.SwitchPort, e.NACRole = sw, port, role
		if e.Name == "" {
			e.Name = name
		}
	}
	if e.Name == "" {
		e.Name = e.User
	}
	return e
}

// postDst is the destination address of a translated tuple
// ("tcp 1.2.3.4:5 > 10.0.0.9:443").
func postDst(t string) string {
	_, dst, ok := strings.Cut(t, " > ")
	if !ok {
		return ""
	}
	if ap, err := netip.ParseAddrPort(dst); err == nil {
		return ap.Addr().Unmap().String()
	}
	if i := strings.LastIndex(dst, ":"); i > 0 {
		return dst[:i]
	}
	return dst
}
