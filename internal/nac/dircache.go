package nac

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

// ErrUnknownUser is a user no directory knows: an answer (no groups), not
// a failure.
var ErrUnknownUser = errors.New("no directory knows the user")

// DirCache keeps the directory's answer to "which groups is this user
// in" for decisions (docs/decisions/0026-nac.md: directory groups from the
// cache, the last known membership kept while the directory cannot be
// asked). A decision never waits longer than Wait: FreeRADIUS gives it a
// second.
type DirCache struct {
	// Lookup asks the directories; the values are what they call the
	// groups (names and DNs). Nil: there is no directory.
	Lookup func(ctx context.Context, user string) ([]string, error)
	// Refresh is how old an answer is asked again (in the background); zero
	// is 10 minutes. Wait is how long a decision waits for an answer it
	// does not have; zero is 600 ms. Timeout bounds one lookup; zero is 10 s.
	Refresh, Wait, Timeout time.Duration

	now func() time.Time
	mu  sync.Mutex
	m   map[string]*dirEntry
}

type dirEntry struct {
	groups  []string
	at      time.Time     // of the last answer; zero: none yet
	failed  time.Time     // of the last failed lookup
	running chan struct{} // closed when the lookup under way ends
}

// retryAfter is how long a failed lookup is not repeated.
const retryAfter = 30 * time.Second

// maxDirUsers bounds the cache; past it the oldest half is dropped.
const maxDirUsers = 50000

func (c *DirCache) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

func dur(d, def time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return def
}

// Groups are the user's directory groups. stale says there is no answer
// younger than staleAfter (the directory cannot be asked, or was too slow
// for this request): a condition on groups cannot be decided.
func (c *DirCache) Groups(user string, staleAfter time.Duration) (groups []string, stale bool) {
	if c == nil || c.Lookup == nil || user == "" {
		return nil, false
	}
	key := strings.ToLower(user)
	c.mu.Lock()
	e := c.m[key]
	if e == nil {
		if c.m == nil {
			c.m = map[string]*dirEntry{}
		}
		c.trim()
		e = &dirEntry{}
		c.m[key] = e
	}
	now := c.clock()
	if !e.at.IsZero() && now.Sub(e.at) < dur(c.Refresh, 10*time.Minute) {
		gs := e.groups
		c.mu.Unlock()
		return gs, false
	}
	done := c.start(key, user, e)
	if !e.at.IsZero() && now.Sub(e.at) < staleAfter {
		gs := e.groups // the last answer while the new one comes
		c.mu.Unlock()
		return gs, false
	}
	c.mu.Unlock()
	select {
	case <-done:
	case <-time.After(dur(c.Wait, 600*time.Millisecond)):
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	fresh := !e.at.IsZero() && c.clock().Sub(e.at) < staleAfter
	return e.groups, !fresh
}

// Prefetch starts a lookup for a user a decision will soon ask about,
// unless a fresh answer is at hand.
func (c *DirCache) Prefetch(user string) {
	if c == nil || c.Lookup == nil || user == "" {
		return
	}
	key := strings.ToLower(user)
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.m[key]
	if e == nil {
		if c.m == nil {
			c.m = map[string]*dirEntry{}
		}
		c.trim()
		e = &dirEntry{}
		c.m[key] = e
	}
	if e.at.IsZero() || c.clock().Sub(e.at) >= dur(c.Refresh, 10*time.Minute) {
		c.start(key, user, e)
	}
}

// start runs one lookup for e unless one is under way (c.mu held); the
// channel closes when it ends.
func (c *DirCache) start(key, user string, e *dirEntry) chan struct{} {
	if e.running != nil {
		return e.running
	}
	done := make(chan struct{})
	if !e.failed.IsZero() && c.clock().Sub(e.failed) < retryAfter {
		// A directory that just failed is not asked again for every request.
		close(done)
		return done
	}
	e.running = done
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), dur(c.Timeout, 10*time.Second))
		gs, err := c.Lookup(ctx, user)
		cancel()
		c.mu.Lock()
		if err == nil || errors.Is(err, ErrUnknownUser) {
			e.groups, e.at, e.failed = gs, c.clock(), time.Time{}
		} else {
			e.failed = c.clock()
		}
		e.running = nil
		c.mu.Unlock()
		close(done)
	}()
	return done
}

// trim drops the older half when the cache is full (c.mu held).
func (c *DirCache) trim() {
	if len(c.m) < maxDirUsers {
		return
	}
	ages := make([]time.Time, 0, len(c.m))
	for _, e := range c.m {
		ages = append(ages, e.at)
	}
	cut := median(ages)
	for k, e := range c.m {
		if e.running == nil && !e.at.After(cut) {
			delete(c.m, k)
		}
	}
}

func median(ts []time.Time) time.Time {
	sort.Slice(ts, func(i, j int) bool { return ts[i].Before(ts[j]) })
	return ts[len(ts)/2]
}

// Forget drops every answer (the directories changed).
func (c *DirCache) Forget() {
	if c == nil {
		return
	}
	c.mu.Lock()
	for k, e := range c.m {
		if e.running == nil {
			delete(c.m, k)
		}
	}
	c.mu.Unlock()
}
