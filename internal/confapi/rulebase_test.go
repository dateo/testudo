package confapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confapply"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/fwrender"
)

// The rule base lists the defaults, the filter rules and what other
// objects add, in the kernel's order, each with its owner and place, and
// joins the kernel's counters when the kernel holds exactly that table.
func TestRuleBaseShowsEveryRuleWithItsOwner(t *testing.T) {
	dir := t.TempDir()
	store, err := confstore.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	current := true
	api := &Server{Store: store, Heartbeat: 50 * time.Millisecond,
		Identify: func(r *http.Request) (Identity, bool) { id, ok := users[r.Header.Get("X-User")]; return id, ok }}
	api.RuleBase = func() (RuleBaseInput, error) {
		text, err := fwrender.Render(store.Current(), fwrender.Options{ProtectedTCPPorts: []int{22}})
		if err != nil {
			return RuleBaseInput{}, err
		}
		l := fwrender.ParseListing(string(text))
		// The kernel: every rule counted, its place times ten packets.
		k := map[string][]KernelLine{}
		for _, ln := range l.Lines {
			k[ln.Chain] = append(k[ln.Chain], KernelLine{Comment: ln.Comment, Packets: uint64(ln.Pos * 10), Counted: true})
		}
		return RuleBaseInput{Listing: l, Kernel: k, Current: current}, nil
	}
	eng, err := confapply.New(store, confapply.Options{Dir: dir, Window: time.Hour, Notify: api.Notice}, modelStage{})
	if err != nil {
		t.Fatal(err)
	}
	api.Engine = eng
	srv := httptest.NewServer(api)
	t.Cleanup(func() { srv.Close(); store.Close() })
	r := &rig{t: t, srv: srv, store: store, eng: eng}

	pol := r.mustCreate("admin", "firewall-policies", map[string]any{"name": "defaults", "default_deny": true, "allow_established": true,
		"allow_loopback": true, "log_drops": true})
	ssh := r.mustCreate("admin", "filter-rules", map[string]any{"name": "ssh", "action": "accept", "direction": "in",
		"protocol": "tcp", "ports": []string{"2222"}, "enabled": true, "sequence": 10})

	res := r.do("viewer", "GET", "/api/v1/rulebase", nil)
	if res.status != 200 {
		t.Fatalf("rulebase: %d %s", res.status, res.body)
	}
	out := res.json(t)
	if out["policies"].(map[string]any)["input"] != "drop" || out["current"] != true {
		t.Errorf("policies, current: %s", res.body)
	}
	find := func(chain, kind, part string) map[string]any {
		for _, x := range out["rows"].([]any) {
			row := x.(map[string]any)
			o := row["owner"].(map[string]any)
			if row["chain"] == chain && o["kind"] == kind && (part == "" || o["part"] == part) {
				return row
			}
		}
		t.Fatalf("no %s row of %s %s in %s", chain, kind, part, res.body)
		return nil
	}
	est := find("input", "firewall_policy", "established")
	if est["owner"].(map[string]any)["id"] != pol["id"] || est["place"] != "before" || est["action"] != "accept" {
		t.Errorf("established: %v", est)
	}
	rule := find("input", "filter_rule", "")
	if rule["owner"].(map[string]any)["id"] != ssh["id"] || rule["place"] != "rule" || rule["owner"].(map[string]any)["name"] != "ssh" {
		t.Errorf("filter rule: %v", rule)
	}
	if rule["packets"] != rule["pos"].(float64)*10 {
		t.Errorf("the rule's counter is not its kernel rule's: %v", rule)
	}
	if logd := find("input", "firewall_policy", "log-drops"); logd["place"] != "after" || logd["action"] != "log" {
		t.Errorf("drop logging: %v", logd)
	}
	if !strings.Contains(rule["text"].(string), "2222") {
		t.Errorf("rule text: %v", rule["text"])
	}

	// A kernel that differs from the model gives no counters.
	current = false
	out = r.do("viewer", "GET", "/api/v1/rulebase", nil).json(t)
	for _, x := range out["rows"].([]any) {
		if _, has := x.(map[string]any)["packets"]; has {
			t.Fatalf("counters from a kernel that differs: %v", x)
		}
	}
	if r.do("nobody", "GET", "/api/v1/rulebase", nil).status != 401 {
		t.Error("the rule base without a user")
	}
}
