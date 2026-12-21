package engine

import (
	"context"
	"log"
	"net"
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffeid"

	"github.com/dateo/testudo/internal/spiffeauth"
	"github.com/dateo/testudo/internal/spirerender"
	"github.com/dateo/testudo/internal/spirestage"
)

// spiffeListenerLoop runs the proof of concept's mTLS listener
// (internal/spiffeauth) while the SPIRE stage has SPIFFE on here: the
// engine's own SVID from the agent, the one caller spiffe_settings.poc_allow
// names. It stops when SPIFFE goes off.
func (e *Engine) spiffeListenerLoop(ctx context.Context) {
	var (
		stop context.CancelFunc
		done chan struct{}
	)
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		if done != nil {
			select {
			case <-done: // ended on its own (the agent not ready yet): again
				stop, done = nil, nil
			default:
			}
		}
		r := e.conf.spire.Applied()
		on := r != nil && r.Enabled
		switch {
		case on && done == nil:
			lctx, cancel := context.WithCancel(ctx)
			stop, done = cancel, make(chan struct{})
			go func(done chan struct{}) {
				defer close(done)
				if err := e.serveSPIFFEListener(lctx); err != nil {
					log.Printf("spiffe: mTLS listener: %v", err)
				}
			}(done)
		case !on && done != nil:
			stop()
			<-done
			stop, done = nil, nil
		}
		select {
		case <-ctx.Done():
			if stop != nil {
				stop()
			}
			return
		case <-tick.C:
		}
	}
}

func (e *Engine) serveSPIFFEListener(ctx context.Context) error {
	wctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	src, err := spiffeauth.WorkloadSource(wctx, spirerender.AgentSocket)
	cancel()
	if err != nil {
		return err
	}
	defer src.Close()
	ln, err := net.Listen("tcp", spiffeauth.Addr)
	if err != nil {
		return err
	}
	allow := func() (spiffeid.ID, bool) {
		set := spirestage.Settings(e.conf.store.Current())
		if set == nil || !set.Enabled || set.PoCAllow == "" {
			return spiffeid.ID{}, false
		}
		id, err := spiffeid.FromString(set.PoCAllow)
		return id, err == nil
	}
	return spiffeauth.Serve(ctx, ln, src, allow)
}
