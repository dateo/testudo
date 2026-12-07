package model

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Device posture (docs/decisions/0043-access-workflows-and-device-posture.md,
// decision 2): what a Testudo client reports about the device it runs on,
// signed with the device key it paired with (ADR 0042). Only such reports
// count; what the inventory guesses (nmap, DHCP fingerprints, TTL) never
// lets anybody in.

// DefaultPostureAge is how old a report may be when a device step names
// no age.
const DefaultPostureAge = time.Hour

// DevicePosture is one paired device's latest report. It is run-time
// state, kept in the replicated store, not in the model.
type DevicePosture struct {
	// Device is the mobile_device the report is from.
	Device        string `json:"device"`
	OS            string `json:"os"`
	OSVersion     string `json:"os_version"`
	ScreenLock    bool   `json:"screen_lock"`
	DiskEncrypted bool   `json:"disk_encrypted"`
	Managed       bool   `json:"managed"`
	AppVersion    string `json:"app_version,omitempty"`
	// ReportedAt is when the node took the report (its own clock).
	ReportedAt time.Time `json:"reported_at"`
}

// Meets says whether a report satisfies the device step at now, and if
// not, why.
func (s *AccessStep) Meets(p DevicePosture, now time.Time) (bool, string) {
	age := DefaultPostureAge
	if d, err := time.ParseDuration(s.MaxReportAge); err == nil && d > 0 {
		age = d
	}
	switch {
	case p.ReportedAt.IsZero() || now.Sub(p.ReportedAt) > age:
		return false, fmt.Sprintf("no posture report in the last %s", age)
	case s.OS != "" && p.OS != s.OS:
		return false, fmt.Sprintf("runs %s, not %s", p.OS, s.OS)
	case s.MinOSVersion != "" && CompareVersions(p.OSVersion, s.MinOSVersion) < 0:
		return false, fmt.Sprintf("%s %s is older than %s", p.OS, p.OSVersion, s.MinOSVersion)
	case s.ScreenLock && !p.ScreenLock:
		return false, "no screen lock"
	case s.DiskEncrypted && !p.DiskEncrypted:
		return false, "storage not encrypted"
	case s.Managed && !p.Managed:
		return false, "not managed"
	}
	return true, ""
}

// CompareVersions orders dotted versions numerically ("17.10" > "17.9",
// "17" == "17.0"); a part that is no number counts as 0. -1, 0 or 1.
func CompareVersions(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(pa), len(pb)); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(strings.TrimSpace(pa[i]))
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(strings.TrimSpace(pb[i]))
		}
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
	}
	return 0
}

// validVersion is a dotted version of numbers, such as 17.4 or 14.
func validVersion(v string) bool {
	if v == "" || len(v) > 32 {
		return false
	}
	for _, part := range strings.Split(v, ".") {
		if _, err := strconv.Atoi(part); err != nil || part == "" {
			return false
		}
	}
	return true
}

// DeviceStep is the policy's enabled device step, or nil.
func (p *AccessPolicy) DeviceStep() *AccessStep { return p.step(StepDevice) }
