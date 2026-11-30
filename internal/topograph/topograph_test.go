package topograph

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func load(t *testing.T, name string) *Scenario {
	t.Helper()
	s, err := Load(name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func byID(g Graph) map[string]Node {
	out := map[string]Node{}
	for _, n := range g.Nodes {
		out[n.ID] = n
	}
	return out
}

// TestLogical (ADR T4): WAN uplinks on top (one degraded), the HA pair as
// a framed unit with its sync link, zones as columns with segments and
// the DMZ's hosts, sites and tunnels in their column, problems said.
func TestLogical(t *testing.T) {
	g := load(t, "logical").Graph("logical")
	n := byID(g)
	if w := n["gw:"+fid(41)]; w.Rank != RankWAN || w.State != StateDegraded || !strings.Contains(w.Sub, "loss 4%") {
		t.Errorf("WAN 2: %+v", w)
	}
	if f := n["fw:"+fid(10)]; f.Rank != RankFirewall || f.Group != "ha:"+fid(42) || f.Sub != "Active" {
		t.Errorf("fw-fra-01: %+v", f)
	}
	var zones []string
	for _, gr := range g.Groups {
		if gr.Kind == "zone" {
			zones = append(zones, gr.Label)
		}
	}
	if strings.Join(zones, ",") != "clients,dmz,guests,mgmt,servers" {
		t.Errorf("zones (the internet zone is the WANs): %v", zones)
	}
	if s := n["seg:"+fid(32)]; s.Label != "VLAN 20" || s.Sub != "10.20.0.0/24" || s.Counts["devices"] != 142 {
		t.Errorf("a segment: %+v", s)
	}
	if h := n["host:"+fid(50)]; h.Group != "zone:"+fid(23) {
		t.Errorf("web-01 in the DMZ: %+v", h)
	}
	if m := n["site:"+fid(2)]; m.State != StateDown || m.Group != "col:sites" {
		t.Errorf("Munich: %+v", m)
	}
	var texts []string
	for _, p := range g.Problems {
		texts = append(texts, p.Text)
	}
	if got := strings.Join(texts, "; "); got != "WAN-2: loss 4%; Tunnel to munich down" {
		t.Errorf("problems: %s", got)
	}
	// Determinism: the same model gives the same graph.
	again := load(t, "logical").Graph("logical")
	if len(again.Nodes) != len(g.Nodes) || again.Nodes[0].ID != g.Nodes[0].ID {
		t.Error("not deterministic")
	}
}

// TestPhysicalRoles (ADR T5): firewalls, the core one hop below, access
// switches below it, access points and clients counted per switch; a down
// uplink with the spanning tree's backup; a device without SNMP.
func TestPhysicalRoles(t *testing.T) {
	g := load(t, "physical").Graph("physical")
	n := byID(g)
	for id, rank := range map[string]int{"d:fw-fra-01": RankPhysFirewall, "d:sw-core-01": RankCore, "d:sw-floor1": RankAccess, "d:sw-floor2": RankAccess,
		"d:sw-dc-01": RankAccess, "edge:sw-floor2": RankEdge, "d:sw-lab-01": RankAccess} {
		if n[id].Rank != rank {
			t.Errorf("%s rank %d, want %d (%s)", id, n[id].Rank, rank, n[id].Detail["role"])
		}
	}
	if _, drawn := n["d:ap-sw-floor2-1"]; drawn {
		t.Error("an access point is drawn one by one")
	}
	if e := n["edge:sw-floor2"]; e.Label != "4 APs · 46 clients" || e.Sub != "floor 2" {
		t.Errorf("counted: %+v", e)
	}
	if s := n["d:sw-floor2"]; s.State != StateDegraded || s.Group != "b:building b/floor 2" {
		t.Errorf("sw-floor2: %+v", s)
	}
	if p := n["d:sw-lab-01"]; p.State != StatePartial || p.Sub != "no SNMP" {
		t.Errorf("sw-lab-01: %+v", p)
	}
	var down, backup int
	for _, e := range g.Edges {
		switch e.State {
		case StateDown:
			down++
			if e.FromPort != "Te1/1/4" || e.ToPort != "Gi1/0/49" {
				t.Errorf("the down link's ports: %+v", e)
			}
		case StateBackup:
			backup++
		}
	}
	if down != 1 || backup != 1 {
		t.Errorf("down %d, backup %d", down, backup)
	}
}

// TestScaleGroups (ADR T6): 40 switches in three buildings and their
// floors, 400 clients counted, never drawn.
func TestScaleGroups(t *testing.T) {
	g := load(t, "scale").Graph("physical")
	var buildings, switches, clients int
	for _, gr := range g.Groups {
		if gr.Kind == "building" {
			buildings++
			switches += gr.Counts["switches"]
			clients += gr.Counts["clients"]
		}
	}
	if buildings != 3 || switches != 40 || clients < 400 {
		t.Errorf("buildings %d, switches %d, clients %d", buildings, switches, clients)
	}
	for _, n := range g.Nodes {
		if n.Kind == "ap" || strings.HasPrefix(n.ID, "d:ap-") {
			t.Fatalf("an access point is drawn: %s", n.ID)
		}
	}
}

func TestParseLocation(t *testing.T) {
	for in, want := range map[string][2]string{
		"Building B / Floor 2 / IDF": {"Building B", "Floor 2"},
		"HQ, 2. OG, Raum 12":         {"HQ", "2. OG"},
		"Bldg A;Level 3":             {"Bldg A", "Level 3"},
		"Server room":                {"Server room", ""},
		"":                           {"", ""},
		"Floor 4":                    {"", "Floor 4"},
	} {
		b, f := ParseLocation(in)
		if b != want[0] || f != want[1] {
			t.Errorf("%q: %q, %q; want %q, %q", in, b, f, want[0], want[1])
		}
	}
}

var update = flag.Bool("update", false, "rewrite the golden graphs the layout's node tests read")

// TestGolden keeps the graphs of the fixtures in
// internal/web/jstest/testdata, where the layout's node tests (ADR T9)
// read them; a change of the builders shows here first. Rewrite them with
// go test ./internal/topograph -run TestGolden -update.
func TestGolden(t *testing.T) {
	// "down since 13:52" is written in the local time zone; the golden
	// files were made at UTC+1. Pinned, the test does not depend on the
	// machine's zone.
	local := time.Local
	time.Local = time.FixedZone("CET", 3600)
	t.Cleanup(func() { time.Local = local })
	for _, c := range []struct{ fixture, view, q, file string }{
		{"logical", "logical", "", ""}, {"logical", "sites", "", ""}, {"physical", "physical", "", ""}, {"scale", "physical", "", ""},
		{"scale", "physical", "3c:7c:3f:12:9a:01", "-search"},
	} {
		sc := load(t, c.fixture)
		g := sc.Graph(c.view)
		g.Fixture = c.fixture
		if c.q != "" {
			p, _ := Search(g, sc.Observed, c.q)
			g.Path = &p
		}
		b, err := json.MarshalIndent(g, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		b = append(b, '\n')
		p := filepath.Join("..", "web", "jstest", "testdata", "topology-"+c.fixture+"-"+c.view+c.file+".json")
		if *update {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, b, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("%v (run with -update)", err)
		}
		if !bytes.Equal(want, b) {
			t.Errorf("%s differs from the builders' graph; rerun with -update and check the diff", p)
		}
	}
}

// TestSearch (ADR T6): the scale scenario's client is found by MAC and by
// address at its switch's group, with the path up to a firewall; a device
// by name; nothing for an unknown query.
func TestSearch(t *testing.T) {
	s := load(t, "scale")
	g := s.Graph("physical")
	for _, q := range []string{"3c:7c:3f:12:9a:01", "3C-7C-3F-12-9A-01", "10.30.0.41"} {
		p, ok := Search(g, s.Observed, q)
		if !ok {
			t.Fatalf("%s: not found", q)
		}
		if p.Node != "edge:sw-b-floor1-1" || p.Port != "Gi1/0/14" || p.Device != "sw-b-floor1-1" {
			t.Fatalf("%s: %+v", q, p)
		}
		// Up to the HA pair, drawn as one node.
		want := []string{"edge:sw-b-floor1-1", "d:sw-b-floor1-1", "d:sw-core-01", "ha:" + fid(42)}
		if strings.Join(p.Nodes, " ") != strings.Join(want, " ") || len(p.Edges) != 3 {
			t.Fatalf("%s: path %v edges %v", q, p.Nodes, p.Edges)
		}
	}
	if p, ok := Search(g, s.Observed, "SW-CORE-01"); !ok || p.Node != "d:sw-core-01" || len(p.Nodes) != 2 {
		t.Fatalf("by name: %+v %v", p, ok)
	}
	if _, ok := Search(g, s.Observed, "nothing-here"); ok {
		t.Fatal("found an unknown query")
	}
	// Logical: a host of the DMZ, up through its zone's frame to the HA pair.
	l := load(t, "logical")
	lg := l.Graph("logical")
	p, ok := Search(lg, l.Observed, "web-01")
	if !ok || !strings.HasPrefix(p.Node, "host:") || len(p.Nodes) < 2 || !strings.HasPrefix(p.Nodes[1], "ha:") {
		t.Fatalf("logical: %+v %v", p, ok)
	}
}
