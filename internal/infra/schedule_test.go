package infra

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *fakeClock) Add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }
func (c *fakeClock) Set(t time.Time)     { c.mu.Lock(); c.t = t; c.mu.Unlock() }
func newClock() *fakeClock               { return &fakeClock{t: time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)} }
func sectionsOf(reads [][]string) []string {
	var out []string
	for _, r := range reads {
		out = append(out, r...)
	}
	return out
}

type readLog struct {
	mu    sync.Mutex
	reads map[string][][]string
	errs  map[string]int
}

func (l *readLog) on(t Target, _ Device, secs []string, err error, _ Health) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err != nil {
		l.errs[t.ID]++
		return
	}
	l.reads[t.ID] = append(l.reads[t.ID], secs)
}

// TestSchedulerIntervals: a new device is read whole at once; after that
// the state every minute, the addresses every 5, the configuration every
// 15 and the inventory every 60 minutes.
func TestSchedulerIntervals(t *testing.T) {
	clock, log := newClock(), &readLog{reads: map[string][][]string{}, errs: map[string]int{}}
	s := &Scheduler{Now: clock.Now, OnRead: log.on, Dial: func(string, Profile) (Walker, error) { return swtdo(), nil }}
	s.Sync([]Target{{ID: "sw", Address: "10.0.0.2"}})
	ctx := context.Background()
	if s.Step(ctx) != 1 {
		t.Fatal("a new device was not read")
	}
	s.Wait()
	if got := log.reads["sw"][0]; len(got) != 4 {
		t.Fatalf("first read: %v", got)
	}
	count := map[string]int{}
	for m := 1; m <= 60; m++ {
		clock.Add(time.Minute)
		s.Step(ctx)
		s.Wait()
	}
	for _, sec := range sectionsOf(log.reads["sw"][1:]) {
		count[sec]++
	}
	want := map[string]int{SectionState: 60, SectionAddresses: 12, SectionConfig: 4, SectionInventory: 1}
	for sec, n := range want {
		if count[sec] != n {
			t.Errorf("%s read %d times in an hour, want %d", sec, count[sec], n)
		}
	}
}

// TestSchedulerBacksOff: a silent device is asked again after 1, 2, 4
// minutes, is unreachable after three misses, and Read now asks at once.
func TestSchedulerBacksOff(t *testing.T) {
	clock, log := newClock(), &readLog{reads: map[string][][]string{}, errs: map[string]int{}}
	s := &Scheduler{Now: clock.Now, OnRead: log.on, Dial: func(string, Profile) (Walker, error) { return deadDevice{}, nil }}
	s.Sync([]Target{{ID: "gone", Address: "10.0.0.3"}})
	ctx := context.Background()
	var asked []int
	for m := 0; m <= 8; m++ {
		if s.Step(ctx) > 0 {
			asked = append(asked, m)
		}
		s.Wait()
		clock.Add(time.Minute)
	}
	if want := []int{0, 1, 3, 7}; !equalInts(asked, want) {
		t.Errorf("asked at minutes %v, want %v", asked, want)
	}
	h, _ := s.Health("gone")
	if !h.Unreachable() || h.UnreachableSince.IsZero() {
		t.Errorf("health after four misses: %+v", h)
	}
	if !s.ReadNow("gone") || s.Step(ctx) != 1 {
		t.Error("Read now did not ask at once")
	}
	s.Wait()
	if backoff(20) != 30*time.Minute {
		t.Errorf("back-off is capped at 30 minutes: %v", backoff(20))
	}
}

// TestSchedulerLimits: one session per device, at most Workers devices.
func TestSchedulerLimits(t *testing.T) {
	clock := newClock()
	release, entered := make(chan struct{}), make(chan struct{}, 8)
	var mu sync.Mutex
	inFlight, most := 0, 0
	s := &Scheduler{Now: clock.Now, Workers: 2, Dial: func(string, Profile) (Walker, error) {
		mu.Lock()
		inFlight++
		most = max(most, inFlight)
		mu.Unlock()
		entered <- struct{}{}
		<-release
		mu.Lock()
		inFlight--
		mu.Unlock()
		return nil, errors.New("closed")
	}}
	s.Sync([]Target{{ID: "a"}, {ID: "b"}, {ID: "c"}})
	ctx := context.Background()
	if n := s.Step(ctx); n != 2 {
		t.Errorf("started %d reads with 2 workers", n)
	}
	if n := s.Step(ctx); n != 0 {
		t.Errorf("started %d more while both are busy (and a device twice?)", n)
	}
	for i := 0; i < 2; i++ { // both reads are dialling now
		select {
		case <-entered:
		case <-time.After(5 * time.Second):
			t.Fatal("the reads did not start")
		}
	}
	close(release)
	s.Wait()
	if most != 2 {
		t.Errorf("%d devices were read at once", most)
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
