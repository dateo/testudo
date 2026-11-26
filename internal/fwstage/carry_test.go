package fwstage

import (
	"fmt"
	"testing"

	"github.com/noahzmr/testudo/internal/fwrender"
)

// countingRunner is a kernel table with one rule whose counter the test
// sets; loading a ruleset starts it at zero, as nft -f does.
type countingRunner struct {
	loaded  int
	packets uint64
	bytes   uint64
}

const ruleID = "0e5c4c46-6c31-4c55-9c0f-6a3b0b2e1a01"

func (r *countingRunner) WritesAllowed() bool   { return true }
func (r *countingRunner) NftCheck(string) error { return nil }
func (r *countingRunner) NftApply(string) error {
	r.loaded++
	r.packets, r.bytes = 0, 0
	return nil
}
func (r *countingRunner) NftListTable(string, string) ([]byte, error) {
	return []byte(fmt.Sprintf(`{"nftables":[{"rule":{"chain":"forward","comment":%q,"expr":[{"counter":{"packets":%d,"bytes":%d}}]}}]}`,
		ruleID, r.packets, r.bytes)), nil
}

// A rule's count survives an apply: the stage keeps what the replaced
// ruleset counted (ADR flow counters C4), on disk across a restart.
func TestRuleCountersSurviveAReload(t *testing.T) {
	dir := t.TempDir()
	r := &countingRunner{}
	s := &Stage{Runner: r, Dir: dir}
	load := func(text string) {
		t.Helper()
		s.mu.Lock()
		s.frags = fwrender.Fragments{}
		s.applied = "" // a different ruleset each time
		err := s.loadLocked()
		s.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
	}
	load("one")
	r.packets, r.bytes = 10, 1000
	if c, _ := s.Counters(); c[ruleID].Packets != 10 {
		t.Fatalf("before the reload: %+v", c[ruleID])
	}
	load("two")
	r.packets, r.bytes = 3, 300
	if c, _ := s.Counters(); c[ruleID].Packets != 13 || c[ruleID].Bytes != 1300 {
		t.Errorf("after a reload: %+v, want 13 packets and 1300 bytes", c[ruleID])
	}
	// A restarted stage reads the carried totals back.
	again := &Stage{Runner: r, Dir: dir}
	if c, _ := again.Counters(); c[ruleID].Packets != 13 {
		t.Errorf("after a restart: %+v, want 13 packets", c[ruleID])
	}
}
