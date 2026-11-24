package v3

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/radrender"
)

// fakeDecider stands in for Testudo's decision API: per MAC it accepts
// with a VLAN, rejects, or fails (500), and it counts accounting.
type fakeDecider struct {
	mu       sync.Mutex
	acctFail bool
	acct     int
	bodies   []map[string]any
}

func (f *fakeDecider) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	json.Unmarshal(raw, &body)
	f.mu.Lock()
	f.bodies = append(f.bodies, body)
	acctFail := f.acctFail
	if r.URL.Path == "/v1/accounting" && !acctFail {
		f.acct++
	}
	f.mu.Unlock()
	mac := attr(body, "Testudo-MAC")
	switch {
	case r.URL.Path == "/v1/accounting" && acctFail:
		w.WriteHeader(http.StatusInternalServerError)
	case r.URL.Path == "/v1/accounting":
		w.WriteHeader(http.StatusNoContent)
	case strings.HasSuffix(mac, ":01"):
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"reply:Tunnel-Type":"VLAN","reply:Tunnel-Medium-Type":"IEEE-802","reply:Tunnel-Private-Group-Id":"20","control:Testudo-Decision":"accept"}`))
	case strings.HasSuffix(mac, ":02"):
		w.WriteHeader(http.StatusUnauthorized)
	default:
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// attr reads one attribute's first value from an rlm_rest JSON body.
func attr(body map[string]any, name string) string {
	a, ok := body[name].(map[string]any)
	if !ok {
		return ""
	}
	vs, _ := a["value"].([]any)
	if len(vs) == 0 {
		return ""
	}
	s, _ := vs[0].(string)
	return s
}

// TestMABFlows runs Testudo's FreeRADIUS with the rendered configuration
// against a fake decision API and sends real requests with radclient:
// accept with a VLAN, an explicit reject, each fail mode when the API
// fails, quarantine from the fallback table, and accounting buffered while
// the API fails and replayed when it answers again. Needs Docker and
// TESTUDO_FREERADIUS_IMAGE (see TestRadiusdAcceptsTheConfig).
func TestMABFlows(t *testing.T) {
	image := os.Getenv("TESTUDO_FREERADIUS_IMAGE")
	if image == "" {
		t.Skip("TESTUDO_FREERADIUS_IMAGE is not set")
	}
	vlan := func(v string) []radrender.Attr {
		return []radrender.Attr{{Name: "Tunnel-Type", Value: "VLAN"}, {Name: "Tunnel-Medium-Type", Value: "IEEE-802"}, {Name: "Tunnel-Private-Group-Id", Value: v}}
	}
	in := base()
	in.Methods = radrender.Methods{MAB: true}
	in.Clients = []radrender.Client{{Name: "test-switch", Prefixes: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}, Secret: "switch-secret", Vendor: "generic"}}
	in.Fallback = radrender.Fallback{
		Quarantined:  []string{"aa:bb:cc:00:00:05"},
		Quarantine:   &radrender.Reply{Role: "Quarantine", PerClient: map[string][]radrender.Attr{"test-switch": vlan("999")}},
		Registration: &radrender.Reply{Role: "Registration", PerClient: map[string][]radrender.Attr{"test-switch": vlan("900")}},
		Scopes:       []radrender.FallbackScope{{Name: "everywhere", Mode: "enforce"}},
	}

	type want struct {
		mac    string
		answer string // Access-Accept, Access-Reject, or "" for no answer
		vlan   string
	}
	for _, tc := range []struct {
		mode  string
		wants []want
	}{
		{radrender.FailDefaults, []want{
			{"AA-BB-CC-00-00-01", "Access-Accept", "20"},  // Testudo: accept, VLAN 20
			{"aabb.cc00.0002", "Access-Reject", ""},       // Testudo: reject
			{"AABBCC000003", "Access-Accept", "900"},      // Testudo fails: registration
			{"aa:bb:cc:00:00:05", "Access-Accept", "999"}, // Testudo fails, quarantined
		}},
		{radrender.FailReject, []want{
			{"AA-BB-CC-00-00-01", "Access-Accept", "20"},
			{"AABBCC000003", "Access-Reject", ""},
		}},
		{radrender.FailNoAnswer, []want{
			{"AA-BB-CC-00-00-01", "Access-Accept", "20"},
			{"AABBCC000003", "", ""},
		}},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			in := in
			in.FailMode = tc.mode
			dec := &fakeDecider{}
			ctr := startRadiusd(t, image, in, dec)
			for _, w := range tc.wants {
				got, vlanGot := radclientAuth(t, ctr, w.mac)
				if got != w.answer || vlanGot != w.vlan {
					t.Errorf("%s: got %q VLAN %q, want %q VLAN %q", w.mac, got, vlanGot, w.answer, w.vlan)
				}
			}
			if tc.mode != radrender.FailDefaults {
				return
			}
			// What FreeRADIUS sends Testudo: the request and the MAC it read.
			dec.mu.Lock()
			first := dec.bodies[0]
			dec.mu.Unlock()
			if attr(first, "Testudo-MAC") != "aa:bb:cc:00:00:01" || attr(first, "Calling-Station-Id") == "" {
				t.Errorf("the decision request lacks the normalised MAC: %v", first)
			}
			// Accounting while Testudo fails is answered and kept, then replayed.
			dec.mu.Lock()
			dec.acctFail = true
			dec.mu.Unlock()
			if got := radclientAcct(t, ctr, "AA-BB-CC-00-00-01"); got != "Accounting-Response" {
				t.Fatalf("accounting while Testudo fails: %q", got)
			}
			dec.mu.Lock()
			dec.acctFail = false
			dec.mu.Unlock()
			deadline := time.Now().Add(20 * time.Second)
			for {
				dec.mu.Lock()
				n := dec.acct
				dec.mu.Unlock()
				if n >= 1 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("the buffered accounting was not replayed within 20s")
				}
				time.Sleep(250 * time.Millisecond)
			}
		})
	}
}

func startRadiusd(t *testing.T, image string, in radrender.Input, dec http.Handler) string {
	t.Helper()
	files, err := New().Render(in)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	conf := filepath.Join(dir, "conf")
	for _, p := range files.Paths() {
		path := filepath.Join(conf, p)
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, files[p].Data, 0o644)
	}
	for _, d := range []string{"state/detail", "log", "sock"} {
		os.MkdirAll(filepath.Join(dir, d), 0o777)
		os.Chmod(filepath.Join(dir, d), 0o777)
	}
	sock := filepath.Join(dir, "sock", "decide.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(sock, 0o777)
	srv := &http.Server{Handler: dec}
	go srv.Serve(l)
	t.Cleanup(func() { srv.Close() })

	name := fmt.Sprintf("testudo-radtest-%d", time.Now().UnixNano())
	debug := []string{"-f", "-l", "stdout"}
	if os.Getenv("TESTUDO_RADIUSD_DEBUG") != "" {
		debug = []string{"-X"}
	}
	args := []string{"run", "-d", "--rm", "--name", name, "--network", "none",
		"-v", conf + ":" + in.ConfDir + ":ro",
		"-v", filepath.Join(dir, "state") + ":" + in.StateDir,
		"-v", filepath.Join(dir, "log") + ":" + in.LogDir,
		"-v", filepath.Join(dir, "sock") + ":" + filepath.Dir(in.Decision),
		"--tmpfs", "/run/testudo-radius",
		image, in.Prefix + "/sbin/radiusd", "-d", in.ConfDir}
	out, err := exec.Command("docker", append(args, debug...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("docker run: %v\n%s", err, out)
	}
	t.Cleanup(func() {
		if t.Failed() {
			logs, _ := exec.Command("docker", "logs", name).CombinedOutput()
			n := 60
			if os.Getenv("TESTUDO_RADIUSD_DEBUG") != "" {
				n = 400
			}
			t.Logf("radiusd:\n%s", tail(string(logs), n))
		}
		exec.Command("docker", "rm", "-f", name).Run()
	})
	// Ready when Status-Server answers.
	deadline := time.Now().Add(15 * time.Second)
	for {
		o, _ := exec.Command("docker", "exec", name, "sh", "-c",
			`echo 'Message-Authenticator = 0x00' | `+in.Prefix+`/bin/radclient -t 1 -r 1 127.0.0.1:18121 status `+healthSecret).CombinedOutput()
		if strings.Contains(string(o), "Access-Accept") {
			return name
		}
		if time.Now().After(deadline) {
			t.Fatalf("radiusd did not answer Status-Server:\n%s", o)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// radclientAuth sends a MAB request for mac and returns the answer and the
// VLAN in it.
func radclientAuth(t *testing.T, ctr, mac string) (answer, vlan string) {
	t.Helper()
	user := strings.ToLower(strings.NewReplacer("-", "", ":", "", ".", "").Replace(mac))
	req := fmt.Sprintf(`User-Name = "%s", User-Password = "%s", Calling-Station-Id = "%s", NAS-Port-Id = "ge-0/0/1", Service-Type = Call-Check, Message-Authenticator = 0x00`, user, user, mac)
	out, _ := exec.Command("docker", "exec", ctr, "sh", "-c",
		"echo '"+req+"' | /usr/lib/testudo/freeradius/bin/radclient -x -t 2 -r 1 127.0.0.1:1812 auth switch-secret").CombinedOutput()
	s := string(out)
	for _, a := range []string{"Access-Accept", "Access-Reject"} {
		if strings.Contains(s, "Received "+a) {
			answer = a
		}
	}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Tunnel-Private-Group-Id") {
			if _, v, ok := strings.Cut(line, "="); ok {
				vlan = strings.Trim(strings.TrimSpace(v), `"`)
				if i := strings.Index(vlan, ":"); i >= 0 && !strings.Contains(vlan[:i], " ") && len(vlan[:i]) <= 2 {
					vlan = vlan[i+1:] // a tag such as 0:20
				}
			}
		}
	}
	return answer, vlan
}

func radclientAcct(t *testing.T, ctr, mac string) string {
	t.Helper()
	req := fmt.Sprintf(`User-Name = "x", Acct-Status-Type = Start, Acct-Session-Id = "s1", Calling-Station-Id = "%s", Framed-IP-Address = 10.0.0.9`, mac)
	out, _ := exec.Command("docker", "exec", ctr, "sh", "-c",
		"echo '"+req+"' | /usr/lib/testudo/freeradius/bin/radclient -x -t 2 -r 1 127.0.0.1:1813 acct switch-secret").CombinedOutput()
	if strings.Contains(string(out), "Received Accounting-Response") {
		return "Accounting-Response"
	}
	return string(out)
}
