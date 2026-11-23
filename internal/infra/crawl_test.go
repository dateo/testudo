package infra

import (
	"context"
	"sort"
	"strings"
	"sync"
	"testing"
)

// lab is a set of fake devices by address.
type lab map[string]fakeDevice

func (l lab) crawl(seeds []string, nets []string, follow bool, max int) (Result, []string) {
	var mu sync.Mutex
	var asked []string
	c := Crawl{Seeds: seeds, Follow: follow, Max: max, Profiles: []Profile{{Name: "lab"}},
		Probe: func(_ context.Context, a string, ps []Profile) (Profile, error) {
			mu.Lock()
			asked = append(asked, a)
			mu.Unlock()
			if _, ok := l[a]; ok {
				return ps[0], nil
			}
			return Profile{}, ErrNoAnswer
		},
		Dial: func(a string, _ Profile) (Walker, error) { return l[a], nil }}
	for _, n := range nets {
		_, p, _ := Expand([]string{n})
		c.Networks = append(c.Networks, p...)
	}
	r, _ := c.Run(context.Background())
	sort.Strings(asked)
	return r, asked
}

// device: a switch named name, with an LLDP neighbour at mgmt.
func device(name string, chassis byte, mgmt ...string) fakeDevice {
	vars := []Var{s(oidSystem+".5.0", name), n(oidLLDPLocal+".1.0", 4), b(oidLLDPLocal+".2.0", 2, 0, 0, 0, 0, chassis)}
	for i, m := range mgmt {
		idx := ".0.1." + string(rune('1'+i))
		vars = append(vars, b(oidLLDPRem+".5"+idx, 2, 0, 0, 0, 1, byte(i)), s(oidLLDPRem+".9"+idx, "peer"))
		vars = append(vars, n(oidLLDPRemMan+".3"+idx+".1.4."+m, 2))
	}
	return fakeDevice{vars: vars}
}

func TestCrawlFollowsNeighbours(t *testing.T) {
	l := lab{
		"10.66.50.10": device("swmgt", 1, "10.66.50.12", "192.0.2.9"), // 192.0.2.9 lies outside
		"10.66.50.12": device("swsvc", 2),
	}
	// Seed: the single switch; the neighbour inside 10.66.50.0/24 is asked,
	// the one outside is not.
	r, asked := l.crawl([]string{"10.66.50.10"}, []string{"10.66.50.0/24"}, true, 0)
	if len(r.Devices) != 2 || strings.Join(asked, ",") != "10.66.50.10,10.66.50.12" {
		t.Errorf("devices %d, asked %v", len(r.Devices), asked)
	}
	// Without following, only the seed.
	r, asked = l.crawl([]string{"10.66.50.10"}, []string{"10.66.50.0/24"}, false, 0)
	if len(r.Devices) != 1 || len(asked) != 1 {
		t.Errorf("no follow: %d devices, asked %v", len(r.Devices), asked)
	}
}

func TestCrawlASeedNetwork(t *testing.T) {
	l := lab{"10.66.50.2": device("a", 1), "10.66.50.5": device("b", 2, "10.66.50.9")}
	r, asked := l.crawl([]string{"10.66.50.0/29"}, nil, true, 0)
	// .1 to .6 asked (no network, no broadcast); two answer; .9 is outside
	// the seed network, which is the default boundary.
	if len(asked) != 6 || len(r.Devices) != 2 {
		t.Errorf("asked %v, devices %d", asked, len(r.Devices))
	}
	// Silent addresses of a seed network are no failures.
	if len(r.Failed) != 0 {
		t.Errorf("failed: %v", r.Failed)
	}
	// A neighbour's address that does not answer is.
	l["10.66.50.5"] = device("b", 2, "10.66.50.6")
	r, _ = l.crawl([]string{"10.66.50.5"}, []string{"10.66.50.0/29"}, true, 0)
	if r.Failed["10.66.50.6"] == "" {
		t.Errorf("a silent neighbour is not reported: %v", r.Failed)
	}
}

func TestCrawlStopsAtMax(t *testing.T) {
	l := lab{"10.66.50.1": device("a", 1), "10.66.50.2": device("b", 2), "10.66.50.3": device("c", 3)}
	r, _ := l.crawl([]string{"10.66.50.0/29"}, nil, false, 2)
	if len(r.Devices) != 2 {
		t.Errorf("devices: %d", len(r.Devices))
	}
}

func TestExpandRefusesLargeSeeds(t *testing.T) {
	if _, _, err := Expand([]string{"10.66.0.0/16"}); err == nil {
		t.Error("a /16 seed expanded")
	}
}
