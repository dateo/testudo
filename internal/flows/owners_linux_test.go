//go:build linux

package flows

import (
	"net"
	"os"
	"strings"
	"syscall"
	"testing"
)

// A socket this process holds is named after this process: the scan the
// privileged helper runs for the unprivileged engine (ProcMatcher.Owners).
func TestSocketOwnersNamesTheHolder(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	f, err := ln.(*net.TCPListener).File()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var st syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
		t.Fatal(err)
	}
	comm, _ := os.ReadFile("/proc/self/comm")
	want := strings.TrimSpace(string(comm))
	if got := SocketOwners()[st.Ino]; got != want {
		t.Fatalf("owner of the listener's socket: %q, want %q", got, want)
	}
	// The matcher takes what Owners returns instead of scanning itself.
	m := NewProcMatcher()
	m.Owners = func() (map[uint64]string, error) { return map[uint64]string{st.Ino: "from-helper"}, nil }
	m.Refresh()
	port := uint16(ln.Addr().(*net.TCPAddr).Port)
	if got := m.Lookup("tcp", "127.0.0.1", port); got != "from-helper" {
		t.Fatalf("lookup through Owners: %q", got)
	}
}
