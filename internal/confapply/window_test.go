package confapply

import (
	"bytes"
	"log"
	"strings"
	"testing"
	"time"
)

// TestWindowStartsWhenApplied: the client gets the whole confirmation
// window after it was answered, however long the stages took to apply
// (#124). A window that started at the commit ran out under a slow apply
// before the client could know the change was pending.
func TestWindowStartsWhenApplied(t *testing.T) {
	const window = 400 * time.Millisecond
	r := newRig(t, window)
	r.a.applyTakes = 300 * time.Millisecond

	p, err := r.eng.Apply(ctx, "alice", "import", addAlias("web"))
	if err != nil {
		t.Fatal(err)
	}
	answered := time.Now()
	r.eng.Answered(p.Index)
	if left := p.Deadline.Sub(answered); left < window-50*time.Millisecond {
		t.Fatalf("the answer leaves %v to confirm, want about %v", left, window)
	}
	time.Sleep(window / 2)
	if _, ok := r.eng.Pending(); !ok {
		t.Fatalf("the change was rolled back %v after its answer: %s", time.Since(answered), r.events())
	}
	if err := r.eng.ConfirmIndex("alice", p.Index); err != nil {
		t.Fatal(err)
	}
	if got := r.aliases(); got != "web" {
		t.Fatalf("model after confirm: %q", got)
	}
}

// TestRollbackLogsWhenAnswered: a change nobody confirmed is logged with
// its reason and the time its client was answered, or that it never was.
func TestRollbackLogsWhenAnswered(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })

	r := newRig(t, 50*time.Millisecond)
	p, err := r.eng.Apply(ctx, "alice", "import", addAlias("web"))
	if err != nil {
		t.Fatal(err)
	}
	r.eng.Answered(p.Index)
	waitFor(t, "the rollback", func() bool { _, ok := r.eng.Pending(); return !ok })
	line := buf.String()
	for _, want := range []string{"rolling back record", "not confirmed in time", "answered at "} {
		if !strings.Contains(line, want) {
			t.Fatalf("rollback log lacks %q: %s", want, line)
		}
	}

	buf.Reset()
	if _, err := r.eng.Apply(ctx, "alice", "import", addAlias("db")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the rollback", func() bool { _, ok := r.eng.Pending(); return !ok })
	if line := buf.String(); !strings.Contains(line, "its answer was never written") {
		t.Fatalf("rollback of an unanswered change: %s", line)
	}
}
