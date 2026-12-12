package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/update"
)

// Appliance updates (docs/decisions/0047-appliance-updates.md): the node's
// update manager, driven by its update_policy.

// slotInstaller is the privileged side of updates, through netops.
type slotInstaller struct{ w *netops.Writer }

// Image starts the install of an image into the other slot and follows it
// until it is done: writing a slot takes minutes.
func (s slotInstaller) Image(v, base, dir string) error {
	if err := s.w.SystemUpdate(netops.UpdateRequest{Action: netops.UpdateImage, Version: v, Base: base, Dir: dir}); err != nil {
		return err
	}
	start := time.Now()
	deadline := start.Add(time.Hour)
	for time.Now().Before(deadline) {
		time.Sleep(3 * time.Second)
		state, err := s.w.ImageState()
		if err != nil {
			return err
		}
		switch state {
		case "active":
			return nil
		case "activating", "":
		case "inactive":
			// The unit's start job may not have run yet.
			if time.Since(start) > time.Minute {
				return errors.New("update: the image install never started")
			}
		default:
			return fmt.Errorf("update: the image install is %s", state)
		}
	}
	return errors.New("update: the image install did not finish within an hour")
}
func (s slotInstaller) Package(base, file string) error {
	return s.w.SystemUpdate(netops.UpdateRequest{Action: netops.UpdatePackage, Base: base, File: file})
}
func (s slotInstaller) Reboot() error {
	return s.w.SystemUpdate(netops.UpdateRequest{Action: netops.UpdateReboot})
}
func (s slotInstaller) Rollback() error {
	return s.w.SystemUpdate(netops.UpdateRequest{Action: netops.UpdateRollback})
}
func (s slotInstaller) Slots() (update.Slots, error) {
	sl, err := s.w.SystemSlots()
	return update.Slots{AB: sl.AB, Booted: sl.Booted, Slots: sl.Slots, Entries: sl.Entries}, err
}

// ErrNoUpdatePolicy is a node without an update policy.
var ErrNoUpdatePolicy = errors.New("update: no update policy applies to this node")

// startUpdates makes the update manager and runs its policy.
func (e *Engine) startUpdates(ctx context.Context) {
	if e.netops == nil {
		return
	}
	m := &update.Manager{
		StorageDir: e.cfg.StorageDir,
		Current:    update.Running(Version),
		Installer:  slotInstaller{w: e.netops},
		Emit:       e.updateEvent,
	}
	m.Load()
	e.updates = m
	go e.updateLoop(ctx)
}

// updateEvent puts an update step into the audit log and, where it says
// so, the alerts.
func (e *Engine) updateEvent(ev update.Event) {
	args, _ := json.Marshal(map[string]string{"version": ev.Version, "message": ev.Message})
	actor := ev.Actor
	if actor == "" {
		actor = "system"
	}
	e.Audit(actor, ev.Kind, string(args), ev.Err)
	log.Printf("update: %s %s: %s", ev.Kind, ev.Version, ev.Message)
	if ev.Alert == "" || e.bus == nil {
		return
	}
	sev := map[string]events.Severity{"info": events.SevInfo, "warn": events.SevWarn, "error": events.SevError}[ev.Alert]
	e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "update",
		Payload: events.AnomalyPayload{Severity: string(sev), Message: ev.Message}})
}

func (e *Engine) updateLoop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	ready := false
	for {
		if !ready && e.Ready() == nil {
			ready = true
			e.updates.Ready()
		}
		if p, err := e.UpdatePolicy(); err == nil {
			e.tickUpdates(ctx, p)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// tickUpdates runs what the policy says is due; in a cluster a member
// installs by itself only in its turn.
func (e *Engine) tickUpdates(ctx context.Context, p update.Policy) {
	st := e.updates.Status()
	if p.AutoInstall && st.Available != nil && st.Phase == update.PhaseIdle {
		if ok, why := e.updateTurn(st.Available.Version); !ok {
			p.AutoInstall = false
			if why != "" {
				log.Printf("update: %s waits: %s", st.Available.Version, why)
			}
		}
	}
	e.updates.Tick(ctx, p, time.Now())
}

// updateTurn says whether this member may install target now
// (update.Turn); a node outside a cluster always may.
func (e *Engine) updateTurn(target string) (bool, string) {
	mgr := e.cluster.mgr
	if mgr == nil || !mgr.Member() {
		return true, ""
	}
	cs := mgr.Status()
	if !cs.Quorum {
		return false, "the cluster has no leader"
	}
	preferred := map[string]bool{}
	if st := e.confState(); st != nil {
		for _, o := range st.List(model.KindHAPair) {
			pair := o.(*model.HAPair)
			if !pair.Enabled || len(pair.Nodes) == 0 {
				continue
			}
			if o, ok := st.Get(model.KindClusterNode, pair.Nodes[0].ID); ok {
				if n, ok := o.(*model.ClusterNode); ok {
					preferred[strings.ToLower(n.Hostname)] = true
				}
			}
		}
	}
	var ms []update.Member
	for _, m := range cs.Members {
		ms = append(ms, update.Member{ID: m.ID, Build: m.Build, InGroup: m.InGroup,
			Healthy: m.State == "applied" || m.ID == cs.ID, Preferred: preferred[strings.ToLower(m.Name)], Leader: m.ID == cs.Leader})
	}
	return update.Turn(cs.ID, ms, target)
}

func (e *Engine) confState() *confstore.State {
	if e.conf.store == nil {
		return nil
	}
	return e.conf.store.Current()
}

// UpdatePolicy is the narrowest enabled update policy of this node.
func (e *Engine) UpdatePolicy() (update.Policy, error) {
	st := e.confState()
	if st == nil {
		return update.Policy{}, ErrNoUpdatePolicy
	}
	site, node := e.locate(st)
	rank := map[string]int{"global": 1, "site": 2, "node": 3}
	var best *model.UpdatePolicy
	for _, o := range st.List(model.KindUpdatePolicy) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			continue
		}
		p := eff.(*model.UpdatePolicy)
		if best == nil || rank[p.Scope.Level()] > rank[best.Scope.Level()] {
			best = p
		}
	}
	if best == nil {
		return update.Policy{}, ErrNoUpdatePolicy
	}
	return update.Policy{Channel: best.ChannelName(), Pin: best.Pinned(), Source: best.Source,
		Interval: best.Interval(), AutoInstall: best.AutoInstall,
		RebootAuto: best.RebootMode() == model.UpdateRebootWindow, InWindow: best.InWindow}, nil
}

// UpdateStatus is what System › Updates shows.
type UpdateStatus struct {
	Running string        `json:"running"`
	Slots   update.Slots  `json:"slots"`
	SlotErr string        `json:"slots_error,omitempty"`
	Policy  bool          `json:"policy"`
	State   update.State  `json:"state"`
	Backups []string      `json:"backups,omitempty"`
	Window  *bool         `json:"in_window,omitempty"`
	Turn    string        `json:"waiting_for,omitempty"`
	Keys    []string      `json:"trusted_keys,omitempty"`
	Auto    bool          `json:"auto_install"`
	Reboot  string        `json:"reboot,omitempty"`
	Every   time.Duration `json:"check_interval,omitempty"`
	// Back is the older version in the other slot, the one Roll back
	// boots; empty when there is none.
	Back string `json:"rollback_to,omitempty"`
}

// ErrUpdatesOff is a node whose updates cannot run here (no privileged
// side).
var ErrUpdatesOff = errors.New("update: this node runs no update manager (kernel writes are off)")

// UpdateStatus reports the node's updates.
func (e *Engine) UpdateStatus() (UpdateStatus, error) {
	if e.updates == nil {
		return UpdateStatus{}, ErrUpdatesOff
	}
	out := UpdateStatus{Running: e.updates.Current, State: e.updates.Status(), Backups: e.updates.Backups()}
	if sl, err := (slotInstaller{w: e.netops}).Slots(); err != nil {
		out.SlotErr = err.Error()
	} else {
		out.Slots = sl
		for _, v := range sl.Slots {
			if v != "" && v != out.Running && update.Compare(v, out.Running) < 0 {
				out.Back = v
			}
		}
	}
	if keys, err := update.LoadKeys(update.KeyDir); err == nil {
		for _, k := range keys {
			out.Keys = append(out.Keys, k.ID)
		}
	}
	if p, err := e.UpdatePolicy(); err == nil {
		out.Policy, out.Auto, out.Every = true, p.AutoInstall, p.Interval
		out.Reboot = "manual"
		if p.RebootAuto {
			out.Reboot = "in_window"
		}
		in := p.InWindow(time.Now())
		out.Window = &in
		if a := out.State.Available; a != nil {
			if ok, why := e.updateTurn(a.Version); !ok {
				out.Turn = why
			}
		}
	}
	return out, nil
}

// CheckUpdates looks for a release now.
func (e *Engine) CheckUpdates(ctx context.Context) (*update.Release, error) {
	if e.updates == nil {
		return nil, ErrUpdatesOff
	}
	p, err := e.UpdatePolicy()
	if err != nil {
		return nil, err
	}
	return e.updates.Check(ctx, p)
}

// InstallUpdate installs version ("" the newest): now reboots into an
// image at once, otherwise it waits for the window (or a manual reboot).
func (e *Engine) InstallUpdate(ctx context.Context, actor, version string, now bool) error {
	if e.updates == nil {
		return ErrUpdatesOff
	}
	p, err := e.UpdatePolicy()
	if err != nil {
		return err
	}
	return e.updates.Install(ctx, p, version, actor, now)
}

// StartInstall checks that an install can start and runs it in the
// background: fetching and writing a slot takes minutes. Its steps are
// audit entries and the state of UpdateStatus.
func (e *Engine) StartInstall(actor, version string, now bool) error {
	if e.updates == nil {
		return ErrUpdatesOff
	}
	p, err := e.UpdatePolicy()
	if err != nil {
		return err
	}
	if e.updates.Busy() {
		return update.ErrBusy
	}
	go func() { _ = e.updates.Install(context.Background(), p, version, actor, now) }()
	return nil
}

// RebootUpdate reboots into an installed image now.
func (e *Engine) RebootUpdate(actor string) error {
	if e.updates == nil {
		return ErrUpdatesOff
	}
	return e.updates.Reboot(actor)
}

// RollbackUpdate boots the other slot's version.
func (e *Engine) RollbackUpdate(actor string) error {
	if e.updates == nil {
		return ErrUpdatesOff
	}
	return e.updates.Rollback(actor)
}
