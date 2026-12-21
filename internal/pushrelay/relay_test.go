package pushrelay

import (
	"bytes"
	"context"
	"log"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/push"
)

type fakeAPNs struct {
	mu   sync.Mutex
	sent []string
	gone map[string]bool
}

func (f *fakeAPNs) Send(_ context.Context, d push.Device, collapse string) push.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, "notice|"+d.Environment+"|"+d.Token+"|"+collapse)
	if f.gone[d.Token] {
		return push.Result{Status: 410, Reason: "Unregistered", Gone: true}
	}
	return push.Result{OK: true, Status: 200}
}

func (f *fakeAPNs) SendActivity(_ context.Context, d push.Device, a push.Activity) push.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, "activity|"+d.Environment+"|"+d.Token+"|"+a.State)
	return push.Result{OK: true, Status: 200}
}

func (f *fakeAPNs) take() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sent
	f.sent = nil
	return out
}

func TestHandlesRoundTrip(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	s, _ := NewSealer(key)
	tgt := Target{Token: strings.Repeat("ab", 32), Environment: "sandbox", Kind: KindNotice}
	h1, h2 := s.Seal(tgt), s.Seal(tgt)
	if h1 == h2 {
		t.Fatal("two handles of one token are the same: a node could tell phones apart across nodes")
	}
	if strings.Contains(h1, tgt.Token) {
		t.Fatal("the handle shows the token")
	}
	got, err := s.Open(h1)
	if err != nil || got != tgt {
		t.Fatalf("open: %+v %v", got, err)
	}
	other, _ := NewSealer(bytes.Repeat([]byte{8}, 32))
	if _, err := other.Open(h1); err == nil {
		t.Fatal("another relay's key opened the handle")
	}
	if _, err := s.Open(h1[:len(h1)-2] + "AA"); err == nil {
		t.Fatal("a changed handle opened")
	}
}

// TestRelay: a node registers, trades tokens for handles, pushes notices
// and activity updates; strangers, floods and gone tokens are answered;
// the log holds no handle or token; the state survives a restart.
func TestRelay(t *testing.T) {
	dir := t.TempDir()
	apns := &fakeAPNs{gone: map[string]bool{}}
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(nil) })
	srv, err := New(dir, apns, Limits{RegistrationsPerHour: 2, PerHandleMinute: 3})
	if err != nil {
		t.Fatal(err)
	}
	hs := httptest.NewServer(srv.Handler())
	defer hs.Close()
	ctx := context.Background()

	stranger := &Client{URL: hs.URL, NodeID: "nx", Secret: "nope"}
	if _, status, err := stranger.Handle(ctx, strings.Repeat("ab", 32), "sandbox", KindNotice); err == nil || status != 401 {
		t.Fatalf("a stranger got a handle: %d %v", status, err)
	}
	c := &Client{URL: hs.URL}
	id, secret, err := c.Register(ctx)
	if err != nil {
		t.Fatal(err)
	}
	c.NodeID, c.Secret = id, secret
	if _, _, err := (&Client{URL: hs.URL}).Register(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := (&Client{URL: hs.URL}).Register(ctx); err == nil {
		t.Fatal("a third registration from one address in an hour")
	}

	tok := strings.Repeat("ab", 32)
	h, _, err := c.Handle(ctx, tok, "sandbox", KindNotice)
	if err != nil {
		t.Fatal(err)
	}
	if res := c.Send(ctx, push.Device{Token: h}, "n1"); !res.OK {
		t.Fatalf("notice: %+v", res)
	}
	if got := apns.take(); len(got) != 1 || got[0] != "notice|sandbox|"+tok+"|n1" {
		t.Fatalf("apns got %v", got)
	}
	// A notice handle takes no activity update, and the other way round.
	if res := c.SendActivity(ctx, push.Device{Token: h}, push.Activity{State: "active"}); res.OK {
		t.Fatal("an activity update went to a notice handle")
	}
	ah, _, err := c.Handle(ctx, strings.Repeat("cd", 32), "production", KindActivity)
	if err != nil {
		t.Fatal(err)
	}
	if res := c.SendActivity(ctx, push.Device{Token: ah}, push.Activity{State: "ended", End: true, EndsAt: time.Now()}); !res.OK {
		t.Fatalf("activity: %+v", res)
	}
	if got := apns.take(); len(got) != 1 || !strings.HasPrefix(got[0], "activity|production|") || !strings.HasSuffix(got[0], "|ended") {
		t.Fatalf("apns got %v", got)
	}
	// Per handle: 3 a minute here (one was used above).
	c.Send(ctx, push.Device{Token: h}, "")
	c.Send(ctx, push.Device{Token: h}, "")
	if res := c.Send(ctx, push.Device{Token: h}, ""); res.OK || res.Status != 429 {
		t.Fatalf("a fourth push in a minute: %+v", res)
	}
	// Gone.
	gh, _, _ := c.Handle(ctx, strings.Repeat("ef", 32), "sandbox", KindNotice)
	apns.gone[strings.Repeat("ef", 32)] = true
	if res := c.Send(ctx, push.Device{Token: gh}, ""); !res.Gone {
		t.Fatalf("a gone token: %+v", res)
	}
	if res := c.Send(ctx, push.Device{Token: "garbage"}, ""); !res.Gone {
		t.Fatalf("a handle of no relay should go too: %+v", res)
	}
	for _, secretish := range []string{tok, h, ah, gh, secret} {
		if strings.Contains(logs.String(), secretish) {
			t.Fatalf("the log holds %q: %s", secretish, logs.String())
		}
	}

	// A restart keeps the key and the nodes.
	srv2, err := New(dir, apns, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	hs2 := httptest.NewServer(srv2.Handler())
	defer hs2.Close()
	c.URL = hs2.URL
	if res := c.Send(ctx, push.Device{Token: ah}, ""); res.OK {
		t.Fatal("a notice went to an activity handle after the restart")
	}
	if res := c.SendActivity(ctx, push.Device{Token: ah}, push.Activity{State: "active"}); !res.OK {
		t.Fatalf("after a restart: %+v", res)
	}
}
