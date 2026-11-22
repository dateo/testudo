package engine

import (
	"net/netip"
	"strconv"
	"strings"
	"sync"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/flows"
	"github.com/noahzmr/testudo/internal/fwrender"
	"github.com/noahzmr/testudo/internal/model"
)

// The model's services name flows before the built-in catalogue does: a
// service bound to hosts names the traffic to them on its ports, a service
// of the model the traffic on its ports, and the catalogue the rest
// (ADR 0009).

type svcName struct {
	name     string
	lo, hi   uint16
	protos   []string
	prefixes []netip.Prefix // bound: the hosts' addresses
}

type svcIndex struct {
	mu    sync.Mutex
	index int64
	bound []svcName
	own   []svcName
}

// buildServiceNames indexes the model's services, once per model version.
func (e *Engine) serviceNames(st *confstore.State) ([]svcName, []svcName) {
	x := &e.conf.svcNames
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.index == st.Index() && (x.bound != nil || x.own != nil) {
		return x.bound, x.own
	}
	site, node := e.locate(st)
	var bound, own []svcName
	for _, o := range st.List(model.KindService) {
		v := o.(*model.Service)
		if !model.AppliesTo(v, site, node) {
			continue
		}
		protos := []string{v.Protocol}
		if v.Protocol == "tcp+udp" {
			protos = []string{"tcp", "udp"}
		}
		var prefixes []netip.Prefix
		if len(v.Hosts) > 0 {
			static, runtime, _ := fwrender.AddressContent(st, fwrender.Options{SiteID: site, NodeID: node}, model.ObjIDs(v.Hosts))
			if len(runtime) > 0 {
				elems := e.runtimeElements(st)
				for _, id := range runtime {
					static = append(static, elems[id]...)
				}
			}
			for _, a := range static {
				if p, err := netip.ParsePrefix(a); err == nil {
					prefixes = append(prefixes, p.Masked())
				} else if ip, err := netip.ParseAddr(a); err == nil {
					prefixes = append(prefixes, netip.PrefixFrom(ip, ip.BitLen()))
				}
			}
		}
		for _, p := range v.Ports {
			lo, hi := portRange(p)
			n := svcName{name: v.Name, lo: lo, hi: hi, protos: protos, prefixes: prefixes}
			if len(v.Hosts) > 0 {
				bound = append(bound, n)
			} else {
				own = append(own, n)
			}
		}
	}
	x.index, x.bound, x.own = st.Index(), bound, own
	if x.bound == nil {
		x.bound = []svcName{}
	}
	return x.bound, x.own
}

func portRange(p string) (uint16, uint16) {
	a, b, _ := strings.Cut(p, "-")
	lo, _ := strconv.Atoi(a)
	hi := lo
	if b != "" {
		hi, _ = strconv.Atoi(b)
	}
	return uint16(lo), uint16(hi)
}

// NameServices names flows by the model's services where one fits; the
// rest keep the catalogue's name.
func (e *Engine) NameServices(stats []flows.FlowStats) []flows.FlowStats {
	if e.conf.store == nil {
		return stats
	}
	bound, own := e.serviceNames(e.conf.store.Current())
	if len(bound) == 0 && len(own) == 0 {
		return stats
	}
	match := func(list []svcName, proto string, ep flows.Endpoint, withAddr bool) string {
		var addr netip.Addr
		if withAddr {
			a, err := netip.ParseAddr(ep.IP)
			if err != nil {
				return ""
			}
			addr = a.Unmap()
		}
		for _, n := range list {
			if ep.Port < n.lo || ep.Port > n.hi || !protoIn(n.protos, proto) {
				continue
			}
			if !withAddr {
				return n.name
			}
			for _, p := range n.prefixes {
				if p.Contains(addr) {
					return n.name
				}
			}
		}
		return ""
	}
	out := make([]flows.FlowStats, len(stats))
	for i, f := range stats {
		out[i] = f
		proto := strings.ToLower(f.Key.Proto)
		for _, try := range []func() string{
			func() string { return match(bound, proto, f.Key.B, true) },
			func() string { return match(bound, proto, f.Key.A, true) },
			func() string { return match(own, proto, f.Key.B, false) },
			func() string { return match(own, proto, f.Key.A, false) },
		} {
			if n := try(); n != "" {
				out[i].Service = n
				break
			}
		}
	}
	return out
}

func protoIn(list []string, s string) bool {
	for _, x := range list {
		if x == s || x == "any" {
			return true
		}
	}
	return false
}
