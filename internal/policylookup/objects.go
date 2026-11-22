package policylookup

import (
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/services"
)

// objects are the address and service objects a rule may reference.
type objects struct {
	aliases       map[string]*model.Alias
	hosts         map[string]*model.Host
	hostGroups    map[string]*model.HostGroup
	services      map[string]*model.Service
	serviceGroups map[string]*model.ServiceGroup
}

func loadObjects(s scope, aliases map[string]*model.Alias) objects {
	o := objects{aliases: aliases, hosts: map[string]*model.Host{}, hostGroups: map[string]*model.HostGroup{},
		services: map[string]*model.Service{}, serviceGroups: map[string]*model.ServiceGroup{}}
	for _, h := range effective[*model.Host](s, model.KindHost) {
		o.hosts[h.ID] = h
	}
	for _, g := range effective[*model.HostGroup](s, model.KindHostGroup) {
		o.hostGroups[g.ID] = g
	}
	for _, v := range effective[*model.Service](s, model.KindService) {
		o.services[v.ID] = v
	}
	for _, g := range effective[*model.ServiceGroup](s, model.KindServiceGroup) {
		o.serviceGroups[g.ID] = g
	}
	return o
}

func (o objects) name(id string) string {
	switch {
	case o.aliases[id] != nil:
		return o.aliases[id].Name
	case o.hosts[id] != nil:
		return o.hosts[id].Name
	case o.hostGroups[id] != nil:
		return o.hostGroups[id].Name
	case o.services[id] != nil:
		return o.services[id].Name
	case o.serviceGroups[id] != nil:
		return o.serviceGroups[id].Name
	}
	return id
}

// addrIn reports whether an address is in the networks or objects named;
// otherwise the names of those filled at run time (it may be in them now).
func (o objects) addrIn(ids, nets []string, a netip.Addr) (bool, []string) {
	for _, n := range nets {
		if inHostAddr(n, a) {
			return true, nil
		}
	}
	var refs []model.Ref[model.Alias]
	var dynamic []string
	seen := map[string]bool{}
	var walk func(id string) bool
	walk = func(id string) bool {
		if seen[id] {
			return false
		}
		seen[id] = true
		if h := o.hosts[id]; h != nil {
			for _, x := range h.Addresses {
				if inHostAddr(x, a) {
					return true
				}
			}
			if len(h.FQDNs) > 0 {
				dynamic = append(dynamic, h.Name)
			}
			return false
		}
		if g := o.hostGroups[id]; g != nil {
			for _, m := range g.Members {
				if walk(m.ID) {
					return true
				}
			}
			return false
		}
		if o.aliases[id] != nil {
			refs = append(refs, model.Ref[model.Alias]{ID: id})
		}
		return false
	}
	for _, id := range ids {
		if walk(id) {
			return true, nil
		}
	}
	in, dyn := addrIn(o.aliases, refs, nil, a)
	return in, append(dynamic, dyn...)
}

// inHostAddr matches an address, a network or a range a-b.
func inHostAddr(x string, a netip.Addr) bool {
	if lo, hi, ok := strings.Cut(x, "-"); ok {
		l, err1 := netip.ParseAddr(strings.TrimSpace(lo))
		h, err2 := netip.ParseAddr(strings.TrimSpace(hi))
		a = a.Unmap()
		return err1 == nil && err2 == nil && l.Compare(a) <= 0 && a.Compare(h) <= 0
	}
	return inNet(x, a)
}

// svcs are the services a rule's service references stand for, with the
// catalogue entries of its service groups.
func (o objects) svcs(refs []model.ObjRef) []*model.Service {
	var out []*model.Service
	seen := map[string]bool{}
	var walk func(id string)
	walk = func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		if v := o.services[id]; v != nil {
			out = append(out, v)
		}
		if g := o.serviceGroups[id]; g != nil {
			for _, m := range g.Members {
				walk(m.ID)
			}
			for _, n := range g.Catalog {
				for _, e := range services.Catalog() {
					if strings.EqualFold(e.Name, n) {
						out = append(out, &model.Service{Meta: model.Meta{Name: e.Name}, Protocol: e.Proto, Ports: []string{fmt.Sprint(e.Port)}})
					}
				}
			}
		}
	}
	for _, r := range refs {
		walk(r.ID)
	}
	return out
}

// svcMatch reports whether a connection is one of the services: true when
// it is, false when it is not, and a condition when the query leaves it
// open (no port given).
func (o objects) svcMatch(svcs []*model.Service, ruleProto string, q Query) (bool, string) {
	var open []string
	for _, v := range svcs {
		// The rule's own protocol narrows its services, as in the renderer.
		protos := []string{v.Protocol}
		if v.Protocol == "tcp+udp" {
			protos = []string{"tcp", "udp"}
		}
		if ruleProto != "" && ruleProto != "any" {
			if !slices.Contains(protos, ruleProto) && !slices.Contains(protos, "any") {
				continue
			}
			protos = []string{ruleProto}
		}
		if !slices.ContainsFunc(protos, func(p string) bool { return protoOK(p, q.Proto) }) {
			continue
		}
		if len(v.Hosts) > 0 {
			ids := model.ObjIDs(v.Hosts)
			if in, _ := o.addrIn(ids, nil, q.Dst); !in {
				continue
			}
		}
		switch {
		case len(v.Ports) == 0:
			return true, ""
		case q.Port == 0:
			open = append(open, v.Name)
		case inPorts(v.Ports, q.Port):
			return true, ""
		}
	}
	if len(open) > 0 {
		return false, "the service is " + strings.Join(open, " or ")
	}
	return false, ""
}
