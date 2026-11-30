package setupconsole

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

type call struct{ stdin, cmd string }

func recorder(fail string) (*[]call, func(stdin, name string, args ...string) error) {
	var calls []call
	return &calls, func(stdin, name string, args ...string) error {
		calls = append(calls, call{stdin, name + " " + strings.Join(args, " ")})
		if name == fail {
			return errors.New(name + " refused")
		}
		return nil
	}
}

// The account is made in the break-glass group; the password reaches
// chpasswd on stdin, never a command line.
func TestHostAccountCreate(t *testing.T) {
	calls, run := recorder("")
	h := HostAccounts{Run: run, Exists: func(string) bool { return false }}
	if err := h.Create("olivia", "a long password"); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 2 {
		t.Fatalf("calls %v", *calls)
	}
	if c := (*calls)[0]; c.cmd != "useradd --create-home --shell /bin/bash --groups testudo-admin --comment Testudo break-glass olivia" || c.stdin != "" {
		t.Fatalf("useradd: %+v", c)
	}
	if c := (*calls)[1]; c.cmd != "chpasswd " || c.stdin != "olivia:a long password\n" {
		t.Fatalf("chpasswd: %+v", c)
	}
	for _, c := range *calls {
		if strings.Contains(c.cmd, "a long password") {
			t.Fatal("the password is on a command line")
		}
	}
}

// A password that cannot be set takes the new user away again.
func TestHostAccountCreateCleansUp(t *testing.T) {
	calls, run := recorder("chpasswd")
	h := HostAccounts{Run: run, Exists: func(string) bool { return false }}
	if err := h.Create("olivia", "a long password"); err == nil {
		t.Fatal("no error")
	}
	if last := (*calls)[len(*calls)-1]; last.cmd != "userdel --remove olivia" {
		t.Fatalf("calls %v", *calls)
	}
}

func TestHostAccountCreateRefuses(t *testing.T) {
	calls, run := recorder("")
	h := HostAccounts{Run: run, Exists: func(n string) bool { return n == "taken" }}
	for _, c := range []struct{ name, pw, want string }{
		{"Olivia", "a long password", "lower-case"},
		{"root", "a long password", "taken"},
		{"testudo", "a long password", "taken"},
		{"-x", "a long password", "lower-case"},
		{"olivia", "short", "at least 10"},
		{"olivia", "a long\npassword", "line break"},
		{"taken", "a long password", "exists already"},
	} {
		if err := h.Create(c.name, c.pw); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q/%q: %v, want %q", c.name, c.pw, err, c.want)
		}
	}
	if len(*calls) != 0 {
		t.Fatalf("a refused account ran %v", *calls)
	}
}

func TestHostAccountMembers(t *testing.T) {
	f := filepath.Join(t.TempDir(), "group")
	os.WriteFile(f, []byte("root:x:0:\ntestudo-admin:x:998:olivia,noah\nusers:x:100:olivia\n"), 0o644)
	if got := strings.Join((HostAccounts{GroupFile: f}).Members(), ","); got != "olivia,noah" {
		t.Fatalf("members %q", got)
	}
	os.WriteFile(f, []byte("testudo-admin:x:998:\n"), 0o644)
	if got := (HostAccounts{GroupFile: f}).Members(); len(got) != 0 {
		t.Fatalf("members %v", got)
	}
}

// h asks for a name and the password twice; the password is never on the
// screen; a short or mismatched one is asked for again; Esc gives up.
func TestScreenBreakGlass(t *testing.T) {
	var made string
	m := New(Deps{Version: "t", Gather: func() Snapshot { return Snapshot{} },
		HostAccount: func(n, p string) error { made = n + "/" + p; return nil }})
	m = run(t, m, snapMsg(Snapshot{Ports: []Port{{Device: "port1", Link: "up"}}}))
	if !strings.Contains(m.View(), "no host account yet: press h") {
		t.Fatalf("no hint:\n%s", m.View())
	}
	m = run(t, m, keys("h"))
	m = run(t, m, keys("noah"))
	m = run(t, m, tea.KeyMsg{Type: tea.KeySpace}) // no spaces in a name
	m = run(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = run(t, m, keys("short"))
	m = run(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "at least 10") {
		t.Fatalf("short password taken:\n%s", m.View())
	}
	m = run(t, m, keys("correct horse"))
	if strings.Contains(m.View(), "correct") || !strings.Contains(m.View(), "*************") {
		t.Fatalf("the password shows:\n%s", m.View())
	}
	m = run(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = run(t, m, keys("correct hors"))
	m = run(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "differ") || made != "" {
		t.Fatalf("mismatch taken (%q):\n%s", made, m.View())
	}
	m = run(t, m, keys("correct"))
	m = run(t, m, tea.KeyMsg{Type: tea.KeySpace})
	m = run(t, m, keys("horse"))
	m = run(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = run(t, m, keys("correct horse"))
	m = run(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if made != "noah/correct horse" {
		t.Fatalf("made %q", made)
	}
	if strings.Contains(m.View(), "correct horse") {
		t.Fatal("the password shows after the account was made")
	}
	m = run(t, m, keys("h"))
	m = run(t, m, keys("x"))
	m = run(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.mode != modeNormal {
		t.Fatal("Esc did not give up")
	}
}
