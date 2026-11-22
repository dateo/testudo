package cluster

import (
	"crypto/tls"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestMembersCopyTheLeadersSources: a member gets the leader's copy of an
// IPS rule source (compressed on the way) and of an intelligence source,
// by hash; nobody outside the cluster does.
func TestMembersCopyTheLeadersSources(t *testing.T) {
	dir := t.TempDir()
	rules := strings.Repeat("alert tcp any any -> any any (msg:\"x\"; sid:1;)\n", 2000)
	records := "\x1f\x8b not really gzip"
	os.WriteFile(filepath.Join(dir, "source.rules"), []byte(rules), 0o600)
	os.WriteFile(filepath.Join(dir, "records.json.gz"), []byte(records), 0o600)
	files := func(name, sha string) func(string) (string, string, bool) {
		return func(id string) (string, string, bool) {
			return filepath.Join(dir, name), sha, id == "et"
		}
	}
	a, b, c := trio(t, func(cfg *Config) {
		cfg.IPSRules = files("source.rules", "r1")
		cfg.IntelRecords = files("records.json.gz", "i1")
	})
	l := leaderOf(t, a, b, c)
	var member *box
	for _, n := range []*box{a, b, c} {
		if n != l {
			member = n
			break
		}
	}
	get := func(path, etag string) (*http.Response, string) {
		t.Helper()
		h := http.Header{}
		if etag != "" {
			h.Set("If-None-Match", etag)
		}
		res, ok, err := member.mgr.LeaderGet(ctx, path, h)
		if !ok || err != nil {
			t.Fatalf("%s: %v %v", path, ok, err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res, string(body)
	}
	res, body := get("/cluster/v1/ips-rules/et", "")
	if res.StatusCode != 200 || body != rules || res.Header.Get("ETag") != `"r1"` || !res.Uncompressed {
		t.Errorf("rules: %d, %d bytes, etag %s, compressed %v", res.StatusCode, len(body), res.Header.Get("ETag"), res.Uncompressed)
	}
	if res, _ := get("/cluster/v1/ips-rules/et", `"r1"`); res.StatusCode != http.StatusNotModified {
		t.Errorf("current rules: %d", res.StatusCode)
	}
	if res, _ := get("/cluster/v1/ips-rules/other", ""); res.StatusCode != http.StatusNotFound {
		t.Errorf("unknown source: %d", res.StatusCode)
	}
	res, body = get("/cluster/v1/intel/et", "")
	if res.StatusCode != 200 || body != records || res.Uncompressed {
		t.Errorf("records: %d %q compressed %v", res.StatusCode, body, res.Uncompressed)
	}
	anon := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	if res, err := anon.Get("https://" + l.cfg.APIBind + "/cluster/v1/ips-rules/et"); err == nil {
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("rules without a member certificate: %d", res.StatusCode)
		}
	}
}

// TestSendToOneMember: a member's post reaches exactly the member it names,
// which learns who sent it; nobody outside the cluster can post.
func TestSendToOneMember(t *testing.T) {
	got := map[string]string{}
	var mu sync.Mutex
	a, b, c := trio(t, func(cfg *Config) {
		me := cfg.ID
		cfg.LANIdentity = func(from string, body []byte) error {
			mu.Lock()
			defer mu.Unlock()
			got[me] = from + " " + string(body)
			return nil
		}
	})
	if err := a.mgr.SendTo(ctx, b.id, "/cluster/v1/lanid", []string{"x"}); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	if got[b.id] != a.id+` ["x"]` || got[c.id] != "" || got[a.id] != "" {
		t.Errorf("received: %q", got)
	}
	mu.Unlock()
	if err := a.mgr.Ping(ctx, b.id); err != nil {
		t.Errorf("ping a member: %v", err)
	}
	if err := a.mgr.SendTo(ctx, "nobody", "/cluster/v1/lanid", nil); err == nil {
		t.Error("sent to a member that is not there")
	}
	anon := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	if res, err := anon.Post("https://"+b.cfg.APIBind+"/cluster/v1/lanid", "application/json", strings.NewReader("[]")); err == nil {
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("a post without a member certificate: %d", res.StatusCode)
		}
	}
}
