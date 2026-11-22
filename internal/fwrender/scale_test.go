package fwrender

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/model"
)

// scaleN is the size of the scale tests: modest by default, an
// enterprise's with TESTUDO_SCALE=1.
func scaleN(small, large int) int {
	if os.Getenv("TESTUDO_SCALE") != "" {
		return large
	}
	return small
}

// bigPolicy is a site with many rules over many aliases and a large
// run-time set.
func bigPolicy(t *testing.T, rules, elements int) (*fixture, Options) {
	f := base(t)
	f.add(&model.FirewallPolicy{Meta: meta(40, "default"), DefaultDeny: true, AllowEstablished: true, DropInvalid: true, FlowOffload: true})
	f.add(&model.Alias{Meta: meta(38, "feed"), Type: "intel", Entries: []string{"category:attacker"}})
	for i := 0; i < rules; i++ {
		n := 100000 + i
		f.add(&model.Alias{Meta: meta(n, fmt.Sprintf("hosts-%d", i)), Type: "host", Entries: []string{fmt.Sprintf("10.%d.%d.%d", i/65536, (i/256)%256, i%256)}})
		r := &model.FilterRule{Meta: meta(200000+i, fmt.Sprintf("rule-%d", i)), Sequence: i, Enabled: true, Action: "accept",
			Direction: "forward", Protocol: "tcp", SourceZone: zone(lan), Destination: []model.ObjRef{model.ObjRef{ID: alias(n).ID}},
			Ports: []string{fmt.Sprint(1024 + i%60000)}}
		if i%50 == 0 {
			r.Action, r.Destination = "drop", []model.ObjRef{model.ObjRef{ID: alias(38).ID}}
		}
		f.add(r)
	}
	o := opts()
	elems := make([]string, elements)
	for i := range elems {
		elems[i] = fmt.Sprintf("%d.%d.%d.0/24", 100+i/65536, (i/256)%256, i%256)
	}
	o.Elements = map[string][]string{id(38): elems}
	return f, o
}

func TestRenderAtScale(t *testing.T) {
	rules, elements := scaleN(500, 5000), scaleN(20000, 200000)
	f, o := bigPolicy(t, rules, elements)
	start := time.Now()
	out := f.render(o)
	took := time.Since(start)
	t.Logf("%d rules, %d set elements: rendered %d bytes in %v", rules, elements, len(out), took)
	if !strings.Contains(out, id(200000+rules-1)) || !strings.Contains(out, elementsOf(o, elements-1)) {
		t.Error("the ruleset is incomplete")
	}
	if took > 30*time.Second {
		t.Errorf("rendering took %v", took)
	}
}

func elementsOf(o Options, i int) string { return o.Elements[id(38)][i] }
