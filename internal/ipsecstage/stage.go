// Package ipsecstage applies the model's IPsec tunnels: strongSwan's charon
// runs as a managed daemon, and the tunnels are loaded into it over its
// control socket (vici) by the privileged side. Each tunnel is route-based:
// an XFRM device of its own (made by the interface stage) carries its
// traffic, so zones, rules and routes treat it like any interface.
package ipsecstage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
)

// Defaults: AEAD and elliptic curves first, a widely supported fallback
// after.
var (
	DefaultIKE = []string{"aes256gcm16-prfsha384-ecp384", "aes256-sha256-modp2048"}
	DefaultESP = []string{"aes256gcm16-ecp384", "aes256-sha256-modp2048"}
)

// Runner is the privileged side. *netops.Writer implements it.
type Runner interface {
	DaemonControl(req netops.DaemonRequest) error
	DaemonState(name, runDir string) (string, error)
	SyncIPsec(spec netops.IPsecSpec) error
	IPsecStatus(socket string) ([]netops.IPsecSA, error)
}

// Stage implements confapply.Stage.
type Stage struct {
	// Runner may be nil on a node without network privileges; then only a
	// model without tunnels applies.
	Runner Runner
	Locate func(*confstore.State) (siteID, nodeID string)
	// Dir holds strongswan.conf and charon's log; RunDir its control
	// socket.
	Dir, RunDir string
	// Wait is how long Apply waits for charon's socket; 0 means 15s.
	Wait time.Duration

	mu      sync.Mutex
	running bool
	applied []netops.IPsecConn
}

func (s *Stage) Name() string { return "ipsec" }

type artifact struct {
	Conns []netops.IPsecConn `json:"conns"`
}

func or(v []string, def []string) []string {
	if len(v) == 0 {
		return append([]string(nil), def...)
	}
	return append([]string(nil), v...)
}

// Render lists the node's tunnels as charon connections.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	var site, node string
	if s.Locate != nil {
		site, node = s.Locate(st)
	}
	var conns []netops.IPsecConn
	var errs []error
	ids, devs := map[int]string{}, map[string]string{}
	for _, o := range st.List(model.KindIPsecTunnel) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		t := eff.(*model.IPsecTunnel)
		if !t.Enabled {
			continue
		}
		if other, ok := ids[t.InterfaceID]; ok {
			errs = append(errs, fmt.Errorf("ipsec tunnels %s and %s have the same interface id %d", other, t.Name, t.InterfaceID))
		}
		if other, ok := devs[t.Device]; ok {
			errs = append(errs, fmt.Errorf("ipsec tunnels %s and %s use the same device %s", other, t.Name, t.Device))
		}
		ids[t.InterfaceID], devs[t.Device] = t.Name, t.Name
		c := netops.IPsecConn{Name: t.Name, LocalID: t.LocalID, RemoteID: t.RemoteID, PSK: t.PSK,
			Proposals: or(t.IKEProposals, DefaultIKE), ESPProposals: or(t.ESPProposals, DefaultESP),
			LocalTS: or(t.LocalNetworks, []string{"0.0.0.0/0", "::/0"}), RemoteTS: or(t.RemoteNetworks, nil),
			IfID: uint32(t.InterfaceID), StartAction: t.StartAction, DPDDelay: t.DPDDelay}
		if t.LocalAddress != "" {
			c.LocalAddrs = []string{t.LocalAddress}
		}
		c.RemoteAddrs = []string{"%any"}
		if t.RemoteAddress != "" {
			c.RemoteAddrs = []string{t.RemoteAddress}
			if c.RemoteID == "" {
				// The peer authenticates as its address unless the model
				// says otherwise; the key is found by that identity.
				c.RemoteID = t.RemoteAddress
			}
		} else if c.StartAction == "" {
			c.StartAction = "none" // only answers; there is nobody to call
		}
		if c.DPDDelay == "" {
			c.DPDDelay = "30s"
		}
		conns = append(conns, c)
	}
	sort.Slice(conns, func(i, j int) bool { return conns[i].Name < conns[j].Name })
	if err := (netops.IPsecSpec{Socket: s.socket(), Conns: conns}).Validate(); err != nil {
		errs = append(errs, err)
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return json.MarshalIndent(artifact{Conns: conns}, "", " ")
}

func decode(raw []byte) (artifact, error) {
	var a artifact
	err := json.Unmarshal(raw, &a)
	return a, err
}

// Redact hides the pre-shared keys where an artifact is shown.
func (s *Stage) Redact(raw []byte) []byte {
	a, err := decode(raw)
	if err != nil {
		return nil
	}
	for i := range a.Conns {
		a.Conns[i].PSK = model.SecretMask
	}
	out, _ := json.MarshalIndent(a, "", " ")
	return out
}

func (s *Stage) socket() string   { return filepath.Join(s.RunDir, "charon.vici") }
func (s *Stage) confPath() string { return filepath.Join(s.Dir, "strongswan.conf") }

// Conf is charon's strongswan.conf: the distribution's plugins, its
// control socket where Testudo finds it, no routes of its own (the
// tunnels are route-based) and its log in Dir.
func (s *Stage) Conf() string {
	return fmt.Sprintf(`# Written by Testudo; changes are overwritten.
include /etc/strongswan.d/*.conf
charon {
	load_modular = yes
	install_routes = no
	install_virtual_ip = no
	plugins {
		include /etc/strongswan.d/charon/*.conf
		vici {
			load = yes
			socket = unix://%s
		}
		stroke {
			load = no
		}
	}
	filelog {
		testudo {
			path = %s
			time_format = %%Y-%%m-%%dT%%H:%%M:%%S
			default = 1
		}
		stderr {
			default = 1
		}
	}
}
`, s.socket(), filepath.Join(s.Dir, "charon.log"))
}

// Check makes sure charon is installed when there are tunnels.
func (s *Stage) Check(_ context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil || len(a.Conns) == 0 {
		return err
	}
	if s.Runner == nil {
		return errors.New("IPsec is not available on this node (no network privileges)")
	}
	if st, err := s.Runner.DaemonState("charon", s.RunDir); err != nil || st == "missing" {
		return fmt.Errorf("IPsec needs strongSwan's charon, which is not installed (%v)", err)
	}
	return nil
}

func (s *Stage) request(mode netops.DaemonMode) netops.DaemonRequest {
	return netops.DaemonRequest{Name: "charon", Mode: mode, ConfigFile: s.confPath(), RunDir: s.RunDir,
		LogFile: filepath.Join(s.Dir, "charon.out")}
}

// Apply runs charon while there are tunnels and loads them into it.
func (s *Stage) Apply(_ context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(a.Conns) == 0 {
		// No tunnels: charon's Testudo connections are unloaded where it
		// answers, and it is stopped whenever it runs or this stage started
		// it. A charon that never opened its socket (it did not start, or
		// keeps failing to) has nothing loaded, so the unload may fail;
		// the stop must not, or the rollback of the change that brought
		// the first tunnel would leave it restarting.
		if s.Runner != nil {
			st, _ := s.Runner.DaemonState("charon", s.RunDir)
			if st == "running" {
				_ = s.Runner.SyncIPsec(netops.IPsecSpec{Socket: s.socket()})
			}
			if st == "running" || s.running {
				if err := s.Runner.DaemonControl(s.request(netops.DaemonStop)); err != nil {
					return err
				}
			}
		}
		s.running, s.applied = false, nil
		return nil
	}
	if s.Runner == nil {
		return errors.New("IPsec is not available on this node (no network privileges)")
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	conf := s.Conf()
	mode := netops.DaemonEnsure
	if old, err := os.ReadFile(s.confPath()); err == nil && string(old) != conf {
		mode = netops.DaemonRestart
	}
	if err := os.WriteFile(s.confPath(), []byte(conf), 0o644); err != nil {
		return err
	}
	if err := s.Runner.DaemonControl(s.request(mode)); err != nil {
		return err
	}
	s.running = true
	if err := s.sync(a.Conns); err != nil {
		return err
	}
	s.applied = a.Conns
	return nil
}

// sync loads conns into charon, which opens its socket a moment after it
// starts.
func (s *Stage) sync(conns []netops.IPsecConn) error {
	spec := netops.IPsecSpec{Socket: s.socket(), Conns: conns}
	wait := s.Wait
	if wait == 0 {
		wait = 15 * time.Second
	}
	deadline := time.Now().Add(wait)
	for {
		err := s.Runner.SyncIPsec(spec)
		if err == nil || time.Now().After(deadline) || !strings.Contains(err.Error(), "control socket") {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// Reconcile loads the applied tunnels again into a charon that lost them:
// systemd starts a charon that failed again (testudo-ipsec.service), and
// the new one has nothing loaded until the next change of the model. It
// only reads while charon holds every tunnel, and reports whether it
// loaded them.
func (s *Stage) Reconcile() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.applied) == 0 || s.Runner == nil {
		return false, nil
	}
	loaded := map[string]bool{}
	if sas, err := s.Runner.IPsecStatus(s.socket()); err == nil {
		for _, sa := range sas {
			loaded[sa.Name] = true
		}
	}
	complete := true
	for _, c := range s.applied {
		complete = complete && loaded[c.Name]
	}
	if complete {
		return false, nil
	}
	if err := s.Runner.DaemonControl(s.request(netops.DaemonEnsure)); err != nil {
		return false, err
	}
	if err := s.sync(s.applied); err != nil {
		return false, err
	}
	return true, nil
}

// Healthy reports whether charon runs while there are tunnels. A tunnel
// that is not up yet is no failure: the peer may be away.
func (s *Stage) Healthy(context.Context) error {
	s.mu.Lock()
	n := len(s.applied)
	s.mu.Unlock()
	if n == 0 {
		return nil
	}
	if st, err := s.Runner.DaemonState("charon", s.RunDir); err != nil || st != "running" {
		return fmt.Errorf("charon is not running (%s%v)", st, err)
	}
	return nil
}

// Status reports the tunnels' security associations.
func (s *Stage) Status() ([]netops.IPsecSA, error) {
	s.mu.Lock()
	n := len(s.applied)
	s.mu.Unlock()
	if n == 0 || s.Runner == nil {
		return nil, nil
	}
	return s.Runner.IPsecStatus(s.socket())
}

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{
		model.KindIPsecTunnel,
	}
}
