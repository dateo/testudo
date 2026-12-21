package netops

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Managed daemons other than the proxy: keepalived (VRRP between the two
// nodes of a site), conntrackd (their connection-state sync), and the
// network services: Kea for DHCPv4 and DHCPv6, Unbound, chronyd and radvd.
// The privileged runner starts them with fixed command lines; a request
// only names the daemon, what to do, where its configuration is, and
// options from the daemon's own short list.

const (
	// OpDaemonControl starts, restarts, reloads or stops a daemon (Op.Daemon).
	OpDaemonControl OpKind = "daemon_control"
	// OpQueryDaemonStatus reports "running", "stopped" or "missing".
	OpQueryDaemonStatus OpKind = "daemon_status"
)

// DaemonMode selects what happens to a daemon.
type DaemonMode string

const (
	DaemonEnsure  DaemonMode = "ensure"  // start it unless it runs
	DaemonRestart DaemonMode = "restart" // stop and start
	DaemonReload  DaemonMode = "reload"  // read the configuration again (keepalived: SIGHUP; others restart)
	DaemonStop    DaemonMode = "stop"
	DaemonStatus  DaemonMode = "status"
)

// DaemonRequest is one job for the daemon supervisor.
type DaemonRequest struct {
	Name string     `json:"name"` // "keepalived" or "conntrackd"
	Mode DaemonMode `json:"mode"`
	// ConfigFile is the daemon's configuration, an absolute path with the
	// daemon's usual file name. RunDir holds its pid files. LogFile gets its
	// output.
	ConfigFile string `json:"config_file,omitempty"`
	RunDir     string `json:"run_dir,omitempty"`
	LogFile    string `json:"log_file,omitempty"`
	// Options are named switches the daemon's spec knows (chronyd:
	// "serve-only").
	Options []string `json:"options,omitempty"`
	// Interface is the device of a daemon that runs once per interface
	// (the DHCP clients).
	Interface string `json:"interface,omitempty"`
	// DataDir is where a daemon keeps what lasts across restarts (Kea:
	// the lease files).
	DataDir string `json:"data_dir,omitempty"`
}

func (r DaemonRequest) has(option string) bool {
	for _, o := range r.Options {
		if o == option {
			return true
		}
	}
	return false
}

type daemonSpec struct {
	paths []string
	conf  string // the configuration's file name
	args  func(req DaemonRequest) []string
	// env adds to the daemon's environment.
	env func(req DaemonRequest) []string
	// options are the switches a request may set; optionOK, when set,
	// accepts others of a known form.
	options  []string
	optionOK func(string) bool
	// hup says the daemon reads its configuration again on SIGHUP.
	hup bool
	// perIface: one instance per interface, named by the request. Such a
	// daemon has no configuration file of Testudo's, unless ifaceConf
	// names one: <interface><ifaceConf> in the directory the request says.
	perIface  bool
	ifaceConf string
	// unit is the systemd template that runs the daemon where systemd
	// does (testudo-dhcp@): outside Testudo's own sandbox, so the client's
	// script may set the resolver, and on when Testudo restarts.
	unit string
	// unitEnv, for a unit that takes the daemon's command line from a file
	// (testudo-ips: the queues), is that file's name next to the
	// configuration; it holds <NAME>_ARGS, the arguments args returns
	// (NAME in capitals, "-" as "_"), and what env adds.
	unitEnv string
}

// KeaEnv keeps Kea's pid and lock files in the run directory instead of
// the distribution's. Kea 2.6.3 and later open control sockets and lease
// files only in the directories their environment names (else
// /run/kea and /var/lib/kea), and refuse to start otherwise: the
// sockets are in the run directory's kea/, the leases in the data
// directory. Older Kea ignores the two variables.
func KeaEnv(r DaemonRequest) []string {
	env := []string{"KEA_PIDFILE_DIR=" + r.RunDir, "KEA_LOCKFILE_DIR=" + r.RunDir,
		"KEA_CONTROL_SOCKET_DIR=" + filepath.Join(r.RunDir, "kea")}
	if r.DataDir != "" {
		env = append(env, "KEA_DHCP_DATA_DIR="+r.DataDir)
	}
	return env
}

var daemonSpecs = map[string]daemonSpec{
	"keepalived": {paths: []string{"/usr/sbin/keepalived", "/sbin/keepalived"}, conf: "keepalived.conf", hup: true,
		args: func(r DaemonRequest) []string {
			return []string{"--dont-fork", "--log-console", "--log-detail", "--use-file=" + r.ConfigFile,
				"--pid=" + filepath.Join(r.RunDir, "keepalived.pid"), "--vrrp_pid=" + filepath.Join(r.RunDir, "vrrp.pid"),
				"--checkers_pid=" + filepath.Join(r.RunDir, "checkers.pid")}
		}},
	"conntrackd": {paths: []string{"/usr/sbin/conntrackd", "/sbin/conntrackd"}, conf: "conntrackd.conf",
		args: func(r DaemonRequest) []string { return []string{"-C", r.ConfigFile} }},
	// Kea runs as its own unit under systemd, not as a child of Testudo:
	// testudo.service's NoNewPrivileges would keep AppArmor from letting
	// kea-dhcp4 run kea-lfc under its own profile, and the lease file
	// would never be cleaned up.
	"kea-dhcp4": {paths: []string{"/usr/sbin/kea-dhcp4"}, conf: "kea-dhcp4.conf", hup: true, env: KeaEnv,
		unit: "testudo-kea-dhcp4", unitEnv: "kea-dhcp4.env",
		args: func(r DaemonRequest) []string { return []string{"-c", r.ConfigFile} }},
	"kea-dhcp6": {paths: []string{"/usr/sbin/kea-dhcp6"}, conf: "kea-dhcp6.conf", hup: true, env: KeaEnv,
		unit: "testudo-kea-dhcp6", unitEnv: "kea-dhcp6.env",
		args: func(r DaemonRequest) []string { return []string{"-c", r.ConfigFile} }},
	// Unbound drops to its own user; its configuration lives where that
	// user can read it again on SIGHUP.
	"unbound": {paths: []string{"/usr/sbin/unbound"}, conf: "unbound.conf", hup: true,
		args: func(r DaemonRequest) []string { return []string{"-d", "-p", "-c", r.ConfigFile} }},
	// chronyd has no reload; a change restarts it. serve-only keeps its
	// hands off the system clock.
	"chronyd": {paths: []string{"/usr/sbin/chronyd"}, conf: "chrony.conf", options: []string{"serve-only"},
		args: func(r DaemonRequest) []string {
			args := []string{"-d", "-f", r.ConfigFile}
			if r.has("serve-only") {
				args = append(args, "-x")
			}
			return args
		}},
	"radvd": {paths: []string{"/usr/sbin/radvd"}, conf: "radvd.conf", hup: true,
		args: func(r DaemonRequest) []string {
			return []string{"-n", "-m", "stderr", "-u", "radvd", "-p", filepath.Join(r.RunDir, "radvd.pid"), "-C", r.ConfigFile}
		}},
	// Suricata: inline on NFQUEUE (an option per queue) or on a copy of
	// the interfaces' traffic ("ids", AF_PACKET). SIGHUP reopens its logs;
	// rules are reloaded over its command socket.
	// Under systemd it runs as testudo-ips, so inspection goes on while
	// Testudo restarts.
	"suricata": {paths: []string{"/usr/bin/suricata", "/usr/sbin/suricata"}, conf: "suricata.yaml", hup: true,
		options: []string{"ids"}, optionOK: suricataQueue, unit: "testudo-ips", unitEnv: "suricata.env",
		args: func(r DaemonRequest) []string {
			args := []string{"-c", r.ConfigFile, "--pidfile", filepath.Join(r.RunDir, "suricata.pid")}
			if r.has("ids") {
				return append(args, "--af-packet")
			}
			for _, o := range r.Options {
				if q, ok := strings.CutPrefix(o, "queue:"); ok {
					args = append(args, "-q", q)
				}
			}
			return args
		}},
	// Testudo's own FreeRADIUS build (network access). Its unit runs it as
	// testudo-radius with the configuration directory Testudo swaps (the
	// "active" link); a reload is SIGHUP, which re-reads the modules (the
	// quarantine list, CRLs), a restart takes new clients and sites.
	"radiusd": {paths: []string{"/usr/lib/testudo/freeradius/sbin/radiusd"}, conf: "radiusd.conf", hup: true,
		unit: "testudo-radius",
		args: func(r DaemonRequest) []string { return []string{"-f", "-d", filepath.Dir(r.ConfigFile)} }},
	// strongSwan's IKE daemon. Its configuration (strongswan.conf) only says
	// where its control socket is; connections are loaded over that socket.
	"charon": {paths: []string{"/usr/lib/ipsec/charon", "/usr/libexec/ipsec/charon", "/usr/libexec/strongswan/charon"},
		conf: "strongswan.conf", unit: "testudo-ipsec",
		env:  func(r DaemonRequest) []string { return []string{"STRONGSWAN_CONF=" + r.ConfigFile} },
		args: func(DaemonRequest) []string { return nil }},
	// net-snmp's agent; its configuration holds the users' passwords.
	"snmpd": {paths: []string{"/usr/sbin/snmpd"}, conf: "snmpd.conf",
		args: func(r DaemonRequest) []string {
			// -m "": the agent needs no MIB files, and the distribution's
			// half set fills its log with hundreds of lines at each start.
			return []string{"-f", "-Lo", "-C", "-c", r.ConfigFile, "-m", "", "-p", filepath.Join(r.RunDir, "snmpd.pid")}
		}},
	// dnsmasq as a DHCP relay only; it reads its configuration only at a
	// start.
	"dnsmasq": {paths: []string{"/usr/sbin/dnsmasq"}, conf: "dnsmasq-relay.conf",
		args: func(r DaemonRequest) []string {
			return []string{"--keep-in-foreground", "--log-facility=-", "--conf-file=" + r.ConfigFile}
		}},
	// The DHCP clients of interfaces. dhclient keeps its pid and lease files
	// where the distribution's AppArmor profile lets it write, and its
	// script sets the routes and resolvers it is given.
	"dhclient": {paths: []string{"/usr/sbin/dhclient", "/sbin/dhclient"}, perIface: true, unit: "testudo-dhcp@",
		args: func(r DaemonRequest) []string {
			return []string{"-d", "-4", "-pf", "/run/dhclient-testudo-" + r.Interface + ".pid",
				"-lf", "/var/lib/dhcp/dhclient-testudo-" + r.Interface + ".leases", r.Interface}
		}},
	"dhcpcd": {paths: []string{"/usr/sbin/dhcpcd", "/sbin/dhcpcd"}, perIface: true, unit: "testudo-dhcpcd@",
		args: func(r DaemonRequest) []string { return []string{"-B", "-4", r.Interface} }},
	// The DHCPv6 client of an upstream interface: addresses and delegated
	// prefixes, from its own configuration, next to an IPv4 client there.
	"dhcpcd6": {paths: []string{"/usr/sbin/dhcpcd", "/sbin/dhcpcd"}, perIface: true, ifaceConf: ".dhcpcd6.conf", unit: "testudo-dhcpcd6@",
		args: func(r DaemonRequest) []string { return []string{"-B", "-6", "-f", r.ConfigFile, r.Interface} }},
	// A PPPoE session, one per PPP device; the options file holds the
	// credentials and is never passed on the command line.
	"pppd": {paths: []string{"/usr/sbin/pppd", "/sbin/pppd"}, perIface: true, ifaceConf: ".options", unit: "testudo-pppoe@",
		args: func(r DaemonRequest) []string { return []string{"file", r.ConfigFile} }},
	// A Wi-Fi access point, one per radio (docs/decisions/0037). The
	// configuration holds the passphrase and is never on the command line.
	// hostapd reads it only at a start: a change restarts it.
	// guacd for the console's remote sessions (docs/decisions/0046):
	// Testudo's own build, as testudo-guacd, on the loopback address and
	// port the listen option names. It reads guacd.conf only at a start.
	"guacd": {paths: []string{"/usr/lib/testudo/guacd/sbin/guacd", "/usr/sbin/guacd", "/usr/local/sbin/guacd"}, conf: "guacd.conf",
		unit: "testudo-guacd", unitEnv: "guacd.env", optionOK: guacdListen,
		args: func(r DaemonRequest) []string {
			args := []string{"-f", "-L", "info"}
			for _, o := range r.Options {
				if host, port, ok := guacdHostPort(o); ok {
					args = append(args, "-b", host, "-l", port)
				}
			}
			return args
		}},
	// SPIRE (docs/decisions/0052-spire-on-the-appliance.md): Testudo's
	// package, whose units run the server as testudo-spire and the agent
	// as root with the fixed configuration files Testudo writes. Where
	// the units are missing (the namespace tests) they run as children.
	"spire-server": {paths: []string{"/usr/lib/testudo/spire/bin/spire-server"}, conf: "server.conf", unit: "testudo-spire-server",
		args: func(r DaemonRequest) []string { return []string{"run", "-config", r.ConfigFile} }},
	"spire-agent": {paths: []string{"/usr/lib/testudo/spire/bin/spire-agent"}, conf: "agent.conf", unit: "testudo-spire-agent",
		args: func(r DaemonRequest) []string { return []string{"run", "-config", r.ConfigFile} }},
	"hostapd": {paths: []string{"/usr/sbin/hostapd", "/sbin/hostapd"}, perIface: true, ifaceConf: ".hostapd.conf", unit: "testudo-hostapd@",
		args: func(r DaemonRequest) []string { return []string{r.ConfigFile} }},
}

// DHCPClients are the per-interface DHCP clients, in order of preference.
var DHCPClients = []string{"dhclient", "dhcpcd"}

// ifaceRe is a kernel interface name that cannot be taken for an option.
var ifaceRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:-]{0,14}$`)

// DaemonBinary returns where a managed daemon is installed.
func DaemonBinary(name string) (string, error) {
	spec, ok := daemonSpecs[name]
	if !ok {
		return "", fmt.Errorf("unknown daemon %q", name)
	}
	for _, p := range spec.paths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return exec.LookPath(name)
}

type daemonProc struct {
	cmd  *exec.Cmd
	done chan struct{}
}

func (p *daemonProc) running() bool {
	if p == nil || p.cmd == nil {
		return false
	}
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}

var daemons = struct {
	mu    sync.Mutex
	procs map[string]*daemonProc
}{procs: map[string]*daemonProc{}}

func cleanPath(p string) bool {
	return filepath.IsAbs(p) && filepath.Clean(p) == p && !strings.ContainsAny(p, "\n\x00")
}

// procKey tells instances apart: one per daemon and run directory, so a
// test can run two nodes' daemons in one process.
func procKey(req DaemonRequest) string {
	if req.Interface != "" {
		return req.Name + "%" + req.Interface + "@" + req.RunDir
	}
	return req.Name + "@" + req.RunDir
}

func stopDaemon(key string) {
	p := daemons.procs[key]
	if p.running() {
		_ = p.cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-p.done:
		case <-time.After(10 * time.Second):
			_ = p.cmd.Process.Kill()
			<-p.done
		}
	}
	delete(daemons.procs, key)
}

// checkRequest refuses a request whose paths or options the daemon's
// spec does not allow.
func checkRequest(req DaemonRequest, spec daemonSpec) error {
	if spec.perIface {
		confOK := req.ConfigFile == ""
		if spec.ifaceConf != "" {
			confOK = cleanPath(req.ConfigFile) && filepath.Base(req.ConfigFile) == req.Interface+spec.ifaceConf
		}
		if !ifaceRe.MatchString(req.Interface) || !confOK || !cleanPath(req.RunDir) {
			return fmt.Errorf("%s: bad interface, configuration or run directory", req.Name)
		}
	} else if req.Interface != "" || !cleanPath(req.ConfigFile) || filepath.Base(req.ConfigFile) != spec.conf || !cleanPath(req.RunDir) {
		return fmt.Errorf("%s: bad configuration or run directory path", req.Name)
	}
	if req.DataDir != "" && !cleanPath(req.DataDir) {
		return fmt.Errorf("%s: bad data directory path", req.Name)
	}
	for _, o := range req.Options {
		known := false
		for _, k := range spec.options {
			known = known || o == k
		}
		known = known || spec.optionOK != nil && spec.optionOK(o)
		if !known {
			return fmt.Errorf("%s: unknown option %q", req.Name, o)
		}
	}
	return nil
}

func startDaemon(req DaemonRequest, spec daemonSpec, bin string) error {
	if err := checkRequest(req, spec); err != nil {
		return err
	}
	if err := os.MkdirAll(req.RunDir, 0o700); err != nil {
		return err
	}
	cmd := exec.Command(bin, spec.args(req)...)
	if spec.env != nil {
		cmd.Env = append(os.Environ(), spec.env(req)...)
	}
	if req.LogFile != "" && cleanPath(req.LogFile) {
		if f, err := os.OpenFile(req.LogFile, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600); err == nil {
			cmd.Stdout, cmd.Stderr = f, f
			defer f.Close()
		}
	}
	// The daemon goes down with its supervisor.
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", req.Name, err)
	}
	p := &daemonProc{cmd: cmd, done: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(p.done) }()
	daemons.procs[procKey(req)] = p
	select {
	case <-p.done:
		delete(daemons.procs, procKey(req))
		return fmt.Errorf("%s exited right after starting; see its log", req.Name)
	case <-time.After(300 * time.Millisecond):
		return nil
	}
}

// RunDaemon executes one request against this process's daemon supervisor.
func RunDaemon(req DaemonRequest) NftResult {
	spec, ok := daemonSpecs[req.Name]
	if !ok {
		return NftResult{Error: fmt.Sprintf("unknown daemon %q", req.Name)}
	}
	daemons.mu.Lock()
	defer daemons.mu.Unlock()
	bin, berr := DaemonBinary(req.Name)
	if spec.unit != "" && systemdHasUnit(spec.unit) {
		return runUnit(req, spec, berr)
	}
	key := procKey(req)
	var err error
	switch req.Mode {
	case DaemonStatus:
		switch {
		case berr != nil:
			return NftResult{Output: "missing"}
		case daemons.procs[key].running():
			return NftResult{Output: "running"}
		}
		return NftResult{Output: "stopped"}
	case DaemonEnsure:
		if !daemons.procs[key].running() {
			if berr != nil {
				return NftResult{Error: req.Name + " is not installed"}
			}
			err = startDaemon(req, spec, bin)
		}
	case DaemonReload:
		if p := daemons.procs[key]; spec.hup && p.running() {
			err = p.cmd.Process.Signal(syscall.SIGHUP)
			break
		}
		fallthrough
	case DaemonRestart:
		stopDaemon(key)
		if berr != nil {
			return NftResult{Error: req.Name + " is not installed"}
		}
		err = startDaemon(req, spec, bin)
	case DaemonStop:
		stopDaemon(key)
	default:
		err = fmt.Errorf("unknown mode %q", req.Mode)
	}
	if err != nil {
		return NftResult{Error: err.Error()}
	}
	return NftResult{Output: "ok"}
}

var (
	daemonRunnerMu sync.RWMutex
	daemonRunner   func(DaemonRequest) NftResult
)

// SetDaemonRunner routes every daemon request of this process through fn.
func SetDaemonRunner(fn func(DaemonRequest) NftResult) {
	daemonRunnerMu.Lock()
	daemonRunner = fn
	daemonRunnerMu.Unlock()
}

func runDaemon(req DaemonRequest) (string, error) {
	daemonRunnerMu.RLock()
	fn := daemonRunner
	daemonRunnerMu.RUnlock()
	if fn == nil {
		fn = RunDaemon
	}
	res := fn(req)
	if res.Error != "" {
		return "", errors.New(res.Error)
	}
	return res.Output, nil
}

// DaemonControl starts, restarts, reloads or stops a managed daemon. It is
// a mutation.
func (w *Writer) DaemonControl(req DaemonRequest) error {
	if !w.AllowWrites {
		return fmt.Errorf("%s control: %w", req.Name, ErrWritesDisabled)
	}
	if req.Mode == DaemonStatus {
		return errors.New("daemon control: status is a query")
	}
	return w.mutate(Op{Kind: OpDaemonControl, Daemon: &req})
}

// DaemonState reports "running", "stopped" or "missing" (not installed)
// for the daemon with that run directory.
func (w *Writer) DaemonState(name, runDir string) (string, error) {
	return w.DaemonStateOf(DaemonRequest{Name: name, RunDir: runDir})
}

// DaemonStateOf is DaemonState for a daemon that runs per interface.
func (w *Writer) DaemonStateOf(req DaemonRequest) (string, error) {
	var out string
	req.Mode = DaemonStatus
	err := w.queryInto(Op{Kind: OpQueryDaemonStatus, Daemon: &req}, &out)
	return out, err
}

// ---- daemons run as systemd units -------------------------------------

// unitDirs are where the package installs its units.
var unitDirs = []string{"/etc/systemd/system", "/lib/systemd/system", "/usr/lib/systemd/system"}

// systemdHasUnit reports whether systemd runs this host and knows the
// template.
var systemdHasUnit = func(template string) bool {
	if _, err := os.Stat("/run/systemd/system"); err != nil {
		return false
	}
	for _, d := range unitDirs {
		if _, err := os.Stat(filepath.Join(d, template+".service")); err == nil {
			return true
		}
	}
	return false
}

// systemctl runs systemctl; tests replace it.
var systemctl = func(args ...string) (string, error) {
	out, err := exec.Command("systemctl", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// runUnit does a request through the daemon's systemd unit. The instance
// is the interface name, which the request check keeps to characters a
// unit name allows.
func runUnit(req DaemonRequest, spec daemonSpec, missing error) NftResult {
	unit := spec.unit + ".service"
	if spec.perIface {
		if !ifaceRe.MatchString(req.Interface) {
			return NftResult{Error: req.Name + ": bad interface"}
		}
		unit = spec.unit + req.Interface + ".service"
	}
	active := func() bool {
		out, _ := systemctl("is-active", unit)
		return out == "active" || out == "activating"
	}
	if missing != nil && (req.Mode == DaemonEnsure || req.Mode == DaemonRestart || req.Mode == DaemonReload) {
		return NftResult{Error: req.Name + " is not installed"}
	}
	var err error
	switch req.Mode {
	case DaemonStatus:
		if missing != nil {
			return NftResult{Output: "missing"}
		}
		if active() {
			return NftResult{Output: "running"}
		}
		return NftResult{Output: "stopped"}
	case DaemonEnsure:
		// A daemon whose command line changed starts again with it.
		changed, werr := writeUnitEnv(req, spec)
		switch {
		case werr != nil:
			err = werr
		case changed && active():
			_, err = systemctl("restart", unit)
		default:
			_, err = systemctl("start", unit)
		}
	case DaemonReload:
		if spec.hup && active() && !unitEnvLost(req, spec) {
			_, err = systemctl("reload", unit)
			break
		}
		fallthrough
	case DaemonRestart:
		if _, err = writeUnitEnv(req, spec); err == nil {
			_, err = systemctl("restart", unit)
		}
	case DaemonStop:
		_, err = systemctl("stop", unit)
	default:
		err = fmt.Errorf("unknown mode %q", req.Mode)
	}
	if err != nil {
		return NftResult{Error: fmt.Sprintf("%s: %v", unit, err)}
	}
	return NftResult{Output: "ok"}
}

// unitEnvLost says that a unit's environment file is missing next to its
// configuration: the run directory was made anew (testudo.service started
// again) while the unit ran on, and with it went the daemon's control
// socket and pid file. A reload would not make them again; a restart does.
func unitEnvLost(req DaemonRequest, spec daemonSpec) bool {
	if spec.unitEnv == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(filepath.Dir(req.ConfigFile), spec.unitEnv))
	return errors.Is(err, fs.ErrNotExist)
}

// writeUnitEnv writes the command line of a unit that reads it from a
// file, and reports whether it changed. Each argument is one word of
// plain characters: systemd splits the variable at blanks.
func writeUnitEnv(req DaemonRequest, spec daemonSpec) (bool, error) {
	if spec.unitEnv == "" {
		return false, nil
	}
	if err := checkRequest(req, spec); err != nil {
		return false, err
	}
	plain := func(s string) bool { return s != "" && !strings.ContainsAny(s, " \t\n\r\"'\\$%;`") }
	args := spec.args(req)
	for _, a := range args {
		if !plain(a) {
			return false, fmt.Errorf("%s: argument %q cannot go into a unit's environment", req.Name, a)
		}
	}
	name := strings.ToUpper(strings.ReplaceAll(req.Name, "-", "_"))
	body := []byte(name + "_ARGS=" + strings.Join(args, " ") + "\n")
	if spec.env != nil {
		for _, kv := range spec.env(req) {
			if k, v, ok := strings.Cut(kv, "="); !ok || !envNameRe.MatchString(k) || !plain(v) {
				return false, fmt.Errorf("%s: %q cannot go into a unit's environment", req.Name, kv)
			}
			body = append(body, kv+"\n"...)
		}
	}
	path := filepath.Join(filepath.Dir(req.ConfigFile), spec.unitEnv)
	if old, err := os.ReadFile(path); err == nil && string(old) == string(body) {
		return false, nil
	}
	if err := os.WriteFile(path+".tmp", body, 0o600); err != nil {
		return false, err
	}
	return true, os.Rename(path+".tmp", path)
}

var envNameRe = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

// suricataQueue accepts "queue:<n>", an NFQUEUE number.
func suricataQueue(o string) bool {
	q, ok := strings.CutPrefix(o, "queue:")
	if !ok {
		return false
	}
	n, err := strconv.Atoi(q)
	return err == nil && n >= 0 && n <= 65535 && strconv.Itoa(n) == q
}

// guacdListen accepts "listen:<loopback address>:<port>".
func guacdListen(o string) bool {
	_, _, ok := guacdHostPort(o)
	return ok
}

func guacdHostPort(o string) (host, port string, ok bool) {
	hp, found := strings.CutPrefix(o, "listen:")
	if !found {
		return "", "", false
	}
	host, port, err := net.SplitHostPort(hp)
	if err != nil {
		return "", "", false
	}
	a, err := netip.ParseAddr(host)
	n, perr := strconv.Atoi(port)
	if err != nil || !a.IsLoopback() || perr != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
		return "", "", false
	}
	return a.String(), port, true
}
