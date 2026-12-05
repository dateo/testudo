// Package svcstage applies the node's network services: it writes what
// internal/svcrender produces, checks it with each daemon's own checker,
// and keeps Kea, Unbound, chronyd and radvd running through the
// privileged side. It also reads the leases and keeps the names of DHCP
// clients in the resolver (names.go).
package svcstage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/svcrender"
)

// Runner is the privileged side. *netops.Writer implements it.
type Runner interface {
	DaemonControl(req netops.DaemonRequest) error
	DaemonState(name, runDir string) (string, error)
}

// Stage implements confapply.Stage.
type Stage struct {
	Runner Runner
	Locate func(*confstore.State) (siteID, nodeID string)
	// Dir holds leases and logs (root only). RunDir holds the
	// configuration, which daemons that drop privileges read again on a
	// reload, pid files and control sockets.
	Dir, RunDir, HooksDir string
	// Blocked returns the domains the intelligence records list in the
	// categories, for the resolver's filtering; nil blocks nothing.
	Blocked func(categories []string, minConfidence int) []string
	// DNSTap is the socket the resolver writes its answers to (dnstap,
	// internal/dnstap); empty: none.
	DNSTap string
	// System returns the name and time servers the operating system uses,
	// which DHCP hands out where the node settings say "global".
	System func() (dns, ntp []string)

	mu      sync.Mutex
	applied *svcrender.Result
}

func (s *Stage) Name() string { return "services" }

func (s *Stage) options(st *confstore.State) svcrender.Options {
	o := svcrender.Options{Dir: s.Dir, RunDir: s.RunDir, HooksDir: s.HooksDir, DNSTap: s.DNSTap}
	if s.Locate != nil {
		o.SiteID, o.NodeID = s.Locate(st)
	}
	if s.System != nil {
		o.SystemDNS, o.SystemNTP = s.System()
	}
	return o
}

// Redact hides the SNMP users' passwords where an artifact is shown (the
// plan): in every file with secrets, a createUser line keeps the user and
// the algorithms and loses the passwords.
func (s *Stage) Redact(raw []byte) []byte {
	res, err := decode(raw)
	if err != nil {
		return nil
	}
	for name, conf := range res.Files {
		if !svcrender.Private[name] {
			continue
		}
		lines := strings.Split(conf, "\n")
		for i, l := range lines {
			if f := strings.Fields(l); len(f) >= 4 && f[0] == "createUser" {
				lines[i] = strings.Join([]string{f[0], f[1], f[2], `"` + model.SecretMask + `"`, "AES", `"` + model.SecretMask + `"`}, " ")
			}
		}
		res.Files[name] = strings.Join(lines, "\n")
	}
	out, _ := json.MarshalIndent(res, "", " ")
	return out
}

// Render builds the node's services.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	res, err := svcrender.Render(st, s.options(st))
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(res, "", " ")
}

func decode(raw []byte) (svcrender.Result, error) {
	var r svcrender.Result
	err := json.Unmarshal(raw, &r)
	return r, err
}

// checkers run each daemon's own configuration check on a file.
var checkers = map[string]func(file string) *exec.Cmd{
	svcrender.DaemonKea4:    func(f string) *exec.Cmd { return exec.Command("kea-dhcp4", "-t", f) },
	svcrender.DaemonKea6:    func(f string) *exec.Cmd { return exec.Command("kea-dhcp6", "-t", f) },
	svcrender.DaemonUnbound: func(f string) *exec.Cmd { return exec.Command("unbound-checkconf", f) },
	svcrender.DaemonRadvd:   func(f string) *exec.Cmd { return exec.Command("radvd", "-c", "-C", f) },
	svcrender.DaemonChrony:  func(f string) *exec.Cmd { return exec.Command("chronyd", "-p", "-f", f) },
	svcrender.DaemonRelay:   func(f string) *exec.Cmd { return exec.Command("dnsmasq", "--test", "--conf-file="+f) },
}

// forCheck adapts a configuration for its check alone. Kea refuses a
// subnet on an interface the system does not have, and in a dry run the
// interfaces of the same change (a VLAN and its scope) do not exist yet:
// the interface stage makes them before this one starts. The check copy
// leaves those bindings out; everything else is checked as it is.
var forCheck = map[string]func(conf []byte, exists func(string) bool) []byte{
	svcrender.DaemonKea4: keaWithoutMissing,
	svcrender.DaemonKea6: keaWithoutMissing,
}

func deviceExists(name string) bool {
	_, err := net.InterfaceByName(name)
	return err == nil
}

// keaWithoutMissing drops the subnets' and interfaces-config's references
// to devices that do not exist.
func keaWithoutMissing(conf []byte, exists func(string) bool) []byte {
	var doc map[string]map[string]any
	if json.Unmarshal(conf, &doc) != nil {
		return conf
	}
	for _, root := range doc {
		if ic, ok := root["interfaces-config"].(map[string]any); ok {
			if list, ok := ic["interfaces"].([]any); ok {
				kept := []any{}
				for _, i := range list {
					if n, _ := i.(string); n == "*" || exists(strings.SplitN(n, "/", 2)[0]) {
						kept = append(kept, i)
					}
				}
				ic["interfaces"] = kept
			}
		}
		for _, key := range []string{"subnet4", "subnet6"} {
			subnets, _ := root[key].([]any)
			for _, sn := range subnets {
				if m, ok := sn.(map[string]any); ok {
					if n, _ := m["interface"].(string); n != "" && !exists(n) {
						delete(m, "interface")
					}
				}
			}
		}
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return conf
	}
	return out
}

// Check makes sure every daemon is installed and accepts its configuration,
// and that no other program sets the clock when chronyd is to.
func (s *Stage) Check(ctx context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil || !res.Enabled() {
		return err
	}
	if s.Runner == nil {
		return errors.New("network services are not available on this node (no privileges)")
	}
	// The check runs in the run directory, not /tmp: AppArmor lets the
	// distributions' confined daemons read there (packaging/apparmor).
	base := s.RunDir
	if base == "" {
		base = os.TempDir()
	}
	if err := os.MkdirAll(base, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(base, "check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	// Unbound's check opens the include file and the filtering's zone.
	if err := s.ensureLeaseNames(); err != nil {
		return err
	}
	if res.Block != nil {
		if _, err := os.Stat(filepath.Join(s.RunDir, svcrender.Blocklist)); err != nil {
			if _, err := s.writeBlocklist(res.Block); err != nil {
				return err
			}
		}
	}
	for _, d := range res.Daemons {
		state, err := s.Runner.DaemonState(d, s.RunDir)
		if err != nil {
			return err
		}
		if state == "missing" {
			return fmt.Errorf("%s is not installed on this node", d)
		}
		check, ok := checkers[d]
		if !ok {
			continue // snmpd has no dry run; a refused file shows when it starts
		}
		file := filepath.Join(tmp, svcrender.ConfOf[d])
		content := []byte(res.Files[svcrender.ConfOf[d]])
		if prep, ok := forCheck[d]; ok {
			content = prep(content, deviceExists)
		}
		if err := writeFile(file, content, fileMode(svcrender.ConfOf[d])); err != nil {
			return err
		}
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		cmd := check(file)
		cmd = exec.CommandContext(cctx, cmd.Path, cmd.Args[1:]...)
		if d == svcrender.DaemonKea4 || d == svcrender.DaemonKea6 {
			// The check holds the paths to the rules the server does
			// (Kea 2.6.3 and later): with the server's environment.
			cmd.Env = append(os.Environ(), netops.KeaEnv(netops.DaemonRequest{RunDir: s.RunDir, DataDir: s.Dir})...)
		}
		out, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			return fmt.Errorf("%s refuses its configuration: %s", d, firstLines(string(out), 6))
		}
	}
	if contains(res.Daemons, svcrender.DaemonChrony) && !res.ServeOnly {
		if other := clockDaemons(filepath.Join(s.RunDir, "chronyd.pid")); len(other) > 0 {
			return fmt.Errorf("%s sets the clock already; stop it (for example: systemctl disable --now chrony systemd-timesyncd) or let the NTP service leave the clock alone",
				strings.Join(other, ", "))
		}
	}
	return nil
}

func firstLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// clockDaemons lists other processes that discipline the clock, apart
// from the chronyd whose pid file is ownPid.
func clockDaemons(ownPid string) []string {
	own := 0
	if b, err := os.ReadFile(ownPid); err == nil {
		own, _ = strconv.Atoi(strings.TrimSpace(string(b)))
	}
	names := map[string]bool{"chronyd": true, "ntpd": true, "systemd-timesyn": true, "openntpd": true, "ntpsec": true}
	entries, _ := os.ReadDir("/proc")
	var out []string
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == own {
			continue
		}
		comm, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
		if err != nil {
			continue
		}
		if c := strings.TrimSpace(string(comm)); names[c] {
			out = append(out, fmt.Sprintf("%s (pid %d)", c, pid))
		}
	}
	sort.Strings(out)
	return out
}

func (s *Stage) ensureLeaseNames() error {
	if err := os.MkdirAll(s.RunDir, 0o755); err != nil {
		return err
	}
	if err := os.Chmod(s.RunDir, 0o755); err != nil {
		return err
	}
	// Kea's control sockets: a directory of their own, 0750, as Kea
	// asks of it (svcrender.KeaSocketDir).
	kea := filepath.Join(s.RunDir, svcrender.KeaSocketDir)
	if err := os.MkdirAll(kea, 0o750); err != nil {
		return err
	}
	if err := os.Chmod(kea, 0o750); err != nil {
		return err
	}
	p := filepath.Join(s.RunDir, svcrender.LeaseNames)
	if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
		return writeFile(p, nil, 0o644)
	}
	return nil
}

func (s *Stage) req(name string, mode netops.DaemonMode, res svcrender.Result) netops.DaemonRequest {
	r := netops.DaemonRequest{Name: name, Mode: mode, ConfigFile: filepath.Join(s.RunDir, svcrender.ConfOf[name]),
		RunDir: s.RunDir, LogFile: filepath.Join(s.Dir, name+".log")}
	if name == svcrender.DaemonKea4 || name == svcrender.DaemonKea6 {
		r.DataDir = s.Dir
	}
	if name == svcrender.DaemonChrony && res.ServeOnly {
		r.Options = []string{"serve-only"}
	}
	return r
}

// hups lists the daemons that read their configuration again on SIGHUP;
// the others restart on a change.
var hups = map[string]bool{svcrender.DaemonKea4: true, svcrender.DaemonKea6: true, svcrender.DaemonUnbound: true, svcrender.DaemonRadvd: true}

// Apply writes the files and makes the daemons run with them.
func (s *Stage) Apply(_ context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.applied
	if !res.Enabled() {
		if s.Runner != nil {
			for i := len(svcrender.AllDaemons) - 1; i >= 0; i-- {
				d := svcrender.AllDaemons[i]
				err := s.Runner.DaemonControl(netops.DaemonRequest{Name: d, Mode: netops.DaemonStop, RunDir: s.RunDir})
				if errors.Is(err, netops.ErrWritesDisabled) {
					// Nothing to run, and no say over the daemons: a node
					// with writes turned off still takes the rest of the
					// model.
					break
				}
				if err != nil {
					return err
				}
				_ = os.Remove(filepath.Join(s.RunDir, svcrender.ConfOf[d]))
			}
		}
		s.applied = &res
		return nil
	}
	if s.Runner == nil {
		return errors.New("network services are not available on this node (no privileges)")
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	if err := s.ensureLeaseNames(); err != nil {
		return err
	}
	changed := map[string]bool{}
	// before holds a changed file's earlier content.
	before := map[string]string{}
	for name, body := range res.Files {
		path := filepath.Join(s.RunDir, name)
		old, err := os.ReadFile(path)
		if err == nil && string(old) == body {
			continue
		}
		changed[name] = true
		before[name] = string(old)
		if err := writeFile(path+".tmp", []byte(body), fileMode(name)); err != nil {
			return err
		}
		if err := os.Rename(path+".tmp", path); err != nil {
			return err
		}
	}
	zone := false
	if res.Block != nil {
		if zone, err = s.writeBlocklist(res.Block); err != nil {
			return err
		}
	}
	// Stop what is no longer wanted, last started first.
	for i := len(svcrender.AllDaemons) - 1; i >= 0; i-- {
		d := svcrender.AllDaemons[i]
		if contains(res.Daemons, d) {
			continue
		}
		if err := s.Runner.DaemonControl(netops.DaemonRequest{Name: d, Mode: netops.DaemonStop, RunDir: s.RunDir}); err != nil {
			return err
		}
		_ = os.Remove(filepath.Join(s.RunDir, svcrender.ConfOf[d]))
	}
	for _, d := range res.Daemons {
		mode := netops.DaemonEnsure
		switch {
		case d == svcrender.DaemonChrony && prev != nil && prev.ServeOnly != res.ServeOnly:
			mode = netops.DaemonRestart
		case d == svcrender.DaemonUnbound && changed[svcrender.ConfOf[d]] &&
			listensChanged(before[svcrender.ConfOf[d]], res.Files[svcrender.ConfOf[d]]):
			// unbound binds its addresses only at a start: reloaded with a
			// new one, its access list names an address it never opened
			// and it exits ("cannot update ACL on non-configured
			// interface").
			mode = netops.DaemonRestart
		case isKea(d) && changed[svcrender.ConfOf[d]] &&
			keaIfacesChanged(before[svcrender.ConfOf[d]], res.Files[svcrender.ConfOf[d]]):
			// Kea looks for its interfaces only at a start: reloaded with
			// one it has not seen (a bridge made in the same change), it
			// refuses the whole configuration ("not present in the
			// system") and keeps serving the old one.
			mode = netops.DaemonRestart
		case changed[svcrender.ConfOf[d]] && hups[d]:
			mode = netops.DaemonReload
		case changed[svcrender.ConfOf[d]]:
			mode = netops.DaemonRestart
		}
		if err := s.Runner.DaemonControl(s.req(d, mode, res)); err != nil {
			return err
		}
		if d == svcrender.DaemonUnbound && zone && mode == netops.DaemonEnsure {
			// Running already with the same configuration: only the
			// filtering's names changed.
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			err := unboundControl(ctx, s.RunDir, "auth_zone_reload "+svcrender.BlocklistZone)
			cancel()
			if err != nil {
				return err
			}
		}
	}
	s.applied = &res
	return nil
}

// listensChanged says whether two unbound configurations listen on
// different addresses or ports.
func listensChanged(old, cur string) bool {
	listens := func(conf string) string {
		var out []string
		for _, l := range strings.Split(conf, "\n") {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "interface:") || strings.HasPrefix(l, "port:") {
				out = append(out, l)
			}
		}
		sort.Strings(out)
		return strings.Join(out, "\n")
	}
	return listens(old) != listens(cur)
}

// keaIfacesChanged says whether two Kea configurations name other
// interfaces (interfaces-config.interfaces, in any order). A file that
// does not parse counts as changed.
func keaIfacesChanged(old, cur string) bool {
	ifaces := func(conf string) (string, bool) {
		var c map[string]struct {
			InterfacesConfig struct {
				Interfaces []string `json:"interfaces"`
			} `json:"interfaces-config"`
		}
		if err := json.Unmarshal([]byte(conf), &c); err != nil {
			return "", false
		}
		var out []string
		for _, v := range c {
			out = append(out, v.InterfacesConfig.Interfaces...)
		}
		sort.Strings(out)
		return strings.Join(out, ","), true
	}
	a, okA := ifaces(old)
	b, okB := ifaces(cur)
	return !okA || !okB || a != b
}

// Healthy checks that every daemon stayed up.
func (s *Stage) Healthy(context.Context) error {
	s.mu.Lock()
	res := s.applied
	s.mu.Unlock()
	if res == nil || !res.Enabled() {
		return nil
	}
	time.Sleep(500 * time.Millisecond)
	for _, d := range res.Daemons {
		state, err := s.Runner.DaemonState(d, s.RunDir)
		if err != nil {
			return err
		}
		if state != "running" {
			return fmt.Errorf("%s is not running (%s); see %s", d, state, filepath.Join(s.Dir, d+".log"))
		}
	}
	return nil
}

// Applied returns what was applied last, or nil.
func (s *Stage) Applied() *svcrender.Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applied
}

// fileMode is the mode of a rendered file: readable by the daemons that
// drop privileges, except a file with secrets, which only root reads.
// writeFile writes data with exactly mode. The unit runs with UMask=0077,
// which would make every file 0600: Unbound drops to its own user and reads
// its configuration, the lease names and the blocklist again on SIGHUP, and
// exited when it could not.
func writeFile(path string, data []byte, mode os.FileMode) error {
	if err := os.WriteFile(path, data, mode); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}

func fileMode(name string) os.FileMode {
	if svcrender.Private[name] {
		return 0o600
	}
	return 0o644
}

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{
		model.KindClusterNode,
		model.KindDHCPRelay,
		model.KindDHCPScope,
		model.KindDHCPv6Client,
		model.KindDNSRecord,
		model.KindDNSResolver,
		model.KindHAPair,
		model.KindInterface,
		model.KindNTPService,
		model.KindRouterAdvert,
		model.KindSNMPAgent,
		model.KindSNMPUser,
	}
}

func isKea(d string) bool { return d == svcrender.DaemonKea4 || d == svcrender.DaemonKea6 }
