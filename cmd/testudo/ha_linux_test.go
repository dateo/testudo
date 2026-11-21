//go:build linux

package main

import (
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/testnet"
)

// TestFenceCheck: the fence command answers for a reachable witness and
// refuses without one; with the cluster check it asks the daemon.
func TestFenceCheck(t *testing.T) {
	if testnet.Isolate(t) {
		return
	}
	testnet.Must(t, exec.Command("ip", "link", "set", "lo", "up").Run())
	if err := fenceCheck([]string{"192.0.2.77", "127.0.0.1"}, false, "", time.Second); err != nil {
		t.Errorf("a reachable witness: %v", err)
	}
	if err := fenceCheck([]string{"::1"}, false, "", time.Second); err != nil {
		t.Errorf("an IPv6 witness: %v", err)
	}
	if err := fenceCheck([]string{"192.0.2.77"}, false, "", 300*time.Millisecond); err == nil {
		t.Error("an unreachable witness was enough")
	}
	dir := t.TempDir()
	quorum := false
	ln, err := net.Listen("unix", filepath.Join(dir, "control.sock"))
	testnet.Must(t, err)
	defer ln.Close()
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/cluster" {
			http.NotFound(w, r)
			return
		}
		if quorum {
			w.Write([]byte(`{"member":true,"quorum":true}`))
		} else {
			w.Write([]byte(`{"member":true,"quorum":false}`))
		}
	}))
	if err := fenceCheck(nil, true, dir, time.Second); err == nil || !strings.Contains(err.Error(), "majority") {
		t.Errorf("without quorum: %v", err)
	}
	quorum = true
	if err := fenceCheck(nil, true, dir, time.Second); err != nil {
		t.Errorf("with quorum: %v", err)
	}
	if err := fenceCheck(nil, true, t.TempDir(), time.Second); err == nil {
		t.Error("no daemon was a yes")
	}
}
