package model

import (
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Update policies (docs/decisions/0047-appliance-updates.md): where a node
// looks for signed releases, how often, and when it may install and
// reboot. Without one a node checks nothing. The narrowest that applies
// to a node is the node's.

const KindUpdatePolicy Kind = "update_policy"

// Update channels and reboot modes.
const (
	UpdateStable       = "stable"
	UpdateBeta         = "beta"
	UpdateRebootWindow = "in_window"
	UpdateRebootManual = "manual"
)

// DefaultUpdateInterval is how often a policy without an interval checks.
const DefaultUpdateInterval = 24 * time.Hour

func init() {
	register("update-policies", "Update policy", "system/updates", allLevels, func() Entity { return &UpdatePolicy{} })
}

// UpdatePolicy says where a node finds updates and when it takes them.
type UpdatePolicy struct {
	_             KindDesc `kind:"name=update_policy,label=Update policy,group=system,perm=system.update_policy,ai=read,risk=high" doc:"UpdatePolicy says where a node finds signed releases of Testudo (a channel or a pinned version at a source), how often it checks, and when it may install them and reboot: in its maintenance window, by itself only with auto_install. The narrowest policy that applies to a node is the node's; without one a node checks nothing."`
	Meta          `yaml:",inline"`
	Channel       string   `json:"channel" yaml:"channel" validate:"required,max=32" ui:"label=Channel,order=10,help=stable or beta; or a version to stay on such as 1.4.2" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"stable or beta, or a release version to pin: the node then installs that version and nothing newer."`
	Source        string   `json:"source" yaml:"source" validate:"required,max=512" ui:"label=Source,order=20,help=https://… of the releases; or file:///… for a local source such as a stick" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"url" doc:"Where the releases are: an https:// URL, or file:/// and a directory for a local source (a stick, a mirror on the node). Every release is checked against the signing keys the node trusts."`
	CheckInterval string   `json:"check_interval,omitempty" yaml:"check_interval,omitempty" validate:"omitempty,duration" ui:"label=Check every,order=30,help=empty is 24h" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"How often the node looks for a new release; empty is every 24 hours."`
	WindowDays    []string `json:"window_days,omitempty" yaml:"window_days,omitempty" validate:"max=7,dive,oneof=mon tue wed thu fri sat sun" ui:"label=Window days,widget=multi-select,order=40,help=empty is every day" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The days of the maintenance window; empty is every day."`
	WindowFrom    string   `json:"window_from,omitempty" yaml:"window_from,omitempty" validate:"omitempty,max=5" ui:"label=Window from,order=41,help=HH:MM; empty with to empty is the whole day" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The window's start, HH:MM in its time zone. A window that ends before it starts runs over midnight."`
	WindowTo      string   `json:"window_to,omitempty" yaml:"window_to,omitempty" validate:"omitempty,max=5" ui:"label=Window to,order=42,help=HH:MM" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The window's end, HH:MM in its time zone."`
	WindowTZ      string   `json:"window_tz,omitempty" yaml:"window_tz,omitempty" validate:"omitempty,max=64" ui:"label=Time zone,order=43,help=such as Europe/Berlin; empty is UTC" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The window's time zone, such as Europe/Berlin; empty is UTC."`
	AutoInstall   bool     `json:"auto_install,omitempty" yaml:"auto_install,omitempty" validate:"-" ui:"label=Install by itself,order=50,help=in the window without anyone pressing Install" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The node installs a new release by itself in its window. Off, it only says that one is there, and someone installs it."`
	Reboot        string   `json:"reboot,omitempty" yaml:"reboot,omitempty" validate:"omitempty,oneof=in_window manual" ui:"label=Reboot,widget=select,order=60,help=after an image is installed: in the window by itself; or when someone reboots" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"After an image is installed into the other slot: in_window reboots into it in the maintenance window, manual waits until someone reboots. Empty is in_window."`
}

func (UpdatePolicy) Kind() Kind { return KindUpdatePolicy }

// Pinned is the version the channel pins, or "".
func (p *UpdatePolicy) Pinned() string {
	if p.Channel == UpdateStable || p.Channel == UpdateBeta {
		return ""
	}
	return p.Channel
}

// ChannelName is the channel whose index the node reads: a pinned version
// is looked up in stable.
func (p *UpdatePolicy) ChannelName() string {
	if p.Pinned() != "" {
		return UpdateStable
	}
	return p.Channel
}

// Interval is how often the node checks.
func (p *UpdatePolicy) Interval() time.Duration {
	if d, err := time.ParseDuration(p.CheckInterval); err == nil && d >= time.Minute {
		return d
	}
	return DefaultUpdateInterval
}

// RebootMode is in_window unless manual.
func (p *UpdatePolicy) RebootMode() string {
	if p.Reboot == UpdateRebootManual {
		return UpdateRebootManual
	}
	return UpdateRebootWindow
}

// InWindow says whether t is in the maintenance window.
func (p *UpdatePolicy) InWindow(t time.Time) bool {
	loc := time.UTC
	if p.WindowTZ != "" {
		if l, err := time.LoadLocation(p.WindowTZ); err == nil {
			loc = l
		}
	}
	t = t.In(loc)
	from, okF := clock(p.WindowFrom)
	to, okT := clock(p.WindowTo)
	if !okF || !okT {
		from, to = 0, 24*60
	}
	now := t.Hour()*60 + t.Minute()
	day := t
	if from > to && now < to {
		// Past midnight in a window that began the day before.
		day = t.AddDate(0, 0, -1)
	}
	if len(p.WindowDays) > 0 && !slices.Contains(p.WindowDays, strings.ToLower(day.Weekday().String()[:3])) {
		return false
	}
	if from <= to {
		return now >= from && now < to
	}
	return now >= from || now < to
}

// clock parses HH:MM into minutes of the day.
func clock(s string) (int, bool) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, false
	}
	return t.Hour()*60 + t.Minute(), true
}

// Rules checks the channel, the source and the window.
func (p *UpdatePolicy) Rules() []FieldError {
	var out []FieldError
	if p.Pinned() != "" && !releaseVersion(p.Channel) {
		out = append(out, FieldError{Field: "channel", Rule: "update_channel", Message: "stable, beta, or a release version such as 1.4.2"})
	}
	u, err := url.Parse(p.Source)
	switch {
	case p.Source == "":
	case err != nil:
		out = append(out, FieldError{Field: "source", Rule: "url", Message: "not a URL"})
	case u.Scheme == "https" && u.Host != "":
	case u.Scheme == "file" && u.Host == "" && filepath.IsAbs(u.Path):
	default:
		out = append(out, FieldError{Field: "source", Rule: "update_source", Message: "an https:// URL, or file:/// and an absolute directory"})
	}
	_, okF := clock(p.WindowFrom)
	_, okT := clock(p.WindowTo)
	if p.WindowFrom != "" && !okF {
		out = append(out, FieldError{Field: "window_from", Rule: "clock", Message: "HH:MM, such as 02:00"})
	}
	if p.WindowTo != "" && !okT {
		out = append(out, FieldError{Field: "window_to", Rule: "clock", Message: "HH:MM, such as 05:00"})
	}
	if (p.WindowFrom == "") != (p.WindowTo == "") {
		out = append(out, FieldError{Field: "window_to", Rule: "required", Message: "a window has a start and an end"})
	}
	if p.WindowFrom != "" && p.WindowFrom == p.WindowTo {
		out = append(out, FieldError{Field: "window_to", Rule: "clock", Message: "the window ends when it starts"})
	}
	if p.WindowTZ != "" {
		if _, err := time.LoadLocation(p.WindowTZ); err != nil {
			out = append(out, FieldError{Field: "window_tz", Rule: "time_zone", Message: "not a time zone, such as Europe/Berlin"})
		}
	}
	if p.CheckInterval != "" {
		if d, err := time.ParseDuration(p.CheckInterval); err == nil && d < time.Minute {
			out = append(out, FieldError{Field: "check_interval", Rule: "min", Message: "at least a minute"})
		}
	}
	return out
}

// releaseVersion is a release version (as internal/update.ValidVersion).
func releaseVersion(v string) bool {
	if v == "" || len(v) > 64 || v[0] < '0' || v[0] > '9' {
		return false
	}
	for _, r := range v {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || strings.ContainsRune(".+~-", r)) {
			return false
		}
	}
	return true
}
