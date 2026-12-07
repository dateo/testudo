package model

import (
	"errors"
	"testing"
	"time"
)

// TestTimeStep (ADR 0043, phase 4): a window opens on its days between
// its times in its own time zone; an end before the start runs into the
// next day, counted from the day it opened.
func TestTimeStep(t *testing.T) {
	berlin, _ := time.LoadLocation("Europe/Berlin")
	at := func(day, hhmm string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", day+" "+hhmm, berlin)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	office := AccessStep{Type: StepTime, Days: []string{"mon", "tue", "wed", "thu", "fri"}, StartTime: "08:00", EndTime: "18:00", TimeZone: "Europe/Berlin"}
	night := AccessStep{Type: StepTime, Days: []string{"fri"}, StartTime: "22:00", EndTime: "06:00", TimeZone: "Europe/Berlin"}
	// 2026-12-07 is a Monday; 2026-12-11 a Friday.
	for name, c := range map[string]struct {
		s    AccessStep
		at   time.Time
		open bool
	}{
		"monday morning":           {office, at("2026-12-07", "08:00"), true},
		"monday before eight":      {office, at("2026-12-07", "07:59"), false},
		"monday at six":            {office, at("2026-12-07", "18:00"), false},
		"saturday":                 {office, at("2026-12-12", "10:00"), false},
		"other zone, same instant": {office, at("2026-12-07", "09:00").In(time.UTC), true},
		"friday night":             {night, at("2026-12-11", "23:30"), true},
		"into saturday":            {night, at("2026-12-12", "05:59"), true},
		"saturday six":             {night, at("2026-12-12", "06:00"), false},
		"thursday night":           {night, at("2026-12-10", "23:30"), false},
		"whole day":                {AccessStep{Type: StepTime, Days: []string{"sun"}, TimeZone: "UTC"}, time.Date(2026, 12, 13, 23, 59, 0, 0, time.UTC), true},
	} {
		if open, why := c.s.Open(c.at, nil); open != c.open {
			t.Errorf("%s: open=%v (%s), want %v", name, open, why, c.open)
		}
	}
	if _, why := office.Open(at("2026-12-12", "10:00"), nil); why != "outside its hours: mon, tue, wed, thu, fri 08:00-18:00 Europe/Berlin" {
		t.Errorf("reason: %s", why)
	}

	p := steps(who, office, grant)
	if ev := p.Evaluate(AccessFacts{Source: "local"}); !ev.Standing() || !ev.OnSchedule || ev.Steps[1].Outcome != OutcomeOnSchedule {
		t.Errorf("rendering: %s", outcomes(ev))
	}
	if !p.StandingAt("local", at("2026-12-07", "09:00"), nil) || p.StandingAt("local", at("2026-12-12", "09:00"), nil) {
		t.Error("StandingAt does not follow the window")
	}
	if ev := p.Evaluate(AccessFacts{Source: "local", Now: at("2026-12-12", "09:00")}); ev.Admitted() || ev.Path() != "who, time fail (outside its hours: mon, tue, wed, thu, fri 08:00-18:00 Europe/Berlin)" {
		t.Errorf("outside: %s", ev.Path())
	}
}

// TestTimeStepRules: a time step names its time zone, takes HH:MM, not an
// empty window, no guard; its fields belong to it alone.
func TestTimeStepRules(t *testing.T) {
	for name, c := range map[string]struct {
		p    *AccessPolicy
		rule string
	}{
		"no zone":        {steps(who, AccessStep{Type: StepTime, StartTime: "08:00"}, grant), "required"},
		"bad clock":      {steps(who, AccessStep{Type: StepTime, StartTime: "25:00", TimeZone: "UTC"}, grant), "clock"},
		"empty window":   {steps(who, AccessStep{Type: StepTime, StartTime: "08:00", EndTime: "08:00", TimeZone: "UTC"}, grant), "empty_window"},
		"guarded":        {steps(who, AccessStep{Type: StepTime, TimeZone: "UTC", When: &StepGuard{SignedInThrough: []string{"local"}}}, grant), "no_guard"},
		"days elsewhere": {steps(who, AccessStep{Type: StepApproval, Days: []string{"mon"}}, grant), "unused"},
		"bad day":        {steps(who, AccessStep{Type: StepTime, Days: []string{"monday"}, TimeZone: "UTC"}, grant), "oneof"},
	} {
		var ve *ValidationError
		if err := Validate(c.p); !errors.As(err, &ve) || !hasRule(ve, c.rule) {
			t.Errorf("%s: %v, want rule %s", name, err, c.rule)
		}
	}
	if err := Validate(steps(who, AccessStep{Type: StepTime, Days: []string{"sat", "sun"}, StartTime: "22:00", EndTime: "06:00", TimeZone: "Europe/Berlin"}, grant)); err != nil {
		t.Errorf("valid time step refused: %v", err)
	}
}
