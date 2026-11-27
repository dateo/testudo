package nac

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// PEAPHost is where PEAP-MSCHAPv2's helpers live on the node; tests point
// it at a directory of their own.
type PEAPHost struct {
	// Root is prepended to every path ("" on the node).
	Root string
	// Systemd says FreeRADIUS runs as its unit (as testudo-radius); without
	// systemd Testudo's helper runs it as root and the group does not
	// matter.
	Systemd bool
}

// PEAPProblem is why PEAP cannot work on this node, with what fixes it;
// empty when nothing is in the way.
type PEAPProblem struct {
	Problem, Fix string
}

// Check looks at what ntlm_auth needs (docs/decisions/0026-nac.md Q2):
// Samba's ntlm_auth, winbind running (its privileged pipe) and, under
// systemd, the daemon's user in winbind's privileged group.
func (h PEAPHost) Check() PEAPProblem {
	p := func(s string) string { return filepath.Join(h.Root, s) }
	if _, err := os.Stat(p("/usr/bin/ntlm_auth")); err != nil {
		return PEAPProblem{"PEAP is on, but Samba's ntlm_auth is not installed: password logins are refused",
			"Install winbind and join this node to the domain (net ads join), or turn PEAP off"}
	}
	if _, err := os.Stat(p("/var/lib/samba/winbindd_privileged/pipe")); err != nil {
		return PEAPProblem{"PEAP is on, but winbind is not running: password logins are refused",
			"Start winbind (systemctl start winbind) and check the domain trust with wbinfo -t"}
	}
	if h.Systemd && !inGroup(p("/etc/group"), "winbindd_priv", "testudo-radius") {
		return PEAPProblem{"PEAP is on, but FreeRADIUS may not use winbind: testudo-radius is not in winbindd_priv",
			"Reinstall testudo-freeradius (it adds the group) or run adduser testudo-radius winbindd_priv, then restart testudo-radius"}
	}
	return PEAPProblem{}
}

// inGroup reads a group file for a member (primary groups do not count:
// winbindd_priv is nobody's).
func inGroup(file, group, user string) bool {
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Split(sc.Text(), ":")
		if len(fields) == 4 && fields[0] == group {
			for _, m := range strings.Split(fields[3], ",") {
				if strings.TrimSpace(m) == user {
					return true
				}
			}
		}
	}
	return false
}
