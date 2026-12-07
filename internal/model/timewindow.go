package model

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Time windows (docs/decisions/0043-access-workflows-and-device-posture.md,
// phase 4): a time step opens the access on some weekdays between two
// times of day, in a time zone of its own, so every member of a cluster
// decides the same whatever its own clock's zone.

var weekdays = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// clockMinutes reads HH:MM as minutes after midnight.
func clockMinutes(v string) (int, bool) {
	t, err := time.Parse("15:04", v)
	if err != nil || len(v) != 5 {
		return 0, false
	}
	return t.Hour()*60 + t.Minute(), true
}

// Open says whether the time step lets the access be used at now, and if
// not, why. The window opens at start_time on one of its days and closes
// at end_time; an end before the start closes on the next day.
func (s *AccessStep) Open(now time.Time) (bool, string) {
	loc, err := time.LoadLocation(s.TimeZone)
	if err != nil || s.TimeZone == "" {
		return false, fmt.Sprintf("unknown time zone %q", s.TimeZone)
	}
	t := now.In(loc)
	m := t.Hour()*60 + t.Minute()
	start, _ := clockMinutes(s.StartTime)
	end := 24 * 60
	if e, ok := clockMinutes(s.EndTime); ok {
		end = e
	}
	on := func(d time.Time) bool { return len(s.Days) == 0 || slices.Contains(s.Days, weekdays[d.Weekday()]) }
	var open bool
	if start < end {
		open = on(t) && m >= start && m < end
	} else {
		open = (on(t) && m >= start) || (on(t.AddDate(0, 0, -1)) && m < end)
	}
	if !open {
		return false, "outside its hours: " + s.Window()
	}
	return true, ""
}

// Window says when a time step is open, such as "mon, tue 08:00-18:00
// Europe/Berlin".
func (s *AccessStep) Window() string {
	days := "every day"
	if len(s.Days) > 0 {
		days = strings.Join(s.Days, ", ")
	}
	hours := "all day"
	if s.StartTime != "" || s.EndTime != "" {
		from, until := s.StartTime, s.EndTime
		if from == "" {
			from = "00:00"
		}
		if until == "" {
			until = "24:00"
		}
		hours = from + "-" + until
	}
	return days + " " + hours + " " + s.TimeZone
}

// TimeStep is the policy's enabled time step, or nil.
func (p *AccessPolicy) TimeStep() *AccessStep { return p.step(StepTime) }

// OpenAt says whether the policy's time step, if any, lets the access be
// used at now, and if not, why.
func (p *AccessPolicy) OpenAt(now time.Time) (bool, string) {
	if s := p.TimeStep(); s != nil {
		return s.Open(now)
	}
	return true, ""
}

// StandingAt is StandingFor judged at now: a time step outside its window
// stops it. Where no packet filter rule stands behind the decision (the
// proxy, lookups), this is the one to ask.
func (p *AccessPolicy) StandingAt(source string, now time.Time) bool {
	return p.Evaluate(AccessFacts{Source: source, Now: now}).Standing()
}
