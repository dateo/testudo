package pushrelay

import (
	"sync"
	"time"
)

// limiter allows n events per key in each window, a fixed window: enough
// to keep one node or one phone from flooding the relay.
type limiter struct {
	n      int
	window time.Duration

	mu    sync.Mutex
	start time.Time
	count map[string]int
}

func newLimiter(n int, window time.Duration) *limiter {
	return &limiter{n: n, window: window, count: map[string]int{}}
}

// allow counts one event of key and says whether it is within the limit.
func (l *limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.start) >= l.window {
		l.start, l.count = now, map[string]int{}
	}
	if l.count[key] >= l.n {
		return false
	}
	l.count[key]++
	return true
}
