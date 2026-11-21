//go:build linux

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/testnet"
)

// testDaemon is a running daemon with an administrator logged in.
type testDaemon struct {
	t    *testing.T
	base string
	hc   *http.Client
}

// startDaemon runs the web daemon on port with writes to the kernel
// allowed, logs in as the first-run administrator and stops it when the
// test ends.
func startDaemon(t *testing.T, port int) *testDaemon {
	t.Helper()
	bin := os.Getenv("TESTUDO_E2E_BIN")
	dir := t.TempDir()
	addr := "127.0.0.1:" + strconv.Itoa(port)
	var stderr bytes.Buffer
	cmd := exec.Command(bin, "web", "--listen", addr, "--storage", dir, "--db", filepath.Join(dir, "testudo.db"), "--allow-netops-write")
	cmd.Env = append(os.Environ(), "HOME="+dir)
	cmd.Stderr = &stderr
	testnet.Must(t, cmd.Start())
	t.Cleanup(func() {
		cmd.Process.Signal(os.Interrupt)
		cmd.Wait()
		if t.Failed() {
			t.Logf("daemon stderr:\n%s", stderr.String())
		}
	})
	var pw string
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline) && pw == ""; time.Sleep(100 * time.Millisecond) {
		if m := regexp.MustCompile(`password: (\S+)`).FindStringSubmatch(stderr.String()); m != nil {
			if c, err := net.DialTimeout("tcp", addr, time.Second); err == nil {
				c.Close()
				pw = m[1]
			}
		}
	}
	if pw == "" {
		t.Fatal("the daemon did not come up")
	}
	jar, _ := cookiejar.New(nil)
	d := &testDaemon{t: t, base: "http://" + addr, hc: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
	res, err := d.hc.PostForm(d.base+"/login", url.Values{"username": {"testudo"}, "password": {pw}})
	testnet.Must(t, err)
	res.Body.Close()
	return d
}

// write creates an object (or calls a POST endpoint) and confirms the
// change.
func (d *testDaemon) write(path string, body any) map[string]any {
	d.t.Helper()
	js, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", d.base+path, bytes.NewReader(js))
	req.Header.Set("Content-Type", "application/json")
	res, err := d.hc.Do(req)
	testnet.Must(d.t, err)
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 201 {
		d.t.Fatalf("POST %s: %d %s", path, res.StatusCode, raw)
	}
	var out map[string]any
	json.Unmarshal(raw, &out)
	creq, _ := http.NewRequest("POST", d.base+"/api/v1/apply/confirm", nil)
	if r2, err := d.hc.Do(creq); err == nil {
		r2.Body.Close()
	}
	return out
}

// get returns the status and the decoded body of a GET.
func (d *testDaemon) get(path string, into any) int {
	d.t.Helper()
	res, err := d.hc.Get(d.base + path)
	testnet.Must(d.t, err)
	defer res.Body.Close()
	json.NewDecoder(res.Body).Decode(into)
	return res.StatusCode
}

func toJSON(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
