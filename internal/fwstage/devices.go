package fwstage

import (
	"context"
	"log"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// WatchDevices loads the ruleset again when a network device comes or goes
// while the policy wants flow offload: the flowtable names only devices
// that exist, so a PPPoE session or a tunnel that comes up joins the fast
// path at once instead of at the next change. state is the model to render
// from; busy holds the reload back (a change waiting for confirmation).
func (s *Stage) WatchDevices(ctx context.Context, state func() *confstore.State, busy func() bool) error {
	ch := make(chan netlink.LinkUpdate, 64)
	done := make(chan struct{})
	if err := netlink.LinkSubscribeWithOptions(ch, done, netlink.LinkSubscribeOptions{ErrorCallback: func(err error) {
		log.Printf("packet filter: watching devices: %v", err)
	}}); err != nil {
		close(done)
		return err
	}
	known := map[string]bool{}
	if links, err := netlink.LinkList(); err == nil {
		for _, l := range links {
			known[l.Attrs().Name] = true
		}
	}
	go func() {
		defer close(done)
		var reload <-chan time.Time
		for {
			select {
			case <-ctx.Done():
				return
			case u, ok := <-ch:
				if !ok {
					return
				}
				name := u.Link.Attrs().Name
				gone := u.Header.Type == unix.RTM_DELLINK
				if gone != known[name] {
					continue // a change of state, not of the devices there are
				}
				if gone {
					delete(known, name)
				} else {
					known[name] = true
				}
				if s.offloadWanted() && reload == nil {
					reload = time.After(time.Second) // a burst of devices is one reload
				}
			case <-reload:
				reload = nil
				if busy != nil && busy() {
					reload = time.After(2 * time.Second)
					continue
				}
				if st := state(); st != nil {
					if err := s.Refresh(st); err != nil {
						log.Printf("packet filter: after a change of devices: %v", err)
					}
				}
			}
		}
	}()
	return nil
}

func (s *Stage) offloadWanted() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.frags.OffloadWanted
}
