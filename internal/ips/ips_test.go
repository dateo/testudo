package ips

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const sample = `# Emerging Threats
alert http $HOME_NET any -> $EXTERNAL_NET any (msg:"ET MALWARE Bad Beacon"; flow:established,to_server; http.uri; content:"/gate.php"; classtype:trojan-activity; sid:2000001; rev:2;)
alert tls $HOME_NET any -> $EXTERNAL_NET any (msg:"ET POLICY Old TLS"; tls.version:1.0; classtype:policy-violation; sid:2000002; rev:1;)
#alert dns any any -> any any (msg:"ET INFO Noisy"; dns.query; content:"example"; classtype:misc-activity; sid:2000003; rev:1;)
drop tcp any any -> any 445 (msg:"ET EXPLOIT SMB"; classtype:attempted-admin; sid:2000004; rev:1;)
not a rule
`

func rewrite(t *testing.T, p Policy) string {
	t.Helper()
	var out bytes.Buffer
	if _, err := p.Apply(strings.NewReader(sample), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestRules(t *testing.T) {
	var rules []Rule
	ParseRules(strings.NewReader(sample), func(r Rule) error { rules = append(rules, r); return nil })
	if len(rules) != 4 || rules[0].SID != 2000001 || rules[0].Classtype != "trojan-activity" || rules[0].Msg != "ET MALWARE Bad Beacon" ||
		rules[2].Enabled || rules[3].Action != "drop" {
		t.Fatalf("rules %+v", rules)
	}
	sel := func(s string) Selector {
		v, err := ParseSelector(s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	// Detection: the source's drop only alerts; the commented rule stays off.
	ids := rewrite(t, Policy{})
	if !strings.Contains(ids, `alert tcp any any -> any 445 (msg:"ET EXPLOIT SMB"`) || strings.Contains(ids, "2000003") || strings.Contains(ids, "drop ") {
		t.Errorf("ids:\n%s", ids)
	}
	// Prevention: malware drops, the policy rule is off, the noisy rule on.
	p := Policy{IPS: true, Drop: []Selector{sel("msg:ET MALWARE")}, Disabled: []Selector{sel("classtype:policy-violation")},
		Enable: []Selector{sel("sid:2000003")}}
	ips := rewrite(t, p)
	for _, want := range []string{`drop http $HOME_NET any -> $EXTERNAL_NET any (msg:"ET MALWARE Bad Beacon"`, "sid:2000003", "drop tcp any any -> any 445"} {
		if !strings.Contains(ips, want) {
			t.Errorf("ips lacks %q:\n%s", want, ips)
		}
	}
	if strings.Contains(ips, "2000002") {
		t.Errorf("the disabled rule runs:\n%s", ips)
	}
	if all := rewrite(t, Policy{IPS: true, Drop: []Selector{sel("all")}}); strings.Count(all, "drop ") != 3 {
		t.Errorf("drop all:\n%s", all)
	}
	for _, bad := range []string{"", "sid:x", "sid:0", "colour:red", "msg:"} {
		if _, err := ParseSelector(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestConfig(t *testing.T) {
	c := Config{IPS: true, Queue: 4, Threads: 2, FailOpen: true, HomeNet: []string{"192.168.1.0/24"}, Categories: []string{"malware", "c2"},
		RunDir: "/run/ips", LogDir: "/var/lib/ips"}
	y := c.YAML()
	for _, want := range []string{"%YAML 1.1\n---\n", `HOME_NET: "[192.168.1.0/24]"`, "HTTP_PORTS: \"80\"", "rule-files:\n  - testudo.rules\n  - intel.rules",
		"datasets:\n  testudo-c2:\n    type: string\n    load: /run/ips/testudo-c2.lst", "nfq:\n  mode: accept\n  fail-open: yes",
		"filename: /run/ips/suricata.socket", "default-log-dir: /var/lib/ips"} {
		if !strings.Contains(y, want) {
			t.Errorf("yaml lacks %q:\n%s", want, y)
		}
	}
	if a := strings.Join(c.Args(), " "); !strings.Contains(a, "-q 4 -q 5") {
		t.Errorf("args %s", a)
	}
	ids := Config{Interfaces: []string{"lan"}, RunDir: "/run/ips"}
	if y := ids.YAML(); !strings.Contains(y, "af-packet:\n  - interface: lan") || strings.Contains(y, "nfq") || strings.Contains(y, "datasets") {
		t.Errorf("ids yaml:\n%s", y)
	}
	if a := strings.Join(ids.Args(), " "); !strings.Contains(a, "--af-packet") {
		t.Errorf("ids args %s", a)
	}
	r := IntelRulesText([]string{"malware"}, true)
	if !strings.Contains(r, "drop tls any any -> any any") || !strings.Contains(r, "dataset:isset,testudo-malware") || !strings.Contains(r, "sid:1990002") {
		t.Errorf("intel rules:\n%s", r)
	}
	if d := DatasetText([]string{"evil.example"}); d != "ZXZpbC5leGFtcGxl\n" {
		t.Errorf("dataset %q", d)
	}
}

func TestEve(t *testing.T) {
	path := filepath.Join(t.TempDir(), "eve.json")
	write := func(s string) {
		f, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		f.WriteString(s)
		f.Close()
	}
	write(`{"timestamp":"2026-11-21T10:00:00.123456+0000","event_type":"alert","src_ip":"192.168.1.5","src_port":50000,"dest_ip":"203.0.113.9","dest_port":443,"proto":"TCP","app_proto":"tls","alert":{"action":"blocked","signature_id":1990002,"signature":"testudo intel: TLS to a malware domain","category":"A Network Trojan was detected","severity":1}}
{"timestamp":"2026-11-21T10:00:01.000000+0000","event_type":"tls","src_ip":"192.168.1.5","src_port":50001,"dest_ip":"203.0.113.10","dest_port":443,"proto":"TCP","tls":{"sni":"www.example.com","version":"TLS 1.3"}}
{"timestamp":"2026-11-21T10:00:02.000000+0000","event_type":"stats","stats":{}}
{"timestamp":"2026-11-21T10:00:03.000000+0000","event_type":"http","src_ip":"192.168.1.6"`)
	e := &Eve{Path: path}
	var got []Event
	if _, err := e.Read(func(ev Event) { got = append(got, ev) }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Alert.Action != "blocked" || got[0].Alert.SID != 1990002 || got[0].Proto != "tcp" ||
		got[1].App != "tls" || got[1].Host != "www.example.com" || got[0].Time.IsZero() {
		t.Fatalf("events %+v", got)
	}
	// The half-written line is read when it is complete.
	write(`,"src_port":1,"dest_ip":"198.51.100.1","dest_port":80,"proto":"TCP","http":{"hostname":"example.org"}}` + "\n")
	got = nil
	e.Read(func(ev Event) { got = append(got, ev) })
	if len(got) != 1 || got[0].Host != "example.org" || got[0].App != "http" {
		t.Fatalf("after the rest: %+v", got)
	}
	// A new file is read from its start.
	os.Remove(path)
	write(`{"event_type":"ssh","src_ip":"10.0.0.1","src_port":2,"dest_ip":"10.0.0.2","dest_port":22,"proto":"TCP"}` + "\n")
	got = nil
	e.Read(func(ev Event) { got = append(got, ev) })
	if len(got) != 1 || got[0].App != "ssh" {
		t.Fatalf("after a rotation: %+v", got)
	}
}

func rulesTarGz(rules string) []byte {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range map[string]string{"rules/emerging-malware.rules": rules, "rules/classification.config": "config classification: x,y,1\n"} {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write([]byte(body))
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func TestRuleStore(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		if r.URL.Path == "/plain.rules" {
			w.Write([]byte(sample))
			return
		}
		w.Write(rulesTarGz(sample))
	}))
	defer srv.Close()
	now := time.Now()
	s := NewRuleStore(t.TempDir() + "/rules")
	s.Now = func() time.Time { return now }
	srcs := []RuleSource{{ID: "et", Name: "et-open", URL: srv.URL + "/emerging.rules.tar.gz"}, {ID: "local", Name: "plain", URL: srv.URL + "/plain.rules"}}
	if !s.Sync(context.Background(), srcs) {
		t.Fatal("nothing changed")
	}
	for _, st := range s.Statuses() {
		if st.Error != "" || st.Rules != 4 {
			t.Errorf("%+v", st)
		}
	}
	raw, _ := os.ReadFile(s.RulesPath("et"))
	if !strings.Contains(string(raw), "sid:2000001") || !strings.Contains(string(raw), "# alert dns") || strings.Contains(string(raw), "classification") {
		t.Errorf("kept rules:\n%s", raw)
	}
	now = now.Add(25 * time.Hour)
	if s.Sync(context.Background(), srcs) {
		t.Error("an unchanged source changed")
	}
	if hits.Load() != 4 {
		t.Errorf("%d requests", hits.Load())
	}
	if !s.Sync(context.Background(), srcs[:1]) || len(s.Statuses()) != 1 {
		t.Error("the removed source stayed")
	}
}

func TestControl(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "s")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var seen []string
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		rd := bufio.NewReader(c)
		for {
			// The version message has no newline in Suricata's own client;
			// ours sends one, which Suricata accepts.
			line, err := rd.ReadBytes('\n')
			if err != nil {
				return
			}
			var m map[string]any
			json.Unmarshal(line, &m)
			if cmd, ok := m["command"].(string); ok {
				seen = append(seen, cmd)
				if cmd == "dataset-remove" {
					c.Write([]byte(`{"return":"NOK","message":"item not found"}` + "\n"))
					continue
				}
			}
			c.Write([]byte(`{"return":"OK","message":"done"}` + "\n"))
		}
	}()
	err = Control{Socket: sock}.Do(context.Background(), DatasetAdd("testudo-c2", "evil.example"), DatasetRemove("testudo-c2", "gone.example"), ReloadRules())
	if err != nil || strings.Join(seen, ",") != "dataset-add,dataset-remove,reload-rules" {
		t.Errorf("%v %v", err, seen)
	}
}

// TestRuleStoreCopiesTheLeader: a cluster member takes the leader's rules
// instead of asking the source, keeps them unchanged while the leader's
// are, refuses a copy that is not what the leader said, and asks the
// source when it leads itself.
func TestRuleStoreCopiesTheLeader(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write(rulesTarGz(sample))
	}))
	defer srv.Close()
	srcs := []RuleSource{{ID: "et", Name: "et-open", URL: srv.URL + "/emerging.rules.tar.gz"}}
	leader := NewRuleStore(t.TempDir() + "/rules")
	leader.Sync(context.Background(), srcs)
	if hits.Load() != 1 {
		t.Fatalf("the leader asked the source %d times", hits.Load())
	}

	now := time.Now()
	member := NewRuleStore(t.TempDir() + "/rules")
	member.Now = func() time.Time { return now }
	leads, damaged := false, false
	member.Fetch = func(_ context.Context, src RuleSource, st SourceStatus) (io.ReadCloser, string, error) {
		if leads {
			return nil, "", ErrFromSource
		}
		path, sha, ok := leader.RulesFile(src.ID)
		if !ok {
			return nil, "", errors.New("the leader has nothing")
		}
		if st.SHA256 == sha {
			return nil, "", nil
		}
		raw, _ := os.ReadFile(path)
		if damaged {
			raw = append(raw, "alert tcp any any -> any any (sid:9;)\n"...)
		}
		return io.NopCloser(bytes.NewReader(raw)), sha, nil
	}
	if !member.Sync(context.Background(), srcs) || hits.Load() != 1 {
		t.Fatalf("the member did not take the leader's rules (%d requests to the source)", hits.Load())
	}
	m, l := member.Statuses()[0], leader.Statuses()[0]
	if m.SHA256 != l.SHA256 || m.Rules != l.Rules || m.Error != "" {
		t.Errorf("member %+v, leader %+v", m, l)
	}
	now = now.Add(25 * time.Hour)
	if member.Sync(context.Background(), srcs) {
		t.Error("the leader's unchanged rules changed the member's")
	}

	// The leader's rules change; the copy that arrives is damaged.
	os.Remove(member.RulesPath("et"))
	member.status["et"] = SourceStatus{ID: "et", Name: "et-open", Config: srcs[0].config()}
	damaged, now = true, now.Add(25*time.Hour)
	if member.Sync(context.Background(), srcs) || !strings.Contains(member.Statuses()[0].Error, "not what the leader holds") {
		t.Errorf("a damaged copy: %+v", member.Statuses()[0])
	}
	if _, err := os.Stat(member.RulesPath("et")); err == nil {
		t.Error("a damaged copy was kept")
	}

	// The member leads now: it asks the source.
	leads, now = true, now.Add(25*time.Hour)
	if !member.Sync(context.Background(), srcs) || hits.Load() != 2 {
		t.Errorf("a leading member did not ask the source (%d requests)", hits.Load())
	}
}
