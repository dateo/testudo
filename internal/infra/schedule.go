package infra

import (
	"context"
	"sort"
	"sync"
	"time"
)

// The collection scheduler (N3 of docs/development/design-system/network-devices/
// adr-network-devices.md): each known device is read by section on the
// section's interval, one session per device at a time, a few devices at
// once; a device that does not answer is asked again after 1, 2, 4 … up
// to 30 minutes and called unreachable after three misses.

// DefaultEvery is how often each section is read.
var DefaultEvery = map[string]time.Duration{
	SectionState:     time.Minute,
	SectionAddresses: 5 * time.Minute,
	SectionConfig:    15 * time.Minute,
	SectionInventory: time.Hour,
}

// Target is a device the scheduler reads.
type Target struct {
	ID      string
	Address string
	Profile Profile
	// Every overrides DefaultEvery per section (an adopted device's
	// setting); zero keeps the default.
	Every map[string]time.Duration
	// Adapter forces a vendor adapter by name (an adopted device's
	// setting; "generic" is none); empty chooses by the sysObjectID.
	Adapter string
}

func (t Target) every(section string) time.Duration {
	if d := t.Every[section]; d > 0 {
		return d
	}
	return DefaultEvery[section]
}

// Health is how reading a device goes.
type Health struct {
	Misses           int       `json:"misses,omitempty"`
	RetryAt          time.Time `json:"retry_at,omitzero"`
	UnreachableSince time.Time `json:"unreachable_since,omitzero"`
	LastError        string    `json:"last_error,omitempty"`
}

// Unreachable is a device that missed three reads in a row.
func (h Health) Unreachable() bool { return h.Misses >= 3 }

const maxBackoff = 30 * time.Minute

func backoff(misses int) time.Duration {
	d := time.Minute
	for i := 1; i < misses && d < maxBackoff; i++ {
		d *= 2
	}
	return min(d, maxBackoff)
}

// Scheduler reads targets by section.
type Scheduler struct {
	// Dial opens a session (Dial in this package; a fake in tests).
	Dial func(address string, p Profile) (Walker, error)
	// Workers is how many devices are read at once (8 when zero).
	Workers int
	Now     func() time.Time
	// OnRead is told every read: the device as all its reads describe it,
	// or the error and the device's health.
	OnRead func(t Target, d Device, sections []string, err error, h Health)

	mu   sync.Mutex
	devs map[string]*schedDev
	sem  chan struct{}
	wg   sync.WaitGroup
}

type schedDev struct {
	target Target
	reader *Reader
	next   map[string]time.Time
	health Health
	busy   bool
}

func (s *Scheduler) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Sync sets the devices to read: new ones are read at once, gone ones
// forgotten, the others keep their schedule (a changed address or profile
// starts a new reader).
func (s *Scheduler) Sync(targets []Target) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.devs == nil {
		s.devs = map[string]*schedDev{}
	}
	seen := map[string]bool{}
	for _, t := range targets {
		seen[t.ID] = true
		d, ok := s.devs[t.ID]
		if !ok || d.target.Address != t.Address || d.target.Profile.Name != t.Profile.Name {
			r := NewReader(t.Address, t.Profile.Name)
			r.Force = t.Adapter
			s.devs[t.ID] = &schedDev{target: t, reader: r, next: map[string]time.Time{}}
			continue
		}
		d.target = t
	}
	for id, d := range s.devs {
		if !seen[id] && !d.busy {
			delete(s.devs, id)
		}
	}
}

// ReadNow makes every section of a device due now (and forgets its
// back-off). False when the device is not known.
func (s *Scheduler) ReadNow(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.devs[id]
	if !ok {
		return false
	}
	d.next = map[string]time.Time{}
	d.health.RetryAt = time.Time{}
	return true
}

// Health answers a device's health.
func (s *Scheduler) Health(id string) (Health, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.devs[id]
	if !ok {
		return Health{}, false
	}
	return d.health, true
}

// due lists, per idle device whose back-off has passed, the sections due
// now. The devices come in a stable order (by id).
func (s *Scheduler) due(now time.Time) map[string][]string {
	out := map[string][]string{}
	for id, d := range s.devs {
		if d.busy || now.Before(d.health.RetryAt) {
			continue
		}
		for _, sec := range Sections {
			if !now.Before(d.next[sec]) {
				out[id] = append(out[id], sec)
			}
		}
	}
	return out
}

// Step starts the reads that are due, at most Workers at once, and
// returns how many it started.
func (s *Scheduler) Step(ctx context.Context) int {
	s.mu.Lock()
	if s.sem == nil {
		n := s.Workers
		if n <= 0 {
			n = 8
		}
		s.sem = make(chan struct{}, n)
	}
	now := s.now()
	due := s.due(now)
	ids := make([]string, 0, len(due))
	for id := range due {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	started := 0
	for _, id := range ids {
		select {
		case s.sem <- struct{}{}:
		default:
			s.mu.Unlock()
			return started // every worker busy: the rest wait for the next step
		}
		d := s.devs[id]
		d.busy = true
		started++
		s.wg.Add(1)
		go s.read(ctx, d, due[id])
	}
	s.mu.Unlock()
	return started
}

func (s *Scheduler) read(ctx context.Context, d *schedDev, sections []string) {
	defer s.wg.Done()
	defer func() { <-s.sem }()
	t := d.target
	var dev Device
	w, err := s.Dial(t.Address, t.Profile)
	if err == nil {
		vlan := func(v int) (Walker, error) { return s.Dial(t.Address, VLANProfile(t.Profile, v)) }
		dev, err = d.reader.Read(ctx, w, PollOptions{VLAN: vlan}, sections...)
		if c, ok := w.(interface{ Close() error }); ok {
			c.Close()
		}
	}
	now := s.now()
	s.mu.Lock()
	d.busy = false
	if err == nil {
		for _, sec := range sections {
			d.next[sec] = now.Add(t.every(sec))
		}
		// A full read covers what it read in passing (the inventory, the
		// first time).
		for sec, r := range dev.Sections {
			if !r.ReadAt.IsZero() && d.next[sec].IsZero() {
				d.next[sec] = now.Add(t.every(sec))
			}
		}
		d.health = Health{}
	} else if ctx.Err() == nil {
		d.health.Misses++
		d.health.RetryAt = now.Add(backoff(d.health.Misses))
		d.health.LastError = err.Error()
		if d.health.Misses == 3 {
			d.health.UnreachableSince = now
		}
	}
	h := d.health
	s.mu.Unlock()
	if s.OnRead != nil && ctx.Err() == nil {
		s.OnRead(t, dev, sections, err, h)
	}
}

// Wait waits for the reads in progress.
func (s *Scheduler) Wait() { s.wg.Wait() }

// Run steps every tick until ctx ends; targets is asked for the devices
// to read before each step.
func (s *Scheduler) Run(ctx context.Context, tick time.Duration, targets func() []Target) {
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		s.Sync(targets())
		s.Step(ctx)
		select {
		case <-ctx.Done():
			s.Wait()
			return
		case <-t.C:
		}
	}
}
