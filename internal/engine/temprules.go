package engine

import (
	"context"
	"log"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// temporaryRuleLoop reloads the packet filter when a temporary rule's end
// has passed since the last look (ADR O7): the renderer leaves an ended
// rule out, and nothing else would render again without a model change.
// The reload is a refresh: the same rules the operator confirmed, minus
// the ended one; no confirmation window.
func (e *Engine) temporaryRuleLoop(ctx context.Context) {
	if e.conf.store == nil || e.fwNft == nil {
		return
	}
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	last := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			st := e.conf.store.Current()
			ended := false
			for _, o := range st.List(model.KindFilterRule) {
				r := o.(*model.FilterRule)
				if r.Enabled && r.EndsAt != nil && r.EndsAt.After(last) && !r.EndsAt.After(now) {
					ended = true
					log.Printf("config: temporary rule %s ended", r.Name)
				}
			}
			last = now
			if !ended {
				continue
			}
			if _, pending := e.conf.apply.Pending(); pending {
				continue // the pending apply renders with the present anyway
			}
			if err := e.fwNft.Refresh(st); err != nil {
				log.Printf("config: reload after a temporary rule ended: %v", err)
			}
		}
	}
}
