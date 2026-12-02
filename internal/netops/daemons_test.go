package netops

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDaemonRequestsAreChecked: the privileged side runs only the daemons
// it knows, with their own configuration file name, from clean paths.
func TestDaemonRequestsAreChecked(t *testing.T) {
	for _, tc := range []struct {
		req  DaemonRequest
		want string
	}{
		{DaemonRequest{Name: "sshd", Mode: DaemonEnsure, ConfigFile: "/x/sshd_config", RunDir: "/run/x"}, "unknown daemon"},
		{DaemonRequest{Name: "keepalived", Mode: "explode", ConfigFile: "/x/keepalived.conf", RunDir: "/run/x"}, "unknown mode"},
	} {
		if r := RunDaemon(tc.req); !strings.Contains(r.Error, tc.want) {
			t.Errorf("%+v: %q, want %q", tc.req, r.Error, tc.want)
		}
	}
	spec := daemonSpecs["keepalived"]
	for _, req := range []DaemonRequest{
		{Name: "keepalived", ConfigFile: "/x/other.conf", RunDir: "/run/x"},
		{Name: "keepalived", ConfigFile: "/x/../etc/keepalived.conf", RunDir: "/run/x"},
		{Name: "keepalived", ConfigFile: "relative/keepalived.conf", RunDir: "/run/x"},
		{Name: "keepalived", ConfigFile: "/x/keepalived.conf", RunDir: "/run/../x"},
	} {
		if err := startDaemon(req, spec, "/bin/true"); err == nil || !strings.Contains(err.Error(), "bad configuration") {
			t.Errorf("%+v was accepted: %v", req, err)
		}
	}
	// Options come from the daemon's own list.
	bad := DaemonRequest{Name: "chronyd", ConfigFile: "/x/chrony.conf", RunDir: t.TempDir(), Options: []string{"-q"}}
	if err := startDaemon(bad, daemonSpecs["chronyd"], "/bin/true"); err == nil || !strings.Contains(err.Error(), "unknown option") {
		t.Errorf("an option chronyd does not list was accepted: %v", err)
	}
	if args := daemonSpecs["chronyd"].args(DaemonRequest{ConfigFile: "/x/chrony.conf", Options: []string{"serve-only"}}); args[len(args)-1] != "-x" {
		t.Errorf("serve-only: %v", args)
	}
	// Suricata takes queue numbers, nothing that looks like one.
	sur := daemonSpecs["suricata"]
	for _, o := range []string{"queue:-1", "queue:65536", "queue:1 -l /", "queue:01", "queue:x"} {
		if err := startDaemon(DaemonRequest{Name: "suricata", ConfigFile: "/x/suricata.yaml", RunDir: t.TempDir(), Options: []string{o}}, sur, "/bin/true"); err == nil || !strings.Contains(err.Error(), "unknown option") {
			t.Errorf("suricata option %q was accepted: %v", o, err)
		}
	}
	if args := strings.Join(sur.args(DaemonRequest{ConfigFile: "/x/suricata.yaml", RunDir: "/r", Options: []string{"queue:0", "queue:1"}}), " "); args != "-c /x/suricata.yaml --pidfile /r/suricata.pid -q 0 -q 1" {
		t.Errorf("suricata args %s", args)
	}
	// Without a running daemon the status is "stopped" (or "missing" when
	// it is not installed), never "running".
	if r := RunDaemon(DaemonRequest{Name: "conntrackd", Mode: DaemonStatus, RunDir: "/run/none"}); r.Output == "running" {
		t.Errorf("status of a daemon never started: %q", r.Output)
	}
}

// TestDHCPClientRequestsAreChecked: a DHCP client runs for a valid
// interface name only, never takes a configuration file, and an interface
// name cannot smuggle in an option.
func TestDHCPClientRequestsAreChecked(t *testing.T) {
	spec := daemonSpecs["dhclient"]
	dir := t.TempDir()
	for _, req := range []DaemonRequest{
		{Name: "dhclient", Interface: "-sf/tmp/x", RunDir: dir},
		{Name: "dhclient", Interface: "eth0 eth1", RunDir: dir},
		{Name: "dhclient", Interface: "averyveryverylongname", RunDir: dir},
		{Name: "dhclient", Interface: "", RunDir: dir},
		{Name: "dhclient", Interface: "eth0", ConfigFile: "/x/dhclient.conf", RunDir: dir},
	} {
		if err := startDaemon(req, spec, "/bin/true"); err == nil || !strings.Contains(err.Error(), "bad interface") {
			t.Errorf("%+v was accepted: %v", req, err)
		}
	}
	// pppd reads the options file named after its device, and no other.
	ppp := daemonSpecs["pppd"]
	for _, conf := range []string{"", "/x/ppp1.options", "/x/../ppp0.options", "relative/ppp0.options"} {
		req := DaemonRequest{Name: "pppd", Interface: "ppp0", ConfigFile: conf, RunDir: dir}
		if err := startDaemon(req, ppp, "/bin/true"); err == nil || !strings.Contains(err.Error(), "bad interface") {
			t.Errorf("pppd with %q was accepted: %v", conf, err)
		}
	}
	// A daemon with one instance per node does not take an interface.
	if err := startDaemon(DaemonRequest{Name: "radvd", Interface: "eth0", ConfigFile: "/x/radvd.conf", RunDir: dir}, daemonSpecs["radvd"], "/bin/true"); err == nil {
		t.Error("radvd took an interface")
	}
	args := spec.args(DaemonRequest{Interface: "eth0"})
	if args[len(args)-1] != "eth0" || !strings.Contains(strings.Join(args, " "), "/var/lib/dhcp/dhclient-testudo-eth0.leases") {
		t.Errorf("dhclient arguments: %v", args)
	}
	// Two interfaces are two instances.
	if procKey(DaemonRequest{Name: "dhclient", Interface: "eth0", RunDir: dir}) == procKey(DaemonRequest{Name: "dhclient", Interface: "eth1", RunDir: dir}) {
		t.Error("one process key for two interfaces")
	}
}

// TestDHCPClientsRunAsUnitsUnderSystemd: where systemd runs the host and
// knows the template, a DHCP client is its unit; an interface name that a
// unit name cannot hold never reaches systemctl.
func TestDHCPClientsRunAsUnitsUnderSystemd(t *testing.T) {
	var calls []string
	active := map[string]bool{}
	oldHas, oldCtl := systemdHasUnit, systemctl
	t.Cleanup(func() { systemdHasUnit, systemctl = oldHas, oldCtl })
	systemdHasUnit = func(string) bool { return true }
	systemctl = func(args ...string) (string, error) {
		calls = append(calls, strings.Join(args, " "))
		switch args[0] {
		case "start":
			active[args[1]] = true
		case "stop":
			delete(active, args[1])
		case "is-active":
			if active[args[1]] {
				return "active", nil
			}
			return "inactive", errors.New("exit status 3")
		}
		return "", nil
	}
	spec := daemonSpecs["dhclient"]
	run := func(mode DaemonMode, iface string) NftResult {
		return runUnit(DaemonRequest{Name: "dhclient", Mode: mode, Interface: iface}, spec, nil)
	}
	if r := run(DaemonEnsure, "eth0"); r.Error != "" {
		t.Fatal(r.Error)
	}
	if r := run(DaemonStatus, "eth0"); r.Output != "running" {
		t.Errorf("status: %+v", r)
	}
	run(DaemonStop, "eth0")
	if r := run(DaemonStatus, "eth0"); r.Output != "stopped" {
		t.Errorf("status after stop: %+v", r)
	}
	n := len(calls)
	if r := run(DaemonEnsure, "eth0;x"); r.Error == "" || len(calls) != n {
		t.Errorf("a bad interface name reached systemctl: %v", calls[n:])
	}
	if want := "start testudo-dhcp@eth0.service"; calls[0] != want {
		t.Errorf("first call %q, want %q", calls[0], want)
	}
}

// TestSuricataRunsAsItsUnit: under systemd Suricata is testudo-ips; its
// command line goes into the unit's environment file, a changed one
// restarts it, an unchanged one leaves a running Suricata alone, and a
// reload is a SIGHUP, not a restart.
func TestSuricataRunsAsItsUnit(t *testing.T) {
	var calls []string
	active := false
	oldHas, oldCtl := systemdHasUnit, systemctl
	t.Cleanup(func() { systemdHasUnit, systemctl = oldHas, oldCtl })
	systemdHasUnit = func(string) bool { return true }
	systemctl = func(args ...string) (string, error) {
		calls = append(calls, strings.Join(args, " "))
		switch args[0] {
		case "start", "restart":
			active = true
		case "stop":
			active = false
		case "is-active":
			if active {
				return "active", nil
			}
			return "inactive", errors.New("exit status 3")
		}
		return "", nil
	}
	dir := t.TempDir()
	spec := daemonSpecs["suricata"]
	run := func(mode DaemonMode, opts ...string) NftResult {
		return runUnit(DaemonRequest{Name: "suricata", Mode: mode, ConfigFile: filepath.Join(dir, "suricata.yaml"), RunDir: dir,
			Options: opts}, spec, nil)
	}
	mutations := func() []string {
		var out []string
		for _, c := range calls {
			if !strings.HasPrefix(c, "is-active") {
				out = append(out, c)
			}
		}
		calls = nil
		return out
	}
	if r := run(DaemonEnsure, "queue:0", "queue:1"); r.Error != "" {
		t.Fatal(r.Error)
	}
	env, err := os.ReadFile(filepath.Join(dir, "suricata.env"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "SURICATA_ARGS=-c " + dir + "/suricata.yaml --pidfile " + dir + "/suricata.pid -q 0 -q 1\n"; string(env) != want {
		t.Errorf("environment file %q, want %q", env, want)
	}
	if got := mutations(); strings.Join(got, ",") != "start testudo-ips.service" {
		t.Errorf("first ensure: %v", got)
	}
	run(DaemonEnsure, "queue:0", "queue:1")
	if got := mutations(); strings.Join(got, ",") != "start testudo-ips.service" {
		t.Errorf("ensure with the same command line: %v", got)
	}
	run(DaemonEnsure, "queue:0")
	if got := mutations(); strings.Join(got, ",") != "restart testudo-ips.service" {
		t.Errorf("ensure with another command line: %v", got)
	}
	run(DaemonReload)
	if got := mutations(); strings.Join(got, ",") != "reload testudo-ips.service" {
		t.Errorf("reload: %v", got)
	}
	if r := run(DaemonEnsure, "queue:0", "queue:1;x"); r.Error == "" {
		t.Error("a bad option was written")
	}
	bad := DaemonRequest{Name: "suricata", Mode: DaemonRestart, ConfigFile: "/tmp/a b/suricata.yaml", RunDir: dir}
	if r := runUnit(bad, spec, nil); r.Error == "" || len(mutations()) != 0 {
		t.Errorf("a path with a blank reached systemctl: %+v", r)
	}
}

func TestSysctlList(t *testing.T) {
	w := &Writer{AllowWrites: true}
	for _, r := range []SysctlRequest{{"net/ipv4/ip_forward", "1"}, {"net/netfilter/nf_conntrack_tcp_loose", "2"}, {"../../etc/passwd", "0"}} {
		if err := w.SetSysctl(r.Key, r.Value); err == nil || !strings.Contains(err.Error(), "not a setting") {
			t.Errorf("%v: %v", r, err)
		}
	}
	if err := (&Writer{}).SetSysctl("net/netfilter/nf_conntrack_tcp_loose", "0"); err == nil {
		t.Error("set without writes allowed")
	}
}

// TestKeaRunsAsItsUnit: under systemd Kea is testudo-kea-dhcp4 (and -6),
// outside testudo.service's NoNewPrivileges so its lease file cleanup may
// run; the unit reads the command line and Kea's directories from a file
// next to the configuration.
func TestKeaRunsAsItsUnit(t *testing.T) {
	var calls []string
	oldHas, oldCtl := systemdHasUnit, systemctl
	t.Cleanup(func() { systemdHasUnit, systemctl = oldHas, oldCtl })
	systemdHasUnit = func(string) bool { return true }
	systemctl = func(args ...string) (string, error) {
		calls = append(calls, strings.Join(args, " "))
		if args[0] == "is-active" {
			return "inactive", errors.New("exit status 3")
		}
		return "", nil
	}
	dir := t.TempDir()
	for _, fam := range []string{"4", "6"} {
		name := "kea-dhcp" + fam
		calls = nil
		r := runUnit(DaemonRequest{Name: name, Mode: DaemonEnsure, ConfigFile: filepath.Join(dir, name+".conf"), RunDir: dir},
			daemonSpecs[name], nil)
		if r.Error != "" {
			t.Fatal(r.Error)
		}
		env, err := os.ReadFile(filepath.Join(dir, name+".env"))
		if err != nil {
			t.Fatal(err)
		}
		want := "KEA_DHCP" + fam + "_ARGS=-c " + dir + "/" + name + ".conf\nKEA_PIDFILE_DIR=" + dir + "\nKEA_LOCKFILE_DIR=" + dir + "\nKEA_CONTROL_SOCKET_DIR=" + dir + "/kea\n"
		if string(env) != want {
			t.Errorf("%s: environment file %q, want %q", name, env, want)
		}
		if calls[len(calls)-1] != "start testudo-"+name+".service" {
			t.Errorf("%s: %v", name, calls)
		}
	}
	bad := DaemonRequest{Name: "kea-dhcp4", Mode: DaemonEnsure, ConfigFile: filepath.Join(dir, "kea-dhcp4.conf"), RunDir: "/run/a b"}
	if r := runUnit(bad, daemonSpecs["kea-dhcp4"], nil); r.Error == "" {
		t.Error("a run directory with a blank reached the unit's environment")
	}
}

// TestAUnitThatLostItsRunDirectoryStartsAgain: testudo.service started again
// makes /run/testudo-svc anew while Kea's unit runs on, without its control
// socket, pid file and environment file. A reload then restarts the unit
// with its environment written again; once that is there, a reload is one.
func TestAUnitThatLostItsRunDirectoryStartsAgain(t *testing.T) {
	var calls []string
	oldHas, oldCtl := systemdHasUnit, systemctl
	t.Cleanup(func() { systemdHasUnit, systemctl = oldHas, oldCtl })
	systemdHasUnit = func(string) bool { return true }
	systemctl = func(args ...string) (string, error) {
		calls = append(calls, strings.Join(args, " "))
		if args[0] == "is-active" {
			return "active", nil
		}
		return "", nil
	}
	dir := t.TempDir()
	req := DaemonRequest{Name: "kea-dhcp4", Mode: DaemonReload, ConfigFile: filepath.Join(dir, "kea-dhcp4.conf"), RunDir: dir}
	for _, want := range []string{"restart", "reload"} {
		calls = nil
		if r := runUnit(req, daemonSpecs["kea-dhcp4"], nil); r.Error != "" {
			t.Fatal(r.Error)
		}
		if _, err := os.Stat(filepath.Join(dir, "kea-dhcp4.env")); err != nil {
			t.Fatal(err)
		}
		if last := calls[len(calls)-1]; last != want+" testudo-kea-dhcp4.service" {
			t.Errorf("want %s, systemctl calls %v", want, calls)
		}
	}
}

// TestUnitsMayLoseTheirRunDirectory:/run/testudo-svc is testudo.service's
// runtime directory, made anew when it starts again, while a daemon's own
// unit (Kea) runs on. Such a unit's environment file there is optional, or
// systemd refuses its reload until Testudo has written the file again.
func TestUnitsMayLoseTheirRunDirectory(t *testing.T) {
	units, err := filepath.Glob("../../packaging/systemd/testudo-*.service")
	if err != nil || len(units) == 0 {
		t.Fatalf("no units: %v", err)
	}
	seen := 0
	for _, u := range units {
		b, err := os.ReadFile(u)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(string(b), "\n") {
			v, ok := strings.CutPrefix(l, "EnvironmentFile=")
			if !ok || !strings.Contains(v, "/run/testudo-svc/") {
				continue
			}
			seen++
			if !strings.HasPrefix(v, "-") {
				t.Errorf("%s: %s is not optional", filepath.Base(u), l)
			}
		}
	}
	if seen == 0 {
		t.Error("no unit reads an environment file from /run/testudo-svc")
	}
}

// Kea 2.6.3 and later refuse lease files outside the directory their
// environment names: the data directory of the request goes there, and
// a path that is not clean is refused before anything starts.
func TestKeaEnvDataDir(t *testing.T) {
	r := DaemonRequest{Name: "kea-dhcp4", Mode: DaemonEnsure, ConfigFile: "/run/x/kea-dhcp4.conf", RunDir: "/run/x", DataDir: "/var/lib/testudo/services"}
	env := strings.Join(KeaEnv(r), "\n")
	for _, want := range []string{"KEA_CONTROL_SOCKET_DIR=/run/x/kea", "KEA_DHCP_DATA_DIR=/var/lib/testudo/services"} {
		if !strings.Contains(env, want) {
			t.Errorf("env %q lacks %s", env, want)
		}
	}
	if err := checkRequest(r, daemonSpecs["kea-dhcp4"]); err != nil {
		t.Errorf("clean data directory refused: %v", err)
	}
	r.DataDir = "relative/dir"
	if err := checkRequest(r, daemonSpecs["kea-dhcp4"]); err == nil {
		t.Error("a relative data directory is accepted")
	}
}
