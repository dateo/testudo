package engine

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// roamFixture: three nodes of a site, each with a network of one roaming
// group; this engine is fw1.
type roamFixture struct {
	e     *Engine
	s     *confstore.Store
	site  string
	nodes map[string]string // name -> node id
	nets  map[string]string // node name -> network id
	group *model.WiFiRoamingGroup
}

func newRoamFixture(t *testing.T) *roamFixture {
	t.Helper()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	ctx := context.Background()
	mk := func(e model.Entity) string {
		t.Helper()
		out, err := s.Create(ctx, "t", e)
		if err != nil {
			t.Fatal(err)
		}
		return out.GetMeta().ID
	}
	f := &roamFixture{s: s, nodes: map[string]string{}, nets: map[string]string{}}
	f.site = mk(&model.Site{Meta: model.Meta{Name: "hq"}})
	psk := mk(&model.Credential{Meta: model.Meta{Name: "psk"}, Type: "psk", ValueSet: true})
	var refs []model.Ref[model.WiFiNetwork]
	for i, name := range []string{"fw1", "fw2", "fw3"} {
		node := mk(&model.ClusterNode{Meta: model.Meta{Name: name}, Site: model.Ref[model.Site]{ID: f.site}, Hostname: name, Address: "10.0.0.1"})
		at := model.NodeScope(node)
		radio := mk(&model.WiFiRadio{Meta: model.Meta{Name: name + "-radio", Scope: at}, Enabled: true, Device: "wlan0", Band: "2.4ghz", Channel: []int{1, 6, 11}[i], Country: "DE"})
		net := mk(&model.WiFiNetwork{Meta: model.Meta{Name: name + "-corp", Scope: at}, Enabled: true, Radio: model.Ref[model.WiFiRadio]{ID: radio},
			SSID: "corp", Security: "wpa2", Credential: model.Ref[model.Credential]{ID: psk}})
		f.nodes[name], f.nets[name] = node, net
		refs = append(refs, model.Ref[model.WiFiNetwork]{ID: net})
	}
	g, err := s.Create(ctx, "t", &model.WiFiRoamingGroup{Meta: model.Meta{Name: "corp", Scope: model.SiteScope(f.site)}, Enabled: true, Networks: refs})
	if err != nil {
		t.Fatal(err)
	}
	f.group = g.(*model.WiFiRoamingGroup)
	f.e = &Engine{}
	f.e.conf.store = s
	f.e.cfg.NodeName = "fw1"
	f.e.roamInit(time.Now().Add(-time.Hour))
	return f
}

func (f *roamFixture) ap(node, bssid string, sends bool, stations ...string) roamAP {
	return roamAP{Network: f.nets[node], Device: "wlan0", BSSID: bssid, Channel: 6, Sends: sends, Stations: stations, NR: "02000000000" + bssid[len(bssid)-1:] + "2f0d0000510607"}
}

// TestPeerWiFiRoamingKeepsWhatTheSenderOwns: a member speaks only for its
// own node and its own networks of a common group.
func TestPeerWiFiRoamingKeepsWhatTheSenderOwns(t *testing.T) {
	f := newRoamFixture(t)
	body, _ := json.Marshal(roamReport{Node: f.nodes["fw2"], APs: []roamAP{
		f.ap("fw2", "02:00:00:00:00:02", true, "aa:bb:cc:00:00:01", "not-a-mac"),
		f.ap("fw3", "02:00:00:00:00:03", true, "aa:bb:cc:00:00:09"), // fw3's network: not fw2's to report
	}})
	if err := f.e.peerWiFiRoaming("fw2", body); err != nil {
		t.Fatal(err)
	}
	got := f.e.roam.peers["fw2"]
	if len(got.APs) != 1 || got.APs[0].Network != f.nets["fw2"] || len(got.APs[0].Stations) != 1 {
		t.Errorf("kept %+v", got.APs)
	}
	lie, _ := json.Marshal(roamReport{Node: f.nodes["fw3"]})
	if err := f.e.peerWiFiRoaming("fw2", lie); err == nil {
		t.Error("fw2 spoke for fw3")
	}
}

// TestRoamObserve: a client seen on fw1 and then on fw2 within 10 s has
// roamed; one seen again much later has not.
func TestRoamObserve(t *testing.T) {
	f := newRoamFixture(t)
	st := f.s.Current()
	groups := []*model.WiFiRoamingGroup{f.group}
	t0 := time.Now()
	f.e.roam.local = roamReport{Node: f.nodes["fw1"], At: t0, APs: []roamAP{f.ap("fw1", "02:00:00:00:00:01", true, "aa:bb:cc:00:00:01", "aa:bb:cc:00:00:02")}}
	f.e.roamObserve(st, groups, t0)

	t1 := t0.Add(5 * time.Second)
	f.e.roam.local = roamReport{Node: f.nodes["fw1"], At: t1, APs: []roamAP{f.ap("fw1", "02:00:00:00:00:01", true, "aa:bb:cc:00:00:02")}}
	f.e.roam.peers["fw2"] = roamReport{Node: f.nodes["fw2"], At: t1, APs: []roamAP{f.ap("fw2", "02:00:00:00:00:02", true, "aa:bb:cc:00:00:01")}}
	f.e.roamObserve(st, groups, t1)
	if r := f.e.roam.roams[f.group.ID]; len(r) != 1 || r[0].MAC != "aa:bb:cc:00:00:01" || r[0].From != "fw1" || r[0].To != "fw2" {
		t.Fatalf("roams %+v", r)
	}

	// aa:..:02 leaves, and turns up on fw3 a minute later: no roam.
	t2 := t1.Add(time.Minute)
	f.e.roam.local = roamReport{Node: f.nodes["fw1"], At: t2}
	f.e.roam.peers = map[string]roamReport{"fw3": {Node: f.nodes["fw3"], At: t2, APs: []roamAP{f.ap("fw3", "02:00:00:00:00:03", true, "aa:bb:cc:00:00:02")}}}
	f.e.roamObserve(st, groups, t2)
	if r := f.e.roam.roams[f.group.ID]; len(r) != 1 {
		t.Errorf("a late sighting counted: %+v", r)
	}

	status := f.e.WiFiRoaming()
	if len(status) != 1 || status[0].LastHour != 1 || len(status[0].Members) != 3 {
		t.Errorf("status %+v", status)
	}
}

// TestRoamHealth: a member whose radio does not send, and one that stopped
// reporting, while this node's sends.
func TestRoamHealth(t *testing.T) {
	f := newRoamFixture(t)
	st := f.s.Current()
	now := time.Now()
	f.e.roam.local = roamReport{Node: f.nodes["fw1"], At: now, APs: []roamAP{f.ap("fw1", "02:00:00:00:00:01", true)}}
	f.e.roam.peers["fw2"] = roamReport{Node: f.nodes["fw2"], At: now, APs: []roamAP{f.ap("fw2", "02:00:00:00:00:02", false)}}
	msg := f.e.roamHealth(st, f.site, f.nodes["fw1"], now)
	for _, want := range []string{"the radio of fw2 does not send", "fw3 does not report"} {
		if !strings.Contains(msg, want) {
			t.Errorf("%q lacks %q", msg, want)
		}
	}
	f.e.roam.peers["fw2"] = roamReport{Node: f.nodes["fw2"], At: now, APs: []roamAP{f.ap("fw2", "02:00:00:00:00:02", true)}}
	f.e.roam.peers["fw3"] = roamReport{Node: f.nodes["fw3"], At: now, APs: []roamAP{f.ap("fw3", "02:00:00:00:00:03", true)}}
	if msg := f.e.roamHealth(st, f.site, f.nodes["fw1"], now); msg != "" {
		t.Errorf("all up: %q", msg)
	}
	// Our own radio down: the node's own entry says so, not this.
	f.e.roam.local.APs[0].Sends = false
	delete(f.e.roam.peers, "fw3")
	if msg := f.e.roamHealth(st, f.site, f.nodes["fw1"], now); msg != "" {
		t.Errorf("own radio down: %q", msg)
	}
}

// TestWantNeighbors: each local access point gets the others that send,
// with the network's SSID; neighbor reports off gives none.
func TestWantNeighbors(t *testing.T) {
	f := newRoamFixture(t)
	st := f.s.Current()
	reports := []roamReport{
		{Node: f.nodes["fw1"], APs: []roamAP{f.ap("fw1", "02:00:00:00:00:01", true)}},
		{Node: f.nodes["fw2"], APs: []roamAP{f.ap("fw2", "02:00:00:00:00:02", true)}},
		{Node: f.nodes["fw3"], APs: []roamAP{f.ap("fw3", "02:00:00:00:00:03", false)}},
	}
	want := wantNeighbors(st, []*model.WiFiRoamingGroup{f.group}, reports)
	if got := want["wlan0"]; len(got) != 1 || got[0].BSSID != "02:00:00:00:00:02" || got[0].SSID != "636f7270" {
		t.Errorf("neighbors %+v", got)
	}
	off := *f.group
	off.NoNeighborReports = true
	if want := wantNeighbors(st, []*model.WiFiRoamingGroup{&off}, reports); len(want) != 0 {
		t.Errorf("reports off: %+v", want)
	}
}
