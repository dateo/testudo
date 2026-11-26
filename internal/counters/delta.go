// Package counters turns cumulative counters into deltas (ADR flow
// counters C4). A counter is known by an identity (a connection, a rule, an
// interface) and a generation (a connection's start, a rule's apply, an
// interface's index): a value smaller than the last one or a new
// generation starts a new series, whose first delta is its whole value. A
// delta is never negative and nothing is counted twice.
package counters

import "sync"

// Deltas remembers the last value of every counter it has seen.
type Deltas struct {
	mu   sync.Mutex
	last map[string]entry
	seen map[string]bool
}

type entry struct {
	gen   int64
	value uint64
}

// Delta returns how much the counter id grew since the last call.
func (d *Deltas) Delta(id string, gen int64, value uint64) uint64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.last == nil {
		d.last, d.seen = map[string]entry{}, map[string]bool{}
	}
	d.seen[id] = true
	prev, ok := d.last[id]
	d.last[id] = entry{gen, value}
	if !ok || prev.gen != gen || value < prev.value {
		return value
	}
	return value - prev.value
}

// Sweep forgets the counters not seen since the last Sweep (connections
// that ended), so the memory stays bounded.
func (d *Deltas) Sweep() {
	d.mu.Lock()
	defer d.mu.Unlock()
	for id := range d.last {
		if !d.seen[id] {
			delete(d.last, id)
		}
	}
	d.seen = map[string]bool{}
}

// Len is how many counters are remembered.
func (d *Deltas) Len() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.last)
}
