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

	"github.com/dateo/testudo/internal/model"
)

const (
	entryPrefix = "mobile-posture-"
	// SignContext starts the message a device signs over a report.
	SignContext = "testudo-mobile-posture"
)

// Entry names a device's report in the secret store.
func Entry(device string) string { return entryPrefix + device }

// Message is what a device signs for a report (ECDSA P-256, SHA-256,
// ASN.1), one value per line: the context, the device id, the time in
// unix seconds, then os, os_version, screen_lock, disk_encrypted, managed
// (true or false) and app_version. The values themselves are signed, not
// the JSON they came in, so any encoder may send them.
func Message(device string, unix int64, p model.DevicePosture) []byte {
	b := strconv.FormatBool
	return []byte(strings.Join([]string{SignContext, device, strconv.FormatInt(unix, 10),
		p.OS, p.OSVersion, b(p.ScreenLock), b(p.DiskEncrypted), b(p.Managed), p.AppVersion}, "\n"))
}

// Store is where reports are kept: the node's secret store.
type Store interface {
	Get(name string) ([]byte, error)
	Put(name string, value []byte) error
	Delete(name string) error
}

// Read is a device's latest report; false when it has none.
func Read(s Store, device string) (model.DevicePosture, bool) {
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

// Forget drops a device's report (it was unpaired).
func Forget(s Store, device string) { _ = s.Delete(Entry(device)) }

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
