package netops

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

// The managed proxy (Traefik) is a child of the privileged side: it has to
// bind listener ports, and it must not die when the engine restarts a
// request. Four requests exist: make sure it runs, restart it, stop it, and
// say whether it runs.

const (
	// OpProxyControl starts, restarts or stops the proxy (Op.Proxy).
	OpProxyControl OpKind = "proxy_control"
	// OpQueryProxyStatus reports "running", "stopped" or "missing".
	OpQueryProxyStatus OpKind = "proxy_status"
)

// ProxyMode selects what happens to the proxy process.
type ProxyMode string

const (
	ProxyEnsure  ProxyMode = "ensure"  // start it unless it runs
	ProxyRestart ProxyMode = "restart" // stop and start: the static configuration changed
	ProxyStop    ProxyMode = "stop"
	ProxyStatus  ProxyMode = "status"
)

// ProxyRequest is one job for the proxy supervisor.
type ProxyRequest struct {
	Mode ProxyMode `json:"mode"`
	// ConfigFile is the static configuration, an absolute path.
	ConfigFile string `json:"config_file,omitempty"`
	// LogFile receives the proxy's own output.
	LogFile string `json:"log_file,omitempty"`
	// SetEnv replaces the proxy's environment file (ProxyEnvFile beside
	// the configuration) with Env: the credentials of DNS-01 providers
	// (ADR 0035, DD6). It is written 0600 here, read when the proxy
	// starts, and never logged or audited (only the names are).
	SetEnv bool              `json:"set_env,omitempty"`
	Env    map[string]string `json:"env,omitempty"`
}

// ProxyEnvFile is the proxy's environment file, beside its configuration.
const ProxyEnvFile = "traefik.env"

// RedactedProxy is a proxy request as the audit log keeps it: the names
// of the environment, not its values.
func RedactedProxy(r ProxyRequest) map[string]any {
	names := make([]string, 0, len(r.Env))
	for k := range r.Env {
		names = append(names, k)
	}
	sort.Strings(names)
	return map[string]any{"mode": r.Mode, "config_file": r.ConfigFile, "set_env": r.SetEnv, "env": names}
}

// writeProxyEnv replaces the environment file: KEY=value lines, 0600; no
// variable at all removes it.
func writeProxyEnv(configFile string, env map[string]string) error {
	path := filepath.Join(filepath.Dir(configFile), ProxyEnvFile)
	if len(env) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	keys := make([]string, 0, len(env))
	for k, v := range env {
		if !proxyEnvName.MatchString(k) || strings.ContainsAny(v, "\n\r\x00") {
			return fmt.Errorf("proxy environment: %q is not a variable this file can hold", k)
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k + "=" + env[k] + "\n")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

var proxyEnvName = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

// readProxyEnv is the environment file's variables, for the proxy's start.
func readProxyEnv(configFile string) []string {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(configFile), ProxyEnvFile))
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if k, _, ok := strings.Cut(l, "="); ok && proxyEnvName.MatchString(k) {
			out = append(out, l)
		}
	}
	return out
}

// ProxyWrapper, when set, is put in front of the proxy's command line. The
// daemon sets it to a re-execution of itself that sheds every capability
// the proxy has no use for before it becomes the proxy.
var ProxyWrapper []string

// proxyPaths: the package's binary first (testudo-traefik, the tested
// version, in the appliance image: issue #184), then one an operator put
// in by hand on a host without the package.
var proxyPaths = []string{"/usr/bin/traefik", "/usr/local/bin/traefik"}

func proxyBinary() (string, error) {
	for _, p := range proxyPaths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return exec.LookPath("traefik")
}

type proxySupervisor struct {
	mu   sync.Mutex
	cmd  *exec.Cmd
	done chan struct{}
}

var proxySup proxySupervisor

func (s *proxySupervisor) running() bool {
	if s.cmd == nil {
		return false
	}
	select {
	case <-s.done:
		return false
	default:
		return true
	}
}

func (s *proxySupervisor) stop() {
	if !s.running() {
		s.cmd = nil
		return
	}
	_ = s.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-s.done:
	case <-time.After(10 * time.Second):
		_ = s.cmd.Process.Kill()
		<-s.done
	}
	s.cmd = nil
}

func (s *proxySupervisor) start(req ProxyRequest) error {
	bin, err := proxyBinary()
	if err != nil {
		return errors.New("the proxy (traefik) is not installed")
	}
	if !filepath.IsAbs(req.ConfigFile) || filepath.Base(req.ConfigFile) != "traefik.yml" {
		return errors.New("bad proxy configuration path")
	}
	args := append(append([]string{}, ProxyWrapper...), bin, "--configFile="+req.ConfigFile)
	cmd := exec.Command(args[0], args[1:]...)
	if env := readProxyEnv(req.ConfigFile); len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	if req.LogFile != "" && filepath.IsAbs(req.LogFile) {
		if f, err := os.OpenFile(req.LogFile, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600); err == nil {
			cmd.Stdout, cmd.Stderr = f, f
			defer f.Close()
		}
	}
	// The proxy goes down with its supervisor.
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start the proxy: %w", err)
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	s.cmd, s.done = cmd, done
	// A proxy that cannot bind its ports or read its configuration exits at
	// once; say so instead of reporting a start.
	select {
	case <-done:
		s.cmd = nil
		return errors.New("the proxy exited right after starting; see its log")
	case <-time.After(300 * time.Millisecond):
		return nil
	}
}

// RunProxy executes one request against this process's proxy supervisor.
func RunProxy(req ProxyRequest) NftResult {
	s := &proxySup
	s.mu.Lock()
	defer s.mu.Unlock()
	var err error
	if req.SetEnv && req.Mode != ProxyStatus && req.ConfigFile != "" {
		if !filepath.IsAbs(req.ConfigFile) || filepath.Base(req.ConfigFile) != "traefik.yml" {
			return NftResult{Error: "bad proxy configuration path"}
		}
		if err := writeProxyEnv(req.ConfigFile, req.Env); err != nil {
			return NftResult{Error: err.Error()}
		}
	}
	switch req.Mode {
	case ProxyStatus:
		if _, berr := proxyBinary(); berr != nil {
			return NftResult{Output: "missing"}
		}
		if s.running() {
			return NftResult{Output: "running"}
		}
		return NftResult{Output: "stopped"}
	case ProxyEnsure:
		if !s.running() {
			err = s.start(req)
		}
	case ProxyRestart:
		s.stop()
		err = s.start(req)
	case ProxyStop:
		s.stop()
	default:
		err = fmt.Errorf("unknown proxy mode %q", req.Mode)
	}
	if err != nil {
		return NftResult{Error: err.Error()}
	}
	return NftResult{Output: "ok"}
}

var (
	proxyRunnerMu sync.RWMutex
	proxyRunner   func(ProxyRequest) NftResult
)

// SetProxyRunner routes every proxy request of this process through fn.
func SetProxyRunner(fn func(ProxyRequest) NftResult) {
	proxyRunnerMu.Lock()
	proxyRunner = fn
	proxyRunnerMu.Unlock()
}

func runProxy(req ProxyRequest) (string, error) {
	proxyRunnerMu.RLock()
	fn := proxyRunner
	proxyRunnerMu.RUnlock()
	if fn == nil {
		fn = RunProxy
	}
	res := fn(req)
	if res.Error != "" {
		return "", errors.New("proxy: " + res.Error)
	}
	return res.Output, nil
}

// ProxyControl starts, restarts or stops the proxy. It is a mutation.
func (w *Writer) ProxyControl(mode ProxyMode, configFile, logFile string) error {
	if !w.AllowWrites {
		return fmt.Errorf("proxy control: writes are disabled")
	}
	return w.mutate(Op{Kind: OpProxyControl, Proxy: &ProxyRequest{Mode: mode, ConfigFile: configFile, LogFile: logFile}})
}

// ProxyControlEnv is ProxyControl that also replaces the proxy's
// environment file with env first. It is a mutation.
func (w *Writer) ProxyControlEnv(mode ProxyMode, configFile, logFile string, env map[string]string) error {
	if !w.AllowWrites {
		return fmt.Errorf("proxy control: writes are disabled")
	}
	if env == nil {
		env = map[string]string{}
	}
	return w.mutate(Op{Kind: OpProxyControl, Proxy: &ProxyRequest{Mode: mode, ConfigFile: configFile, LogFile: logFile, SetEnv: true, Env: env}})
}

// ProxyState reports "running", "stopped" or "missing" (not installed).
func (w *Writer) ProxyState() (string, error) {
	var out string
	err := w.queryInto(Op{Kind: OpQueryProxyStatus}, &out)
	return out, err
}
