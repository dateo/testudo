//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/testnet"
)

// TestHTTPSResourceNeedsGrant puts web applications behind the real proxy
// as https access resources (docs/decisions/0036-access-by-name.md, DA4;
// issue #14) and visits them like a browser: a person under a policy
// without approval gets through after the console's login, one without
// access is refused and audited, one with a grant gets through until the
// grant is gone; the backend and the proxy's access log name the person
// and the grant. A second resource speaks HTTPS to a self-signed backend
// (skip_verify, issue #12).
func TestHTTPSResourceNeedsGrant(t *testing.T) {
	bin := os.Getenv("TESTUDO_E2E_BIN")
	if bin == "" {
		t.Skip("TESTUDO_E2E_BIN is not set")
	}
	if _, err := exec.LookPath("traefik"); err != nil {
		t.Skip("traefik is not installed")
	}
	if testnet.Isolate(t) {
		return
	}
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	const console = "http://127.0.0.1:18080"
	const wiki, legacy = "https://wiki.corp.example:8443", "https://legacy.corp.example:8443"
	// The applications say who the proxy told them the visitor is, and
	// under which grant.
	echo := func(name string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "%s: %s under %s at %s", name, r.Header.Get("X-Forwarded-User"), r.Header.Get("X-Testudo-Grant"), r.URL.RequestURI())
		})
	}
	plain := &http.Server{Addr: "127.0.0.1:9000", Handler: echo("wiki")}
	go plain.ListenAndServe()
	defer plain.Close()
	selfSigned := httptest.NewUnstartedServer(echo("legacy"))
	ln, err := net.Listen("tcp", "127.0.0.1:9443")
	if err != nil {
		t.Fatal(err)
	}
	selfSigned.Listener = ln
	selfSigned.StartTLS()
	defer selfSigned.Close()

	dir := t.TempDir()
	var stderr bytes.Buffer
	cmd := exec.Command(bin, "web", "--listen", "127.0.0.1:18080", "--storage", dir, "--db", filepath.Join(dir, "testudo.db"),
		"--allow-netops-write", "--public-url", console)
	cmd.Env = append(os.Environ(), "HOME="+dir)
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cmd.Process.Signal(os.Interrupt)
		done := make(chan struct{})
		go func() { cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			cmd.Process.Kill()
		}
		if t.Failed() {
			t.Logf("daemon stderr:\n%s", stderr.String())
		}
	}()

	type browser struct{ *http.Client }
	newBrowser := func() browser {
		jar, _ := cookiejar.New(nil)
		// Every host name is this machine; the port decides who answers.
		dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
			_, port, _ := net.SplitHostPort(addr)
			return (&net.Dialer{}).DialContext(ctx, network, "127.0.0.1:"+port)
		}
		// The proxy presents a certificate of the appliance's own
		// authority; the test's browser does not know that authority.
		return browser{&http.Client{Jar: jar, Timeout: 20 * time.Second,
			Transport:     &http.Transport{DialContext: dial, DisableKeepAlives: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	}
	do := func(b browser, method, target string, body any, hdr ...string) (int, string, http.Header) {
		t.Helper()
		var rd io.Reader
		ctype := ""
		switch v := body.(type) {
		case nil:
		case url.Values:
			rd, ctype = strings.NewReader(v.Encode()), "application/x-www-form-urlencoded"
		default:
			js, _ := json.Marshal(v)
			rd, ctype = bytes.NewReader(js), "application/json"
		}
		req, _ := http.NewRequest(method, target, rd)
		if ctype != "" {
			req.Header.Set("Content-Type", ctype)
		}
		for i := 0; i+1 < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		res, err := b.Do(req)
		if err != nil {
			return 0, err.Error(), nil
		}
		defer res.Body.Close()
		data, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(data), res.Header
	}
	admin := newBrowser()
	pw := ""
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline) && pw == ""; time.Sleep(100 * time.Millisecond) {
		if m := regexp.MustCompile(`password: (\S+)`).FindStringSubmatch(stderr.String()); m != nil {
			if status, _, _ := do(admin, "GET", console+"/login", nil); status == 200 {
				pw = m[1]
			}
		}
	}
	if pw == "" {
		t.Fatalf("the console did not come up:\n%s", stderr.String())
	}
	if status, _, _ := do(admin, "POST", console+"/login", url.Values{"username": {"testudo"}, "password": {pw}}); status != http.StatusSeeOther {
		t.Fatalf("admin login: %d", status)
	}
	write := func(method, path string, body any, hdr ...string) map[string]any {
		t.Helper()
		status, data, h := do(admin, method, console+"/api/v1"+path, body, hdr...)
		if status/100 != 2 {
			t.Fatalf("%s %s: %d %s", method, path, status, data)
		}
		if h.Get("Testudo-Pending") != "" {
			if s, d, _ := do(admin, "POST", console+"/api/v1/apply/confirm", nil); s != 204 {
				t.Fatalf("confirm: %d %s", s, d)
			}
		}
		var m map[string]any
		json.Unmarshal([]byte(data), &m)
		return m
	}

	// Three local users: alice under a policy, carol under a grant, bob
	// with nothing.
	var roles []map[string]any
	_, rolesRaw, _ := do(admin, "GET", console+"/api/v1/roles", nil)
	json.Unmarshal([]byte(rolesRaw), &roles)
	readOnly := ""
	for _, r := range roles {
		if r["name"] == "read-only" {
			readOnly = r["id"].(string)
		}
	}
	users := map[string]map[string]any{}
	for _, name := range []string{"alice", "bob", "carol"} {
		users[name] = write("POST", "/users", map[string]any{"name": name, "username": name, "source": "local", "roles": []string{readOnly}})
		write("POST", "/users/"+users[name]["id"].(string)+"/password", map[string]string{"password": name + "-Passw0rd-for-test"})
	}

	// The listener, its certificate from the appliance's authority, and
	// the two resources.
	zone := write("POST", "/zones", map[string]any{"name": "wan", "default_action": "drop"})
	svc := write("POST", "/lb-services", map[string]any{"name": "web-tls", "enabled": true, "zone": zone["id"], "port": 8443, "protocol": "https", "mode": "proxy"})
	issued := write("POST", "/pki/issue", map[string]any{"domains": []string{"wiki.corp.example", "legacy.corp.example"}})
	issued["name"] = "corp"
	delete(issued, "not_after")
	cert := write("POST", "/certificates", issued)
	resource := func(name, port string, extra map[string]any) map[string]any {
		body := map[string]any{"name": name, "type": "https", "target": "127.0.0.1", "names": []string{name + ".corp.example"},
			"protocol": "tcp", "ports": port, "listeners": []string{svc["id"].(string)}, "certificate": cert["id"]}
		maps.Copy(body, extra)
		return write("POST", "/access-resources", body)
	}
	wikiRes := resource("wiki", "9000", nil)
	legacyRes := resource("legacy", "9443", map[string]any{"backend_tls": "skip_verify"})
	policy := func(res map[string]any, name, user string, approval bool) map[string]any {
		steps := []map[string]any{{"type": "who", "users": []string{users[user]["id"].(string)}}}
		if approval {
			steps = append(steps, map[string]any{"type": "approval"})
		}
		steps = append(steps, map[string]any{"type": "grant", "max_duration": "8h"})
		return write("POST", "/access-policies", map[string]any{"name": name, "resource": res["id"], "steps": steps})
	}
	alicePolicy := policy(wikiRes, "wiki-for-alice", "alice", false)
	policy(legacyRes, "legacy-for-alice", "alice", false)
	policy(wikiRes, "wiki-for-carol", "carol", true)

	// visit goes to a page and follows the redirects through the console's
	// login, and returns what the application finally answered.
	visit := func(b browser, page, user string) (int, string) {
		t.Helper()
		at := page
		status, body, h := do(b, "GET", at, nil)
		for hops := 0; status/100 == 3 && hops < 8; hops++ {
			base, _ := url.Parse(at)
			next, err := base.Parse(h.Get("Location"))
			if err != nil {
				t.Fatalf("redirect to %q", h.Get("Location"))
			}
			at = next.String()
			if next.Path == "/login" {
				status, body, h = do(b, "POST", at, url.Values{"username": {user}, "password": {user + "-Passw0rd-for-test"}})
				continue
			}
			status, body, h = do(b, "GET", at, nil)
		}
		return status, body
	}
	// The proxy may still be starting.
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(250 * time.Millisecond) {
		if status, _, _ := do(newBrowser(), "GET", wiki+"/", nil); status == http.StatusFound {
			break
		}
	}

	// 1. Without a login: sent to the console.
	status, _, h := do(newBrowser(), "GET", wiki+"/page", nil)
	if status != http.StatusFound || !strings.HasPrefix(h.Get("Location"), console+"/access/login?") {
		t.Fatalf("first visit: %d %q", status, h.Get("Location"))
	}

	// 2. alice, under her policy: through, named, the policy as the grant.
	ab := newBrowser()
	want := fmt.Sprintf("wiki: alice under %s at /page?x=1", alicePolicy["id"])
	if status, body := visit(ab, wiki+"/page?x=1", "alice"); status != 200 || body != want {
		t.Fatalf("alice: %d %q, want %q", status, body, want)
	}
	// The same through HTTPS to a self-signed backend.
	if status, body := visit(ab, legacy+"/", "alice"); status != 200 || !strings.HasPrefix(body, "legacy: alice under ") {
		t.Errorf("alice on the HTTPS backend: %d %q", status, body)
	}

	// 3. bob: logged in, no access, refused and audited.
	if status, body := visit(newBrowser(), wiki+"/", "bob"); status != http.StatusForbidden || !strings.Contains(body, "no access to wiki") {
		t.Errorf("bob: %d %q", status, body)
	}
	if _, audit, _ := do(admin, "GET", console+"/api/v1/audit?limit=100", nil); !strings.Contains(audit, "access_denied") {
		t.Errorf("no access_denied in the audit log")
	}

	// 4. carol: her policy needs an approval. Before it, refused; she asks
	//    in the console, the admin approves, she gets through under the
	//    grant (she has no WireGuard peer: a browser is enough); revoked,
	//    refused again.
	cb := newBrowser()
	if status, _ := visit(cb, wiki+"/", "carol"); status != http.StatusForbidden {
		t.Fatalf("carol before asking: %d", status)
	}
	status, data, _ := do(cb, "POST", console+"/api/pam/request", map[string]any{"resource_id": wikiRes["id"], "ttl_sec": 3600,
		"justification": "edit the runbook"})
	var req map[string]any
	json.Unmarshal([]byte(data), &req)
	if status != 200 || req["state"] != "pending" {
		t.Fatalf("carol's request: %d %s", status, data)
	}
	if status, data, _ := do(admin, "POST", console+"/api/pam/approve", map[string]any{"grant_id": req["id"]}); status != 200 {
		t.Fatalf("approve: %d %s", status, data)
	}
	var body string
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(250 * time.Millisecond) {
		if status, body, _ = do(cb, "GET", wiki+"/", nil); status == 200 {
			break
		}
	}
	if status != 200 || !strings.HasPrefix(body, "wiki: carol under ") || strings.HasSuffix(body, "under  at /") {
		t.Fatalf("carol under her grant: %d %q", status, body)
	}
	if status, data, _ := do(admin, "POST", console+"/api/pam/revoke", map[string]any{"grant_id": req["id"], "reason": "done"}); status != 200 {
		t.Fatalf("revoke: %d %s", status, data)
	}
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(250 * time.Millisecond) {
		if status, _, _ = do(cb, "GET", wiki+"/", nil); status == http.StatusForbidden {
			break
		}
	}
	if status != http.StatusForbidden {
		t.Errorf("carol after her grant was revoked: %d", status)
	}

	// 5. The proxy's access log names the person and the grant.
	logFile := filepath.Join(dir, "proxy", "access.log")
	var accessLog string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(250 * time.Millisecond) {
		b, _ := os.ReadFile(logFile)
		if accessLog = string(b); strings.Contains(accessLog, alicePolicy["id"].(string)) {
			break
		}
	}
	if !strings.Contains(accessLog, `"alice"`) || !strings.Contains(accessLog, alicePolicy["id"].(string)) {
		t.Errorf("the access log does not name alice and her policy:\n%s", accessLog)
	}
}
