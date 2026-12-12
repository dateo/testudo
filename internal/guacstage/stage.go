// Package guacstage runs guacd for the node's managed remote gateway
// (docs/decisions/0046-managed-guacd.md): on loopback only, through the
// privileged side as testudo-guacd, started while the model has an enabled
// managed gateway for the node and stopped when it has none.
package guacstage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
)

// Daemon is guacd's name for the privileged side, and ConfFile its
// configuration's (internal/netops/daemons.go).
const (
	Daemon   = "guacd"
	ConfFile = "guacd.conf"
)

// ConfDir holds guacd.conf, which guacd reads at its start, and the
// unit's guacd.env, which systemd reads: root's, in guacd's group, so
// that guacd reads its configuration but cannot change it or its own
// listen address (packaging/guacd/postinst). Testudo's state (root
// only) is closed to guacd: a guacd.conf there stops it.
const ConfDir = "/var/lib/testudo-guacd"

// Recordings is where guacd keeps recordings and typescripts, flat, named
// after the grant: its own directory; root's group, setgid, so that
// Testudo reads and prunes them (packaging/guacd/postinst).
const Recordings = ConfDir + "/recordings"

// Runner is the privileged side. *netops.Writer implements it.
type Runner interface {
	DaemonControl(req netops.DaemonRequest) error
	DaemonStateOf(req netops.DaemonRequest) (string, error)
}

// Stage implements confapply.Stage.
type Stage struct {
	Runner Runner
	Locate func(*confstore.State) (siteID, nodeID string)
	// Dir holds guacd.conf and the unit's guacd.env: ConfDir.
	// RunDir holds its pid file where it runs as a child.
	Dir, RunDir string
	// Dial checks guacd answers; nil dials TCP.
	Dial func(ctx context.Context, addr string) error

	mu      sync.Mutex
	applied *Result
}

// Result is what the stage runs: nothing, or guacd for the gateway.
type Result struct {
	Gateway string `json:"gateway,omitempty"`
	Name    string `json:"name,omitempty"`
	Listen  string `json:"listen,omitempty"`
	Conf    string `json:"conf,omitempty"`
}

func (s *Stage) Name() string { return "guacd" }

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind { return []model.Kind{model.KindRemoteGateway} }

// NodeGateway is the narrowest enabled remote gateway that applies to the
// node, as it applies there; nil when it has none.
func NodeGateway(st *confstore.State, site, node string) *model.RemoteGateway {
	rank := map[string]int{"global": 1, "site": 2, "node": 3}
	var best *model.RemoteGateway
	for _, o := range st.List(model.KindRemoteGateway) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			continue
		}
		g := eff.(*model.RemoteGateway)
		if g.Enabled && (best == nil || rank[g.Scope.Level()] > rank[best.Scope.Level()]) {
			best = g
		}
	}
	return best
}

// Render picks the node's gateway: guacd runs for a managed one.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	var site, node string
	if s.Locate != nil {
		site, node = s.Locate(st)
	}
	var res Result
	if g := NodeGateway(st, site, node); g != nil && g.Managed() {
		host, port, err := net.SplitHostPort(g.GuacdAddr())
		if err != nil {
			return nil, fmt.Errorf("remote gateway %s: %w", g.Name, err)
		}
		res = Result{Gateway: g.ID, Name: g.Name, Listen: g.GuacdAddr(),
			Conf: fmt.Sprintf("# Rendered by Testudo for the remote gateway %s.\n[server]\nbind_host = %s\nbind_port = %s\n\n[daemon]\nlog_level = info\n", g.Name, host, port)}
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

func (s *Stage) request(mode netops.DaemonMode, listen string) netops.DaemonRequest {
	req := netops.DaemonRequest{Name: Daemon, Mode: mode, RunDir: s.RunDir,
		ConfigFile: filepath.Join(s.Dir, ConfFile), LogFile: filepath.Join(s.Dir, "guacd.log")}
	if listen != "" {
		req.Options = []string{"listen:" + listen}
	}
	return req
}

// Check is the dry run: the node must have guacd.
func (s *Stage) Check(_ context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil || res.Gateway == "" {
		return err
	}
	if s.Runner == nil {
		return errors.New("remote sessions are not available on this node (no privileges)")
	}
	state, err := s.Runner.DaemonStateOf(s.request(netops.DaemonStatus, ""))
	if err != nil {
		return err
	}
	if state == "missing" {
		return errors.New("guacd is not installed on this node (the testudo-guacd package)")
	}
	return nil
}

// Apply writes guacd.conf and keeps guacd running with it; a changed file
// restarts it. Without a managed gateway guacd stops and the file goes.
func (s *Stage) Apply(_ context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.Dir, ConfFile)
	if res.Gateway == "" {
		if _, err := os.Stat(path); err == nil {
			if s.Runner == nil {
				return errors.New("remote sessions are not available on this node (no privileges)")
			}
			if err := s.Runner.DaemonControl(s.request(netops.DaemonStop, "")); err != nil {
				return fmt.Errorf("guacd: %w", err)
			}
			_ = os.Remove(path)
		}
		s.applied = &res
		return nil
	}
	if s.Runner == nil {
		return errors.New("remote sessions are not available on this node (no privileges)")
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	mode := netops.DaemonEnsure
	if old, err := os.ReadFile(path); err != nil || string(old) != res.Conf {
		// guacd reads it through the directory's group; it holds no
		// secret (an address and a log level). Chmod, as Testudo's umask
		// (0077 under its unit) would leave it root's alone.
		if err := os.WriteFile(path+".tmp", []byte(res.Conf), 0o644); err != nil {
			return err
		}
		if err := os.Chmod(path+".tmp", 0o644); err != nil {
			return err
		}
		if err := os.Rename(path+".tmp", path); err != nil {
			return err
		}
		if err == nil {
			mode = netops.DaemonRestart
		}
	}
	if err := s.Runner.DaemonControl(s.request(mode, res.Listen)); err != nil {
		return fmt.Errorf("guacd: %w", err)
	}
	s.applied = &res
	return nil
}

// settle is how long guacd gets to answer after an apply, and poll how
// often it is asked.
var (
	settle = 10 * time.Second
	poll   = 250 * time.Millisecond
)

func dialTCP(ctx context.Context, addr string) error {
	c, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	return c.Close()
}

// Healthy checks that guacd runs and answers on its address.
func (s *Stage) Healthy(ctx context.Context) error {
	s.mu.Lock()
	res := s.applied
	s.mu.Unlock()
	if res == nil || res.Gateway == "" {
		return nil
	}
	dial := s.Dial
	if dial == nil {
		dial = dialTCP
	}
	deadline := time.Now().Add(settle)
	for {
		state, err := s.Runner.DaemonStateOf(s.request(netops.DaemonStatus, ""))
		switch {
		case err != nil:
			return err
		case state != "running" && state != "":
			return fmt.Errorf("guacd is not running (%s); see %s", state, filepath.Join(s.Dir, "guacd.log"))
		}
		derr := dial(ctx, res.Listen)
		if derr == nil {
			return nil
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("guacd runs but does not answer on %s after %s: %v", res.Listen, settle, derr)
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

// Status is guacd's state for the health view: "" when no managed gateway
// applies, else the daemon's ("running", "stopped", "missing") and whether
// it answers.
func (s *Stage) Status(ctx context.Context) (gateway, state string, answers bool, err error) {
	res := s.Applied()
	if res == nil || res.Gateway == "" {
		return "", "", false, nil
	}
	if s.Runner == nil {
		return res.Name, "", false, errors.New("remote sessions are not available on this node (no privileges)")
	}
	state, err = s.Runner.DaemonStateOf(s.request(netops.DaemonStatus, ""))
	if err != nil {
		return res.Name, "", false, err
	}
	dial := s.Dial
	if dial == nil {
		dial = dialTCP
	}
	return res.Name, state, state == "running" && dial(ctx, res.Listen) == nil, nil
}
