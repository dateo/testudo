package model

import (
	"errors"
	"testing"
	"time"
)

// TestDeviceStep (ADR 0043, decision 2): a device step judges the
// person's posture reports: the OS and its version (numerically), screen
// lock, encryption, management and the report's age; one device that
// meets it is enough; without reports (rendering) it is left to the
// packet filter per device and does not stop standing access.
func TestDeviceStep(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	step := AccessStep{Type: StepDevice, OS: "ios", MinOSVersion: "17.4", ScreenLock: true, MaxReportAge: "30m"}
	good := DevicePosture{Device: "d1", OS: "ios", OSVersion: "17.10", ScreenLock: true, ReportedAt: now.Add(-10 * time.Minute)}
	for name, c := range map[string]struct {
		p    DevicePosture
		ok   bool
		want string
	}{
		"meets":        {good, true, ""},
		"too old":      {DevicePosture{OS: "ios", OSVersion: "17.3.1", ScreenLock: true, ReportedAt: good.ReportedAt}, false, "ios 17.3.1 is older than 17.4"},
		"other OS":     {DevicePosture{OS: "android", OSVersion: "18", ScreenLock: true, ReportedAt: good.ReportedAt}, false, "runs android, not ios"},
		"no lock":      {DevicePosture{OS: "ios", OSVersion: "18", ReportedAt: good.ReportedAt}, false, "no screen lock"},
		"stale report": {DevicePosture{OS: "ios", OSVersion: "18", ScreenLock: true, ReportedAt: now.Add(-time.Hour)}, false, "no posture report in the last 30m0s"},
		"no report":    {DevicePosture{}, false, "no posture report in the last 30m0s"},
	} {
		if ok, why := step.Meets(c.p, now); ok != c.ok || why != c.want {
			t.Errorf("%s: %v %q, want %v %q", name, ok, why, c.ok, c.want)
		}
	}
	anyOS := AccessStep{Type: StepDevice, ScreenLock: true}
	if ok, why := anyOS.Meets(DevicePosture{OS: "android", OSVersion: "14", ScreenLock: true, ReportedAt: good.ReportedAt}, now); !ok {
		t.Errorf("any system: %s", why)
	}
	p := steps(who, step, grant)
	if ev := p.Evaluate(AccessFacts{Source: "local"}); !ev.Standing() || !ev.PerDevice || ev.Steps[1].Outcome != OutcomePerDevice {
		t.Errorf("rendering: %s standing=%v", outcomes(ev), ev.Standing())
	}
	bad := good
	bad.OSVersion = "16.7"
	if ev := p.Evaluate(AccessFacts{Source: "local", Devices: []DevicePosture{bad, good}, Now: now}); !ev.Admitted() {
		t.Errorf("one good device of two: %s", ev.Path())
	}
	if ev := p.Evaluate(AccessFacts{Source: "local", Devices: []DevicePosture{bad}, Now: now}); ev.Admitted() || ev.Path() != "who, device fail (ios 16.7 is older than 17.4)" {
		t.Errorf("only an old device: %s", ev.Path())
	}
	if ev := p.Evaluate(AccessFacts{Source: "local", Devices: []DevicePosture{}, Now: now}); ev.Admitted() {
		t.Errorf("no device at all: %s", ev.Path())
	}
}

func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"17.10", "17.9", 1}, {"17", "17.0", 0}, {"17.4", "17.4.1", -1}, {"18.0.1", "18", 1}, {"", "1", -1}} {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("%s vs %s: %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// TestDeviceStepRules: a device step needs an OS only for a version,
// takes a dotted version,
// has no guard and is not combined with a from step.
func TestDeviceStepRules(t *testing.T) {
	zone := AccessStep{Type: StepFrom, Zones: []Ref[Zone]{{ID: "00000000-0000-4000-8000-000000000003"}}}
	for name, c := range map[string]struct {
		p    *AccessPolicy
		rule string
	}{
		"version, no os":   {steps(who, AccessStep{Type: StepDevice, MinOSVersion: "17.4"}, grant), "needs_os"},
		"bad version":      {steps(who, AccessStep{Type: StepDevice, OS: "ios", MinOSVersion: "17.x"}, grant), "version"},
		"guarded":          {steps(who, AccessStep{Type: StepDevice, OS: "ios", When: &StepGuard{SignedInThrough: []string{"local"}}}, grant), "no_guard"},
		"with zones":       {steps(who, zone, AccessStep{Type: StepDevice, OS: "ios"}, grant), "vpn_only"},
		"os elsewhere":     {steps(who, AccessStep{Type: StepApproval, OS: "ios"}, grant), "unused"},
		"compliant, phone": {steps(who, AccessStep{Type: StepDevice, Compliant: true}, grant), "needs_mdm"},
		"jailbreak, phone": {steps(who, AccessStep{Type: StepDevice, NotJailbroken: true}, grant), "needs_mdm"},
		"mdm elsewhere":    {steps(who, AccessStep{Type: StepApproval, RequireMDM: true}, grant), "unused"},
	} {
		var ve *ValidationError
		if err := Validate(c.p); !errors.As(err, &ve) || !hasRule(ve, c.rule) {
			t.Errorf("%s: %v, want rule %s", name, err, c.rule)
		}
	}
	if err := Validate(steps(who, AccessStep{Type: StepDevice, OS: "ios", MinOSVersion: "17.4", ScreenLock: true}, grant)); err != nil {
		t.Errorf("valid device step refused: %v", err)
	}
	if err := Validate(steps(who, AccessStep{Type: StepDevice, ScreenLock: true}, grant)); err != nil {
		t.Errorf("a device step for any system refused: %v", err)
	}
	if err := Validate(steps(who, AccessStep{Type: StepDevice, RequireMDM: true, Compliant: true, NotJailbroken: true}, grant)); err != nil {
		t.Errorf("an MDM device step refused: %v", err)
	}
}

// TestDeviceStepMDM (ADR 0044): a step that requires an MDM takes only a
// posture an MDM built, and only an MDM vouches for compliance and for
// not being jailbroken.
func TestDeviceStepMDM(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	step := AccessStep{Type: StepDevice, RequireMDM: true, Compliant: true, NotJailbroken: true}
	mdm := DevicePosture{Device: "d1", OS: "ios", OSVersion: "18.1", Managed: true, FromMDM: true, Compliant: true, ReportedAt: now.Add(-5 * time.Minute)}
	for name, c := range map[string]struct {
		edit func(*DevicePosture)
		want string
	}{
		"meets":      {func(*DevicePosture) {}, ""},
		"phone only": {func(p *DevicePosture) { p.FromMDM = false }, "the Testudo app reports no serial number from an MDM"},
		"not matched": {func(p *DevicePosture) {
			p.FromMDM, p.MDMSerial, p.MDMProblem = false, "F2LX", "no MDM knows serial F2LX"
		}, "no MDM knows serial F2LX"},
		"not compliant": {func(p *DevicePosture) { p.Compliant = false }, "not compliant in the MDM"},
		"jailbroken":    {func(p *DevicePosture) { p.Jailbroken = true }, "jailbroken"},
		"stale MDM":     {func(p *DevicePosture) { p.ReportedAt = now.Add(-2 * time.Hour) }, "no posture report in the last 1h0m0s"},
	} {
		p := mdm
		c.edit(&p)
		if ok, why := step.Meets(p, now); ok != (c.want == "") || why != c.want {
			t.Errorf("%s: %v %q, want %q", name, ok, why, c.want)
		}
	}
	// Without the requirement, a phone's own report still passes a step
	// that checks what a phone can report.
	plain := AccessStep{Type: StepDevice, Managed: true}
	if ok, why := plain.Meets(DevicePosture{OS: "ios", Managed: true, ReportedAt: now}, now); !ok {
		t.Errorf("a phone's report under a plain step: %s", why)
	}
}
