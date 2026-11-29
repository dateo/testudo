package namewatch

import (
	"context"
	"errors"
	"testing"
	"time"
)

type dns struct {
	addrs map[string][]string
	ttl   time.Duration
	asked map[string]int
}

func (d *dns) lookup(_ context.Context, n string) ([]string, time.Duration, error) {
	d.asked[n]++
	a, ok := d.addrs[n]
	if !ok {
		return nil, 0, errors.New("no such host")
	}
	return a, d.ttl, nil
}

func TestWatcher(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	d := &dns{addrs: map[string][]string{"phone.example.org": {"198.51.100.7"}}, ttl: 10 * time.Second, asked: map[string]int{}}
	w := New(d.lookup)
	w.Now = func() time.Time { return now }
	ctx := context.Background()
	names := []string{"phone.example.org"}

	if r := w.Resolve(ctx, names); len(r.Changed) != 1 {
		t.Fatalf("first answer: %+v", r)
	}
	// A TTL under a minute is asked again after a minute, not before.
	now = now.Add(59 * time.Second)
	w.Resolve(ctx, names)
	if d.asked["phone.example.org"] != 1 {
		t.Fatal("asked before the minimum")
	}
	now = now.Add(time.Second)
	if r := w.Resolve(ctx, names); len(r.Changed) != 0 || d.asked["phone.example.org"] != 2 {
		t.Fatalf("same answer: %+v, asked %d", r, d.asked["phone.example.org"])
	}
	// A long TTL is cut at an hour.
	d.ttl = 24 * time.Hour
	now = now.Add(time.Minute)
	w.Resolve(ctx, names)
	if e, _ := w.Get("phone.example.org"); !e.Next.Equal(now.Add(time.Hour)) {
		t.Fatalf("next %v", e.Next)
	}
	// The address changes.
	d.addrs["phone.example.org"] = []string{"198.51.100.9", "2001:db8::9"}
	now = now.Add(time.Hour)
	if r := w.Resolve(ctx, names); len(r.Changed) != 1 {
		t.Fatalf("change: %+v", r)
	}
	// It stops resolving: the last addresses stay for 24 hours, then go.
	delete(d.addrs, "phone.example.org")
	lastOK := now
	for now.Sub(lastOK) <= 24*time.Hour {
		now = now.Add(time.Hour)
		r := w.Resolve(ctx, names)
		e, _ := w.Get("phone.example.org")
		if now.Sub(lastOK) <= 24*time.Hour && (len(e.Addresses) != 2 || len(r.Changed) != 0 || e.Error == "") {
			t.Fatalf("at +%v: %+v", now.Sub(lastOK), e)
		}
	}
	e, _ := w.Get("phone.example.org")
	if len(e.Addresses) != 0 || !e.Expired {
		t.Fatalf("after 24 h: %+v", e)
	}
	// A name no longer wanted is forgotten.
	w.Resolve(ctx, nil)
	if _, ok := w.Get("phone.example.org"); ok {
		t.Fatal("kept")
	}
}
