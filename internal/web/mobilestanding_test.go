package web

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/model"
)

// TestMyStandingAccess (#146): the caller's standing access with its
// target, ports, policy and time condition; nothing for a user no policy
// names, nor for a resource that needs a request; paused, with the grant,
// while a grant to a resource that pauses standing access is in force.
func TestMyStandingAccess(t *testing.T) {
	s, alice := mobileServer(t)
	addUser(t, s, "bob", "access:read")
	ctx := context.Background()
	st := s.Engine.ConfigStore()
	res := func(id string) model.Ref[model.AccessResource] { return model.Ref[model.AccessResource]{ID: id} }
	mk := func(e model.Entity) string {
		t.Helper()
		got, err := st.Create(ctx, "test", e)
		if err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
		return got.GetMeta().ID
	}
	web2 := mk(&model.AccessResource{Meta: model.Meta{Name: "web2-phone"}, Type: "network", Target: "10.66.81.12", Protocol: "tcp", Ports: "80"})
	web1 := mk(&model.AccessResource{Meta: model.Meta{Name: "web1-phone"}, Type: "network", Target: "10.66.81.11", Protocol: "tcp", Ports: "80", PausesStanding: true})
	grant := model.AccessStep{Type: model.StepGrant, MaxDuration: "1h"}
	mk(&model.AccessPolicy{Meta: model.Meta{Name: "alice-web2"}, Resource: res(web2), Steps: []model.AccessStep{
		{Type: model.StepWho, Users: []model.Ref[model.User]{{ID: alice.ID}}},
		{Type: model.StepTime, Days: []string{"mon", "tue", "wed", "thu", "fri"}, StartTime: "08:00", EndTime: "18:00", TimeZone: "Europe/Berlin"}, grant}})
	web1Pol := mk(&model.AccessPolicy{Meta: model.Meta{Name: "web1-on-request"}, Resource: res(web1), Steps: []model.AccessStep{
		{Type: model.StepWho, Everyone: true}, {Type: model.StepApproval}, grant}})

	get := func(user string) standingAnswer {
		t.Helper()
		var out standingAnswer
		if c := do(t, s, sessionOf(t, s, user, "GET", "/api/v1/me/access/standing", nil), &out); c != 200 {
			t.Fatalf("%s: %d", user, c)
		}
		return out
	}
	a := get("alice")
	if len(a.Standing) != 1 || a.PausedBy != nil {
		t.Fatalf("alice: %+v", a)
	}
	if v := a.Standing[0]; v.Resource != "web2-phone" || v.Policy != "alice-web2" || !slices.Equal(v.Targets, []string{"10.66.81.12/32"}) ||
		v.Protocol != "tcp" || v.Ports != "80" || v.Schedule != "mon, tue, wed, thu, fri 08:00-18:00 Europe/Berlin" {
		t.Errorf("alice's standing access: %+v", v)
	}
	if b := get("bob"); len(b.Standing) != 0 || b.PausedBy != nil {
		t.Errorf("bob has standing access: %+v", b)
	}

	// A grant to web1, which pauses standing access, comes into force.
	ends := time.Now().Add(time.Hour)
	mk(&model.AccessGrant{Meta: model.Meta{Name: "alice-web1"}, Resource: res(web1), User: model.Ref[model.User]{ID: alice.ID},
		Policy: model.Ref[model.AccessPolicy]{ID: web1Pol}, Ends: &ends, ApprovedBy: "dave", Request: "grant-abc"})
	a = get("alice")
	if a.PausedBy == nil || a.PausedBy.GrantID != "grant-abc" || a.PausedBy.Resource != "web1-phone" || len(a.Standing) != 1 {
		t.Errorf("alice while web1 is in force: %+v", a)
	}
}
