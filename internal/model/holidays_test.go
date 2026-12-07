package model

import (
	"errors"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

// TestEasterSunday against published dates.
func TestEasterSunday(t *testing.T) {
	for year, want := range map[int]string{2024: "2024-03-31", 2025: "2025-04-20", 2026: "2026-04-05", 2027: "2027-03-28", 2038: "2038-04-25"} {
		if got := easterSunday(year).Format("2006-01-02"); got != want {
			t.Errorf("%d: %s, want %s", year, got, want)
		}
	}
}

// TestPublicHolidays: nationwide German holidays hold in every state,
// state holidays only in theirs, and the movable ones fall on their
// days.
func TestPublicHolidays(t *testing.T) {
	for _, c := range []struct{ region, date, want string }{
		{"DE", "2026-10-03", "German Unity Day"},
		{"DE-BY", "2026-10-03", "German Unity Day"},
		{"DE-BY", "2026-06-04", "Corpus Christi"}, // Easter + 60
		{"DE-BE", "2026-06-04", ""},
		{"DE-BE", "2026-03-08", "International Women's Day"},
		{"DE-MV", "2022-03-08", ""},
		{"DE", "2026-04-03", "Good Friday"},
		{"DE", "2026-05-14", "Ascension Day"},
		{"DE", "2026-05-25", "Whit Monday"},
		{"DE-SN", "2026-11-18", "Day of Repentance and Prayer"},
		{"DE-SN", "2027-11-17", "Day of Repentance and Prayer"},
		{"DE-BY", "2026-11-18", ""},
		{"DE-NI", "2017-10-31", "Reformation Day (500th anniversary)"},
		{"DE-BY", "2018-10-31", ""},
		{"DE-NI", "2018-10-31", "Reformation Day"},
		{"AT", "2026-12-08", "Immaculate Conception"},
		{"AT", "2026-04-03", ""},
		{"CH", "2026-08-01", "Swiss National Day"},
		{"CH", "2026-12-26", ""},
		{"DE", "2026-12-24", ""},
	} {
		if got := PublicHoliday(c.region, day(c.date)); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.region, c.date, got, c.want)
		}
	}
}

// TestHolidayCalendarStep: a calendar keeps a time step shut on its
// public holidays and own days, also for the part of an overnight window
// after midnight, and opens it for its extra openings; a calendar that
// cannot be found closes the step.
func TestHolidayCalendarStep(t *testing.T) {
	berlin, _ := time.LoadLocation("Europe/Berlin")
	at := func(d, hhmm string) time.Time {
		v, _ := time.ParseInLocation("2006-01-02 15:04", d+" "+hhmm, berlin)
		return v
	}
	cal := &HolidayCalendar{Meta: Meta{ID: "c1"}, Regions: []string{"DE-BY"}, Closed: []string{"2026-12-28..2026-12-31"}, Open: []string{"2026-12-12 06:00-14:00"}}
	cals := func(id string) *HolidayCalendar {
		if id == "c1" {
			return cal
		}
		return nil
	}
	office := AccessStep{Type: StepTime, Days: []string{"mon", "tue", "wed", "thu", "fri"}, StartTime: "08:00", EndTime: "18:00", TimeZone: "Europe/Berlin", Calendar: Ref[HolidayCalendar]{ID: "c1"}}
	night := AccessStep{Type: StepTime, Days: []string{"thu"}, StartTime: "22:00", EndTime: "06:00", TimeZone: "Europe/Berlin", Calendar: Ref[HolidayCalendar]{ID: "c1"}}
	for name, c := range map[string]struct {
		s    AccessStep
		at   time.Time
		open bool
		why  string
	}{
		"a working day":                {office, at("2026-12-07", "09:00"), true, ""},
		"Christmas Day":                {office, at("2026-12-25", "09:00"), false, "closed: Christmas Day (DE-BY)"},
		"Corpus Christi":               {office, at("2026-06-04", "09:00"), false, "closed: Corpus Christi (DE-BY)"},
		"the company break":            {office, at("2026-12-29", "09:00"), false, "closed: closed on 2026-12-28..2026-12-31"},
		"extra Saturday":               {office, at("2026-12-12", "07:00"), true, ""},
		"after the extra":              {office, at("2026-12-12", "14:00"), false, "outside its hours: mon, tue, wed, thu, fri 08:00-18:00 Europe/Berlin"},
		"night before a holiday opens": {night, at("2026-12-24", "23:00"), true, ""},
		"night from a holiday":         {night, at("2026-06-05", "02:00"), false, "closed: Corpus Christi (DE-BY)"},
	} {
		if open, why := c.s.Open(c.at, cals); open != c.open || why != c.why {
			t.Errorf("%s: %v %q, want %v %q", name, open, why, c.open, c.why)
		}
	}
	if open, why := office.Open(at("2026-12-07", "09:00"), func(string) *HolidayCalendar { return nil }); open || why != "its holiday calendar is missing" {
		t.Errorf("missing calendar: %v %q", open, why)
	}
}

// TestHolidayCalendarRules: dates, ranges and openings are checked; an
// empty calendar is refused.
func TestHolidayCalendarRules(t *testing.T) {
	for name, c := range map[string]struct {
		cal  HolidayCalendar
		rule string
	}{
		"bad date":       {HolidayCalendar{Meta: Meta{ID: "00000000-0000-4000-8000-000000000009", Name: "c", Scope: ScopeGlobal}, Closed: []string{"24.12.2026"}}, "date"},
		"backward range": {HolidayCalendar{Meta: Meta{ID: "00000000-0000-4000-8000-000000000009", Name: "c", Scope: ScopeGlobal}, Closed: []string{"2027-01-02..2026-12-23"}}, "date"},
		"backward hours": {HolidayCalendar{Meta: Meta{ID: "00000000-0000-4000-8000-000000000009", Name: "c", Scope: ScopeGlobal}, Open: []string{"2026-12-12 14:00-06:00"}}, "opening"},
		"unknown region": {HolidayCalendar{Meta: Meta{ID: "00000000-0000-4000-8000-000000000009", Name: "c", Scope: ScopeGlobal}, Regions: []string{"FR"}}, "oneof"},
		"empty":          {HolidayCalendar{Meta: Meta{ID: "00000000-0000-4000-8000-000000000009", Name: "c", Scope: ScopeGlobal}}, "required"},
	} {
		var ve *ValidationError
		if err := Validate(&c.cal); !errors.As(err, &ve) || !hasRule(ve, c.rule) {
			t.Errorf("%s: %v, want rule %s", name, err, c.rule)
		}
	}
	if err := Validate(&HolidayCalendar{Meta: Meta{ID: "00000000-0000-4000-8000-000000000009", Name: "c", Scope: ScopeGlobal}, Regions: []string{"DE-BY", "AT"}, Closed: []string{"2026-12-24"}, Open: []string{"2026-12-12", "2026-12-13 06:00-24:00"}}); err != nil {
		t.Errorf("valid calendar refused: %v", err)
	}
}
