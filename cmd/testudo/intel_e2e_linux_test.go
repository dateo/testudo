//go:build linux

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/testnet"
)

// TestIntelEndToEnd: sources of the model are fetched into the node's
// store; an intel alias selects a threat category and a country, a GeoIP
// alias is served from the same records, the lookup answers from the
// store, and a source that changes its list changes the kernel's set
// without a model change. A source is asked again only when due.
func TestIntelEndToEnd(t *testing.T) {
	if os.Getenv("TESTUDO_E2E_BIN") == "" {
		t.Skip("TESTUDO_E2E_BIN is not set")
	}
	if testnet.Isolate(t) {
		return
	}
	if os.Geteuid() != 0 {
		t.Skip("needs root for the helper to hold network capabilities")
	}
	testnet.Must(t, exec.Command("ip", "link", "set", "lo", "up").Run())
	var c2 atomic.Pointer[string]
	first := "# c2 servers\n192.0.2.66\n198.51.100.0/25\n"
	c2.Store(&first)
	var asked, notModified atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/c2.txt":
			asked.Add(1)
			body := *c2.Load()
			etag := `"` + string(rune('a'+len(body)%26)) + `"`
			if r.Header.Get("If-None-Match") == etag {
				notModified.Add(1)
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", etag)
			w.Write([]byte(body))
		case "/country.csv":
			w.Write([]byte("203.0.113.0,203.0.113.255,KP\n2001:db8:100::,2001:db8:100:ffff:ffff:ffff:ffff:ffff,KP\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	d := startDaemon(t, 18091)
	d.write("/api/v1/firewall-policies", map[string]any{"name": "default", "default_deny": true, "allow_established": true,
		"allow_loopback": true, "allow_icmp": true})
	d.write("/api/v1/intel-sources", map[string]any{"name": "test-c2", "enabled": true, "importer": "addresses",
		"url": srv.URL + "/c2.txt", "category": "c2", "confidence": 90, "refresh": "5m"})
	d.write("/api/v1/intel-sources", map[string]any{"name": "test-geo", "enabled": true, "importer": "dbip-country-csv",
		"url": srv.URL + "/country.csv", "license": "test data"})
	bad := d.write("/api/v1/aliases", map[string]any{"name": "bad", "type": "intel", "entries": []string{"category:c2&confidence:80"}})
	geo := d.write("/api/v1/aliases", map[string]any{"name": "kp", "type": "geoip", "entries": []string{"KP"}})
	d.write("/api/v1/filter-rules", map[string]any{"name": "drop-c2", "enabled": true, "action": "drop", "direction": "forward",
		"protocol": "any", "destination": []string{bad["id"].(string)}})
	d.write("/api/v1/filter-rules", map[string]any{"name": "drop-kp", "enabled": true, "action": "drop", "direction": "forward",
		"protocol": "any", "source": []string{geo["id"].(string)}})

	elements := func(alias string, v6 bool) string {
		out, err := exec.Command("nft", "list", "table", "inet", "testudo").CombinedOutput()
		testnet.Must(t, err)
		fam := "a4"
		if v6 {
			fam = "a6"
		}
		m := regexp.MustCompile(`set ` + fam + `_` + alias + `_\w+ \{[^}]*?(elements = \{([^}]*)\})?\s*\}`).FindStringSubmatch(string(out))
		if m == nil {
			return ""
		}
		return m[2]
	}
	waitFor := func(what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
			if ok() {
				return
			}
		}
		out, _ := exec.Command("nft", "list", "table", "inet", "testudo").CombinedOutput()
		var rt map[string]any
		d.get("/api/v1/runtime", &rt)
		t.Fatalf("%s did not happen; sources %s:\n%s", what, toJSON(rt["intel"]), out)
	}
	waitFor("the c2 set filled", func() bool {
		e := elements("bad", false)
		return strings.Contains(e, "192.0.2.66") && strings.Contains(e, "198.51.100.0/25")
	})
	waitFor("the GeoIP set filled from the country source", func() bool {
		return strings.Contains(elements("kp", false), "203.0.113.0/24") && strings.Contains(elements("kp", true), "2001:db8:100::/48")
	})
	var info map[string]any
	if d.get("/api/v1/intel/lookup?q=192.0.2.66", &info); !strings.Contains(strings.ToLower(toJSON(info)), `"category":"c2"`) {
		t.Errorf("lookup: %v", info)
	}
	if d.get("/api/v1/intel/lookup?q=203.0.113.9", &info); info["country"] != "KP" {
		t.Errorf("lookup: %v", info)
	}
	var rt map[string]any
	d.get("/api/v1/runtime", &rt)
	if !strings.Contains(toJSON(rt["intel"]), `"records":2`) {
		t.Errorf("runtime: %v", rt["intel"])
	}
	// The list changes; nothing in the model does. The source is asked
	// at its pace: a change of the model's source asks it at once.
	next := "192.0.2.77\n"
	c2.Store(&next)
	before := asked.Load()
	d.write("/api/v1/intel-sources", map[string]any{"name": "test-c2-again", "enabled": true, "importer": "addresses",
		"url": srv.URL + "/c2.txt", "category": "c2", "confidence": 90})
	waitFor("the set followed the list", func() bool { return strings.Contains(elements("bad", false), "192.0.2.77") })
	if asked.Load()-before > 2 {
		t.Errorf("the source was asked %d times for one change", asked.Load()-before)
	}
}
