package testutil

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
)

// KnownBroken runs a test of something the product does not do yet
// (docs/development/testing/journeys.md): the body is expected to fail, and the
// test passes while it does. When the body passes, the test fails and says
// to remove the marker, so a journey that starts working is noticed and
// its test becomes an ordinary one. TESTUDO_KNOWN_BROKEN=run runs the body
// as an ordinary test, to see what it reports.
//
// journey names the row of the journey map ("J7").
func KnownBroken(t *testing.T, journey string, body func(t testing.TB)) {
	t.Helper()
	if journey == "" {
		t.Fatal("testutil.KnownBroken needs the journey it belongs to")
	}
	if os.Getenv("TESTUDO_KNOWN_BROKEN") == "run" {
		body(t)
		return
	}
	r := &recorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		body(r)
	}()
	<-done
	if !r.Failed() {
		t.Fatalf("%s works now: remove testutil.KnownBroken from this test and mark the journey in docs/development/testing/journeys.md", journey)
	}
	t.Logf("%s is still broken, as expected: %s", journey, r.first())
}

// recorder is a testing.TB that notes failures instead of reporting them.
type recorder struct {
	testing.TB
	mu     sync.Mutex
	failed bool
	msgs   []string
}

func (r *recorder) note(msg string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failed = true
	if msg != "" {
		r.msgs = append(r.msgs, msg)
	}
}

func (r *recorder) first() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.msgs) == 0 {
		return "failed"
	}
	return r.msgs[0]
}

func (r *recorder) Failed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.failed
}

func (r *recorder) Fail()                             { r.note("") }
func (r *recorder) Error(args ...any)                 { r.note(fmt.Sprint(args...)) }
func (r *recorder) Errorf(format string, args ...any) { r.note(fmt.Sprintf(format, args...)) }
func (r *recorder) FailNow()                          { r.note(""); runtime.Goexit() }
func (r *recorder) Fatal(args ...any)                 { r.note(fmt.Sprint(args...)); runtime.Goexit() }
func (r *recorder) Fatalf(format string, args ...any) {
	r.note(fmt.Sprintf(format, args...))
	runtime.Goexit()
}
func (r *recorder) Skip(args ...any) { r.note("skipped: " + fmt.Sprint(args...)); runtime.Goexit() }
func (r *recorder) Skipf(format string, args ...any) {
	r.note("skipped: " + fmt.Sprintf(format, args...))
	runtime.Goexit()
}
func (r *recorder) SkipNow() { r.note("skipped"); runtime.Goexit() }
