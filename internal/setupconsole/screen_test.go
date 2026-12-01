package setupconsole

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// A port nothing brought up is "off", not "down": a cable in it shows no
// link until it is up.
func TestPortOff(t *testing.T) {
	src := source(t, factoryAPI())
	os.WriteFile(filepath.Join(src.SysNet, "port10", "flags"), []byte("0x1002\n"), 0o644)
	os.WriteFile(filepath.Join(src.SysNet, "port2", "flags"), []byte("0x1003\n"), 0o644)
	snap := src.Gather()
	if snap.Ports[2].Link != "off" || snap.Ports[1].Link != "up" {
		t.Fatalf("links %q %q", snap.Ports[1].Link, snap.Ports[2].Link)
	}
}

// While the daemon does not answer, the screen says what its unit does
// and where to look.
func TestDaemonState(t *testing.T) {
	src := source(t, &fakeAPI{get: map[string]any{}})
	src.Unit = func(name string) string {
		return map[string]string{DaemonUnit: "failed", StateMountUnit: "active"}[name]
	}
	snap := src.Gather()
	if snap.DaemonState != "failed" || snap.StateMount != "active" {
		t.Fatalf("states %q %q", snap.DaemonState, snap.StateMount)
	}
	v := run(t, New(Deps{Version: "1"}), snapMsg(snap)).View()
	for _, want := range []string{"testudo.service failed", "journalctl -u testudo -b"} {
		if !strings.Contains(v, want) {
			t.Errorf("screen has no %q:\n%s", want, v)
		}
	}
	// Answering again: no state asked.
	src = source(t, factoryAPI())
	src.Unit = func(string) string { t.Fatal("asked the unit while the daemon answers"); return "" }
	src.Gather()
}

// No state partition (repart found no room on a small disk): the screen
// says so rather than that the daemon failed.
func TestStateNotMounted(t *testing.T) {
	src := source(t, &fakeAPI{get: map[string]any{}})
	src.Unit = func(name string) string {
		return map[string]string{DaemonUnit: "inactive", StateMountUnit: "failed"}[name]
	}
	v := run(t, New(Deps{Version: "1"}), snapMsg(src.Gather())).View()
	if !strings.Contains(v, "state partition is not mounted (failed)") {
		t.Fatalf("no word on the state partition:\n%s", v)
	}
}

// The screen fills the terminal: the keys on its last line but one, the
// panels as wide as it is.
func TestFullScreen(t *testing.T) {
	m := New(Deps{Version: "1"})
	m = run(t, m, tea.WindowSizeMsg{Width: 120, Height: 33})
	m = run(t, m, snapMsg(Snapshot{Daemon: errors.New("x"), Ports: []Port{{Device: "port1", Link: "up"}}}))
	lines := strings.Split(strings.TrimSuffix(m.View(), "\n"), "\n")
	if len(lines) != 32 || !strings.Contains(lines[len(lines)-1], "b blink") {
		t.Fatalf("%d lines, last %q", len(lines), lines[len(lines)-1])
	}
	for _, l := range lines {
		if w := len([]rune(l)); w > 120 {
			t.Fatalf("a line of %d columns: %q", w, l)
		}
	}
	if !strings.HasSuffix(strings.TrimRight(lines[0], " "), "testudo") || len([]rune(lines[0])) != 120 {
		t.Fatalf("the title bar is not the screen's width: %q", lines[0])
	}
}

// r draws the screen anew, as does every tenth refresh.
func TestRepaint(t *testing.T) {
	m := New(Deps{Version: "1", Gather: func() Snapshot { return Snapshot{} }})
	_, cmd := m.Update(keys("r"))
	if !hasClear(cmd) {
		t.Fatal("r does not clear the screen")
	}
	for i := 1; i <= repaintEvery; i++ {
		nm, cmd := m.Update(tickMsg{})
		m = nm.(Model)
		if hasClear(cmd) != (i == repaintEvery) {
			t.Fatalf("refresh %d: clear %v", i, hasClear(cmd))
		}
	}
}

// hasClear reports tea.ClearScreen among the commands of a batch, by
// identity: the others (the refresh's timer) would wait when run.
func hasClear(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	b, ok := cmd().(tea.BatchMsg)
	if !ok {
		return false
	}
	for _, c := range b {
		if c != nil && reflect.ValueOf(c).Pointer() == reflect.ValueOf(tea.ClearScreen).Pointer() {
			return true
		}
	}
	return false
}
