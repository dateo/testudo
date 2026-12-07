package model

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Holiday calendars (docs/decisions/0043-access-workflows-and-device-posture.md,
// phase 4): days a time step stays closed although its weekday matches,
// the public holidays of regions and dates of the organisation's own, and
// extra openings outside the weekly window. Time steps share a calendar,
// so a holiday is entered once.

// HolidayCalendar is a set of closed days and extra openings that time
// steps of access policies follow.
type HolidayCalendar struct {
	_       KindDesc `kind:"name=holiday_calendar,label=Holiday calendar,group=access,perm=access.holiday_calendar,ai=read,risk=high" doc:"HolidayCalendar is the days time steps of access policies stay closed on (public holidays of regions and dates of your own) and extra openings outside their weekly window."`
	Meta    `yaml:",inline"`
	Regions []string `json:"regions,omitempty" yaml:"regions,omitempty" validate:"max=8,dive,oneof=DE DE-BW DE-BY DE-BE DE-BB DE-HB DE-HH DE-HE DE-MV DE-NI DE-NW DE-RP DE-SL DE-SN DE-ST DE-SH DE-TH AT CH" ui:"label=Public holidays of,widget=list,list=text,order=10,help=DE or a German state such as DE-BY; AT; CH" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The regions whose public holidays close the time steps: DE (the nationwide holidays), a German state such as DE-BY (its own as well), AT or CH (the days every canton keeps)."`
	Closed  []string `json:"closed,omitempty" yaml:"closed,omitempty" validate:"max=128,dive,max=22" ui:"label=Also closed,widget=list,list=text,order=20,help=A date such as 2026-12-24 or a range such as 2026-12-23..2027-01-02" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Days of your own that close the time steps: a date (2026-12-24) or a range of dates (2026-12-23..2027-01-02)."`
	Open    []string `json:"open,omitempty" yaml:"open,omitempty" validate:"max=64,dive,max=22" ui:"label=Extra openings,widget=list,list=text,order=30,help=A date with hours such as 2026-12-12 06:00-14:00; a date alone is the whole day" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Openings outside the weekly window, which win over closed days: a date with hours (2026-12-12 06:00-14:00) or a date alone for the whole day."`
}

func (HolidayCalendar) Kind() Kind { return KindHolidayCalendar }

// HolidayRegions are the regions whose public holidays Testudo knows.
var HolidayRegions = []string{"DE", "DE-BW", "DE-BY", "DE-BE", "DE-BB", "DE-HB", "DE-HH", "DE-HE", "DE-MV", "DE-NI", "DE-NW", "DE-RP", "DE-SL", "DE-SN", "DE-ST", "DE-SH", "DE-TH", "AT", "CH"}

// holiday is one public holiday: a fixed date, or a day counted from
// Easter Sunday, or (for the Day of Repentance) a rule of its own.
type holiday struct {
	name         string
	month, day   int // a fixed date, when month > 0
	easter       int // days after Easter Sunday, when month == 0
	repentance   bool
	regions      []string // "DE" applies to every German state
	since, until int      // the years it is kept, 0 for no bound
}

// German holidays kept statewide only; those of single towns or of the
// Catholic parts of a state (Assumption in Bavaria, Corpus Christi in
// Saxony and Thuringia) are left to Closed.
var holidays = []holiday{
	{name: "New Year's Day", month: 1, day: 1, regions: []string{"DE", "AT", "CH"}},
	{name: "Epiphany", month: 1, day: 6, regions: []string{"DE-BW", "DE-BY", "DE-ST", "AT"}},
	{name: "International Women's Day", month: 3, day: 8, regions: []string{"DE-BE"}, since: 2019},
	{name: "International Women's Day", month: 3, day: 8, regions: []string{"DE-MV"}, since: 2023},
	{name: "Good Friday", easter: -2, regions: []string{"DE"}},
	{name: "Easter Sunday", easter: 0, regions: []string{"DE-BB"}},
	{name: "Easter Monday", easter: 1, regions: []string{"DE", "AT"}},
	{name: "Labour Day", month: 5, day: 1, regions: []string{"DE", "AT"}},
	{name: "Ascension Day", easter: 39, regions: []string{"DE", "AT", "CH"}},
	{name: "Whit Sunday", easter: 49, regions: []string{"DE-BB"}},
	{name: "Whit Monday", easter: 50, regions: []string{"DE", "AT"}},
	{name: "Corpus Christi", easter: 60, regions: []string{"DE-BW", "DE-BY", "DE-HE", "DE-NW", "DE-RP", "DE-SL", "AT"}},
	{name: "Swiss National Day", month: 8, day: 1, regions: []string{"CH"}},
	{name: "Assumption Day", month: 8, day: 15, regions: []string{"DE-SL", "AT"}},
	{name: "World Children's Day", month: 9, day: 20, regions: []string{"DE-TH"}, since: 2019},
	{name: "German Unity Day", month: 10, day: 3, regions: []string{"DE"}},
	{name: "Austrian National Day", month: 10, day: 26, regions: []string{"AT"}},
	{name: "Reformation Day", month: 10, day: 31, regions: []string{"DE-BB", "DE-MV", "DE-SN", "DE-ST", "DE-TH"}},
	{name: "Reformation Day", month: 10, day: 31, regions: []string{"DE-HB", "DE-HH", "DE-NI", "DE-SH"}, since: 2018},
	{name: "Reformation Day (500th anniversary)", month: 10, day: 31, regions: []string{"DE"}, since: 2017, until: 2017},
	{name: "All Saints' Day", month: 11, day: 1, regions: []string{"DE-BW", "DE-BY", "DE-NW", "DE-RP", "DE-SL", "AT"}},
	{name: "Day of Repentance and Prayer", repentance: true, regions: []string{"DE-SN"}},
	{name: "Immaculate Conception", month: 12, day: 8, regions: []string{"AT"}},
	{name: "Christmas Day", month: 12, day: 25, regions: []string{"DE", "AT", "CH"}},
	{name: "St Stephen's Day", month: 12, day: 26, regions: []string{"DE", "AT"}},
}

// easterSunday is the date of Easter Sunday in a year (Gregorian, the
// anonymous algorithm of Meeus, Jones and Butcher).
func easterSunday(year int) time.Time {
	a, b, c := year%19, year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

// date is a calendar day, free of any time zone.
type date struct {
	y int
	m time.Month
	d int
}

func dateOf(t time.Time) date { y, m, d := t.Date(); return date{y, m, d} }

func (d date) String() string { return fmt.Sprintf("%04d-%02d-%02d", d.y, d.m, d.d) }

func (d date) time() time.Time { return time.Date(d.y, d.m, d.d, 0, 0, 0, 0, time.UTC) }

func parseDate(s string) (date, bool) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(s))
	if err != nil {
		return date{}, false
	}
	return dateOf(t), true
}

// inRegion says whether a holiday of regions applies in region: a German
// state keeps the nationwide holidays too.
func inRegion(regions []string, region string) bool {
	return slices.Contains(regions, region) || (strings.HasPrefix(region, "DE-") && slices.Contains(regions, "DE"))
}

func (h holiday) on(d date) bool {
	if (h.since > 0 && d.y < h.since) || (h.until > 0 && d.y > h.until) {
		return false
	}
	switch {
	case h.month > 0:
		return int(d.m) == h.month && d.d == h.day
	case h.repentance:
		// The Wednesday before 23 November.
		nov23 := time.Date(d.y, 11, 23, 0, 0, 0, 0, time.UTC)
		back := (int(nov23.Weekday()) - int(time.Wednesday) + 7) % 7
		if back == 0 {
			back = 7
		}
		return dateOf(nov23.AddDate(0, 0, -back)) == d
	default:
		return dateOf(easterSunday(d.y).AddDate(0, 0, h.easter)) == d
	}
}

// PublicHoliday is the name of the public holiday on a day in region, or
// "".
func PublicHoliday(region string, t time.Time) string {
	d := dateOf(t)
	for _, h := range holidays {
		if inRegion(h.regions, region) && h.on(d) {
			return h.name
		}
	}
	return ""
}

// closedRange reads a Closed entry: a date or from..to.
func closedRange(s string) (from, to date, ok bool) {
	a, b, isRange := strings.Cut(s, "..")
	if from, ok = parseDate(a); !ok {
		return
	}
	if !isRange {
		return from, from, true
	}
	if to, ok = parseDate(b); !ok || to.time().Before(from.time()) {
		return date{}, date{}, false
	}
	return from, to, true
}

// opening reads an Open entry: a date, optionally with HH:MM-HH:MM.
func opening(s string) (d date, start, end int, ok bool) {
	day, hours, withHours := strings.Cut(strings.TrimSpace(s), " ")
	if d, ok = parseDate(day); !ok {
		return
	}
	if !withHours {
		return d, 0, 24 * 60, true
	}
	a, b, found := strings.Cut(strings.TrimSpace(hours), "-")
	var okA, okB bool
	start, okA = clockMinutes(a)
	end, okB = clockMinutes(b)
	if b == "24:00" {
		end, okB = 24*60, true
	}
	if !found || !okA || !okB || end <= start {
		return date{}, 0, 0, false
	}
	return d, start, end, true
}

// ClosedOn says why the calendar closes a day, or "": a public holiday of
// one of its regions or a day of its own.
func (c *HolidayCalendar) ClosedOn(t time.Time) string {
	for _, r := range c.Regions {
		if name := PublicHoliday(r, t); name != "" {
			return fmt.Sprintf("%s (%s)", name, r)
		}
	}
	d := dateOf(t).time()
	for _, s := range c.Closed {
		if from, to, ok := closedRange(s); ok && !d.Before(from.time()) && !d.After(to.time()) {
			return "closed on " + strings.TrimSpace(s)
		}
	}
	return ""
}

// OpenAt says whether one of the calendar's extra openings holds at the
// wall-clock time t (already in the time step's zone).
func (c *HolidayCalendar) OpenAt(t time.Time) bool {
	d, m := dateOf(t), t.Hour()*60+t.Minute()
	for _, s := range c.Open {
		if od, start, end, ok := opening(s); ok && od == d && m >= start && m < end {
			return true
		}
	}
	return false
}

// Rules checks the dates and openings.
func (c *HolidayCalendar) Rules() []FieldError {
	var out []FieldError
	for i, s := range c.Closed {
		if _, _, ok := closedRange(s); !ok {
			out = append(out, FieldError{Field: fmt.Sprintf("closed[%d]", i), Rule: "date", Message: "a date such as 2026-12-24, or a range such as 2026-12-23..2027-01-02 (from before to)"})
		}
	}
	for i, s := range c.Open {
		if _, _, _, ok := opening(s); !ok {
			out = append(out, FieldError{Field: fmt.Sprintf("open[%d]", i), Rule: "opening", Message: "a date with hours such as 2026-12-12 06:00-14:00 (from before until), or a date alone"})
		}
	}
	if len(c.Regions) == 0 && len(c.Closed) == 0 && len(c.Open) == 0 {
		out = append(out, FieldError{Field: "regions", Rule: "required", Message: "name a region, a closed day or an extra opening: an empty calendar changes nothing"})
	}
	return out
}
