package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/overview"
)

func TestSummaryDue(t *testing.T) {
	loc := time.FixedZone("x", 3600)
	at := func(h, m int) time.Time { return time.Date(2026, 11, 24, h, m, 0, 0, loc) }
	for _, c := range []struct {
		now  time.Time
		last string
		want bool
	}{
		{at(7, 29), "", false},
		{at(7, 30), "", true},
		{at(7, 59), "2026-11-23", true},
		{at(8, 0), "", false}, // missed by the window: not sent late
		{at(7, 45), "2026-11-24", false},
	} {
		if got := summaryDue("07:30", c.now, c.last); got != c.want {
			t.Errorf("summaryDue(07:30, %s, %q) = %v, want %v", c.now.Format("15:04"), c.last, got, c.want)
		}
	}
	if summaryDue("7.30", at(7, 30), "") {
		t.Error("a malformed time is never due")
	}
}

func TestWriteSummary(t *testing.T) {
	at := time.Date(2026, 11, 24, 7, 30, 0, 0, time.UTC)
	kpis := []overview.KPIValue{{KPI: overview.KPI{Label: "Network health"}, Value: "A+", Unit: "95/100", Foot: "Excellent"}}
	quiet := overview.Answer{Def: overview.Def{Normal: "Everything is running normally"}, Quiet: true, KPIs: kpis,
		Rows: [][]overview.PanelAnswer{{{Panel: overview.Panel{Kind: "list", Title: "Coming up"}, State: "ok",
			Data: map[string]any{"items": []overview.Item{{Severity: "info", Text: "Certificate web ends", Context: "in 5 days"}}}}}}}
	s := writeSummary(quiet, at, "fw1")
	if s.Subject != "Testudo: everything is running normally" || !s.Quiet {
		t.Errorf("quiet subject %q", s.Subject)
	}
	for _, want := range []string{"fw1, Tuesday 24 November, 07:30", "Everything is running normally.", "Network health: A+ 95/100 (Excellent)", "Coming up:", "Certificate web ends (in 5 days)"} {
		if !strings.Contains(s.Text, want) {
			t.Errorf("quiet text lacks %q:\n%s", want, s.Text)
		}
	}
	busy := overview.Answer{Attention: []overview.Item{{Severity: "bad", Text: "Tunnel to branch is down"}, {Severity: "warn", Text: "3 new devices"}}, KPIs: kpis}
	s = writeSummary(busy, at, "fw1")
	if s.Subject != "Testudo: 2 things need your attention" || s.Quiet {
		t.Errorf("busy subject %q", s.Subject)
	}
	if !strings.Contains(s.Text, "!! Tunnel to branch is down") || !strings.Contains(s.Text, "!  3 new devices") {
		t.Errorf("busy text:\n%s", s.Text)
	}
	one := writeSummary(overview.Answer{Attention: busy.Attention[:1]}, at, "fw1")
	if one.Subject != "Testudo: 1 thing needs your attention" {
		t.Errorf("one subject %q", one.Subject)
	}
}

func TestPostSummary(t *testing.T) {
	var got summary
	var ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		_ = json.NewDecoder(r.Body).Decode(&got)
	}))
	defer srv.Close()
	ns := &model.NodeSettings{SummaryWebhook: srv.URL}
	sum := summary{Subject: "Testudo: all normal", Text: "All normal.\n", Quiet: true}
	if err := (&Server{}).postSummary(context.Background(), ns, sum); err != nil {
		t.Fatal(err)
	}
	if got.Text != sum.Text || !got.Quiet || ua != "testudo-summary" {
		t.Fatalf("webhook got %+v (agent %q)", got, ua)
	}
	refuse := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", http.StatusForbidden) }))
	defer refuse.Close()
	if err := (&Server{}).postSummary(context.Background(), &model.NodeSettings{SummaryWebhook: refuse.URL}, sum); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("a refusing webhook: %v", err)
	}
}

func TestPresentAuth(t *testing.T) {
	for _, c := range []struct {
		auth intel.Auth
		test func(*http.Request) bool
	}{
		{intel.Auth{Kind: "bearer"}, func(r *http.Request) bool { return r.Header.Get("Authorization") == "Bearer tok" }},
		{intel.Auth{Kind: "header", Header: "X-Key"}, func(r *http.Request) bool { return r.Header.Get("X-Key") == "tok" }},
		{intel.Auth{Kind: "query", Param: "key"}, func(r *http.Request) bool { return r.URL.Query().Get("key") == "tok" }},
		{intel.Auth{Kind: "basic", User: "u"}, func(r *http.Request) bool { u, p, ok := r.BasicAuth(); return ok && u == "u" && p == "tok" }},
	} {
		r := httptest.NewRequest("POST", "https://hooks.example/x", nil)
		presentAuth(r, "tok", c.auth)
		if !c.test(r) {
			t.Errorf("%s not presented", c.auth.Kind)
		}
	}
}
