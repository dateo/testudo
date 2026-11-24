package web

import (
	"context"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/identity"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/overview"
)

func TestWallPairing(t *testing.T) {
	var p wallPairs
	now := time.Now()
	x, ok := p.issue(now)
	if !ok || normCode(x.code) != x.code {
		t.Fatalf("issue: %+v %v", x, ok)
	}
	// Before pairing: the screen with the nonce waits; anyone else learns nothing.
	if s, ok := p.poll(x.code, x.nonce, now); !ok || s != "" {
		t.Fatalf("waiting poll = %q %v", s, ok)
	}
	if _, ok := p.poll(x.code, "someone-else", now); ok {
		t.Fatal("a poll without the screen's nonce must not see the code")
	}
	if !p.waiting(x.code, now) || !p.claim(x.code, "twd_secret", now) {
		t.Fatal("claim of a waiting code failed")
	}
	if p.claim(x.code, "twd_other", now) {
		t.Fatal("a code is paired once")
	}
	if _, ok := p.poll(x.code, "someone-else", now); ok {
		t.Fatal("the secret goes only to the screen's nonce")
	}
	if s, ok := p.poll(x.code, x.nonce, now); !ok || s != "twd_secret" {
		t.Fatalf("paired poll = %q %v", s, ok)
	}
	if _, ok := p.poll(x.code, x.nonce, now); ok {
		t.Fatal("the secret is handed over once")
	}
	// Codes expire.
	y, _ := p.issue(now)
	if p.claim(y.code, "twd_late", now.Add(wallCodeTTL+time.Second)) {
		t.Fatal("an expired code was paired")
	}
	// The waiting list is bounded.
	var q wallPairs
	for range wallMaxPending {
		if _, ok := q.issue(now); !ok {
			t.Fatal("refused below the bound")
		}
	}
	if _, ok := q.issue(now); ok {
		t.Fatal("more screens than the bound are waiting")
	}
}

func TestWallCode(t *testing.T) {
	for in, want := range map[string]string{"kd4m-7xqa": "KD4M-7XQA", "KD4M7XQA": "KD4M-7XQA", " kd4m 7xqa ": "KD4M-7XQA", "KD4M-7XQ": "", "": ""} {
		if got := normCode(in); got != want {
			t.Errorf("normCode(%q) = %q, want %q", in, got, want)
		}
	}
	for range 50 {
		c := wallCode()
		if len(c) != 9 || c[4] != '-' || strings.ContainsAny(c, "01OIBSZ258") {
			t.Fatalf("wallCode() = %q", c)
		}
	}
}

func TestWallReadOnly(t *testing.T) {
	ro := &sessionRecord{principal: identity.Principal{Permissions: []string{"firewall:read", "logs:read@site:abc"}}}
	rw := &sessionRecord{principal: identity.Principal{Permissions: []string{"firewall:read", "logs:write@site:abc"}}}
	if !readOnly(ro) || readOnly(rw) {
		t.Fatalf("readOnly: ro %v rw %v", readOnly(ro), readOnly(rw))
	}
}

func TestWallScope(t *testing.T) {
	d := &model.WallDisplay{Site: model.Ref[model.Site]{ID: "site-a"}, Overviews: []string{"home", "firewall"}}
	r := httptest.NewRequest("GET", "/api/v1/overviews/firewall?scope=site-b", nil)
	r = r.WithContext(context.WithValue(r.Context(), wallCtxKey{}, d))
	scope := "site-b"
	if !wallScope(r, "firewall", &scope) || scope != "site-a" {
		t.Fatalf("own overview: scope %q", scope)
	}
	if wallScope(r, "users", &scope) {
		t.Fatal("a display read an overview it does not show")
	}
	// A session is not narrowed.
	plain := httptest.NewRequest("GET", "/", nil)
	scope = "site-b"
	if !wallScope(plain, "users", &scope) || scope != "site-b" {
		t.Fatal("a session was narrowed")
	}
}

// TestWallOverviewsMatchDefinitions: the overviews a wall display may
// name are the overview definitions, no more and no fewer.
func TestWallOverviewsMatchDefinitions(t *testing.T) {
	defs, err := overview.Load()
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for a := range defs {
		want = append(want, a)
	}
	f, _ := reflect.TypeOf(model.WallDisplay{}).FieldByName("Overviews")
	_, list, _ := strings.Cut(f.Tag.Get("validate"), "oneof=")
	got := strings.Fields(list)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("WallDisplay.Overviews oneof = %v, definitions = %v", got, want)
	}
}
