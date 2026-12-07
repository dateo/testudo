package web

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
)

// TestAccessUnder: a request to an https resource gets through with a
// grant that has not ended, or a policy without approval or a second factor
// that names the person, a group of theirs or everyone; nothing else does
// (docs/decisions/0036-access-by-name.md, DA4).
func TestAccessUnder(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	id := func(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
	m := func(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }
	now := time.Now()
	ends := func(d time.Duration) *time.Time { t := now.Add(d); return &t }
	res := model.Ref[model.AccessResource]{ID: id(30)}
	for _, e := range []model.Entity{
		&model.Zone{Meta: m(10, "wan"), DefaultAction: "drop"},
		&model.LBService{Meta: m(11, "https"), Enabled: true, Zone: model.Ref[model.Zone]{ID: id(10)}, Port: 443, Protocol: "https", Mode: "proxy"},
		&model.Certificate{Meta: m(12, "corp"), Source: "internal_ca", Domains: []string{"*.corp.example"},
			ChainPEM: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n", KeyRef: "cert-corp"},
		&model.Group{Meta: m(20, "writers")},
		&model.User{Meta: m(21, "alice"), Username: "alice", Source: "local"},
		&model.User{Meta: m(22, "bob"), Username: "bob", Source: "local"},
		&model.User{Meta: m(23, "carol"), Username: "carol", Source: "local"},
		&model.AccessResource{Meta: m(30, "wiki"), Type: "https", Target: "10.50.0.30", Names: []string{"wiki.corp.example"}, Protocol: "tcp", Ports: "8080",
			Listeners: []model.Ref[model.LBService]{{ID: id(11)}}, Certificate: model.Ref[model.Certificate]{ID: id(12)}},
		&model.AccessPolicy{Meta: m(40, "writers"), Resource: res, Steps: []model.AccessStep{{Type: model.StepWho, Groups: []model.Ref[model.Group]{{ID: id(20)}}}, {Type: model.StepGrant, MaxDuration: "8h"}}},
		&model.AccessPolicy{Meta: m(41, "carol-approved"), Resource: res, Steps: []model.AccessStep{{Type: model.StepWho, Users: []model.Ref[model.User]{{ID: id(23)}}}, {Type: model.StepApproval}, {Type: model.StepGrant, MaxDuration: "1h"}}},
		&model.AccessGrant{Meta: m(50, "alice-now"), Resource: res, User: model.Ref[model.User]{ID: id(21)}, Ends: ends(time.Hour)},
		&model.AccessGrant{Meta: m(51, "carol-over"), Resource: res, User: model.Ref[model.User]{ID: id(23)}, Ends: ends(-time.Minute)},
	} {
		if _, err := s.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	st := s.Current()
	wiki := httpsResourceFor(st, id(30), "WIKI.corp.example")
	if wiki == nil || httpsResourceFor(st, id(30), "other.corp.example") != nil || !httpsResourceHost(st, "wiki.corp.example") {
		t.Fatal("the resource and its host")
	}
	session := func(user string, groups ...string) *sessionRecord {
		return &sessionRecord{user: user, principal: identity.Principal{Name: user, Source: "local", Groups: groups}}
	}
	for _, c := range []struct {
		who  *sessionRecord
		want string
	}{
		{session("alice"), id(50)},       // her grant
		{session("bob", id(20)), id(40)}, // a policy without approval, through his group
		{session("bob"), ""},             // not in the group
		{session("carol"), ""},           // her grant ended; her policy needs an approval
		{&sessionRecord{user: "alice", principal: identity.Principal{Source: "oidc"}}, ""}, // another account of that name
	} {
		if got := accessUnder(st, c.who, wiki, now); got != c.want {
			t.Errorf("%s (%s): %q, want %q", c.who.user, c.who.principal.Source, got, c.want)
		}
	}

	// One network at a time: alice turns on another resource, and her
	// wiki grant waits; a standing policy is not a grant and stays.
	if _, err := s.Create(context.Background(), "test", &model.AccessResource{Meta: m(31, "git"), Type: "network", Target: "10.50.0.31", Protocol: "tcp", Ports: "22"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(context.Background(), "test", &model.AccessGrant{Meta: m(52, "alice-git"), Resource: model.Ref[model.AccessResource]{ID: id(31)},
		User: model.Ref[model.User]{ID: id(21)}, Ends: ends(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	st = s.Current()
	if got := accessUnder(st, session("alice"), wiki, now); got != "" {
		t.Errorf("alice's wiki grant lets her in while her git grant is in force: %q", got)
	}
	if got := accessUnder(st, session("bob", id(20)), wiki, now); got != id(40) {
		t.Errorf("bob's standing access: %q", got)
	}
}

// TestAccessUnderGates (ADR 0043): the proxy has no packet filter rule
// behind it, so it judges a time step itself and lets nobody in under a
// device step, which a browser session cannot pass: neither standing
// access nor a grant under such a policy.
func TestAccessUnderGates(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	id := func(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }
	m := func(n int, name string) model.Meta { return model.Meta{ID: id(n), Name: name} }
	monday9 := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC) // 09:00 in Berlin
	ends := monday9.Add(30 * 24 * time.Hour)
	res := func(n int) model.Ref[model.AccessResource] { return model.Ref[model.AccessResource]{ID: id(n)} }
	office := model.AccessStep{Type: model.StepTime, Days: []string{"mon", "tue", "wed", "thu", "fri"}, StartTime: "08:00", EndTime: "18:00", TimeZone: "Europe/Berlin"}
	who := model.AccessStep{Type: model.StepWho, Everyone: true}
	grant := model.AccessStep{Type: model.StepGrant, MaxDuration: "8h"}
	for _, e := range []model.Entity{
		&model.Zone{Meta: m(10, "wan"), DefaultAction: "drop"},
		&model.LBService{Meta: m(11, "https"), Enabled: true, Zone: model.Ref[model.Zone]{ID: id(10)}, Port: 443, Protocol: "https", Mode: "proxy"},
		&model.Certificate{Meta: m(12, "corp"), Source: "internal_ca", Domains: []string{"*.corp.example"},
			ChainPEM: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n", KeyRef: "cert-corp"},
		&model.User{Meta: m(21, "alice"), Username: "alice", Source: "local"},
		&model.User{Meta: m(22, "bob"), Username: "bob", Source: "local"},
		&model.AccessResource{Meta: m(30, "wiki"), Type: "https", Target: "10.50.0.30", Names: []string{"wiki.corp.example"}, Protocol: "tcp", Ports: "8080",
			Listeners: []model.Ref[model.LBService]{{ID: id(11)}}, Certificate: model.Ref[model.Certificate]{ID: id(12)}, Combinable: true},
		&model.AccessResource{Meta: m(31, "hr"), Type: "https", Target: "10.50.0.31", Names: []string{"hr.corp.example"}, Protocol: "tcp", Ports: "8080",
			Listeners: []model.Ref[model.LBService]{{ID: id(11)}}, Certificate: model.Ref[model.Certificate]{ID: id(12)}, Combinable: true},
		&model.AccessPolicy{Meta: m(40, "wiki-office"), Resource: res(30), Steps: []model.AccessStep{who, office, grant}},
		&model.AccessPolicy{Meta: m(41, "hr-phone"), Resource: res(31), Steps: []model.AccessStep{who, {Type: model.StepDevice}, {Type: model.StepApproval}, grant}},
		&model.AccessGrant{Meta: m(50, "bob-hr"), Resource: res(31), User: model.Ref[model.User]{ID: id(22)}, Policy: model.Ref[model.AccessPolicy]{ID: id(41)}, Ends: &ends, ApprovedBy: "dave"},
	} {
		if _, err := s.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	st := s.Current()
	alice := &sessionRecord{user: "alice", principal: identity.Principal{Name: "alice", Source: "local"}}
	bob := &sessionRecord{user: "bob", principal: identity.Principal{Name: "bob", Source: "local"}}
	wiki, hr := httpsResourceFor(st, id(30), "wiki.corp.example"), httpsResourceFor(st, id(31), "hr.corp.example")
	if got := accessUnder(st, alice, wiki, monday9); got != id(40) {
		t.Errorf("in the window: %q", got)
	}
	if got := accessUnder(st, alice, wiki, monday9.Add(10*time.Hour)); got != "" {
		t.Errorf("after hours: %q", got)
	}
	if got := accessUnder(st, bob, hr, monday9); got != "" {
		t.Errorf("a grant under a device step through the proxy: %q", got)
	}
}
