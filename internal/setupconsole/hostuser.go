package setupconsole

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"strings"
	"unicode/utf8"
)

// AdminGroup is the host group whose accounts are the break-glass way in:
// they sign in on the console's Web UI through PAM when its own users do
// not work, and over SSH (docs/operations/runbooks/locked-out.md). The
// package makes the group.
const AdminGroup = "testudo-admin"

// MinHostPassword is the shortest password a break-glass account gets here.
const MinHostPassword = 10

var hostUserRe = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// ParseHostUser checks the name of a new host account.
func ParseHostUser(name string) error {
	switch {
	case !hostUserRe.MatchString(name):
		return errors.New("a host user name: lower-case letters, digits, dash and underscore, starting with a letter; up to 32")
	case name == "root" || name == "testudo":
		return fmt.Errorf("%s is taken: choose a name of your own", name)
	}
	return nil
}

// HostAccounts makes break-glass accounts on the host. The console runs
// as root outside the daemon's sandbox, which keeps /etc read-only for the
// daemon: this is the one place where an account can be made without
// loosening that.
type HostAccounts struct {
	// GroupFile is /etc/group.
	GroupFile string
	// Run runs a program with stdin; nil runs it for real.
	Run func(stdin, name string, args ...string) error
	// Exists reports whether a host user of that name exists; nil looks
	// it up.
	Exists func(name string) bool
}

func (h HostAccounts) run(stdin, name string, args ...string) error {
	if h.Run != nil {
		return h.Run(stdin, name, args...)
	}
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return fmt.Errorf("%s: %s", name, msg)
		}
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func (h HostAccounts) exists(name string) bool {
	if h.Exists != nil {
		return h.Exists(name)
	}
	_, err := user.Lookup(name)
	return err == nil
}

// Members are the accounts of the break-glass group, by name.
func (h HostAccounts) Members() []string {
	f, err := os.Open(h.GroupFile)
	if err != nil {
		return nil
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		parts := strings.Split(sc.Text(), ":")
		if len(parts) == 4 && parts[0] == AdminGroup {
			var out []string
			for _, m := range strings.Split(parts[3], ",") {
				if m = strings.TrimSpace(m); m != "" {
					out = append(out, m)
				}
			}
			return out
		}
	}
	return nil
}

// Create makes a break-glass account: a host user with a home and a shell,
// in AdminGroup, with the password given. The password goes to chpasswd
// on its standard input, never on a command line. A user whose password
// cannot be set is removed again.
func (h HostAccounts) Create(name, password string) error {
	if err := ParseHostUser(name); err != nil {
		return err
	}
	if utf8.RuneCountInString(password) < MinHostPassword {
		return fmt.Errorf("the password has at least %d characters", MinHostPassword)
	}
	if strings.ContainsAny(password, "\n\r") {
		return errors.New("the password cannot hold a line break")
	}
	if h.exists(name) {
		return fmt.Errorf("the host user %s exists already: give it a password with passwd, and add it with adduser %s %s", name, name, AdminGroup)
	}
	if err := h.run("", "useradd", "--create-home", "--shell", "/bin/bash", "--groups", AdminGroup,
		"--comment", "Testudo break-glass", name); err != nil {
		return err
	}
	if err := h.run(name+":"+password+"\n", "chpasswd"); err != nil {
		_ = h.run("", "userdel", "--remove", name)
		return err
	}
	return nil
}
