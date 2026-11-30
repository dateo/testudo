package lbrender

import (
	"net"
	"net/netip"
	"sort"

	"github.com/noahzmr/testudo/internal/model"
)

// https resources of the access layer (docs/decisions/0036-access-by-name.md,
// DA4): each one becomes a router per proxy service it is offered on, for
// its names, to a pool of its one backend, behind a check of the person's
// grant. They go through the same rendering as the operator's routers.

// GrantHeader carries the policy or grant that let a request through, from
// the check to the backend and the access log.
const GrantHeader = "X-Testudo-Grant"

// accessRoutes adds the routers and pools of the https resources in effect
// to routers and pools, and returns which resource each router is for.
func accessRoutes(r *renderer, services map[string]*model.LBService, routers map[string]*model.LBRouter, pools map[string]*model.LBBackendPool) map[string]string {
	hosts := effective[*model.Host](r, model.KindHost)
	out := map[string]string{}
	resources := effective[*model.AccessResource](r, model.KindAccessResource)
	for _, id := range sortedIDs(resources) {
		res := resources[id]
		if res.Type != "https" {
			continue
		}
		backend := accessBackend(res, hosts)
		if backend == "" {
			r.fail(res, "its target host has no address or name in effect on this node")
			continue
		}
		pool := &model.LBBackendPool{Meta: model.Meta{ID: res.ID, Name: "access-" + res.Name}, Algorithm: "weighted_round_robin",
			Backends: []model.LBBackend{{Address: backend}}}
		pools[pool.ID] = pool
		listeners := append([]model.Ref[model.LBService](nil), res.Listeners...)
		sort.Slice(listeners, func(i, j int) bool { return listeners[i].ID < listeners[j].ID })
		for _, l := range listeners {
			svc := services[l.ID]
			if svc == nil {
				continue // a service not in effect on this node
			}
			// Service names are unique: the router's name is too.
			rt := &model.LBRouter{Meta: model.Meta{ID: res.ID + "/" + l.ID, Name: "access-" + res.Name + "-" + svc.Name}, Enabled: true,
				Service: l, Hosts: res.Names, TLS: "terminate", Certificate: res.Certificate, Pool: model.Ref[model.LBBackendPool]{ID: pool.ID}}
			routers[rt.ID] = rt
			out[rt.ID] = res.ID
		}
	}
	return out
}

// accessBackend is the backend's host:port: the target address, the target
// host's first static address, or its first DNS name (the proxy resolves it
// through the node's resolver, which answers the real address).
func accessBackend(res *model.AccessResource, hosts map[string]*model.Host) string {
	host := res.Target
	if h := hosts[res.TargetHost.ID]; host == "" && h != nil {
		for _, a := range h.Addresses {
			if p, err := netip.ParsePrefix(a); err == nil && p.IsSingleIP() {
				host = p.Addr().String()
				break
			} else if ad, err := netip.ParseAddr(a); err == nil {
				host = ad.String()
				break
			}
		}
		if host == "" && len(h.FQDNs) > 0 {
			host = h.FQDNs[0]
		}
	}
	if p, err := netip.ParsePrefix(host); err == nil && p.IsSingleIP() {
		host = p.Addr().String()
	}
	if host == "" {
		return ""
	}
	return net.JoinHostPort(host, res.Ports)
}
