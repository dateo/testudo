package testutil

import "testing"

func TestKnownBrokenPassesWhileTheBodyFails(t *testing.T) {
	KnownBroken(t, "J0", func(t testing.TB) { t.Fatal("not built") })
	KnownBroken(t, "J0", func(t testing.TB) { t.Errorf("not built %d", 1) })
}

func TestKnownBrokenFailsWhenTheBodyPasses(t *testing.T) {
	r := &recorder{TB: t}
	if r.Failed() {
		t.Fatal("a fresh recorder has failed")
	}
	done := make(chan struct{})
	go func() { defer close(done); r.Fatal("x"); t.Error("ran past Fatal") }()
	<-done
	if !r.Failed() || r.first() != "x" {
		t.Fatalf("recorder: %v %q", r.Failed(), r.first())
	}
}
