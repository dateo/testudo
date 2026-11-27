// Package jobs runs the node's long tasks (scans, imports, feed
// refreshes, applies) so they outlive the request that started them, show
// progress and can be cancelled ([ADR 0012](../../docs/decisions/0012-discovery-jobs.md)).
//
// A job is kept in memory while it runs and among the last ones after;
// a Store, when given, keeps the finished ones across restarts.
package jobs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// State is where a job is.
type State string

const (
	Queued    State = "queued"
	Running   State = "running"
	Done      State = "done"
	Failed    State = "failed"
	Cancelled State = "cancelled"
)

// Finished reports whether the job has ended, one way or another.
func (s State) Finished() bool { return s == Done || s == Failed || s == Cancelled }

// Progress is how far a job is. Total 0 means it cannot tell; Percent
// and ETA are then empty.
type Progress struct {
	Done    int64   `json:"done"`
	Total   int64   `json:"total"`
	Unit    string  `json:"unit,omitempty"`
	Step    string  `json:"step,omitempty"`
	Percent float64 `json:"percent,omitempty"`
	// ETA is the seconds left, estimated from the pace so far.
	ETA int64 `json:"eta,omitempty"`
}

// Result is what a finished job found, and where to look at it.
type Result struct {
	Summary string `json:"summary"`
	Link    string `json:"link,omitempty"`
}

// Job is one long task.
type Job struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Actor string `json:"actor"`
	// Area is the permission area whose readers see the job (besides
	// whoever started it), and whose writers may cancel it.
	Area     string    `json:"area"`
	Started  time.Time `json:"started"`
	Ended    time.Time `json:"ended,omitzero"`
	State    State     `json:"state"`
	Progress Progress  `json:"progress"`
	Result   Result    `json:"result,omitzero"`
	Error    string    `json:"error,omitempty"`
	// Cancellable says whether DELETE stops it.
	Cancellable bool `json:"cancellable"`
}

// Store keeps finished jobs across restarts.
type Store interface {
	SaveJob(ctx context.Context, j Job) error
	ListJobs(ctx context.Context, limit int) ([]Job, error)
}

// Keep is how many finished jobs the runner remembers.
const Keep = 200

// ErrNotFound is a job the runner does not know.
var ErrNotFound = errors.New("no such job")

// ErrFinished is a cancel of a job that has already ended.
var ErrFinished = errors.New("the job has already ended")

// ErrNotCancellable is a cancel of a job that cannot stop halfway.
var ErrNotCancellable = errors.New("this job cannot be stopped halfway")

// Handle is what a running job reports through.
type Handle struct {
	r  *Runner
	id string
}

// Progress sets how far the job is: done of total units (total 0: not
// known), and the step it is on.
func (h *Handle) Progress(done, total int64, unit, step string) {
	h.r.update(h.id, func(j *Job) {
		p := Progress{Done: done, Total: total, Unit: unit, Step: step}
		if total > 0 {
			p.Percent = float64(done) * 100 / float64(total)
			if el := time.Since(j.Started); done > 0 && done < total {
				p.ETA = int64((el * time.Duration(total-done) / time.Duration(done)).Seconds())
			}
		}
		j.Progress = p
	})
}

// Func is a job's work. It returns what it found, or an error.
type Func func(ctx context.Context, h *Handle) (Result, error)

type entry struct {
	job    Job
	cancel context.CancelFunc
	done   chan struct{}
}

// Runner runs jobs and remembers them.
type Runner struct {
	store    Store
	onChange func()

	mu   sync.Mutex
	jobs map[string]*entry
	rev  atomic.Uint64
}

// New makes a runner. store may be nil; onChange, when given, is called
// after every change (start, progress, end), for the live stream.
func New(store Store, onChange func()) *Runner {
	r := &Runner{store: store, onChange: onChange, jobs: map[string]*entry{}}
	if store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if old, err := store.ListJobs(ctx, Keep); err == nil {
			for _, j := range old {
				// A job the last run left running ended with it.
				if !j.State.Finished() {
					j.State, j.Error = Failed, "the node restarted while it ran"
					if j.Ended.IsZero() {
						j.Ended = j.Started
					}
				}
				c := make(chan struct{})
				close(c)
				r.jobs[j.ID] = &entry{job: j, done: c}
			}
		}
	}
	return r
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Spec says what a job is.
type Spec struct {
	Kind, Title, Actor, Area string
	// Cancellable says whether the work stops when its context ends.
	Cancellable bool
}

// Start runs fn as a job. It keeps ctx's values but not its end: a job
// outlives the request that started it; Cancel ends it.
func (r *Runner) Start(ctx context.Context, sp Spec, fn Func) Job {
	jctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	e := &entry{
		job: Job{ID: newID(), Kind: sp.Kind, Title: sp.Title, Actor: sp.Actor, Area: sp.Area, Started: time.Now(),
			State: Running, Cancellable: sp.Cancellable},
		cancel: cancel,
		done:   make(chan struct{}),
	}
	r.mu.Lock()
	r.jobs[e.job.ID] = e
	r.trim()
	j := e.job
	r.mu.Unlock()
	r.changed()
	go r.run(jctx, e, fn)
	return j
}

func (r *Runner) run(ctx context.Context, e *entry, fn Func) {
	defer close(e.done)
	defer e.cancel()
	h := &Handle{r: r, id: e.job.ID}
	var res Result
	var err error
	func() {
		defer func() {
			if p := recover(); p != nil {
				err = errors.New("the job stopped unexpectedly")
			}
		}()
		res, err = fn(ctx, h)
	}()
	r.mu.Lock()
	j := &e.job
	switch {
	case j.State == Cancelled:
		// Cancel set the state and the time.
	case err != nil:
		j.Ended = time.Now()
		j.State, j.Error = Failed, err.Error()
	default:
		j.Ended = time.Now()
		j.State, j.Result = Done, res
		if j.Progress.Total > 0 {
			j.Progress.Done, j.Progress.Percent, j.Progress.ETA = j.Progress.Total, 100, 0
		}
	}
	final := *j
	r.mu.Unlock()
	if r.store != nil {
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = r.store.SaveJob(sctx, final)
		cancel()
	}
	r.changed()
}

func (r *Runner) update(id string, f func(*Job)) {
	r.mu.Lock()
	e, ok := r.jobs[id]
	if ok && !e.job.State.Finished() {
		f(&e.job)
	}
	r.mu.Unlock()
	if ok {
		r.changed()
	}
}

func (r *Runner) changed() {
	r.rev.Add(1)
	if r.onChange != nil {
		r.onChange()
	}
}

// trim forgets the oldest finished jobs beyond Keep. r.mu is held.
func (r *Runner) trim() {
	if len(r.jobs) <= Keep {
		return
	}
	var ended []*entry
	for _, e := range r.jobs {
		if e.job.State.Finished() {
			ended = append(ended, e)
		}
	}
	sort.Slice(ended, func(a, b int) bool { return ended[a].job.Started.Before(ended[b].job.Started) })
	for _, e := range ended {
		if len(r.jobs) <= Keep {
			return
		}
		delete(r.jobs, e.job.ID)
	}
}

// Filter narrows List; empty fields match everything.
type Filter struct {
	Kind  string
	State State
	Actor string
	// Since keeps jobs still running or ended after it.
	Since time.Time
}

// List returns the jobs that match, newest first.
func (r *Runner) List(f Filter) []Job {
	r.mu.Lock()
	out := make([]Job, 0, len(r.jobs))
	for _, e := range r.jobs {
		j := e.job
		if (f.Kind != "" && j.Kind != f.Kind) || (f.State != "" && j.State != f.State) || (f.Actor != "" && j.Actor != f.Actor) {
			continue
		}
		if !f.Since.IsZero() && j.State.Finished() && j.Ended.Before(f.Since) {
			continue
		}
		out = append(out, j)
	}
	r.mu.Unlock()
	sort.Slice(out, func(a, b int) bool { return out[a].Started.After(out[b].Started) })
	return out
}

// Get returns one job.
func (r *Runner) Get(id string) (Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.jobs[id]
	if !ok {
		return Job{}, ErrNotFound
	}
	return e.job, nil
}

// Wait blocks until the job has ended or ctx is done, and returns it.
func (r *Runner) Wait(ctx context.Context, id string) (Job, error) {
	r.mu.Lock()
	e, ok := r.jobs[id]
	r.mu.Unlock()
	if !ok {
		return Job{}, ErrNotFound
	}
	select {
	case <-e.done:
	case <-ctx.Done():
		return Job{}, ctx.Err()
	}
	return r.Get(id)
}

// Cancel stops a running job: its context ends, and the job is marked
// cancelled at once.
func (r *Runner) Cancel(id string) (Job, error) {
	r.mu.Lock()
	e, ok := r.jobs[id]
	if !ok {
		r.mu.Unlock()
		return Job{}, ErrNotFound
	}
	if e.job.State.Finished() {
		j := e.job
		r.mu.Unlock()
		return j, ErrFinished
	}
	if !e.job.Cancellable {
		j := e.job
		r.mu.Unlock()
		return j, ErrNotCancellable
	}
	e.job.State = Cancelled
	e.job.Ended = time.Now()
	j := e.job
	r.mu.Unlock()
	e.cancel()
	r.changed()
	return j, nil
}

// Summary is what the live stream carries: a number that changes with
// every start, step and end, and how many jobs run. Viewers that see it
// change ask GET /api/v1/jobs for the jobs they may see.
type Summary struct {
	Rev     uint64 `json:"rev"`
	Running int    `json:"running"`
}

// Summary returns the runner's Summary.
func (r *Runner) Summary() Summary {
	r.mu.Lock()
	n := 0
	for _, e := range r.jobs {
		if !e.job.State.Finished() {
			n++
		}
	}
	r.mu.Unlock()
	return Summary{Rev: r.rev.Load(), Running: n}
}
