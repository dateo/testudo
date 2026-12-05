package wifistage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
)

// Daemon is hostapd's name for the privileged side, and ConfExt the
// ending of its file, <device>.hostapd.conf (internal/netops/daemons.go).
const (
	Daemon  = "hostapd"
	ConfExt = ".hostapd.conf"
)

// Runner is the privileged side. *netops.Writer implements it.
type Runner interface {
	DaemonControl(req netops.DaemonRequest) error
	DaemonStateOf(req netops.DaemonRequest) (string, error)
}

// Stage implements confapply.Stage.
type Stage struct {
	Runner Runner
	Locate func(*confstore.State) (siteID, nodeID string)
	// Dir holds the configurations, with the passphrases (root only):
	// <storage>/wifi, where testudo-hostapd@.service reads them. RunDir
	// holds the control sockets.
	Dir, RunDir string
	// Wireless says whether a device exists and is a Wi-Fi device; nil
	// looks in /sys.
	Wireless func(device string) error
	// Sending says whether a radio's link is up; nil reads /sys.
	Sending func(device string) bool
	// MAC is a radio's permanent address; nil reads its phy in /sys.
	MAC func(device string) string
	// Secret reads a credential's value (an enterprise network's RADIUS
	// shared secret).
	Secret func(credID string) (string, error)
	// FTKey is a roaming group's key for its Enterprise members (hex,
	// 256 bits), from the replicated secret store.
	FTKey func(groupID string) (string, error)

	mu      sync.Mutex
	applied *Result
}

func (s *Stage) Name() string { return "wifi" }

func (s *Stage) options(st *confstore.State) Options {
	o := Options{MAC: s.MAC, Dir: s.Dir, Secret: s.Secret, FTKey: s.FTKey}
	if o.MAC == nil {
		o.MAC = permanentMAC
	}
	if s.RunDir != "" {
		o.CtrlDir = filepath.Join(s.RunDir, "hostapd")
	}
	if s.Locate != nil {
		o.SiteID, o.NodeID = s.Locate(st)
	}
	return o
}

// Render builds the node's access points.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	res, err := Render(st, s.options(st))
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(res, "", " ")
}

func decode(raw []byte) (Result, error) {
	var r Result
	if len(raw) == 0 {
		return r, nil
	}
	err := json.Unmarshal(raw, &r)
	return r, err
}

var (
	secretLine = regexp.MustCompile(`(?m)^(wpa_passphrase|wpa_psk|sae_password|auth_server_shared_secret|acct_server_shared_secret)=.*$`)
	dasLine    = regexp.MustCompile(`(?m)^(radius_das_client=\S+) .*$`)
	// khLine is a key holder of a roaming group: its last field is the key.
	khLine = regexp.MustCompile(`(?m)^(r[01]kh=\S+ \S+) .*$`)
)

// Redact hides the passphrases and shared secrets where an artifact is
// shown (the plan).
func (s *Stage) Redact(raw []byte) []byte {
	res, err := decode(raw)
	if err != nil {
		return nil
	}
	for i := range res.Radios {
		res.Radios[i].Conf = secretLine.ReplaceAllString(res.Radios[i].Conf, "${1}="+model.SecretMask)
		res.Radios[i].Conf = dasLine.ReplaceAllString(res.Radios[i].Conf, "${1} "+model.SecretMask)
		res.Radios[i].Conf = khLine.ReplaceAllString(res.Radios[i].Conf, "${1} "+model.SecretMask)
	}
	out, _ := json.MarshalIndent(res, "", " ")
	return out
}

// wireless looks for the device and its phy in /sys.
func wireless(device string) error {
	if _, err := net.InterfaceByName(device); err != nil {
		return fmt.Errorf("this node has no device %s", device)
	}
	if _, err := os.Stat(filepath.Join("/sys/class/net", device, "phy80211")); err != nil {
		return fmt.Errorf("%s is not a Wi-Fi device", device)
	}
	return nil
}

// Check is the dry run (ADR 0037 W5): the renderer has checked the
// values; here the node must have hostapd and the radios.
func (s *Stage) Check(_ context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil || len(res.Radios) == 0 {
		return err
	}
	if s.Runner == nil {
		return errors.New("Wi-Fi is not available on this node (no privileges)")
	}
	isWireless := s.Wireless
	if isWireless == nil {
		isWireless = wireless
	}
	var errs []error
	for i, r := range res.Radios {
		if i == 0 {
			state, err := s.Runner.DaemonStateOf(s.request(r.Device, netops.DaemonStatus))
			if err != nil {
				return err
			}
			if state == "missing" {
				return errors.New("hostapd is not installed on this node")
			}
		}
		if err := isWireless(r.Device); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Stage) request(device string, mode netops.DaemonMode) netops.DaemonRequest {
	return netops.DaemonRequest{Name: Daemon, Mode: mode, Interface: device, RunDir: s.RunDir,
		ConfigFile: filepath.Join(s.Dir, device+ConfExt), LogFile: filepath.Join(s.Dir, device+".log")}
}

// onDisk lists the devices with a configuration in Dir: what an earlier
// run of this process, or an earlier process, started.
func (s *Stage) onDisk() []string {
	entries, _ := os.ReadDir(s.Dir)
	var out []string
	for _, e := range entries {
		if d, ok := strings.CutSuffix(e.Name(), ConfExt); ok && !e.IsDir() {
			out = append(out, d)
		}
	}
	return out
}

// Apply writes each radio's file and keeps its hostapd running with it; a
// changed file restarts it (hostapd reads its file only at a start). The
// radios that left are stopped and their files removed.
func (s *Stage) Apply(_ context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(res.Radios) == 0 && len(s.onDisk()) == 0 {
		s.applied = &res
		return nil
	}
	if s.Runner == nil {
		return errors.New("Wi-Fi is not available on this node (no privileges)")
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	var errs []error
	want := map[string]bool{}
	for _, r := range res.Radios {
		want[r.Device] = true
		path := filepath.Join(s.Dir, r.Device+ConfExt)
		mode := netops.DaemonEnsure
		changed, err := s.syncVLANFiles(r)
		if err != nil {
			errs = append(errs, fmt.Errorf("wifi %s: %w", r.Device, err))
			continue
		}
		if changed {
			mode = netops.DaemonRestart
		}
		if old, err := os.ReadFile(path); err != nil || string(old) != r.Conf {
			if err := os.WriteFile(path+".tmp", []byte(r.Conf), 0o600); err != nil {
				errs = append(errs, err)
				continue
			}
			if err := os.Rename(path+".tmp", path); err != nil {
				errs = append(errs, err)
				continue
			}
			if err == nil {
				mode = netops.DaemonRestart
			}
		}
		if err := s.Runner.DaemonControl(s.request(r.Device, mode)); err != nil {
			errs = append(errs, fmt.Errorf("wifi %s: %w", r.Device, err))
		}
	}
	gone := s.onDisk()
	sort.Strings(gone)
	for _, d := range gone {
		if want[d] {
			continue
		}
		if err := s.Runner.DaemonControl(s.request(d, netops.DaemonStop)); err != nil {
			errs = append(errs, fmt.Errorf("wifi %s: %w", d, err))
			continue
		}
		_ = os.Remove(filepath.Join(s.Dir, d+ConfExt))
		_, _ = s.syncVLANFiles(Radio{Device: d})
	}
	s.applied = &res
	return errors.Join(errs...)
}

// settle is how long hostapd gets to bring a radio up before the health
// check fails it, and poll how often it looks. hostapd first waits up to
// five seconds for the country's channels (COUNTRY_UPDATE) and only then
// refuses a channel the card may not use, or exits.
var (
	settle = 15 * time.Second
	poll   = 500 * time.Millisecond
)

// sending says whether a device's link is up: hostapd brings it up when
// the radio sends, with or without clients; down before that and after
// hostapd gave up.
func sending(device string) bool {
	b, err := os.ReadFile(filepath.Join("/sys/class/net", device, "operstate"))
	return err == nil && strings.TrimSpace(string(b)) == "up"
}

// Healthy checks that hostapd runs on every radio and the radio sends
// (ADR 0037 W5): a change it cannot bring up rolls back at once.
func (s *Stage) Healthy(ctx context.Context) error {
	s.mu.Lock()
	res := s.applied
	s.mu.Unlock()
	if res == nil || len(res.Radios) == 0 {
		return nil
	}
	up := s.Sending
	if up == nil {
		up = sending
	}
	deadline := time.Now().Add(settle)
	wait := map[string]bool{}
	for _, r := range res.Radios {
		wait[r.Device] = true
	}
	for {
		var errs []error
		for _, r := range res.Radios {
			if !wait[r.Device] {
				continue
			}
			state, err := s.Runner.DaemonStateOf(s.request(r.Device, netops.DaemonStatus))
			switch {
			case err != nil:
				errs = append(errs, err)
			case state != "running":
				errs = append(errs, fmt.Errorf("hostapd on %s is not running (%s); see %s", r.Device, state, filepath.Join(s.Dir, r.Device+".log")))
			case up(r.Device):
				delete(wait, r.Device)
			}
		}
		if len(errs) > 0 {
			return errors.Join(errs...)
		}
		if len(wait) == 0 {
			return nil
		}
		if !time.Now().Before(deadline) {
			for d := range wait {
				errs = append(errs, fmt.Errorf("hostapd on %s runs but the radio does not send after %s (a channel or country the card may not use?); see %s",
					d, settle, filepath.Join(s.Dir, d+".log")))
			}
			return errors.Join(errs...)
		}
		select {
		case <-time.After(poll):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Applied returns what was applied last, or nil.
func (s *Stage) Applied() *Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applied
}

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{model.KindWiFiNetwork, model.KindWiFiRadio, model.KindBridge, model.KindRADIUSClient, model.KindCredential, model.KindWiFiRoaming}
}

// Status is a radio's state for the health view: hostapd's state on the
// device ("running", "stopped", "missing", ...) and whether the radio
// sends. err is the privileged side's.
func (s *Stage) Status(device string) (state string, sends bool, err error) {
	if s.Runner == nil {
		return "", false, errors.New("Wi-Fi is not available on this node (no privileges)")
	}
	state, err = s.Runner.DaemonStateOf(s.request(device, netops.DaemonStatus))
	if err != nil {
		return "", false, err
	}
	up := s.Sending
	if up == nil {
		up = sending
	}
	return state, state == "running" && up(device), nil
}

// permanentMAC is the address of a device's phy: the card's own, which
// hostapd does not change when it gives the networks theirs.
func permanentMAC(device string) string {
	phy, err := os.ReadFile(filepath.Join("/sys/class/net", device, "phy80211", "name"))
	if err != nil {
		return ""
	}
	b, err := os.ReadFile(filepath.Join("/sys/class/ieee80211", strings.TrimSpace(string(phy)), "macaddress"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// syncVLANFiles writes a radio's VLAN files and removes the ones it no
// longer has; it says whether anything changed (hostapd reads them at
// start).
func (s *Stage) syncVLANFiles(r Radio) (bool, error) {
	changed := false
	for name, body := range r.VLANFiles {
		path := filepath.Join(s.Dir, name)
		if old, err := os.ReadFile(path); err == nil && string(old) == body {
			continue
		}
		if err := os.WriteFile(path+".tmp", []byte(body), 0o600); err != nil {
			return changed, err
		}
		if err := os.Rename(path+".tmp", path); err != nil {
			return changed, err
		}
		changed = true
	}
	old, _ := filepath.Glob(filepath.Join(s.Dir, r.Device+"*.vlan"))
	for _, path := range old {
		if _, ok := r.VLANFiles[filepath.Base(path)]; !ok {
			_ = os.Remove(path)
			changed = true
		}
	}
	return changed, nil
}
