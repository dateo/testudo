package engine

import (
	"context"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/flows"
	"github.com/noahzmr/testudo/internal/ipfix"
)

// Flows that switches and routers export (§6.1 of
// docs/development/testing/journeys.md, Q7): received on the node setting's port,
// resolved like the node's own flows and labelled with their exporter.

// externalKeep bounds the received flows kept for the console.
const externalKeep = 5000

type externalFlows struct {
	mu   sync.Mutex
	by   map[flows.FlowKey]flows.FlowStats
	port int
	stop context.CancelFunc
}

// receiveExternal resolves received flows and keeps the newest of each.
func (e *Engine) receiveExternal(fs []flows.FlowStats) {
	fs = e.Attribute(fs)
	x := &e.external
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.by == nil {
		x.by = map[flows.FlowKey]flows.FlowStats{}
	}
	for _, f := range fs {
		if old, ok := x.by[f.Key]; ok {
			f.Bytes += old.Bytes
			f.Packets += old.Packets
			if old.FirstSeen.Before(f.FirstSeen) {
				f.FirstSeen = old.FirstSeen
			}
		}
		x.by[f.Key] = f
	}
	if len(x.by) > externalKeep {
		all := make([]flows.FlowStats, 0, len(x.by))
		for _, f := range x.by {
			all = append(all, f)
		}
		sort.Slice(all, func(i, j int) bool { return all[i].LastSeen.After(all[j].LastSeen) })
		x.by = map[flows.FlowKey]flows.FlowStats{}
		for _, f := range all[:externalKeep] {
			x.by[f.Key] = f
		}
	}
}

// ExternalFlows are the flows received from exporters, newest first.
func (e *Engine) ExternalFlows() []flows.FlowStats {
	x := &e.external
	x.mu.Lock()
	defer x.mu.Unlock()
	out := make([]flows.FlowStats, 0, len(x.by))
	for _, f := range x.by {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastSeen.After(out[j].LastSeen) })
	return out
}

// collectorLoop runs the collector on the port the node settings name,
// and moves it when the setting changes.
func (e *Engine) collectorLoop(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		port := 0
		if e.settings != nil {
			port = e.settings.Snapshot().FlowCollectorPort
		}
		x := &e.external
		x.mu.Lock()
		if port != x.port {
			if x.stop != nil {
				x.stop()
				x.stop = nil
			}
			x.port = port
			if port > 0 {
				cctx, cancel := context.WithCancel(ctx)
				x.stop = cancel
				c := &ipfix.Collector{Port: port, Flows: e.receiveExternal}
				go func() {
					if err := c.Run(cctx); err != nil {
						slog.Warn("flow collector", "port", port, "err", err)
					}
				}()
			}
		}
		x.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
