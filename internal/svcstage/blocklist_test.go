package svcstage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/svcrender"
)

func TestBlocklistZone(t *testing.T) {
	b := &svcrender.Block{Categories: []string{"malware"}, Answer: "nxdomain", Allow: []string{"good.evil.example"}}
	z := string(BlocklistZone([]string{"evil.example", "bad.example"}, b, 7))
	for _, want := range []string{"@ IN SOA localhost. hostmaster.localhost. 7 ", "evil.example CNAME .\n*.evil.example CNAME .\n",
		"good.evil.example CNAME rpz-passthru.\n*.good.evil.example CNAME rpz-passthru.\n"} {
		if !strings.Contains(z, want) {
			t.Errorf("zone lacks %q:\n%s", want, z)
		}
	}
	b.Answer = "nodata"
	if z := string(BlocklistZone([]string{"evil.example"}, b, 7)); !strings.Contains(z, "evil.example CNAME *.\n") {
		t.Errorf("nodata zone:\n%s", z)
	}
}

func TestWriteBlocklist(t *testing.T) {
	names := []string{"evil.example"}
	s := &Stage{RunDir: t.TempDir(), Blocked: func(cats []string, conf int) []string {
		if cats[0] != "malware" || conf != 50 {
			t.Errorf("asked for %v %d", cats, conf)
		}
		return names
	}}
	b := &svcrender.Block{Categories: []string{"malware"}, MinConfidence: 50, Answer: "nxdomain"}
	if changed, err := s.writeBlocklist(b); err != nil || !changed {
		t.Fatalf("first write: %v %v", changed, err)
	}
	if changed, _ := s.writeBlocklist(b); changed {
		t.Error("the same names were a change")
	}
	names = append(names, "worse.example")
	if changed, _ := s.writeBlocklist(b); !changed {
		t.Error("a new name was no change")
	}
	raw, _ := os.ReadFile(filepath.Join(s.RunDir, svcrender.Blocklist))
	if !strings.Contains(string(raw), "worse.example CNAME .") {
		t.Errorf("zone:\n%s", raw)
	}
}
