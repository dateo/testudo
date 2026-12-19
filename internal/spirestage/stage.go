// Package spirestage runs SPIRE on a node
// (docs/decisions/0052-spire-on-the-appliance.md): while the model's
// spiffe_settings are enabled, the agent on every node and the server on
// the cluster's leader, with the configuration internal/spirerender
// writes. On the leader it also keeps the server's registration entries
// in step with the model (internal/spirectl).
//
// This is the proof of concept's stage (ADR 0051 §9, PR 4): the identity
// authority is the node's own, in files, and SPIRE's server signs its CA
// with it through the disk UpstreamAuthority; the agent attests with an
// x509pop credential that authority issues.
package spirestage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffeid"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/spiffeids"
	"github.com/dateo/testudo/internal/spirectl"
	"github.com/dateo/testudo/internal/spirerender"
)

// The daemons' names for the privileged side (internal/netops/daemons.go).
const (
	ServerDaemon = "spire-server"
	AgentDaemon  = "spire-agent"
)

// Ports. The server listens on the member address; everything else on
// loopback.
const (
	ServerPort        = 8081
	ServerHealthPort  = 18082
	ServerMetricsPort = 18083
	AgentHealthPort   = 18084
	AgentMetricsPort  = 18085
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
	// Leads reports whether this node runs the server: it leads its
	// cluster or has none.
	Leads func() bool
	// ServerAddr is where agents reach the server: the member address;
	// nil is loopback (a node on its own).
	ServerAddr func() netip.Addr
	// RunDir holds the daemons' logs and pid files where they run as
	// children (no units).
	RunDir string
	// CoreSelectors override the engine's workload selectors (tests run
	// it from a test binary); nil is spirectl.CoreSelectors.
	CoreSelectors []spirectl.Selector
	// Now is the clock; nil is time.Now.
	Now func() time.Time

	mu      sync.Mutex
	applied *Result
}

// Result is what the stage runs.
type Result struct {
	Enabled      bool          `json:"enabled"`
	TrustDomain  string        `json:"trust_domain,omitempty"`
	Node         string        `json:"node,omitempty"`
	Server       bool          `json:"server,omitempty"`
	ServerConf   string        `json:"server_conf,omitempty"`
	AgentConf    string        `json:"agent_conf,omitempty"`
	ComponentTTL time.Duration `json:"component_ttl,omitempty"`
}

func (s *Stage) Name() string { return "spire" }

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{model.KindSPIFFESettings, model.KindClusterNode}
}

func (s *Stage) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Settings returns the model's SPIFFE settings, or nil.
func Settings(st *confstore.State) *model.SPIFFESettings {
	for _, e := range st.List(model.KindSPIFFESettings) {
		return e.(*model.SPIFFESettings)
	}
	return nil
}

// TrustDomain is the cluster's trust domain: the settings' name, or
// <the settings' UUID>.testudo.invalid.
func TrustDomain(set *model.SPIFFESettings) (spiffeid.TrustDomain, error) {
	if set.TrustDomain != "" {
		return spiffeids.TrustDomain(set.TrustDomain)
	}
	return spiffeids.DefaultTrustDomain(set.ID)
}

// Render decides whether SPIRE runs here and writes its configuration.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	set := Settings(st)
	if set == nil || !set.Enabled {
		return json.Marshal(Result{})
	}
	var node string
	if s.Locate != nil {
		_, node = s.Locate(st)
	}
	if node == "" {
		return nil, errors.New("SPIFFE needs this machine as a node of the model (Cluster → Nodes)")
	}
	td, err := TrustDomain(set)
	if err != nil {
		return nil, fmt.Errorf("SPIFFE trust domain: %w", err)
	}
	svid, component, ca, agentTTL := set.TTLs()
	server := s.Leads == nil || s.Leads()
	addr := netip.MustParseAddr("127.0.0.1")
	if s.ServerAddr != nil {
		if a := s.ServerAddr(); a.IsValid() {
			addr = a
		}
	}
	core, err := spiffeids.NodeComponent(td, node, spiffeids.Core)
	if err != nil {
		return nil, err
	}
	res := Result{Enabled: true, TrustDomain: td.Name(), Node: node, Server: server, ComponentTTL: component}
	agentConf, err := spirerender.RenderAgent(spirerender.Agent{TrustDomain: td, ServerAddress: addr, ServerPort: ServerPort,
		Delegates: []spiffeid.ID{core}, HealthPort: AgentHealthPort, MetricsPort: AgentMetricsPort})
	if err != nil {
		return nil, err
	}
	res.AgentConf = string(agentConf)
	if server {
		serverConf, err := spirerender.RenderServer(spirerender.Server{TrustDomain: td, BindAddress: addr, BindPort: ServerPort,
			CATTL: ca, SVIDTTL: svid, JWTSVIDTTL: 5 * time.Minute, AgentTTL: agentTTL,
			HealthPort: ServerHealthPort, MetricsPort: ServerMetricsPort})
		if err != nil {
			return nil, err
		}
		res.ServerConf = string(serverConf)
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

func (s *Stage) request(name string, mode netops.DaemonMode) netops.DaemonRequest {
	conf := spirerender.AgentConfig
	if name == ServerDaemon {
		conf = spirerender.ServerConfig
	}
	return netops.DaemonRequest{Name: name, Mode: mode, RunDir: s.RunDir, ConfigFile: conf,
		LogFile: filepath.Join(s.RunDir, name+".log")}
}

// Check is the dry run: the node must have SPIRE.
func (s *Stage) Check(_ context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil || !res.Enabled {
		return err
	}
	if s.Runner == nil {
		return errors.New("SPIFFE is not available on this node (no privileges)")
	}
	for _, d := range []string{AgentDaemon, ServerDaemon} {
		state, err := s.Runner.DaemonStateOf(s.request(d, netops.DaemonStatus))
		if err != nil {
			return err
		}
		if state == "missing" {
			return fmt.Errorf("%s is not installed on this node (the testudo-spire package)", d)
		}
	}
	return nil
}

// Apply writes SPIRE's files and keeps the daemons running with them;
// without SPIFFE it stops them and leaves the files (agents attest again
// with them when it comes back).
func (s *Stage) Apply(ctx context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !res.Enabled {
		if s.applied != nil && s.applied.Enabled || fileExists(spirerender.AgentConfig) {
			if s.Runner == nil {
				return errors.New("SPIFFE is not available on this node (no privileges)")
			}
			for _, d := range []string{AgentDaemon, ServerDaemon} {
				if err := s.Runner.DaemonControl(s.request(d, netops.DaemonStop)); err != nil {
					return fmt.Errorf("%s: %w", d, err)
				}
			}
			// The configuration goes, so that the units do not start
			// on their own (ConditionPathExists).
			_ = os.Remove(spirerender.AgentConfig)
			_ = os.Remove(spirerender.ServerConfig)
		}
		s.applied = &res
		return nil
	}
	if s.Runner == nil {
		return errors.New("SPIFFE is not available on this node (no privileges)")
	}
	td, err := spiffeid.TrustDomainFromString(res.TrustDomain)
	if err != nil {
		return err
	}
	if err := dirs(); err != nil {
		return err
	}
	auth, err := s.authority(td)
	if err != nil {
		return err
	}
	credChanged, err := s.exchange(auth, td, res.Node)
	if err != nil {
		return err
	}
	if res.Server {
		changed, err := writeIfChanged(spirerender.ServerConfig, []byte(res.ServerConf), 0o640)
		if err != nil {
			return err
		}
		if err := s.ensure(ServerDaemon, changed); err != nil {
			return err
		}
		if err := s.reconcile(ctx, td, res); err != nil {
			return err
		}
	} else {
		if err := s.Runner.DaemonControl(s.request(ServerDaemon, netops.DaemonStop)); err != nil {
			return fmt.Errorf("%s: %w", ServerDaemon, err)
		}
		_ = os.Remove(spirerender.ServerConfig)
	}
	changed, err := writeIfChanged(spirerender.AgentConfig, []byte(res.AgentConf), 0o600)
	if err != nil {
		return err
	}
	if err := s.ensure(AgentDaemon, changed || credChanged); err != nil {
		return err
	}
	s.applied = &res
	return nil
}

func (s *Stage) ensure(daemon string, restart bool) error {
	mode := netops.DaemonEnsure
	if restart {
		mode = netops.DaemonRestart
	}
	if err := s.Runner.DaemonControl(s.request(daemon, mode)); err != nil {
		return fmt.Errorf("%s: %w", daemon, err)
	}
	return nil
}

// dirs makes the state directories where the package has not (a node
// without it, the namespace tests). Modes follow packaging/spire/postinst.
func dirs() error {
	for _, d := range []struct {
		path string
		mode os.FileMode
	}{
		{spirerender.StateDir, 0o751}, {spirerender.UpstreamDir, 0o750},
		{spirerender.AgentDataDir, 0o700}, {spirerender.ServerDataDir, 0o700},
	} {
		if err := os.Mkdir(d.path, d.mode); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
	}
	// The sockets' directories: the units make them; where the daemons
	// run as children, nothing else does. Under testudo.service /run is
	// read-only and the units' directories are there already.
	for _, d := range []struct {
		path string
		mode os.FileMode
	}{
		{filepath.Dir(spirerender.ServerSocket), 0o750},
		{filepath.Dir(spirerender.AgentSocket), 0o755},
		{filepath.Dir(spirerender.AgentAdminSocket), 0o700},
	} {
		_ = os.MkdirAll(d.path, d.mode)
	}
	return nil
}

// authority loads this node's identity authority, or makes it, and
// writes the files the disk UpstreamAuthority reads and the agents'
// bundle.
func (s *Stage) authority(td spiffeid.TrustDomain) (*Authority, error) {
	a, err := LoadAuthority(spirerender.UpstreamCert, spirerender.UpstreamKey, td)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) && fileExists(spirerender.UpstreamCert) {
			// Another trust domain: a new one is a new authority
			// (ADR 0054: renaming is a migration).
			_ = os.Rename(spirerender.UpstreamCert, spirerender.UpstreamCert+".old")
			_ = os.Rename(spirerender.UpstreamKey, spirerender.UpstreamKey+".old")
		}
		if a, err = NewAuthority(td, s.now()); err != nil {
			return nil, err
		}
		if err := writeFile(spirerender.UpstreamKey, a.KeyPEM, 0o640); err != nil {
			return nil, err
		}
		if err := writeFile(spirerender.UpstreamCert, a.CertPEM, 0o640); err != nil {
			return nil, err
		}
	}
	if _, err := writeIfChanged(spirerender.UpstreamBundle, a.CertPEM, 0o640); err != nil {
		return nil, err
	}
	if _, err := writeIfChanged(spirerender.AgentBundle, a.CertPEM, 0o600); err != nil {
		return nil, err
	}
	return a, nil
}

// exchange keeps the node's x509pop credential fresh; it reports whether
// it issued a new one.
func (s *Stage) exchange(a *Authority, td spiffeid.TrustDomain, node string) (bool, error) {
	id, err := spiffeids.Exchange(td, spiffeids.ExchangeNode, node)
	if err != nil {
		return false, err
	}
	if cur, err := os.ReadFile(spirerender.AgentCert); err == nil && fileExists(spirerender.AgentKey) && a.ExchangeFresh(cur, id, s.now()) {
		return false, nil
	}
	key, cert, err := a.NewExchange(id, s.now())
	if err != nil {
		return false, err
	}
	if err := writeFile(spirerender.AgentKey, key, 0o600); err != nil {
		return false, err
	}
	return true, writeFile(spirerender.AgentCert, cert, 0o600)
}

// serverWait is how long a server that was just started gets to answer.
var serverWait = 60 * time.Second

// reconcile brings the server's entries in step with the model. The
// server may have just started: it is asked until it answers.
func (s *Stage) reconcile(ctx context.Context, td spiffeid.TrustDomain, res Result) error {
	want, err := spirectl.Build(td, []spirectl.Node{{ID: res.Node}}, res.ComponentTTL, s.CoreSelectors)
	if err != nil {
		return err
	}
	c, err := spirectl.Dial(spirerender.ServerSocket)
	if err != nil {
		return err
	}
	defer c.Close()
	deadline := time.Now().Add(serverWait)
	for {
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		_, err = spirectl.Reconcile(cctx, c, want)
		cancel()
		if err == nil || !time.Now().Before(deadline) {
			return err
		}
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Healthy checks that the daemons run and say they are ready.
func (s *Stage) Healthy(ctx context.Context) error {
	s.mu.Lock()
	res := s.applied
	s.mu.Unlock()
	if res == nil || !res.Enabled {
		return nil
	}
	checks := []struct {
		daemon string
		port   int
	}{{AgentDaemon, AgentHealthPort}}
	if res.Server {
		checks = append(checks, struct {
			daemon string
			port   int
		}{ServerDaemon, ServerHealthPort})
	}
	for _, c := range checks {
		if err := s.ready(ctx, c.daemon, c.port); err != nil {
			return err
		}
	}
	return nil
}

// settle is how long a daemon gets to say it is ready after an apply.
var settle = 60 * time.Second

func (s *Stage) ready(ctx context.Context, daemon string, port int) error {
	url := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) + "/ready"
	deadline := time.Now().Add(settle)
	for {
		state, err := s.Runner.DaemonStateOf(s.request(daemon, netops.DaemonStatus))
		if err != nil {
			return err
		}
		if state != "running" && state != "" {
			return fmt.Errorf("%s is not running (%s)", daemon, state)
		}
		rerr := get(ctx, url)
		if rerr == nil {
			return nil
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("%s runs but is not ready after %s: %v", daemon, settle, rerr)
		}
		select {
		case <-time.After(500 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func get(ctx context.Context, url string) error {
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	return nil
}

// Applied returns what was applied last, or nil.
func (s *Stage) Applied() *Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applied
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// writeFile replaces a file atomically with the mode given (Chmod: the
// engine's umask would narrow it).
func writeFile(path string, b []byte, mode os.FileMode) error {
	if err := os.WriteFile(path+".tmp", b, mode); err != nil {
		return err
	}
	if err := os.Chmod(path+".tmp", mode); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func writeIfChanged(path string, b []byte, mode os.FileMode) (bool, error) {
	if old, err := os.ReadFile(path); err == nil && string(old) == string(b) {
		return false, nil
	}
	return true, writeFile(path, b, mode)
}
