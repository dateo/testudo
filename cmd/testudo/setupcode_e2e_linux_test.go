//go:build linux

package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/testnet"
)

// TestSetupCodeEndToEnd: a node started with --first-admin=code makes no
// user; the code is served over the control socket only; the login page
// asks for it; a wrong code is refused; the right one makes the
// administrator, signs them in and leads to the first-setup wizard; then
// the node is set up and the login page is the usual one.
func TestSetupCodeEndToEnd(t *testing.T) {
	bin := os.Getenv("TESTUDO_E2E_BIN")
	if bin == "" {
		t.Skip("TESTUDO_E2E_BIN is not set")
	}
	if testnet.Isolate(t) {
		return
	}
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	testnet.Must(t, exec.Command("ip", "link", "set", "lo", "up").Run())
	dir := t.TempDir()
	var stderr strings.Builder
	cmd := exec.Command(bin, "web", "--listen", "127.0.0.1:18087", "--storage", dir, "--db", filepath.Join(dir, "testudo.db"), "--default-data", "none")
	cmd.Env = append(os.Environ(), "HOME="+dir, "TESTUDO_FIRST_ADMIN=code")
	cmd.Stderr = &stderr
	testnet.Must(t, cmd.Start())
	defer func() {
		cmd.Process.Signal(os.Interrupt)
		cmd.Wait()
		if t.Failed() {
			t.Logf("daemon stderr:\n%s", stderr.String())
		}
	}()
	base := "http://127.0.0.1:18087"
	plain := &http.Client{Timeout: 10 * time.Second}
	sock := filepath.Join(dir, "control.sock")
	control := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}}}
	setup := func(hc *http.Client, at string) map[string]any {
		t.Helper()
		res, err := hc.Get(at + "/api/setup")
		if err != nil {
			return nil
		}
		defer res.Body.Close()
		var m map[string]any
		json.NewDecoder(res.Body).Decode(&m)
		return m
	}
	var code string
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline) && code == ""; time.Sleep(200 * time.Millisecond) {
		if m := setup(control, "http://testudo"); m != nil && m["pending"] == true {
			code, _ = m["code"].(string)
		}
	}
	if code == "" {
		t.Fatal("no setup code over the control socket")
	}
	if strings.Contains(stderr.String(), code) || strings.Contains(stderr.String(), "password:") {
		t.Fatal("the code or a password went to the log")
	}
	if m := setup(plain, base); m["pending"] != true || m["code"] != nil {
		t.Fatalf("over HTTP: %v (the code must not be served)", m)
	}
	res, err := plain.Get(base + "/login")
	testnet.Must(t, err)
	page, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(page), `name="setup_code"`) {
		t.Fatal("the login page does not ask for the setup code")
	}

	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	claim := func(c, pw2 string) *http.Response {
		t.Helper()
		res, err := hc.PostForm(base+"/login", url.Values{"step": {"setup"}, "setup_code": {c}, "username": {"olivia"},
			"password": {"a long enough password"}, "password2": {pw2}})
		testnet.Must(t, err)
		res.Body.Close()
		return res
	}
	if r := claim("AAAA-BBBB-CCCC", "a long enough password"); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong code: %d", r.StatusCode)
	}
	if r := claim(code, "another password"); r.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("passwords differ: %d", r.StatusCode)
	}
	r := claim(strings.ToLower(code), "a long enough password")
	if r.StatusCode != http.StatusSeeOther || r.Header.Get("Location") != "/?setup=1" {
		t.Fatalf("claim: %d %s", r.StatusCode, r.Header.Get("Location"))
	}
	res, err = hc.Get(base + "/api/me")
	testnet.Must(t, err)
	var me map[string]any
	json.NewDecoder(res.Body).Decode(&me)
	res.Body.Close()
	if me["user"] != "olivia" || me["role"] != "admin" {
		t.Fatalf("after the claim: %v", me)
	}
	if m := setup(control, "http://testudo"); m["pending"] != false || m["code"] != nil {
		t.Fatalf("after the claim: %v", m)
	}
	if r := claim(code, "a long enough password"); r.StatusCode != http.StatusSeeOther || r.Header.Get("Location") != "/login" {
		t.Fatalf("a second claim: %d %s", r.StatusCode, r.Header.Get("Location"))
	}
	res, err = plain.Get(base + "/login")
	testnet.Must(t, err)
	page, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(page), `name="setup_code"`) {
		t.Fatal("the login page still asks for the setup code")
	}
}
