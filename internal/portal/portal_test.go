package portal

import (
	"testing"
	"time"
)

func TestVouchers(t *testing.T) {
	key := []byte("cluster key")
	a, b := Voucher(key, "batch1", 0), Voucher(key, "batch1", 1)
	if len(a) != 11 || a[5] != '-' || a == b || Voucher(key, "batch2", 0) == a || Voucher([]byte("other"), "batch1", 0) == a {
		t.Fatalf("codes %s %s", a, b)
	}
	if i := FindVoucher(key, "batch1", 10, b); i != 1 {
		t.Errorf("found %d", i)
	}
	// Typed loosely: lower case, without the dash, spaces.
	typed := " " + a[:5] + a[6:] + " "
	if i := FindVoucher(key, "batch1", 10, typed); i != 0 {
		t.Errorf("typed %q: %d", typed, i)
	}
	for _, bad := range []string{"", "ABCDE-FGHJK", a[:9]} {
		if FindVoucher(key, "batch1", 10, bad) != -1 {
			t.Errorf("%q was found", bad)
		}
	}
	if FindVoucher(key, "batch1", 1, b) != -1 {
		t.Error("a code past the batch's count was found")
	}
}

func TestLimiterAndPending(t *testing.T) {
	now := time.Now()
	l := &Limiter{Max: 3, Window: time.Minute}
	for i := 0; i < 3; i++ {
		if !l.Allow("10.0.0.5", now) {
			t.Fatal("refused early")
		}
	}
	if l.Allow("10.0.0.5", now) || !l.Allow("10.0.0.6", now) || !l.Allow("10.0.0.5", now.Add(2*time.Minute)) {
		t.Error("limiter")
	}
	p := &Pending{TTL: 15 * time.Minute}
	code := p.New("10.0.0.5", "guest@example.com", now)
	if _, ok := p.Take("10.0.0.6", code, now); ok {
		t.Error("another address took the code")
	}
	if e, ok := p.Take("10.0.0.5", code, now); !ok || e != "guest@example.com" {
		t.Errorf("take: %q %v", e, ok)
	}
	if _, ok := p.Take("10.0.0.5", code, now); ok {
		t.Error("a code was good twice")
	}
	code = p.New("10.0.0.5", "guest@example.com", now)
	if _, ok := p.Take("10.0.0.5", code, now.Add(time.Hour)); ok {
		t.Error("an old code was good")
	}
	for email, want := range map[string]bool{"a@corp.example": true, "a@eu.corp.example": true, "a@corp.example.evil": false, "a@sub.partner.example": true, "a@partner.example": false, "nobody": false} {
		if got := DomainAllowed(email, []string{"corp.example", "*.partner.example"}); got != want {
			t.Errorf("%s: %v", email, got)
		}
	}
}
