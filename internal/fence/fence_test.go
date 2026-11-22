package fence

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// bmc is a Redfish controller of one system that powers off a moment
// after it is told to.
type bmc struct {
	mu     sync.Mutex
	state  string
	resets []string
}

func (b *bmc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if u, p, ok := r.BasicAuth(); !ok || u != "admin" || p != "s3cret" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case r.Method == "GET" && r.URL.Path == "/redfish/v1/Systems":
		json.NewEncoder(w).Encode(map[string]any{"Members": []map[string]string{{"@odata.id": "/redfish/v1/Systems/1"}}})
	case r.Method == "GET" && r.URL.Path == "/redfish/v1/Systems/1":
		json.NewEncoder(w).Encode(map[string]string{"PowerState": b.state})
	case r.Method == "POST" && r.URL.Path == "/redfish/v1/Systems/1/Actions/ComputerSystem.Reset":
		var in struct{ ResetType string }
		json.NewDecoder(r.Body).Decode(&in)
		b.resets = append(b.resets, in.ResetType)
		if in.ResetType == "ForceOff" {
			go func() {
				time.Sleep(1500 * time.Millisecond)
				b.mu.Lock()
				b.state = "Off"
				b.mu.Unlock()
			}()
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

func TestRedfish(t *testing.T) {
	b := &bmc{state: "On"}
	srv := httptest.NewTLSServer(b)
	defer srv.Close()
	ca := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}))
	d := Device{Type: "redfish", Address: srv.URL, Username: "admin", Password: "s3cret", CA: ca, Wait: 10 * time.Second}
	ctx := context.Background()
	if st, err := d.Status(ctx); err != nil || st != "On" {
		t.Fatalf("status: %q %v", st, err)
	}
	if err := d.Fence(ctx); err != nil {
		t.Fatal(err)
	}
	if st, _ := d.Status(ctx); st != "Off" || strings.Join(b.resets, ",") != "ForceOff" {
		t.Errorf("after fencing: %s %v", st, b.resets)
	}
	// Reset instead of off; not waited for.
	d.Action = "reboot"
	if err := d.Fence(ctx); err != nil || b.resets[1] != "ForceRestart" {
		t.Errorf("reboot: %v %v", b.resets, err)
	}
	// Wrong credentials, an unknown authority, a node that never goes off.
	bad := d
	bad.Password = "wrong"
	if _, err := bad.Status(ctx); err == nil {
		t.Error("wrong credentials worked")
	}
	untrusted := d
	untrusted.CA = ""
	if _, err := untrusted.Status(ctx); err == nil {
		t.Error("an unknown certificate was trusted")
	}
	b.state = "On"
	stuck := Device{Type: "redfish", Address: srv.URL, Username: "admin", Password: "s3cret", CA: ca, System: "/redfish/v1/Systems/1", Wait: 500 * time.Millisecond}
	if err := stuck.Fence(ctx); err == nil || !strings.Contains(err.Error(), "not off") {
		t.Errorf("an unconfirmed power-off: %v", err)
	}
}

func TestAgent(t *testing.T) {
	dir := t.TempDir()
	old := AgentDirs
	AgentDirs = []string{dir}
	t.Cleanup(func() { AgentDirs = old })
	log := filepath.Join(dir, "stdin.log")
	// A fake agent: records its standard input, is off after "off".
	script := "#!/bin/sh\ncat > " + log + ".tmp\ncat " + log + ".tmp >> " + log + "\n" +
		"grep -q '^action=status' " + log + ".tmp && { [ -f " + dir + "/off ] && exit 2; exit 0; }\n" +
		"grep -q '^action=off' " + log + ".tmp && touch " + dir + "/off\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "fence_test"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	d := Device{Type: "agent", Agent: "fence_test", Address: "10.0.0.9", Username: "admin", Password: "s3cret", Options: []string{"lanplus=1"}}
	ctx := context.Background()
	if st, err := d.Status(ctx); err != nil || st != "On" {
		t.Fatalf("status: %q %v", st, err)
	}
	if err := d.Fence(ctx); err != nil {
		t.Fatal(err)
	}
	if st, _ := d.Status(ctx); st != "Off" {
		t.Errorf("after fencing: %s", st)
	}
	in, _ := os.ReadFile(log)
	if !strings.Contains(string(in), "ip=10.0.0.9\nusername=admin\npassword=s3cret\nlanplus=1\naction=off\n") {
		t.Errorf("the agent got:\n%s", in)
	}
	for _, bad := range []Device{
		{Type: "agent", Agent: "../bin/sh"},
		{Type: "agent", Agent: "fence_test", Options: []string{"action=on"}},
		{Type: "agent", Agent: "fence_test", Options: []string{"x=1\naction=on"}},
		{Type: "agent", Agent: "fence_missing"},
		{Type: "redfish", Address: "bmc1"},
	} {
		if err := bad.Fence(ctx); err == nil {
			t.Errorf("%+v fenced", bad)
		}
	}
}
