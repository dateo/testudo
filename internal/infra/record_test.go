package infra

import (
	"bytes"
	"context"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func recordingOf(f fakeDevice) *Recording {
	return &Recording{Header: [][2]string{{"device", "swtdo"}, {"source", "test"}}, Contexts: map[string][]Var{"": f.vars}}
}

// TestSnmprecRoundTrip: a recording written and read back polls to the
// same device as the walks it was made from.
func TestSnmprecRoundTrip(t *testing.T) {
	rec := recordingOf(swtdo())
	rec.Contexts["vlan-80"] = []Var{n(oidBasePort+".1", 2)}
	var buf bytes.Buffer
	if err := rec.WriteSnmprec(&buf); err != nil {
		t.Fatal(err)
	}
	back, err := ReadSnmprec(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if back.Get("device") != "swtdo" || len(back.Contexts["vlan-80"]) != 1 {
		t.Fatalf("header or context lost: %+v", back.Header)
	}
	want, _ := Poll(context.Background(), swtdo(), "10.66.80.4", "lab")
	got, err := Poll(context.Background(), NewReplay(back), "10.66.80.4", "lab")
	if err != nil {
		t.Fatal(err)
	}
	want.PolledAt, want.Took, got.Took = got.PolledAt, "", ""
	want.Sections, got.Sections = nil, nil // when each section was read
	if !reflect.DeepEqual(want, got) {
		t.Errorf("replayed device differs:\nwant %+v\ngot  %+v", want, got)
	}
	// Lines are snmpsim's: OID|TAG|VALUE, hex marked "x".
	if !strings.Contains(mustWrite(t, rec), "1.3.6.1.2.1.2.2.1.6.2|4x|020000000001") {
		t.Errorf("snmprec lines:\n%s", mustWrite(t, rec))
	}
}

func mustWrite(t *testing.T, r *Recording) string {
	var b bytes.Buffer
	if err := r.WriteSnmprec(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestOIDOrder(t *testing.T) {
	if !oidLess("1.3.6.1.2", "1.3.6.1.10") || oidLess("1.3.6.1.10", "1.3.6.1.2") || !oidLess("1.3.6", "1.3.6.1") {
		t.Error("OIDs are ordered arc by arc")
	}
}

// TestAnonymiser: nothing identifying survives, and the anonymised walks
// still poll to the same switch: the same ports, VLANs, the same number of
// MACs on the same ports, the LLDP neighbour with its management address.
func TestAnonymiser(t *testing.T) {
	rec := recordingOf(swtdo())
	a := NewAnonymiser([]byte("test key"))
	a.Recording(rec)
	text := mustWrite(t, rec)
	for _, secret := range []string{
		"swtdo", "tdo1", "scan-lab", "uplink to tdo1", // names, location, port description
		"10.66.80", "10.66.1.19", // addresses, also inside indexes (dotted)
		"|4x|5254000aa0064", "aa0064", "70d04900", // MACs (device part)
		".10.66.80.4", ".10.66.80.100", ".1.4.10.66.1.19", // addresses inside table indexes
		".170.0.100", ".208.73.0", // MAC device parts inside FDB indexes
	} {
		if strings.Contains(text, secret) {
			t.Errorf("%q survived anonymising:\n%s", secret, text)
		}
	}
	if rec.Get("anonymised") != "yes" {
		t.Error("the recording is not marked anonymised")
	}
	orig, _ := Poll(context.Background(), swtdo(), "10.66.80.4", "lab")
	anon, err := Poll(context.Background(), NewReplay(rec), "10.0.1.4", "lab")
	if err != nil {
		t.Fatal(err)
	}
	if len(anon.Ports) != len(orig.Ports) || len(anon.VLANs) != len(orig.VLANs) || len(anon.FDB) != len(orig.FDB) {
		t.Fatalf("shape changed: ports %d/%d vlans %d/%d fdb %d/%d", len(anon.Ports), len(orig.Ports), len(anon.VLANs), len(orig.VLANs), len(anon.FDB), len(orig.FDB))
	}
	for i := range orig.FDB {
		if anon.FDB[i].IfIndex != orig.FDB[i].IfIndex || anon.FDB[i].VLAN != orig.FDB[i].VLAN || anon.FDB[i].MAC[:8] != orig.FDB[i].MAC[:8] {
			t.Errorf("fdb %d: %+v, was %+v (vendor prefix and port kept)", i, anon.FDB[i], orig.FDB[i])
		}
	}
	if !reflect.DeepEqual(anon.Port(2).Tagged, []int{80, 81}) || anon.VLANs[0].Name != "vlan-80" {
		t.Errorf("vlans: %+v, trunk %+v", anon.VLANs, *anon.Port(2))
	}
	// The ARP entry's MAC is the FDB's MAC: the tables still join.
	if len(anon.ARP) != 1 || anon.ARP[0].MAC != anon.FDB[1].MAC || !strings.HasPrefix(anon.ARP[0].IP, "10.") {
		t.Errorf("arp %+v does not join fdb %+v", anon.ARP, anon.FDB)
	}
	nb := anon.Neighbors[0]
	if nb.SysName == "tdo1" || len(nb.Management) != 1 || nb.Management[0] == "10.66.1.19" || nb.PortID != "ens3" {
		t.Errorf("neighbour: %+v", nb)
	}
	// One run maps the same value the same way in another recording.
	other := &Recording{Contexts: map[string][]Var{"": {s(oidSystem+".5.0", "tdo1"), {OID: oidSystem + ".9.0", Tag: 64, Bytes: []byte{10, 66, 80, 7}}}}}
	a.Recording(other)
	if got := string(other.Contexts[""][0].Bytes); got != nb.SysName {
		t.Errorf("tdo1 became %q here and %q there", got, nb.SysName)
	}
	if got := other.Contexts[""][1].Bytes; got[0] != 10 || got[3] != 7 || !strings.HasPrefix(anon.Addresses[0].Address, "10."+strconv.Itoa(int(got[1]))+"."+strconv.Itoa(int(got[2]))+".") {
		t.Errorf("10.66.80.7 became %v, the switch's own %s: not the same /24", got, anon.Addresses[0].Address)
	}
}

// TestRecordACiscoSwitch: the recorder walks the standard and Cisco
// subtrees, finds the operational VLANs in vtpVlanTable (not the reserved
// 1002 to 1005, not a suspended one) and walks each VLAN's bridge context.
func TestRecordACiscoSwitch(t *testing.T) {
	dev := &Recording{Contexts: map[string][]Var{
		"": {
			s(oidSystem+".5.0", "c9300"), {OID: oidSystem + ".2.0", ObjID: "1.3.6.1.4.1.9.1.2694", Tag: 6},
			s(oidIfXTable+".1.1", "Gi1/0/1"),
			n("1.3.6.1.4.1.9.9.46.1.3.1.1.2.1.1", 1), n("1.3.6.1.4.1.9.9.46.1.3.1.1.2.1.20", 1),
			n("1.3.6.1.4.1.9.9.46.1.3.1.1.2.1.30", 2), n("1.3.6.1.4.1.9.9.46.1.3.1.1.2.1.1002", 1),
			n("1.3.6.1.4.1.9.9.68.1.5.1.1.1.1", 40),
		},
		"vlan-1":  {n(oidBasePort+".1", 1)},
		"vlan-20": {n(oidBasePort+".1", 1), n(oidTpFdb+".2.0.12.0.112.208.73.0", 1)},
	}}
	replay := NewReplay(dev)
	var dialled []int
	rec, err := Record(context.Background(), func(vlan int) (Walker, error) {
		dialled = append(dialled, vlan)
		if vlan == 0 {
			return replay, nil
		}
		return replay.InContext("vlan-" + strconv.Itoa(vlan)), nil
	}, []string{"1.3.6.1.4.1.9.9.999"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dialled, []int{0, 1, 20}) {
		t.Errorf("dialled VLAN contexts %v, want 0 1 20", dialled)
	}
	if rec.Get("device") != "c9300" || rec.Get("object-id") != "1.3.6.1.4.1.9.1.2694" {
		t.Errorf("header: %+v", rec.Header)
	}
	if len(rec.Contexts["vlan-20"]) != 2 || len(rec.Contexts["vlan-1"]) != 1 {
		t.Errorf("per-VLAN contexts: %+v", rec.Contexts)
	}
	if !strings.Contains(rec.Get("missing"), "pethObjects") || !strings.Contains(rec.Get("missing"), "extra 1") {
		t.Errorf("missing: %q", rec.Get("missing"))
	}
	var voice bool
	for _, v := range rec.Contexts[""] {
		voice = voice || strings.HasPrefix(v.OID, "1.3.6.1.4.1.9.9.68.1.5.1")
	}
	if !voice {
		t.Error("the Cisco voice VLAN table was not walked")
	}
}
