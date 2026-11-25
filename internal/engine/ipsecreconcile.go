package engine

import (
	"context"
	"log"
	"time"

	"github.com/noahzmr/testudo/internal/events"
)

// ipsecReconcileLoop keeps the IPsec tunnels loaded in charon. systemd
// starts a charon that failed again, and the new one has none until the
// next change of the model: they are loaded again within a check, and
// that it was needed is a warning.
func (e *Engine) ipsecReconcileLoop(ctx context.Context) {
	tick := time.NewTicker(firewallReconcileInterval)
	defer tick.Stop()
	prev := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if e.conf.ipsec == nil {
			continue
		}
		loaded, err := e.conf.ipsec.Reconcile()
		now := time.Now()
		if loaded {
			log.Printf("config: charon had lost the IPsec tunnels; they are loaded again")
			e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: now, Source: "ipsec",
				Payload: events.AnomalyPayload{Severity: string(events.SevWarn),
					Message: "charon had lost the IPsec tunnels (it was started again); they are loaded again"}})
		}
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		if msg != prev && msg != "" {
			log.Printf("config: loading the IPsec tunnels into charon again: %v", err)
			e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: now, Source: "ipsec",
				Payload: events.AnomalyPayload{Severity: string(events.SevError), Message: "IPsec: the tunnels could not be loaded again: " + msg}})
		}
		prev = msg
	}
}
