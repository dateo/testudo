package engine

import (
	"context"
	"errors"
	"net/netip"

	"github.com/noahzmr/testudo/internal/diagnose"
	"github.com/noahzmr/testudo/internal/netops"
)

// Diagnose follows one connection through this node: the kernel's route,
// the model's zones, NAT and rules, the intelligence sources, the logged
// packets and the connection table (internal/diagnose).
func (e *Engine) Diagnose(ctx context.Context, q diagnose.Query) (diagnose.Report, error) {
	if e.conf.store == nil {
		return diagnose.Report{}, errors.New("the configuration model is not available on this node")
	}
	st := e.conf.store.Current()
	site, node := e.locate(st)
	d := diagnose.Deps{
		State: st, SiteID: site, NodeID: node, Protected: e.ProtectedTCPPorts(), Cluster: e.ClusterTCPPorts(),
		Route:    netops.RouteTo,
		Intel:    e.IntelIndex(),
		Identify: e.IdentityView().Index(),
		Log: func() []diagnose.LogRecord {
			var out []diagnose.LogRecord
			for _, r := range e.FirewallLog(2000) {
				out = append(out, diagnose.LogRecord{Time: r.Time, Src: r.Src, Dst: r.Dst, Proto: r.Proto, DstPort: int(r.DstPort),
					Action: r.Action, Rule: r.Rule, RuleID: r.RuleID})
			}
			return out
		},
	}
	if nw := e.netops; nw != nil {
		d.Conns = func(src, dst netip.Addr) ([]netops.ConntrackFlow, error) {
			res, err := nw.ListConntrackQuery(netops.ConntrackQuery{SrcIPs: []string{src.String()}, DstCIDR: dst.String(), Limit: 200})
			return res.Flows, err
		}
	}
	return diagnose.Run(ctx, d, q)
}
