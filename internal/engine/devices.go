package engine

import (
	"context"
	"log/slog"
	"time"

	"github.com/noahzmr/testudo/internal/bindings"
	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/storage"
)

// deviceRetention is how long a device no source has seen is kept, with
// its evidence (docs/decisions/0033-journeys.md, I1).
const deviceRetention = 90 * 24 * time.Hour

// loadDevices puts the stored devices back into the inventory.
func (e *Engine) loadDevices(ctx context.Context) {
	if e.inventory == nil || e.store == nil {
		return
	}
	recs, err := e.store.LoadDevices(ctx, time.Now().Add(-deviceRetention))
	if err != nil {
		slog.Warn("devices: loading the inventory", "err", err)
		return
	}
	states := make([]discovery.DeviceState, 0, len(recs))
	for _, r := range recs {
		s := discovery.DeviceState{ID: r.ID, FirstSeen: r.FirstSeen, LastSeen: r.LastSeen, Aliases: r.Aliases}
		for _, ev := range r.Evidence {
			s.Evidence = append(s.Evidence, discovery.Evidence{Attr: ev.Attr, Value: ev.Value, Source: ev.Source, Reporter: ev.Reporter,
				First: ev.First, Last: ev.Last, Until: ev.Until, Confidence: ev.Confidence})
		}
		states = append(states, s)
	}
	e.inventory.Load(states)
	if bs, err := e.store.LoadBindings(ctx, time.Now().Add(-storage.RollupRetention)); err == nil {
		e.bindings.Load(bs)
	}
}

// Bindings is who had an address when, for resolving observations as of
// their time (§6.2 of docs/development/testing/journeys.md).
func (e *Engine) Bindings() *bindings.History { return e.bindings }

// syncMerges gives the inventory the model's device merges when the model
// changed since they were read.
func (e *Engine) syncMerges() {
	if e.inventory == nil || e.conf.store == nil {
		return
	}
	st := e.conf.store.Current()
	if st == nil || e.mergesFrom.Load() == st {
		return
	}
	var ms []discovery.Merge
	for _, o := range st.List(model.KindDeviceMerge) {
		m := o.(*model.DeviceMerge)
		ms = append(ms, discovery.Merge{ID: m.ID, Devices: m.Devices, Choices: m.Choices})
	}
	e.inventory.SetMerges(ms)
	e.mergesFrom.Store(st)
}

// flushDevices stores what changed in the inventory and drops devices
// past retention.
func (e *Engine) flushDevices(ctx context.Context) {
	if e.inventory == nil || e.store == nil {
		return
	}
	e.inventory.MarkStale(deviceRetention)
	changed, removed := e.inventory.Changes()
	recs := make([]storage.DeviceRecord, 0, len(changed))
	for _, s := range changed {
		r := storage.DeviceRecord{ID: s.ID, FirstSeen: s.FirstSeen, LastSeen: s.LastSeen, Aliases: s.Aliases}
		for _, ev := range s.Evidence {
			r.Evidence = append(r.Evidence, storage.EvidenceRow{Attr: ev.Attr, Value: ev.Value, Source: ev.Source, Reporter: ev.Reporter,
				First: ev.First, Last: ev.Last, Until: ev.Until, Confidence: ev.Confidence})
		}
		recs = append(recs, r)
	}
	if err := e.store.SaveDevices(ctx, recs, removed); err != nil {
		slog.Warn("devices: storing the inventory", "err", err)
	}
	if e.bindings != nil {
		// Bindings live as long as the longest flow data that refers to
		// them.
		e.bindings.Prune(time.Now().Add(-storage.RollupRetention))
		if err := e.store.SaveBindings(ctx, e.bindings.Changes()); err != nil {
			slog.Warn("bindings: storing", "err", err)
		}
	}
}
