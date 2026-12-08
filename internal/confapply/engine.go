// Package confapply turns a change to the configuration model into a change
// of the running system, and takes it back unless the operator confirms.
//
//	validate -> render -> dry run -> commit -> apply -> health check
//	         -> wait for confirmation -> keep, or roll back automatically
//
// Nothing touches the system before every stage has rendered and passed its
// dry run. The pending confirmation is written to disk before the first
// stage is applied, so a crash or reboot inside the window rolls back on the
// next start instead of leaving an unconfirmed change in place.
package confapply

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// Stage renders one part of the system (packet filter, routing daemon, VPN,
// proxy) from the model and applies it. Render must be pure: the same state
// always gives the same bytes, which is what golden-file tests pin down.
type Stage interface {
	Name() string
	Render(s *confstore.State) ([]byte, error)
	// Check is the dry run: it must not change the running system.
	Check(ctx context.Context, artifact []byte) error
	// Apply replaces the running configuration atomically.
	Apply(ctx context.Context, artifact []byte) error
	// Healthy reports whether the stage works after an apply.
	Healthy(ctx context.Context) error
}

// Redactor is implemented by stages whose artifact can contain secrets. Its
// result is what a person is shown instead of the artifact.
type Redactor interface {
	Redact(artifact []byte) []byte
}

// Display returns the artifacts in the form a person may see.
func (e *Engine) Display(arts map[string][]byte) map[string]string {
	out := make(map[string]string, len(arts))
	for _, st := range e.stages {
		a, ok := arts[st.Name()]
		if !ok {
			continue
		}
		if r, ok := st.(Redactor); ok {
			a = r.Redact(a)
		}
		out[st.Name()] = string(a)
	}
	return out
}

// DefaultWindow is how long an applied change waits for confirmation.
const DefaultWindow = 60 * time.Second

// SystemActor is recorded as the author of automatic rollbacks.
const SystemActor = "system:rollback"

var (
	// ErrPending is returned while an applied change awaits confirmation.
	// No further change is accepted until it is confirmed or rolled back.
	ErrPending = errors.New("confapply: a change is waiting for confirmation")
	// ErrNothingPending is returned by Confirm and Rollback when no change
	// is waiting.
	ErrNothingPending = errors.New("confapply: no change is waiting for confirmation")
	// ErrCanaryPending means the change has not been tried by its canary
	// yet; it can be confirmed once the canary is healthy.
	ErrCanaryPending = errors.New("confapply: the canary has not applied the change yet; confirm once it has")
	// ErrOtherPending is returned by ConfirmIndex and RollbackIndex when
	// the change waiting is not the one the caller named.
	ErrOtherPending = errors.New("confapply: a different change is waiting for confirmation")
)

// StageError says which stage failed in which phase.
type StageError struct {
	Stage string
	Phase string // "render", "check", "apply", "health", "rollback"
	Err   error
	// RolledBack is set when the failure happened after the commit and the
	// previous configuration was restored.
	RolledBack bool
}

func (e *StageError) Error() string {
	s := fmt.Sprintf("%s failed in stage %s: %v", e.Phase, e.Stage, e.Err)
	if e.RolledBack {
		s += " (previous configuration restored)"
	}
	return s
}
func (e *StageError) Unwrap() error { return e.Err }

// Pending describes the change that awaits confirmation.
type Pending struct {
	Index    int64     `json:"index"`
	Actor    string    `json:"actor"`
	Note     string    `json:"note,omitempty"`
	Deadline time.Time `json:"deadline"`
	// Direct is a change that alters nothing running (ADR 0017): it was
	// committed with no countdown, and nothing waits for confirmation.
	Direct bool `json:"direct,omitempty"`
}

// AccessKinds are the kinds a change to which always waits for
// confirmation, whatever it renders (ADR 0017): who may sign in and what
// they may do, the cluster, HA and the node settings.
var AccessKinds = map[model.Kind]bool{
	model.KindUser: true, model.KindGroup: true, model.KindRole: true, model.KindAPIToken: true, model.KindWallDisplay: true,
	model.KindOIDCProvider: true, model.KindSAMLProvider: true, model.KindLDAPDirectory: true,
	model.KindRADIUSServer: true, model.KindTACACSServer: true,
	model.KindSite: true, model.KindClusterNode: true, model.KindHAPair: true, model.KindNodeSettings: true,
}

// Impact is what a change would do to the running system, before it is
// made: whether it waits for confirmation, and why.
type Impact struct {
	Confirm bool `json:"confirm"`
	// Stages whose rendered output differs from what runs.
	Stages []string `json:"stages,omitempty"`
	// Access lists the access kinds it touches.
	Access []string `json:"access,omitempty"`
	// Cluster says a cluster always confirms (for now).
	Cluster bool `json:"cluster,omitempty"`
}

// impactOf compares the rendered output with what runs.
func (e *Engine) impactOf(ops []confstore.Op, prev, arts map[string][]byte) Impact {
	var im Impact
	seen := map[model.Kind]bool{}
	for _, op := range ops {
		if AccessKinds[op.Kind] && !seen[op.Kind] {
			seen[op.Kind] = true
			im.Access = append(im.Access, string(op.Kind))
		}
	}
	for _, st := range e.stages {
		if e.changes(st.Name(), prev[st.Name()], arts[st.Name()]) {
			im.Stages = append(im.Stages, st.Name())
		}
	}
	im.Cluster = e.cluster != nil
	im.Confirm = im.Cluster || len(im.Access) > 0 || len(im.Stages) > 0
	return im
}

// Impact says whether ops would wait for confirmation, and why.
func (e *Engine) Impact(ctx context.Context, actor string, ops []confstore.Op) (Impact, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	prev, err := e.render(e.store.Current())
	if err != nil {
		return Impact{}, err
	}
	arts, _, err := e.Plan(ctx, actor, ops)
	if err != nil {
		return Impact{}, err
	}
	return e.impactOf(ops, prev, arts), nil
}

// ApplyConfirmed applies ops and confirms them at once, for the system's
// own changes; a direct change needs no confirmation.
func (e *Engine) ApplyConfirmed(ctx context.Context, actor, note string, ops []confstore.Op) (Pending, error) {
	p, err := e.Apply(ctx, actor, note, ops)
	if err != nil || p.Direct {
		return p, err
	}
	return p, e.Confirm(actor)
}

// Notice is emitted for every outcome so the caller can audit and display it.
type Notice struct {
	Event  string // "applied", "confirmed", "rolled_back", "rollback_failed"
	Index  int64
	Actor  string
	Reason string
	Err    error
}

// Engine serialises applies for one node.
type Engine struct {
	store  *confstore.Store
	stages []Stage
	window time.Duration
	file   string
	notify func(Notice)

	mu      sync.Mutex
	pending *Pending
	prev    map[string][]byte // artifacts in force before the pending change
	// touched lists the stages the pending change gave other artifacts;
	// nil after a restart, when it is not known.
	touched map[string]bool
	// applied holds, per stage, the artifact it last applied successfully.
	// A stage's rendering may depend on more than the model (run-time
	// alias contents, backend health), so this, not a fresh render of the
	// current model, is what a change is compared with.
	appliedArt map[string][]byte
	// stageErr is, per stage, why what it runs is not what the model says
	// (a failed start, convergence or rollback); cleared by its next apply.
	stageErr map[string]StageFailure
	timer    *time.Timer
	// committedAt and answeredAt are when the pending change was committed
	// here and when its client was answered (Answered); zero when not
	// known. The rollback's log line names them.
	committedAt, answeredAt time.Time

	// Cluster membership (see cluster.go). applied is the model index this
	// member last put into effect, failed the one it last failed at.
	cluster Cluster
	// clusterRead is cluster for Pending, which reads it without mu.
	clusterRead atomic.Pointer[clusterRef]
	maxFailed   int
	// canaryPolicy chooses a change's canary; nil is the leader.
	canaryPolicy CanaryPolicy
	applied      int64
	failed       int64
	override     *LocalOverride
	overFile     string
	// overrideTold is when the cluster was last told about the override.
	overrideTold time.Time
}

// stateT and Op keep cluster.go readable.
type (
	stateT = *confstore.State
	Op     = confstore.Op
)

// LocalOverride is a change that is in force on one member only, made
// while that member was cut off from the cluster.
type LocalOverride struct {
	Actor  string    `json:"actor"`
	Reason string    `json:"reason"`
	Base   int64     `json:"base"` // the model index it was made on
	At     time.Time `json:"at"`
	Ops    []Op      `json:"ops"`
}

func (e *Engine) writeOverride(o *LocalOverride) error {
	if o == nil {
		if err := os.Remove(e.overFile); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	data, err := json.Marshal(o)
	if err != nil {
		return err
	}
	tmp := e.overFile + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, e.overFile)
}

// Options configures an Engine.
type Options struct {
	// Dir holds the pending-confirmation marker (created 0700).
	Dir string
	// Window overrides DefaultWindow.
	Window time.Duration
	// Notify receives every outcome. It is called with the engine locked
	// and must not call back into it.
	Notify func(Notice)
}

// New builds an engine. Stages are applied in the given order and rolled
// back in reverse.
func New(store *confstore.Store, opts Options, stages ...Stage) (*Engine, error) {
	if err := os.MkdirAll(opts.Dir, 0o700); err != nil {
		return nil, err
	}
	e := &Engine{store: store, stages: stages, window: opts.Window, notify: opts.Notify,
		file: filepath.Join(opts.Dir, "pending-apply.json"), overFile: filepath.Join(opts.Dir, "local-override.json")}
	if e.window <= 0 {
		e.window = DefaultWindow
	}
	if e.notify == nil {
		e.notify = func(Notice) {}
	}
	return e, nil
}

// Pending returns the change that awaits confirmation, if any.
func (e *Engine) Pending() (Pending, bool) {
	// A member answers from the cluster's view, the same on every member,
	// without the engine's lock: an apply holds that for as long as its
	// stages take (Suricata's start with a full rule set, a minute and
	// more), and the console, a confirmation and the operator's tools ask
	// for the pending change all the while.
	if r := e.clusterRead.Load(); r != nil && r.c != nil {
		if p := r.c.View().Pending; p != nil {
			return *p, true
		}
		return Pending{}, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.pending == nil {
		return Pending{}, false
	}
	return *e.pending, true
}

// Start brings the running system in line with the model. If the process
// stopped while a change was unconfirmed, that change is rolled back first.
// Call it once before serving requests.
func (e *Engine) Start(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if data, err := os.ReadFile(e.overFile); err == nil {
		// A local override survives a restart: it is in force until
		// someone resolves it.
		var o LocalOverride
		if json.Unmarshal(data, &o) == nil {
			if cand, _, perr := e.store.Current().Prepare(o.Actor, o.Ops); perr == nil {
				e.override = &o
				return e.convergeLocked(ctx, cand)
			}
		}
	}
	if e.cluster != nil {
		// Fail-static: the member starts with the last model it has, and
		// follows the cluster from there. Whether a change is pending is
		// the cluster's knowledge, not a file's.
		head := e.store.Current()
		if err := e.convergeLocked(ctx, head); err != nil {
			return err
		}
		e.applied = head.Index()
		return nil
	}
	if data, err := os.ReadFile(e.file); err == nil {
		var p Pending
		if err := json.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("confapply: unreadable %s: %w", e.file, err)
		}
		e.pending = &p
		return e.rollbackLocked(ctx, SystemActor, "restart before the change was confirmed")
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	arts, err := e.render(e.store.Current())
	if err != nil {
		return err
	}
	for _, st := range e.stages {
		if err := st.Apply(ctx, arts[st.Name()]); err != nil {
			return e.stageFailed(&StageError{Stage: st.Name(), Phase: "apply", Err: err})
		}
		e.recordApplied(st.Name(), arts[st.Name()])
	}
	return nil
}

// recordApplied remembers what a stage runs now.
func (e *Engine) recordApplied(stage string, art []byte) {
	if e.appliedArt == nil {
		e.appliedArt = map[string][]byte{}
	}
	e.appliedArt[stage] = art
	delete(e.stageErr, stage)
}

// changes reports whether a stage has to apply art: it differs from what
// the stage last applied, or, for a stage that never applied anything
// successfully, from what the current model renders to.
func (e *Engine) changes(stage string, prev, art []byte) bool {
	if last, ok := e.appliedArt[stage]; ok {
		return !bytes.Equal(last, art)
	}
	return !bytes.Equal(prev, art)
}

func (e *Engine) render(s *confstore.State) (map[string][]byte, error) {
	out := make(map[string][]byte, len(e.stages))
	for _, st := range e.stages {
		a, err := st.Render(s)
		if err != nil {
			return nil, &StageError{Stage: st.Name(), Phase: "render", Err: err}
		}
		out[st.Name()] = a
	}
	return out, nil
}

// Plan validates ops and renders every stage without committing or changing
// anything. It returns the artifacts the change would produce.
func (e *Engine) Plan(ctx context.Context, actor string, ops []confstore.Op) (map[string][]byte, []confstore.Change, error) {
	return e.plan(ctx, actor, ops, nil)
}

// plan is Plan, checking only the stages need says yes to (all when need
// is nil).
func (e *Engine) plan(ctx context.Context, actor string, ops []confstore.Op, need func(stage string, art []byte) bool) (map[string][]byte, []confstore.Change, error) {
	cand, changes, err := e.store.Preview(actor, ops)
	if err != nil {
		return nil, nil, err
	}
	arts, err := e.render(cand)
	if err != nil {
		return nil, nil, err
	}
	for _, st := range e.stages {
		if need != nil && !need(st.Name(), arts[st.Name()]) {
			continue
		}
		t0 := time.Now()
		err := st.Check(ctx, arts[st.Name()])
		slow(st.Name(), "check", t0)
		if err != nil {
			return nil, nil, &StageError{Stage: st.Name(), Phase: "check", Err: err}
		}
	}
	return arts, changes, nil
}

// slow logs a stage's phase that took a second or more: where the time of
// a change goes.
func slow(stage, phase string, since time.Time) {
	if d := time.Since(since); d >= time.Second {
		log.Printf("config: stage %s: %s took %v", stage, phase, d.Round(10*time.Millisecond))
	}
}

// Apply runs the whole pipeline for ops as one transaction. changeSets are
// consumed by the commit. On success the change is live and waits for
// Confirm until the returned deadline; without it the previous configuration
// comes back.
func (e *Engine) Apply(ctx context.Context, actor, note string, ops []confstore.Op, changeSets ...string) (Pending, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.override != nil {
		return Pending{}, ErrOverride
	}
	if c := e.cluster; c != nil {
		if !c.IsLeader() {
			return Pending{}, ErrNotLeader
		}
		if c.View().Pending != nil {
			return Pending{}, ErrPending
		}
	}
	if e.pending != nil {
		return Pending{}, ErrPending
	}
	prev, err := e.render(e.store.Current())
	if err != nil {
		return Pending{}, err
	}
	// Only the stages the change alters are checked: the others run what
	// was checked when it was applied, and Apply leaves them alone. Each
	// check is a dry run of its daemon (nft -c, Kea, Unbound, FRR,
	// Traefik, charon, Suricata's rule set): all of them for every change
	// took some 12 seconds on the scan lab's nodes, for a new zone.
	arts, _, err := e.plan(ctx, actor, ops, func(stage string, art []byte) bool { return e.changes(stage, prev[stage], art) })
	if err != nil {
		return Pending{}, err
	}
	// A change that alters nothing running and touches no access kind
	// is committed without a countdown (ADR 0017, option A). Anything
	// that reaches the kernel or a daemon keeps it.
	if im := e.impactOf(ops, prev, arts); !im.Confirm {
		rec, err := e.store.Commit(ctx, actor, note, ops, changeSets...)
		if err != nil {
			return Pending{}, err
		}
		e.notify(Notice{Event: "applied_direct", Index: rec.Index, Actor: actor})
		return Pending{Index: rec.Index, Actor: actor, Note: note, Direct: true}, nil
	}

	deadline := time.Now().Add(e.window).UTC()
	canary := ""
	if e.cluster != nil {
		limit := e.maxFailed
		canary = e.cluster.NodeID()
		if e.canaryPolicy != nil {
			if c, m := e.canaryPolicy(e.store.Current()); c != "" {
				canary, limit = c, m
			} else {
				limit = m
			}
		}
		// The deadline and the rollout go into the same log entry as the
		// record.
		e.cluster.AttachPending(Pending{Actor: actor, Note: note, Deadline: deadline}, canary, limit)
	}
	rec, err := e.store.Commit(ctx, actor, note, ops, changeSets...)
	if err != nil {
		return Pending{}, err
	}
	p := Pending{Index: rec.Index, Actor: actor, Note: note, Deadline: deadline}
	if e.cluster != nil {
		// No marker file: the cluster holds the pending change.
	} else if err := e.writeMarker(p); err != nil {
		// Without a durable marker a crash could leave the change
		// unconfirmed forever, so do not start applying.
		_, rerr := e.store.Revert(ctx, SystemActor, rec.Index, "could not record the pending confirmation")
		return Pending{}, errors.Join(fmt.Errorf("confapply: write marker: %w", err), rerr)
	}
	if c := e.cluster; c != nil && canary != "" && canary != c.NodeID() {
		// Another member tries the change first; this one applies it with
		// everyone once the canary is healthy (Sync), and takes it back if
		// the canary fails (leadLocked) or nobody confirms in time.
		e.pending, e.prev, e.touched = &p, prev, nil
		e.committedAt, e.answeredAt = time.Now(), time.Time{}
		e.timer = time.AfterFunc(time.Until(deadline), func() {
			e.mu.Lock()
			defer e.mu.Unlock()
			if e.pending != nil && e.pending.Index == p.Index && e.cluster != nil && e.cluster.IsLeader() {
				_ = e.rollbackLocked(context.Background(), SystemActor, "not confirmed in time")
			}
		})
		e.notify(Notice{Event: "canary", Index: p.Index, Actor: actor, Reason: "applied first on " + canary})
		return p, nil
	}
	// A stage the change does not touch is left alone: its artifacts are
	// what it runs already, and a stage that cannot be applied here (no
	// privileges, a daemon missing) does not block unrelated changes.
	touched := map[string]bool{}
	for _, st := range e.stages {
		touched[st.Name()] = e.changes(st.Name(), prev[st.Name()], arts[st.Name()])
	}
	e.pending, e.prev, e.touched = &p, prev, touched
	e.committedAt, e.answeredAt = time.Now(), time.Time{}

	fail := func(stage, phase string, cause error) (Pending, error) {
		rbErr := e.rollbackLocked(ctx, SystemActor, fmt.Sprintf("%s failed in stage %s: %v", phase, stage, cause))
		return Pending{}, errors.Join(&StageError{Stage: stage, Phase: phase, Err: cause, RolledBack: rbErr == nil}, rbErr)
	}
	for _, st := range e.stages {
		if !touched[st.Name()] {
			continue
		}
		t0 := time.Now()
		err := st.Apply(ctx, arts[st.Name()])
		slow(st.Name(), "apply", t0)
		if err != nil {
			return fail(st.Name(), "apply", err)
		}
		e.recordApplied(st.Name(), arts[st.Name()])
	}
	for _, st := range e.stages {
		if !touched[st.Name()] {
			continue
		}
		t0 := time.Now()
		err := st.Healthy(ctx)
		slow(st.Name(), "health", t0)
		if err != nil {
			return fail(st.Name(), "health", err)
		}
	}

	if e.cluster == nil {
		// The window starts now that the change is in effect and its
		// answer can go out: the time the stages took to apply is not
		// taken from the client that has to confirm it (#124). A
		// cluster's deadline travels in the record's log entry.
		p.Deadline = time.Now().Add(e.window).UTC()
	}
	if c := e.cluster; c != nil {
		// This member was the canary and is healthy: the others follow.
		e.applied, e.failed = p.Index, 0
		c.Report(p.Index, nil, "")
		if err := c.OpenRollout(p.Index); err != nil {
			rbErr := e.rollbackLocked(ctx, SystemActor, fmt.Sprintf("the rollout could not be opened: %v", err))
			return Pending{}, errors.Join(err, rbErr)
		}
	}
	e.timer = time.AfterFunc(time.Until(p.Deadline), func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		// The timer may fire while Confirm holds the lock.
		if e.pending != nil && e.pending.Index == p.Index && (e.cluster == nil || e.cluster.IsLeader()) {
			_ = e.rollbackLocked(context.Background(), SystemActor, "not confirmed in time")
		}
	})
	e.notify(Notice{Event: "applied", Index: p.Index, Actor: actor})
	return p, nil
}

// Answered records that the client that made change index was answered
// that it is pending. A rollback names when, so a change nobody confirmed
// can be told from one whose answer never reached its client.
func (e *Engine) Answered(index int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.pending != nil && e.pending.Index == index {
		e.answeredAt = time.Now()
	}
}

// logRollback says in the journal why a pending change goes, and when its
// client was told it waited for confirmation.
func (e *Engine) logRollback(p Pending, reason string) {
	since, answered := "unknown", "whether its answer was written is not known"
	if !e.committedAt.IsZero() {
		since, answered = e.committedAt.UTC().Format(time.RFC3339Nano), "its answer was never written"
	}
	if !e.answeredAt.IsZero() {
		answered = "answered at " + e.answeredAt.UTC().Format(time.RFC3339Nano)
	}
	log.Printf("config: rolling back record %d by %s (%s): %s; committed at %s, confirm by %s, %s",
		p.Index, p.Actor, p.Note, reason, since, p.Deadline.Format(time.RFC3339Nano), answered)
}

// Confirm keeps the pending change.
func (e *Engine) Confirm(actor string) error { return e.ConfirmIndex(actor, 0) }

// ConfirmIndex keeps the pending change if it is change want (any change
// when want is 0): a client confirms the change it made, never one
// somebody else applied in between (ErrOtherPending).
func (e *Engine) ConfirmIndex(actor string, want int64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if c := e.cluster; c != nil {
		view := c.View()
		p := view.Pending
		if p == nil {
			return ErrNothingPending
		}
		if want != 0 && p.Index != want {
			return ErrOtherPending
		}
		if !c.IsLeader() {
			return ErrNotLeader
		}
		if r := view.Rollout; r != nil && !r.Open && r.Canary != c.NodeID() {
			// Confirming ends the rollout: the others would apply a change
			// nobody tried yet.
			return ErrCanaryPending
		}
		if err := c.ClearPending(); err != nil {
			return err
		}
		if e.timer != nil {
			e.timer.Stop()
		}
		e.pending, e.prev, e.timer, e.touched = nil, nil, nil, nil
		e.notify(Notice{Event: "confirmed", Index: p.Index, Actor: actor})
		return nil
	}
	if e.pending == nil {
		return ErrNothingPending
	}
	if want != 0 && e.pending.Index != want {
		return ErrOtherPending
	}
	if e.timer != nil {
		e.timer.Stop()
	}
	if err := os.Remove(e.file); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	idx := e.pending.Index
	e.pending, e.prev, e.timer, e.touched = nil, nil, nil, nil
	e.notify(Notice{Event: "confirmed", Index: idx, Actor: actor})
	return nil
}

// Rollback takes the pending change back now.
func (e *Engine) Rollback(ctx context.Context, actor, reason string) error {
	return e.RollbackIndex(ctx, actor, reason, 0)
}

// RollbackIndex takes the pending change back if it is change want (any
// change when want is 0); another change waiting is ErrOtherPending.
func (e *Engine) RollbackIndex(ctx context.Context, actor, reason string, want int64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if c := e.cluster; c != nil {
		if !c.IsLeader() {
			return ErrNotLeader
		}
		if p := c.View().Pending; p != nil && e.pending == nil {
			q := *p
			e.pending = &q
		}
	}
	if e.pending == nil {
		return ErrNothingPending
	}
	if want != 0 && e.pending.Index != want {
		return ErrOtherPending
	}
	return e.rollbackLocked(ctx, actor, reason)
}

// rollbackLocked reverts the pending record in the model and re-applies the
// previous artifacts to every stage, in reverse order. It keeps going after
// a failing stage so one broken stage cannot keep the others on the new
// configuration.
func (e *Engine) rollbackLocked(ctx context.Context, actor, reason string) error {
	p := *e.pending
	e.logRollback(p, reason)
	if e.timer != nil {
		e.timer.Stop()
	}
	var errs []error
	if e.cluster != nil {
		// The revert ends the confirmation window and the rollout in the
		// same log entry.
		e.cluster.AttachClear()
	}
	rev, err := e.store.Revert(ctx, actor, p.Index, reason)
	if err != nil {
		errs = append(errs, fmt.Errorf("revert record %d: %w", p.Index, err))
	} else if e.cluster != nil {
		e.applied, e.failed = rev.Index, 0
		defer func() { e.cluster.Report(rev.Index, nil, "") }()
	}
	prev := e.prev
	if prev == nil {
		// After a restart the previous artifacts are gone; the reverted
		// model renders to the same thing.
		var err error
		if prev, err = e.render(e.store.Current()); err != nil {
			errs = append(errs, err)
		}
	}
	for i := len(e.stages) - 1; i >= 0 && prev != nil; i-- {
		st := e.stages[i]
		if e.touched != nil && !e.touched[st.Name()] {
			continue
		}
		if err := st.Apply(ctx, prev[st.Name()]); err != nil {
			errs = append(errs, e.stageFailed(&StageError{Stage: st.Name(), Phase: "rollback", Err: err}))
		} else {
			e.recordApplied(st.Name(), prev[st.Name()])
		}
	}
	if err := os.Remove(e.file); err != nil && !errors.Is(err, os.ErrNotExist) {
		errs = append(errs, err)
	}
	e.pending, e.prev, e.timer, e.touched = nil, nil, nil, nil
	if err := errors.Join(errs...); err != nil {
		e.notify(Notice{Event: "rollback_failed", Index: p.Index, Actor: actor, Reason: reason, Err: err})
		return fmt.Errorf("confapply: rollback of record %d incomplete: %w", p.Index, err)
	}
	e.notify(Notice{Event: "rolled_back", Index: p.Index, Actor: actor, Reason: reason})
	return nil
}

func (e *Engine) writeMarker(p Pending) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	tmp := e.file + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, e.file)
}
