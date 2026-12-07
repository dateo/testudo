// Package posture keeps the device posture reports of paired Testudo
// clients (docs/decisions/0043-access-workflows-and-device-posture.md,
// decision 2): one entry per device in the node's replicated secret
// store, written by the API when a signed report comes in and read by the
// engine, which fills the packet filter's posture sets from them. A
// report is run-time state, not part of the model or its log.
package posture

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/model"
)

const (
	entryPrefix = "mobile-posture-"
	mdmPrefix   = "mobile-mdm-"
	// SignContext starts the message a device signs over a report.
	SignContext = "testudo-mobile-posture"
)

// Entry names a device's report in the secret store.
func Entry(device string) string { return entryPrefix + device }

// Message is what a device signs for a report (ECDSA P-256, SHA-256,
// ASN.1), one value per line: the context, the device id, the time in
// unix seconds, then os, os_version, screen_lock, disk_encrypted, managed
// (true or false) and app_version, and mdm_serial when the app has one
// (ADR 0044; an app that has none signs the lines it always did). The
// values themselves are signed, not the JSON they came in, so any encoder
// may send them.
func Message(device string, unix int64, p model.DevicePosture) []byte {
	b := strconv.FormatBool
	lines := []string{SignContext, device, strconv.FormatInt(unix, 10),
		p.OS, p.OSVersion, b(p.ScreenLock), b(p.DiskEncrypted), b(p.Managed), p.AppVersion}
	if p.MDMSerial != "" {
		lines = append(lines, p.MDMSerial)
	}
	return []byte(strings.Join(lines, "\n"))
}

// Store is where reports are kept: the node's secret store.
type Store interface {
	Get(name string) ([]byte, error)
	Put(name string, value []byte) error
	Delete(name string) error
}

// Read is a device's posture: what an MDM says about it when an MDM
// connection matched the serial number the phone reports (ADR 0044),
// otherwise the phone's own latest report; false when it has none.
func Read(s Store, device string) (model.DevicePosture, bool) {
	p, ok := ReadReport(s, device)
	if !ok || p.MDMSerial == "" {
		return p, ok
	}
	m, ok := ReadMDM(s, device)
	switch {
	case !ok || !strings.EqualFold(m.Serial, p.MDMSerial):
		p.MDMProblem = "not looked up in the MDM yet"
	case m.Posture != nil:
		out := *m.Posture
		out.AppVersion, out.MDMSerial, out.MDMProblem = p.AppVersion, p.MDMSerial, m.Problem
		return out, true
	default:
		p.MDMProblem = m.Problem
	}
	return p, true
}

// ReadReport is a device's latest report as the phone sent it.
func ReadReport(s Store, device string) (model.DevicePosture, bool) {
	b, err := s.Get(Entry(device))
	if err != nil {
		return model.DevicePosture{}, false
	}
	var p model.DevicePosture
	if json.Unmarshal(b, &p) != nil || p.Device != device {
		return model.DevicePosture{}, false
	}
	return p, true
}

// Write keeps a device's report, replacing the one before.
func Write(s Store, p model.DevicePosture) error {
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return s.Put(Entry(p.Device), b)
}

// Forget drops a device's report and what an MDM said about it (it was
// unpaired).
func Forget(s Store, device string) {
	_ = s.Delete(Entry(device))
	_ = s.Delete(mdmPrefix + device)
}

// MDMState is what the MDM connections said about a device's serial
// number when Testudo last asked.
type MDMState struct {
	Device string `json:"device"`
	Serial string `json:"serial"`
	// Connection is the mdm_connection that matched, if one did.
	Connection string `json:"connection,omitempty"`
	// Posture is the MDM's record as a posture; nil when no MDM vouches
	// for the device. A failed lookup keeps the one before, which then
	// goes stale by its own age.
	Posture *model.DevicePosture `json:"posture,omitempty"`
	// Problem is why no MDM vouches, or what went wrong the last time.
	Problem   string    `json:"problem,omitempty"`
	CheckedAt time.Time `json:"checked_at"`
}

// ReadMDM is what the MDM said about a device last; false when nobody
// asked.
func ReadMDM(s Store, device string) (MDMState, bool) {
	b, err := s.Get(mdmPrefix + device)
	if err != nil {
		return MDMState{}, false
	}
	var m MDMState
	if json.Unmarshal(b, &m) != nil || m.Device != device {
		return MDMState{}, false
	}
	return m, true
}

// WriteMDM keeps what the MDM said about a device.
func WriteMDM(s Store, m MDMState) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return s.Put(mdmPrefix+m.Device, b)
}

// ForgetMDM drops what the MDM said about a device (it reports no serial
// number any more).
func ForgetMDM(s Store, device string) { _ = s.Delete(mdmPrefix + device) }

// Lister is the part of a configuration state OfUser reads.
type Lister interface {
	List(model.Kind) []model.Entity
}

// OfUser are the reports of a user's paired, enabled devices.
func OfUser(s Store, st Lister, userID string) []model.DevicePosture {
	out := []model.DevicePosture{}
	for _, e := range st.List(model.KindMobileDevice) {
		d := e.(*model.MobileDevice)
		if d.User.ID != userID || d.Disabled {
			continue
		}
		if p, ok := Read(s, d.ID); ok {
			out = append(out, p)
		}
	}
	return out
}
