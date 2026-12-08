package web

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/posture"
)

// Device posture (docs/decisions/0043-access-workflows-and-device-posture.md,
// decision 2). The Testudo app reports what it sees of its device: the OS
// and its version, screen lock, encrypted storage, management. It signs
// the report with its device key (posture.Message), so a copied token
// cannot report for a phone; the node keeps the newest report per device
// in its replicated secret store, stamped with its own clock, and the
// packet filter's posture sets follow it.
//
// What the app reports is what the app sees: it vouches that the report
// comes from the paired app, not that a tampered phone tells the truth.

type postureReport struct {
	OS            string `json:"os"`
	OSVersion     string `json:"os_version"`
	ScreenLock    bool   `json:"screen_lock"`
	DiskEncrypted bool   `json:"disk_encrypted"`
	Managed       bool   `json:"managed"`
	AppVersion    string `json:"app_version,omitempty"`
	// MDMSerial is the serial number the MDM pushed to the app through
	// managed app configuration (ADR 0044).
	MDMSerial string `json:"mdm_serial,omitempty"`
}

var postureOSes = []string{"ios", "android", "macos", "windows", "linux"}

func (s *Server) handleMyPosturePost(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil || rec.device == "" {
		writeProblem(w, http.StatusForbidden, "posture comes from a paired device's Testudo app")
		return
	}
	var in struct {
		Report    postureReport `json:"report"`
		Time      int64         `json:"time"`
		Signature string        `json:"signature"`
	}
	if !readJSONProblem(w, r, &in) {
		return
	}
	rep := in.Report
	if !slices.Contains(postureOSes, rep.OS) || !postureText(rep.OSVersion) || !postureText(rep.AppVersion) || (rep.MDMSerial != "" && !model.ValidSerial(rep.MDMSerial)) {
		writeProblem(w, http.StatusBadRequest, "report: os (ios, android, macos, windows or linux), os_version, screen_lock, disk_encrypted, managed, and mdm_serial as letters and digits")
		return
	}
	dev, ok := s.mobileDevice(rec.device)
	if !ok {
		writeProblem(w, http.StatusUnauthorized, "no such device, or it is disabled")
		return
	}
	now := time.Now()
	if d := now.Sub(time.Unix(in.Time, 0)); d > mobileClockSkew || d < -mobileClockSkew {
		writeProblem(w, http.StatusForbidden, "the device's clock is off by more than two minutes")
		return
	}
	pub, err := model.ParseDeviceKey(dev.PublicKey)
	sig, err2 := base64.StdEncoding.DecodeString(in.Signature)
	p := model.DevicePosture{Device: dev.ID, OS: rep.OS, OSVersion: rep.OSVersion, ScreenLock: rep.ScreenLock,
		DiskEncrypted: rep.DiskEncrypted, Managed: rep.Managed, AppVersion: rep.AppVersion, MDMSerial: rep.MDMSerial}
	sum := sha256.Sum256(posture.Message(dev.ID, in.Time, p))
	if err != nil || err2 != nil || !ecdsa.VerifyASN1(pub, sum[:], sig) {
		writeProblem(w, http.StatusForbidden, "bad signature")
		return
	}
	if !s.mobileReplay.first(dev.ID+"|"+in.Signature, now) {
		writeProblem(w, http.StatusForbidden, "this signature was used already")
		return
	}
	p.ReportedAt = now.UTC()
	if err := posture.Write(s.Engine.LocalSecrets(), p); err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	// Ask the MDM about the serial number; the answer counts from the
	// next check on (at most every five minutes for one device).
	if p.MDMSerial != "" && s.mdmEnabled() {
		go s.Engine.CheckMDM(context.WithoutCancel(r.Context()), dev.ID, false)
	}
	writeJSONStatus(w, http.StatusOK, p)
}

// mdmEnabled says whether an MDM connection is enabled (ADR 0044).
func (s *Server) mdmEnabled() bool {
	st := s.modelState()
	if st == nil {
		return false
	}
	for _, e := range st.List(model.KindMDMConnection) {
		if e.(*model.MDMConnection).Enabled {
			return true
		}
	}
	return false
}

// postureText is a version as a report may carry it: short, printable,
// one line (each value is a line of the signed message).
func postureText(v string) bool {
	return len(v) <= 32 && !strings.ContainsFunc(v, func(r rune) bool { return r < 0x20 || r == 0x7f })
}
