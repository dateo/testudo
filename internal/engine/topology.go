package engine

import (
	"context"
	"errors"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/harender"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/topograph"
)

// TopologyObserved is the model and what this node knows now that the
// topology's graph is built from: where the node is, the gateways the
// monitor probes, whether its HA pair is in sync, and the network devices
// read with the ones that stopped answering. The live figures of the
// interfaces, segments and tunnels are added by the caller from the live
// snapshot.
func (e *Engine) TopologyObserved(ctx context.Context) (*confstore.State, topograph.Observed, error) {
	if e.conf.store == nil {
		return nil, topograph.Observed{}, errors.New("the configuration model is not open")
	}
	st := e.conf.store.Current()
	now := time.Now()
	ob := topograph.Observed{Now: now, UpdatedAt: now, Hostname: e.cfg.NodeName}
	ob.SiteID, ob.NodeID = e.locate(st)

	if g := e.conf.gateways; g != nil {
		ob.Gateways = map[string]topograph.Health{}
		for id, s := range g.Status() {
			ob.Gateways[id] = topograph.Health{Down: s.Down, Since: s.Since}
		}
	}

	if res, err := harender.Render(st, harender.Options{SiteID: ob.SiteID, NodeID: ob.NodeID}); err == nil && res.Enabled && res.Pair != "" {
		if h := e.haRuntime(); h != nil {
			if ds, ok := h["daemons"].(map[string]string); ok {
				for _, o := range st.List(model.KindHAPair) {
					if p := o.(*model.HAPair); p.Name == res.Pair {
						ob.HAInSync = map[string]bool{p.ID: ds["conntrackd"] == "running" && ds["keepalived"] == "running"}
					}
				}
			}
		}
	}

	devs, err := e.InfraDevices(ctx)
	if err != nil {
		return st, ob, err
	}
	ob.Devices = devs
	ob.Unreachable = map[string]bool{}
	for _, d := range devs {
		if h, ok := e.InfraHealth(d.ID); ok && h.Unreachable() {
			ob.Unreachable[d.ID] = true
		}
	}
	if m, err := e.InfraMap(ctx); err == nil {
		ob.Map = m
	}
	return st, ob, nil
}
