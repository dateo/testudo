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

	mu      sync.Mutex
	applied *Result
}

func (s *Stage) Name() string { return "wifi" }

func (s *Stage) options(st *confstore.State) Options {
	o := Options{}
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

var secretLine = regexp.MustCompile(`(?m)^(wpa_passphrase|wpa_psk|sae_password)=.*$`)

// Redact hides the passphrases where an artifact is shown (the plan).
func (s *Stage) Redact(raw []byte) []byte {
	res, err := decode(raw)
	if err != nil {
		return nil
	}
	for i := range res.Radios {
		res.Radios[i].Conf = secretLine.ReplaceAllString(res.Radios[i].Conf, "${1}="+model.SecretMask)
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
	}
	s.applied = &res
	return errors.Join(errs...)
}

// settle is how long hostapd gets to bring a radio up before the health
// check; it exits when the driver refuses the channel or the country.
var settle = 2 * time.Second

// Healthy checks that hostapd stayed up on every radio.
func (s *Stage) Healthy(ctx context.Context) error {
	s.mu.Lock()
	res := s.applied
	s.mu.Unlock()
	if res == nil || len(res.Radios) == 0 {
		return nil
	}
	select {
	case <-time.After(settle):
	case <-ctx.Done():
		return ctx.Err()
	}
	var errs []error
	for _, r := range res.Radios {
		state, err := s.Runner.DaemonStateOf(s.request(r.Device, netops.DaemonStatus))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if state != "running" {
			errs = append(errs, fmt.Errorf("hostapd on %s is not running (%s); see %s", r.Device, state, filepath.Join(s.Dir, r.Device+".log")))
		}
	}
	return errors.Join(errs...)
}

// Applied returns what was applied last, or nil.
func (s *Stage) Applied() *Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applied
}

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{model.KindWiFiNetwork, model.KindWiFiRadio}
}
