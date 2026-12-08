package model

import (
	"fmt"
	"slices"
	"time"
)

// An access policy's workflow (docs/decisions/0043-access-workflows-and-device-posture.md):
// an ordered list of steps, every one of which must pass. A step may carry
// a guard; a step whose guard does not hold is skipped, not failed. The
// order is linear: a guard skips its own step and nothing else.

// Step types.
const (
	StepWho             = "who"
	StepSignedInThrough = "signed_in_through"
	StepFrom            = "from"
	StepDevice          = "device"
	StepTime            = "time"
	StepSecondFactor    = "second_factor"
	StepApproval        = "approval"
	StepGrant           = "grant"
)

// StepTypes are the step types in the order a new workflow lists them.
var StepTypes = []string{StepWho, StepSignedInThrough, StepFrom, StepDevice, StepTime, StepSecondFactor, StepApproval, StepGrant}

// IdentitySources are the values of User.Source: how a person signs in.
var IdentitySources = []string{"local", "host", "oidc", "ldap", "radius", "tacacs", "saml"}

// AccessStep is one check of an access policy's workflow. Which fields
// apply depends on its type; Rules refuses the others.
type AccessStep struct {
	Type     string     `json:"type" yaml:"type" validate:"required,oneof=who signed_in_through from device time second_factor approval grant" ui:"label=Step,widget=select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What the step checks: who (the people), signed_in_through (their identity source), from (the VPN or zones), device (the posture the Testudo app reports), time (weekdays and hours), second_factor, approval, or grant (its longest duration)."`
	Disabled bool       `json:"disabled,omitempty" yaml:"disabled,omitempty" validate:"-" ui:"label=Switched off,order=15" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A switched-off step is kept but not checked, for a test; who and grant cannot be switched off."`
	When     *StepGuard `json:"when,omitempty" yaml:"when,omitempty" validate:"-" ui:"label=Only when,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The step is checked only when its guard holds and is skipped otherwise; who and grant have no guard."`
	Else     *ElseStep  `json:"else,omitempty" yaml:"else,omitempty" validate:"omitempty" ui:"label=Otherwise,order=21" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"What the step checks instead for the people its guard leaves out: signed_in_through, second_factor or approval. Without it they skip the step."`
	// who
	Users    []Ref[User]  `json:"users,omitempty" yaml:"users,omitempty" validate:"max=256" ui:"label=Users,widget=ref-picker,ref=user,role=lets_in,order=30" ref:"role=lets_in" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"who: users who may ask for the resource."`
	Groups   []Ref[Group] `json:"groups,omitempty" yaml:"groups,omitempty" validate:"max=64" ui:"label=Groups,widget=ref-picker,ref=group,role=lets_in,order=31" ref:"role=lets_in" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"who: groups whose members may ask for the resource."`
	Everyone bool         `json:"everyone,omitempty" yaml:"everyone,omitempty" validate:"-" ui:"label=Every authenticated user,order=32" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"who: every signed-in user, besides the users and groups named."`
	// signed_in_through
	Sources []string `json:"sources,omitempty" yaml:"sources,omitempty" validate:"max=7,dive,oneof=local host oidc ldap radius tacacs saml" ui:"label=Identity sources,widget=list,list=text,order=40" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"signed_in_through: the identity sources a person must sign in through, such as oidc or ldap."`
	// from
	Zones []Ref[Zone] `json:"zones,omitempty" yaml:"zones,omitempty" validate:"max=32" ui:"label=Used from zones,widget=ref-picker,ref=zone,role=matches_from,order=50" ref:"role=matches_from" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"from: the zones the access may be used from, by the devices Testudo ties to the person; without a from step, only their WireGuard peers (ADR 0041)."`
	// device (ADR 0043, decision 2): what the Testudo app on the device
	// reports, signed with its device key.
	OS            string `json:"os,omitempty" yaml:"os,omitempty" validate:"omitempty,oneof=ios android macos windows linux" ui:"label=Operating system,widget=select,order=52,help=Empty lets any system through" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"device: the operating system the device must run; empty lets any system through."`
	MinOSVersion  string `json:"min_os_version,omitempty" yaml:"min_os_version,omitempty" validate:"max=32" ui:"label=Version or later,order=53,help=For example 17.4" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"device: the oldest operating system version allowed, such as 17.4."`
	ScreenLock    bool   `json:"screen_lock,omitempty" yaml:"screen_lock,omitempty" validate:"-" ui:"label=Screen lock,order=54" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"device: the device must have a passcode or screen lock."`
	DiskEncrypted bool   `json:"disk_encrypted,omitempty" yaml:"disk_encrypted,omitempty" validate:"-" ui:"label=Encrypted storage,order=55" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"device: the device's storage must be encrypted."`
	Managed       bool   `json:"managed,omitempty" yaml:"managed,omitempty" validate:"-" ui:"label=Managed,order=56" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"device: the device must be under management (MDM), as the app sees it."`
	RequireMDM    bool   `json:"require_mdm,omitempty" yaml:"require_mdm,omitempty" validate:"-" ui:"label=Only as an MDM sees it,order=51,help=Only a device an MDM connection matched passes; the phone's own report does not count" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"device: only the posture an MDM connection reports counts, not the phone's own report (ADR 0044)."`
	Compliant     bool   `json:"compliant,omitempty" yaml:"compliant,omitempty" validate:"-" ui:"label=Compliant in the MDM,order=56,help=The MDM says the device meets its compliance policies; needs Only as an MDM sees it" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"device: the MDM says the device meets its compliance policies (ADR 0044); needs require_mdm."`
	NotJailbroken bool   `json:"not_jailbroken,omitempty" yaml:"not_jailbroken,omitempty" validate:"-" ui:"label=Not jailbroken,order=56,help=The MDM has not found the device jailbroken or rooted; needs Only as an MDM sees it" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"device: the MDM has not found the device jailbroken or rooted (ADR 0044); needs require_mdm."`
	MaxReportAge  string `json:"max_report_age,omitempty" yaml:"max_report_age,omitempty" validate:"omitempty,duration" ui:"label=Report at most,order=57,help=How old the posture report may be; empty is 1h" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"device: how old the posture report may be; empty is 1h."`
	// time (ADR 0043, phase 4): when the access may be used, in a time
	// zone of its own so every member decides the same.
	Days      []string             `json:"days,omitempty" yaml:"days,omitempty" validate:"max=7,dive,oneof=mon tue wed thu fri sat sun" ui:"label=Days,widget=list,list=text,order=58,help=mon to sun; empty is every day" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"time: the weekdays the access may start on (mon to sun); empty is every day."`
	StartTime string               `json:"start_time,omitempty" yaml:"start_time,omitempty" validate:"max=5" ui:"label=From,order=59,help=HH:MM such as 08:00; empty is midnight" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"time: when the window opens on those days, HH:MM; empty is 00:00."`
	EndTime   string               `json:"end_time,omitempty" yaml:"end_time,omitempty" validate:"max=5" ui:"label=Until,order=60,help=HH:MM such as 18:00; earlier than From runs past midnight" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"time: when the window closes, HH:MM; empty is midnight at the end of the day, and a time before start_time runs into the next day."`
	Calendar  Ref[HolidayCalendar] `json:"calendar,omitzero" yaml:"calendar,omitempty" validate:"-" ui:"label=Holiday calendar,widget=ref-picker,ref=holiday_calendar,role=closes_on,order=62" ref:"role=closes_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"time: a holiday calendar whose closed days keep the window shut and whose extra openings open it."`
	TimeZone  string               `json:"time_zone,omitempty" yaml:"time_zone,omitempty" validate:"omitempty,tzname" ui:"label=Time zone,order=61,help=Such as Europe/Berlin" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"time: the IANA time zone the days and hours are in, such as Europe/Berlin."`
	// grant
	// ExclusiveWith (ADR 0045): resources that are one at a time with
	// the policy's own and with each other, for each person.
	ExclusiveWith []Ref[AccessResource] `json:"exclusive_with,omitempty" yaml:"exclusive_with,omitempty" validate:"max=32" ui:"label=One at a time with,widget=ref-picker,ref=access_resource,role=one_at_a_time_with,order=61,help=A person holds one grant at a time of this resource and these; a later one waits and its time starts when it comes into force" ref:"role=one_at_a_time_with" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"grant: resources that are one at a time with this policy's and with each other: a person holds at most one grant in force of them, and a later one waits; its time starts when it comes into force. Empty: grants combine."`
	MaxDuration   string                `json:"max_duration,omitempty" yaml:"max_duration,omitempty" validate:"omitempty,duration" ui:"label=Longest grant,order=60,help=For example 4h" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"grant: the longest a grant lasts, for example 4h."`
}

// StepGuard says when a step applies. Its conditions join with AND; a
// list means any of its values. It reads only facts known before any
// step runs.
type StepGuard struct {
	SignedInThrough []string `json:"signed_in_through,omitempty" yaml:"signed_in_through,omitempty" validate:"max=7,dive,oneof=local host oidc ldap radius tacacs saml" ui:"label=Signed in through,widget=list,list=text,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The step applies only to people who sign in through one of these identity sources."`
}

// Holds says whether the guard lets its step apply to a person who signs
// in through source. A nil guard always holds.
func (g *StepGuard) Holds(source string) bool {
	if g == nil {
		return true
	}
	return len(g.SignedInThrough) == 0 || slices.Contains(g.SignedInThrough, source)
}

// ElseStep is the other branch of a guarded step (ADR 0043): the check the
// people its guard leaves out get instead of skipping the step, such as an
// approval for those who do not sign in through the directory. Only the
// checks a guard may lead to can be one.
type ElseStep struct {
	Type    string   `json:"type" yaml:"type" validate:"required,oneof=signed_in_through second_factor approval" ui:"label=Otherwise,widget=select,order=10" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The check instead: signed_in_through (an identity source), second_factor or approval."`
	Sources []string `json:"sources,omitempty" yaml:"sources,omitempty" validate:"max=7,dive,oneof=local host oidc ldap radius tacacs saml" ui:"label=Identity sources,widget=list,list=text,order=20" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"signed_in_through: the identity sources a person must sign in through."`
}

// ElseTypes are the step types an otherwise branch may be.
var ElseTypes = []string{StepSignedInThrough, StepSecondFactor, StepApproval}

// step is the policy's enabled step of a type, or nil.
func (p *AccessPolicy) step(typ string) *AccessStep {
	for i := range p.Steps {
		if s := &p.Steps[i]; s.Type == typ && !s.Disabled {
			return s
		}
	}
	return nil
}

// Who are the people the policy names: its users, groups and everyone.
func (p *AccessPolicy) Who() (users []Ref[User], groups []Ref[Group], everyone bool) {
	if s := p.step(StepWho); s != nil {
		return s.Users, s.Groups, s.Everyone
	}
	return nil, nil, false
}

// FromZones are where the access may be used from; empty is the VPN only.
func (p *AccessPolicy) FromZones() []Ref[Zone] {
	if s := p.step(StepFrom); s != nil {
		return s.Zones
	}
	return nil
}

// ExclusiveWith are the resources the grant step makes one at a time with
// the policy's own (ADR 0045).
func (p *AccessPolicy) ExclusiveWith() []Ref[AccessResource] {
	if s := p.step(StepGrant); s != nil {
		return s.ExclusiveWith
	}
	return nil
}

// MaxDuration is the grant step's longest grant.
func (p *AccessPolicy) MaxDuration() string {
	if s := p.step(StepGrant); s != nil {
		return s.MaxDuration
	}
	return ""
}

// Step outcomes.
const (
	OutcomePass    = "pass"
	OutcomeSkip    = "skip"    // its guard does not hold
	OutcomeOff     = "off"     // switched off
	OutcomeFail    = "fail"    // the request stops here
	OutcomePending = "pending" // passes once the person or an approver acts
	// OutcomePerDevice: a device step without reports to judge (rendering
	// standing access); the packet filter checks it per device, at run
	// time, so it does not stop standing access.
	OutcomePerDevice = "per_device"
	// OutcomeOnSchedule: a time step judged without a clock (rendering
	// standing access); the packet filter opens and closes the access on
	// its schedule.
	OutcomeOnSchedule = "on_schedule"
)

// StepResult is what one step of a workflow did for a person.
type StepResult struct {
	Index   int    `json:"index"`
	Type    string `json:"type"`
	Outcome string `json:"outcome"`
	Reason  string `json:"reason,omitempty"`
	// Branch is "else" when the step's guard left the person out and its
	// otherwise branch ran; Type is then that branch's check.
	Branch string `json:"branch,omitempty"`
}

// AccessFacts are what a workflow is evaluated with.
type AccessFacts struct {
	// Source is the identity source the person signs in through
	// (User.Source).
	Source string
	// MFA says whether the person gave a second factor; nil when not
	// known yet (rendering standing access), so a second-factor step is
	// pending.
	MFA *bool
	// Approved says whether an approver said yes.
	Approved bool
	// Devices are the posture reports of the person's paired devices,
	// judged at Now; nil when not known (rendering), so a device step is
	// left to the packet filter, per device.
	Devices []DevicePosture
	// Now is when the workflow is judged; zero when it is judged for all
	// time (rendering), so a time step is left to the packet filter.
	Now time.Time
	// Calendars finds the holiday calendar a time step names.
	Calendars CalendarFunc
}

// Evaluation is a workflow's verdict for a person, after the who step
// matched (who is decided by the caller, which knows group memberships).
type Evaluation struct {
	Steps []StepResult `json:"steps"`
	// Failed is the index of the step that stopped the request, or -1.
	Failed int `json:"failed"`
	// NeedsMFA and NeedsApproval say which applying steps are left.
	NeedsMFA      bool `json:"needs_mfa"`
	NeedsApproval bool `json:"needs_approval"`
	// PerDevice says a device step applies: the access is used only from
	// devices whose posture meets it (ADR 0043).
	PerDevice bool `json:"per_device"`
	// OnSchedule says a time step applies: the access is open only in its
	// window.
	OnSchedule bool `json:"on_schedule"`
}

// Admitted says the workflow let the person in, once the pending steps
// pass.
func (e Evaluation) Admitted() bool { return e.Failed < 0 }

// Standing says the workflow gives access with nothing to ask for: no
// step failed and none is left for the person or an approver. Such access
// is a standing rule of the packet filter (ADR 0040, decision 4).
func (e Evaluation) Standing() bool { return e.Admitted() && !e.NeedsMFA && !e.NeedsApproval }

// Evaluate runs the policy's workflow for a person. The same function
// decides a request, standing access and the editor's Try it, on every
// member.
func (p *AccessPolicy) Evaluate(f AccessFacts) Evaluation {
	ev := Evaluation{Failed: -1}
	for i, s := range p.Steps {
		r := StepResult{Index: i, Type: s.Type, Outcome: OutcomePass}
		switch {
		case ev.Failed >= 0:
			continue
		case s.Disabled:
			r.Outcome = OutcomeOff
		case !s.When.Holds(f.Source) && s.Else != nil:
			// The other branch: its check, for the people the guard
			// leaves out.
			other := AccessStep{Type: s.Else.Type, Sources: s.Else.Sources}
			r.Type, r.Branch = other.Type, "else"
			r.Outcome, r.Reason = other.judge(f, &ev)
		case !s.When.Holds(f.Source):
			r.Outcome, r.Reason = OutcomeSkip, fmt.Sprintf("signed in through %s", sourceLabel(f.Source))
		default:
			r.Outcome, r.Reason = s.judge(f, &ev)
		}
		if r.Outcome == OutcomeFail {
			ev.Failed = i
		}
		ev.Steps = append(ev.Steps, r)
	}
	return ev
}

// judge is what one applying step does for a person, and why; it notes in
// ev what is left to ask for and how the access is held.
func (s *AccessStep) judge(f AccessFacts, ev *Evaluation) (string, string) {
	switch s.Type {
	case StepSignedInThrough:
		if !slices.Contains(s.Sources, f.Source) {
			return OutcomeFail, fmt.Sprintf("signs in through %s, not %v", sourceLabel(f.Source), s.Sources)
		}
	case StepSecondFactor:
		switch {
		case f.MFA == nil:
			ev.NeedsMFA = true
			return OutcomePending, ""
		case !*f.MFA:
			ev.NeedsMFA = true
			return OutcomeFail, "no second factor"
		}
	case StepApproval:
		if !f.Approved {
			ev.NeedsApproval = true
			return OutcomePending, ""
		}
	case StepDevice:
		ev.PerDevice = true
		return s.judgeDevices(f)
	case StepTime:
		ev.OnSchedule = true
		if f.Now.IsZero() {
			return OutcomeOnSchedule, s.Window()
		}
		if open, why := s.Open(f.Now, f.Calendars); !open {
			return OutcomeFail, why
		}
	}
	return OutcomePass, ""
}

// judgeDevices is a device step's outcome: per device when no reports are
// given; otherwise a pass when one of the person's devices meets it, and
// why not when none does.
func (s *AccessStep) judgeDevices(f AccessFacts) (string, string) {
	if f.Devices == nil {
		return OutcomePerDevice, "checked per device by the packet filter"
	}
	if len(f.Devices) == 0 {
		return OutcomeFail, "no paired device has reported its posture"
	}
	why := ""
	for _, d := range f.Devices {
		ok, reason := s.Meets(d, f.Now)
		if ok {
			return OutcomePass, ""
		}
		if why == "" {
			why = reason
		}
	}
	return OutcomeFail, why
}

func sourceLabel(s string) string {
	if s == "" {
		return "no known source"
	}
	return s
}

// workflowRules are the rules of a workflow beyond its tags.
func (p *AccessPolicy) workflowRules() []FieldError {
	var out []FieldError
	add := func(i int, field, rule, msg string) {
		out = append(out, FieldError{Field: fmt.Sprintf("steps[%d].%s", i, field), Rule: rule, Message: msg})
	}
	n := len(p.Steps)
	if n == 0 || p.Steps[0].Type != StepWho {
		out = append(out, FieldError{Field: "steps", Rule: "who_first", Message: "a workflow starts with a who step"})
	}
	if n == 0 || p.Steps[n-1].Type != StepGrant {
		out = append(out, FieldError{Field: "steps", Rule: "grant_last", Message: "a workflow ends with a grant step"})
	}
	seen := map[string]bool{}
	for _, s := range p.Steps {
		seen[s.Type] = true
	}
	counted := map[string]bool{}
	for i, s := range p.Steps {
		if counted[s.Type] {
			add(i, "type", "once", fmt.Sprintf("a workflow has one %s step", s.Type))
		}
		counted[s.Type] = true
		if e := s.Else; e != nil {
			switch {
			case s.When == nil:
				add(i, "else", "needs_guard", "an otherwise branch is for the people a guard leaves out: set Only when first")
			case e.Type == s.Type:
				add(i, "else.type", "else_same", "the otherwise branch checks the same as the step: remove the guard instead")
			case seen[e.Type] || counted["else:"+e.Type]:
				add(i, "else.type", "once", fmt.Sprintf("a workflow has one %s check: the otherwise branch would ask for it twice", e.Type))
			}
			counted["else:"+e.Type] = true
			if e.Type == StepSignedInThrough && len(e.Sources) == 0 {
				add(i, "else.sources", "required", "name at least one identity source")
			}
			if e.Type != StepSignedInThrough && len(e.Sources) > 0 {
				add(i, "else.sources", "unused", fmt.Sprintf("a %s check has no sources", e.Type))
			}
		}
		if s.Type == StepWho || s.Type == StepGrant {
			if s.Disabled {
				add(i, "disabled", "always_on", fmt.Sprintf("the %s step cannot be switched off", s.Type))
			}
			if s.When != nil {
				add(i, "when", "no_guard", fmt.Sprintf("the %s step has no guard", s.Type))
			}
		}
		unused := func(set bool, field string) {
			if set {
				add(i, field, "unused", fmt.Sprintf("a %s step has no %s", s.Type, field))
			}
		}
		unused(s.Type != StepWho && (len(s.Users) > 0 || len(s.Groups) > 0 || s.Everyone), "users")
		unused(s.Type != StepSignedInThrough && len(s.Sources) > 0, "sources")
		unused(s.Type != StepFrom && len(s.Zones) > 0, "zones")
		unused(s.Type != StepGrant && s.MaxDuration != "", "max_duration")
		unused(s.Type != StepGrant && len(s.ExclusiveWith) > 0, "exclusive_with")
		unused(s.Type != StepTime && (len(s.Days) > 0 || s.StartTime != "" || s.EndTime != "" || s.TimeZone != "" || s.Calendar.ID != ""), "days")
		unused(s.Type != StepDevice && (s.OS != "" || s.MinOSVersion != "" || s.ScreenLock || s.DiskEncrypted || s.Managed || s.MaxReportAge != "" || s.RequireMDM || s.Compliant || s.NotJailbroken), "os")
		switch s.Type {
		case StepSignedInThrough:
			if len(s.Sources) == 0 {
				add(i, "sources", "required", "name at least one identity source")
			}
		case StepFrom:
			if len(s.Zones) == 0 {
				add(i, "zones", "required", "name at least one zone, or remove the step: without it, the access is used from the VPN")
			}
			if hasFirewall(s.Zones) {
				add(i, "zones", "this_firewall", "access is used from devices in zones; This firewall is not one")
			}
		case StepDevice:
			// No OS: any system will do. A version is a version of one
			// system, so it needs one.
			if s.MinOSVersion != "" && s.OS == "" {
				add(i, "min_os_version", "needs_os", "a version is of one operating system: pick it, or leave the version empty")
			}
			if s.MinOSVersion != "" && !validVersion(s.MinOSVersion) {
				add(i, "min_os_version", "version", "a dotted version of numbers, such as 17.4")
			}
			// Only an MDM vouches for these: the phone cannot.
			for _, f := range []struct {
				name string
				set  bool
			}{{"compliant", s.Compliant}, {"not_jailbroken", s.NotJailbroken}} {
				if f.set && !s.RequireMDM {
					add(i, f.name, "needs_mdm", "only an MDM vouches for this, not the phone: turn on Only as an MDM sees it")
				}
			}
			if s.When != nil {
				add(i, "when", "no_guard", "the device step has no guard: it is checked per device by the packet filter")
			}
			if len(p.FromZones()) > 0 {
				add(i, "type", "vpn_only", "a device step is checked on the Testudo app's own VPN peer; devices in zones send no posture, so remove the from step")
			}
		case StepTime:
			if s.TimeZone == "" {
				add(i, "time_zone", "required", "the time zone the hours are in, such as Europe/Berlin: every member decides by it")
			}
			for _, f := range []struct{ name, v string }{{"start_time", s.StartTime}, {"end_time", s.EndTime}} {
				if _, ok := clockMinutes(f.v); f.v != "" && !ok {
					add(i, f.name, "clock", "a time of day as HH:MM, such as 08:00")
				}
			}
			if s.StartTime != "" && s.StartTime == s.EndTime {
				add(i, "end_time", "empty_window", "the window opens and closes at the same time; leave both empty for the whole day")
			}
			if s.When != nil {
				add(i, "when", "no_guard", "the time step has no guard: the packet filter opens and closes the access for everyone it names")
			}
		case StepGrant:
			if s.MaxDuration == "" {
				add(i, "max_duration", "required", "the longest grant, for example 4h")
			}
		}
	}
	return out
}

// Names says whether the who step names the user, one of the groups
// inGroup reports, or everyone.
func (p *AccessPolicy) Names(userID string, inGroup func(groupID string) bool) bool {
	users, groups, everyone := p.Who()
	if everyone {
		return true
	}
	for _, u := range users {
		if u.ID == userID {
			return true
		}
	}
	for _, g := range groups {
		if inGroup(g.ID) {
			return true
		}
	}
	return false
}

// StandingFor says whether the workflow gives standing access to a person
// who signs in through source: nothing left to ask for, nothing failed.
func (p *AccessPolicy) StandingFor(source string) bool {
	return p.Evaluate(AccessFacts{Source: source}).Standing()
}

// Path is the evaluation as one line for the access log: the steps in
// order, each with its outcome unless it passed, and why.
func (e Evaluation) Path() string {
	out := ""
	for i, s := range e.Steps {
		if i > 0 {
			out += ", "
		}
		out += s.Type
		if s.Branch == "else" {
			out += " (otherwise)"
		}
		switch s.Outcome {
		case OutcomePass:
		case OutcomeSkip:
			out += " skipped"
		case OutcomeOff:
			out += " switched off"
		case OutcomePerDevice:
			out += " per device"
		case OutcomeOnSchedule:
			out += " on schedule"
		default:
			out += " " + s.Outcome
		}
		if s.Reason != "" {
			out += " (" + s.Reason + ")"
		}
	}
	return out
}
