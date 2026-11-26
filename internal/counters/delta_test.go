package counters

import "testing"

func TestDeltas(t *testing.T) {
	var d Deltas
	steps := []struct {
		id    string
		gen   int64
		value uint64
		want  uint64
	}{
		{"a", 1, 1000, 1000}, // first sight: the whole value
		{"a", 1, 1300, 300},  // growth
		{"a", 1, 1300, 0},    // nothing new
		{"a", 1, 200, 200},   // smaller: the counter started again
		{"a", 2, 500, 500},   // a new generation (a new connection on the same tuple)
		{"b", 7, 40, 40},
	}
	for i, s := range steps {
		if got := d.Delta(s.id, s.gen, s.value); got != s.want {
			t.Errorf("step %d (%s %d %d): delta %d, want %d", i, s.id, s.gen, s.value, got, s.want)
		}
	}
	d.Sweep() // a and b seen
	d.Delta("a", 2, 600)
	d.Sweep() // b not seen since
	if d.Len() != 1 {
		t.Errorf("after a sweep %d counters remain, want 1", d.Len())
	}
	// Uint64 wrap: a value below the last starts a new series, never a
	// huge positive delta.
	var w Deltas
	w.Delta("x", 1, ^uint64(0)-5)
	if got := w.Delta("x", 1, 10); got != 10 {
		t.Errorf("after a wrap: %d, want 10", got)
	}
}
