package engine

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// Scan schedules (ADR 0012): the node a schedule is scoped to runs it at
// its interval, as the actor "schedule:<name>"; each run is a scan like
// any other. A run waits while another scan runs.

func scheduleActor(name string) string { return "schedule:" + name }

// dueSchedules are this node's enabled schedules whose last run is older
// than their interval.
func (e *Engine) dueSchedules(ctx context.Context, st *confstore.State, now time.Time) []*model.ScanSchedule {
	site, node := e.locate(st)
	if node == "" {
		return nil
	}
	last := map[string]time.Time{}
	if e.store != nil {
		if scans, err := e.store.ListScans(ctx, 500); err == nil {
			for _, sc := range scans {
				if name, ok := strings.CutPrefix(sc.Actor, "schedule:"); ok && sc.Started.After(last[name]) {
					last[name] = sc.Started
				}
			}
		}
	}
	var out []*model.ScanSchedule
	for _, o := range st.List(model.KindScanSchedule) {
		s := o.(*model.ScanSchedule)
		if !s.Enabled || !model.AppliesTo(s, site, node) {
			continue
		}
		every, err := time.ParseDuration(s.Every)
		if err != nil || every < time.Hour {
			continue
		}
		if now.Sub(last[s.Name]) >= every {
			out = append(out, s)
		}
	}
	return out
}

func (e *Engine) scheduleLoop(ctx context.Context) {
	if e.conf.store == nil || e.store == nil {
		return
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-tick.C:
				for _, s := range e.dueSchedules(ctx, e.conf.store.Current(), now) {
					ports := strings.ReplaceAll(s.Ports, ";", ",")
					_, err := e.StartScan(ctx, scheduleActor(s.Name), ScanRequest{Target: s.Target, Profile: s.Profile, Ports: ports})
					var q QuotaError
					switch {
					case errors.Is(err, ErrScanBusy), errors.As(err, &q):
						// Next minute.
					case err != nil:
						log.Printf("scan schedule %s: %v", s.Name, err)
					}
					break // one at a time
				}
			}
		}
	}()
}
