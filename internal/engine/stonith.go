package engine

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/fence"
	"github.com/noahzmr/testudo/internal/model"
)

// STONITH: a node of an HA pair that took the virtual addresses over
// powers its partner off when it cannot reach it, so that the partner
// cannot hold them too. keepalived asks for it, through the daemon, when
// the node becomes the active one.

var stonithMu sync.Mutex

// stonithLast is when this node last fenced its partner: a pair that
// flaps fences once in five minutes, not each time.
var stonithLast time.Time

const stonithHold = 5 * time.Minute

// fenceDevice turns the model's device into one that fences.
func fenceDevice(d *model.FenceDevice) fence.Device {
	return fence.Device{Type: d.Type, Address: d.Address, Username: d.Username, Password: d.Password, System: d.System,
		CA: d.CA, Insecure: d.Insecure, Agent: d.Agent, Options: d.Options, Action: d.Action}
}

// FenceStatus asks a fence device for its node's power state: the check of
// its address and credentials.
func (e *Engine) FenceStatus(ctx context.Context, id string) (string, error) {
	if e.conf.store == nil {
		return "", errors.New("no configuration")
	}
	o, ok := e.conf.store.Current().Get(model.KindFenceDevice, id)
	if !ok {
		return "", fmt.Errorf("no fence device %s", id)
	}
	return fenceDevice(o.(*model.FenceDevice)).Status(ctx)
}

// Stonith fences this node's HA partner if the pair wants it and the
// partner does not answer; it says what it did.
func (e *Engine) Stonith(ctx context.Context) (string, error) {
	if e.conf.store == nil {
		return "", errors.New("no configuration")
	}
	st := e.conf.store.Current()
	me := clusterNodeFor(st, e.cluster.id)
	if me == nil {
		return "this node is not in the model", nil
	}
	var pair *model.HAPair
	partner := ""
	for _, o := range st.List(model.KindHAPair) {
		p := o.(*model.HAPair)
		if !p.Enabled || !p.Stonith || len(p.Nodes) != 2 {
			continue
		}
		switch me.ID {
		case p.Nodes[0].ID:
			pair, partner = p, p.Nodes[1].ID
		case p.Nodes[1].ID:
			pair, partner = p, p.Nodes[0].ID
		}
	}
	if pair == nil {
		return "no HA pair of this node powers its partner off", nil
	}
	var dev *model.FenceDevice
	for _, o := range st.List(model.KindFenceDevice) {
		if d := o.(*model.FenceDevice); d.Enabled && d.Node.ID == partner {
			dev = d
		}
	}
	name := partner
	if o, ok := st.Get(model.KindClusterNode, partner); ok {
		name = o.(*model.ClusterNode).Name
	}
	// A partner that answers is up and knows the cluster: not fenced.
	if mgr := e.cluster.mgr; mgr != nil {
		if member := e.haPartner(e.cluster.id); member != "" {
			for i := 0; i < 3; i++ {
				if mgr.Ping(ctx, member) == nil {
					return fmt.Sprintf("the partner %s answers; not fenced", name), nil
				}
				select {
				case <-ctx.Done():
					return "", ctx.Err()
				case <-time.After(time.Second):
				}
			}
		}
	}
	if dev == nil {
		err := fmt.Errorf("the partner %s does not answer and has no fence device", name)
		e.stonithAlert(pair.Name, name, err)
		return "", err
	}
	stonithMu.Lock()
	defer stonithMu.Unlock()
	if time.Since(stonithLast) < stonithHold {
		return fmt.Sprintf("the partner %s was fenced %s ago; not again", name, time.Since(stonithLast).Round(time.Second)), nil
	}
	err := fenceDevice(dev).Fence(ctx)
	e.Audit("system", "ha.stonith", fmt.Sprintf(`{"pair":%q,"partner":%q,"device":%q,"type":%q}`, pair.Name, name, dev.Name, dev.Type), err)
	e.stonithAlert(pair.Name, name, err)
	if err != nil {
		return "", err
	}
	stonithLast = time.Now()
	return fmt.Sprintf("the partner %s was powered off through %s", name, dev.Name), nil
}

func (e *Engine) stonithAlert(pair, partner string, err error) {
	sev, msg := events.SevWarn, fmt.Sprintf("HA pair %s: the partner %s did not answer and was powered off", pair, partner)
	if err != nil {
		sev, msg = events.SevCritical, fmt.Sprintf("HA pair %s: the partner %s does not answer and could not be powered off: %v", pair, partner, err)
	}
	log.Print(msg)
	e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "ha",
		Payload: events.AnomalyPayload{Severity: string(sev), Message: msg}})
}
