package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/storage"
	"github.com/noahzmr/testudo/internal/tsdb"
)

// TestPortTraffic (network devices ADR N5): two state reads a minute
// apart give each front port's bit rates; a counter that went back gives
// none; a VLAN interface is not recorded.
func TestPortTraffic(t *testing.T) {
	db, err := tsdb.Open(tsdb.Options{Dir: t.TempDir(), Tiers: portTiers, MaxSeries: portSeries})
	if err != nil {
		t.Fatal(err)
	}
	e := &Engine{}
	e.infra.ports, e.infra.counters = db, map[string]portCounter{}
	t0 := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	dev := func(in, out uint64) infra.Device {
		return infra.Device{ID: "sw1", Ports: []infra.Port{
			{IfIndex: 1, Type: 6, Position: &infra.Position{Number: 1}, InOctets: in, OutOctets: out},
			{IfIndex: 100, Type: 136, InOctets: in, OutOctets: out}, // a VLAN interface
		}}
	}
	e.recordPortTraffic(dev(1_000_000, 0), t0)
	e.recordPortTraffic(dev(1_000_000+7_500_000, 750_000), t0.Add(time.Minute)) // 1 Mbit/s in, 0.1 Mbit/s out
	e.recordPortTraffic(dev(5, 5), t0.Add(2*time.Minute))                       // a reload: no rate
	lines, _, err := db.Query("port_in_bps", nil, t0.Add(-time.Hour), t0.Add(time.Hour), 0)
	if err != nil || len(lines) != 1 || lines[0].Labels["port"] != "1" || len(lines[0].Points) != 1 {
		t.Fatalf("in: %+v %v", lines, err)
	}
	if v := lines[0].Points[0].Avg; math.Abs(v-1_000_000) > 1 {
		t.Errorf("in rate %v, want 1 Mbit/s", v)
	}
	out, _, _ := db.Query("port_out_bps", nil, t0.Add(-time.Hour), t0.Add(time.Hour), 0)
	if len(out) != 1 || math.Abs(out[0].Points[0].Avg-100_000) > 1 {
		t.Errorf("out: %+v", out)
	}
}

// TestAdoptedDevicesAreRead (N6): an adopted device is read with its own
// profile, address, intervals and adapter, outside any discovery; a v2c
// profile only with its opt-in.
func TestAdoptedDevicesAreRead(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	st, err := storage.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	e.store = st
	ctx := context.Background()
	cred := &model.Credential{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000e1", Name: "auth"}, Type: "password"}
	prof := &model.SNMPProfile{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000e2", Name: "v3"}, Version: "v3", Username: "ro",
		SecurityLevel: "authNoPriv", AuthCredential: model.Ref[model.Credential]{ID: cred.ID}}
	old := &model.SNMPProfile{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000e3", Name: "old"}, Version: "v2c",
		Community: model.Ref[model.Credential]{ID: cred.ID}}
	core := &model.NetworkDevice{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000e4", Name: "core"}, Match: "00:1b:21:aa:02:10",
		Address: "192.0.2.2", Profile: model.Ref[model.SNMPProfile]{ID: prof.ID}, Role: "core", Adapter: "cisco", StateEvery: "2m"}
	legacy := &model.NetworkDevice{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000e5", Name: "legacy"}, Match: "192.0.2.3",
		Address: "192.0.2.3", Profile: model.Ref[model.SNMPProfile]{ID: old.ID}}
	for _, o := range []model.Entity{cred, prof, old, core, legacy} {
		if _, err := e.conf.store.Create(ctx, "test", o); err != nil {
			t.Fatal(err)
		}
	}
	testnetPut(t, e, cred.ID, "secret")
	ts := e.infraTargets(ctx)
	if len(ts) != 1 {
		t.Fatalf("targets: %+v (the v2c one without its opt-in must not be read)", ts)
	}
	got := ts[0]
	if got.ID != "00:1b:21:aa:02:10" || got.Address != "192.0.2.2" || got.Profile.Name != "v3" || got.Adapter != "cisco" ||
		got.Every[infra.SectionState] != 2*time.Minute {
		t.Errorf("target: %+v", got)
	}
}

// TestArrival (N7): a VLAN arriving tagged on a port is the VLAN
// interface of that port with that id, and its zone; untagged it is the
// port itself.
func TestArrival(t *testing.T) {
	e := credEngine(t)
	defer e.conf.store.Close()
	ctx := context.Background()
	site := &model.Site{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000ef", Name: "hq"}}
	fw := &model.ClusterNode{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f0", Name: "fw1"}, Site: model.Ref[model.Site]{ID: site.ID},
		Hostname: "fw1", Address: "10.0.0.1"}
	node := model.NodeScope(fw.ID)
	lan := &model.Zone{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f1", Name: "mgmt"}, DefaultAction: "drop"}
	clients := &model.Zone{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f2", Name: "clients"}, DefaultAction: "drop"}
	eth3 := &model.Interface{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f3", Name: "eth3", Scope: node}, Device: "eth3", Zone: model.Ref[model.Zone]{ID: lan.ID}}
	v20 := &model.VLAN{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f4", Name: "eth3-20", Scope: node}, Device: "eth3.20", Parent: model.Ref[model.Interface]{ID: eth3.ID}, VID: 20}
	i20 := &model.Interface{Meta: model.Meta{ID: "00000000-0000-4000-8000-0000000000f5", Name: "eth3-20", Scope: node}, Device: "eth3.20", Zone: model.Ref[model.Zone]{ID: clients.ID}}
	for _, o := range []model.Entity{site, fw, lan, clients, eth3, v20, i20} {
		if _, err := e.conf.store.Create(ctx, "test", o); err != nil {
			t.Fatal(err)
		}
	}
	st := e.conf.store.Current()
	if i, z, _ := arrival(st, "eth3", 20); i != "eth3.20" || z != "clients" {
		t.Errorf("tagged 20: %s %s", i, z)
	}
	if i, z, _ := arrival(st, "eth3", 0); i != "eth3" || z != "mgmt" {
		t.Errorf("untagged: %s %s", i, z)
	}
	if i, z, _ := arrival(st, "eth3", 99); i != "eth3" || z != "mgmt" {
		t.Errorf("a VLAN Testudo has no interface for arrives on the port: %s %s", i, z)
	}
}

// TestPinnedController (N9): a pinned controller is reached only with the
// certificate it was pinned to.
func TestPinnedController(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))
	defer srv.Close()
	sum := sha256.Sum256(srv.Certificate().Raw)
	good := hex.EncodeToString(sum[:])
	if r, err := pinnedClient(good).Get(srv.URL); err != nil {
		t.Fatalf("the right pin: %v", err)
	} else {
		r.Body.Close()
	}
	if _, err := pinnedClient(strings.Repeat("0", 64)).Get(srv.URL); err == nil || !strings.Contains(err.Error(), "pinned") {
		t.Errorf("a wrong pin: %v", err)
	}
	if _, err := pinnedClient("").Get(srv.URL); err == nil {
		t.Error("no pin trusted a self-signed certificate")
	}
}
