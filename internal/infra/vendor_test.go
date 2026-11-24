package infra

import (
	"context"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// ios: a Cisco IOS switch without Q-BRIDGE-MIB, written from Cisco's MIBs
// (not recorded): VLANs 1, 20 (Clients), 30 (Guests) in VTP, 1002 reserved,
// 40 suspended; Gi1/0/1 (ifIndex 1, bridge port 1) access VLAN 20 with
// voice VLAN 99, PortFast and BPDU guard; Gi1/0/2 (2, bridge port 2) a
// trunk, native 1, enabled 1-4094 (of which only 20 and 30 exist).
func ios() *Recording {
	vtp := func(id string, state uint64, name string) []Var {
		return []Var{n(oidVtpVlan+".2.1."+id, state), s(oidVtpVlan+".4.1."+id, name)}
	}
	all := make([]byte, 128) // VLANs 0-1023: everything but 0
	for i := range all {
		all[i] = 0xff
	}
	all[0] = 0x7f
	def := []Var{
		s(oidSystem+".5.0", "ios1"), {OID: oidSystem + ".2.0", ObjID: "1.3.6.1.4.1.9.1.1745", Tag: 6},
		s(oidIfTable+".2.1", "GigabitEthernet1/0/1"), n(oidIfTable+".3.1", 6),
		s(oidIfTable+".2.2", "GigabitEthernet1/0/2"), n(oidIfTable+".3.2", 6),
		n(oidBasePort+".1", 1), n(oidBasePort+".2", 2),
		n(oidVmMember+".2.1", 20), n(oidVmVoice+".1.1", 99), n(oidVmVoice+".1.2", 4096),
		n(oidVlanTrunk+".14.2", 1), n(oidVlanTrunk+".5.2", 1), b(oidVlanTrunk+".4.2", all...),
		n(oidVlanTrunk+".14.1", 2),
		n(oidStpxFast+".3.1", 1), n(oidStpxFast+".4.1", 1), n(oidStpxFast+".3.2", 2), n(oidStpxFast+".4.2", 2),
		// PVST: role per VLAN instance; the lowest instance wins.
		n(oidStpxRole+".3.20.2", 3), n(oidStpxRole+".3.1.2", 2), n(oidStpxRole+".3.1.1", 3),
		n(oidPethPort+".3.1.1", 1), n(oidPethPort+".6.1.1", 3), n(oidCpeExtPort+".9.1.1", 6500),
	}
	def = append(def, vtp("1", 1, "default")...)
	def = append(def, vtp("20", 1, "Clients")...)
	def = append(def, vtp("30", 1, "Guests")...)
	def = append(def, vtp("40", 2, "Old")...)
	def = append(def, vtp("1002", 1, "fddi-default")...)
	return &Recording{Contexts: map[string][]Var{
		"":        def,
		"vlan-1":  {n(oidBasePort+".2", 2), n(oidTpFdb+".2.0.27.33.170.2.16", 2)},
		"vlan-20": {n(oidBasePort+".1", 1), n(oidTpFdb+".2.60.124.63.18.154.1", 1)},
		"vlan-30": {},
	}}
}

func TestCiscoAdapter(t *testing.T) {
	rec := NewReplay(ios())
	var asked []int
	d, err := PollWith(context.Background(), rec, "10.0.0.9", "lab", PollOptions{VLAN: func(v int) (Walker, error) {
		asked = append(asked, v)
		return rec.InContext("vlan-" + strconv.Itoa(v)), nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if d.Adapter != "cisco" {
		t.Fatalf("adapter %q", d.Adapter)
	}
	if !reflect.DeepEqual(d.VLANs, []VLAN{{ID: 1, Name: "default"}, {ID: 20, Name: "Clients"}, {ID: 30, Name: "Guests"}}) {
		t.Errorf("vlans: %+v", d.VLANs)
	}
	access, trunk := d.Port(1), d.Port(2)
	if access.PVID != 20 || !reflect.DeepEqual(access.Untagged, []int{20}) || access.VoiceVLAN != 99 || !access.STPEdge || access.BPDUGuard != "on" {
		t.Errorf("access: %+v", *access)
	}
	if trunk.PVID != 1 || !reflect.DeepEqual(trunk.Untagged, []int{1}) || !reflect.DeepEqual(trunk.Tagged, []int{20, 30}) || trunk.VoiceVLAN != 0 || trunk.BPDUGuard != "off" {
		t.Errorf("trunk: %+v", *trunk)
	}
	if trunk.STPRole != "root" || access.STPRole != "designated" {
		t.Errorf("roles: trunk %q access %q", trunk.STPRole, access.STPRole)
	}
	if access.PoE == nil || access.PoE.PowerMW != 6500 {
		t.Errorf("poe: %+v", access.PoE)
	}
	if !reflect.DeepEqual(asked, []int{1, 20, 30}) {
		t.Errorf("VLAN contexts asked: %v", asked)
	}
	if len(d.FDB) != 2 || d.FDB[0].MAC != "00:1b:21:aa:02:10" || d.FDB[0].VLAN != 1 || d.FDB[0].IfIndex != 2 ||
		d.FDB[1].MAC != "3c:7c:3f:12:9a:01" || d.FDB[1].VLAN != 20 || d.FDB[1].IfIndex != 1 {
		t.Errorf("fdb: %+v", d.FDB)
	}
}

func TestArubaCXPoE(t *testing.T) {
	d := Device{Ports: []Port{{IfIndex: 7, Name: "1/1/7", Type: 6, Position: &Position{Member: 1, Slot: 1, Number: 7}, PoE: &PoEPort{Enabled: true}}}}
	arubaCXAdapter.apply(&d, map[string][]Var{oidArubaPoE: {n(oidArubaPoE+".7.1.7", 13200)}}, nil)
	if d.Ports[0].PoE.PowerMW != 13200 {
		t.Errorf("power: %+v", d.Ports[0].PoE)
	}
}

func TestBitmapVLANs(t *testing.T) {
	if got := bitmapVLANs([]byte{0x40, 0x01}, 0); !reflect.DeepEqual(got, []int{1, 15}) {
		t.Errorf("%v", got)
	}
	if got := bitmapVLANs([]byte{0x80}, 1024); !reflect.DeepEqual(got, []int{1024}) {
		t.Errorf("%v", got)
	}
}

// changing answers walks from a list the test changes between reads,
// and can fail one root.
type changing struct {
	vars  []Var
	fail  string
	walks []string
}

func (c *changing) Walk(ctx context.Context, root string) ([]Var, error) {
	c.walks = append(c.walks, root)
	if root == c.fail {
		return nil, context.DeadlineExceeded
	}
	return fakeDevice{vars: c.vars}.Walk(ctx, root)
}

// TestSectionReads (N3): a state read walks only the state tables and
// keeps what the configuration read found; a table that fails keeps its
// last walk, a table answered empty is gone.
func TestSectionReads(t *testing.T) {
	dev := &changing{vars: swtdo().vars}
	r := NewReader("10.66.80.4", "lab")
	d, err := r.Read(context.Background(), dev, PollOptions{})
	if err != nil || len(d.VLANs) != 2 || len(d.Sections) != 4 {
		t.Fatalf("full read: %v vlans %+v sections %v", err, d.VLANs, d.Sections)
	}
	// The trunk's counter goes up; a state read sees it and walks no
	// configuration table.
	dev.vars = append(dev.vars, Var{OID: oidIfXTable + ".6.2", Num: 99, IsNum: true, Tag: 70})
	dev.walks = nil
	d, err = r.Read(context.Background(), dev, PollOptions{}, SectionState)
	if err != nil || d.Port(2).InOctets != 99 || len(d.VLANs) != 2 {
		t.Fatalf("state read: %v octets %d vlans %+v", err, d.Port(2).InOctets, d.VLANs)
	}
	for _, w := range dev.walks {
		if w == oidQVlanStatic || w == oidLLDPRem {
			t.Errorf("a state read walked %s", w)
		}
	}
	// The FDB walk fails: the MACs stay. Then it answers empty: gone.
	dev.fail = oidQTpFdb
	if d, _ = r.Read(context.Background(), dev, PollOptions{}, SectionAddresses); len(d.FDB) != 2 {
		t.Errorf("a failed walk lost the MACs: %+v", d.FDB)
	}
	dev.fail = ""
	var kept []Var
	for _, v := range dev.vars {
		if !strings.HasPrefix(v.OID, oidQTpFdb+".") {
			kept = append(kept, v)
		}
	}
	dev.vars = kept
	if d, _ = r.Read(context.Background(), dev, PollOptions{}, SectionAddresses); len(d.FDB) != 0 {
		t.Errorf("an empty table kept its MACs: %+v", d.FDB)
	}
}

// TestCiscoMACsSurviveAStateRead: the per-VLAN MACs are walked with the
// addresses and kept by a state read, which opens no VLAN context.
func TestCiscoMACsSurviveAStateRead(t *testing.T) {
	rec := NewReplay(ios())
	opened := 0
	opts := PollOptions{VLAN: func(v int) (Walker, error) { opened++; return rec.InContext("vlan-" + strconv.Itoa(v)), nil }}
	r := NewReader("10.0.0.9", "lab")
	if d, err := r.Read(context.Background(), rec, opts); err != nil || len(d.FDB) != 2 {
		t.Fatalf("full read: %v %+v", err, d.FDB)
	}
	opened = 0
	d, err := r.Read(context.Background(), rec, opts, SectionState)
	if err != nil || len(d.FDB) != 2 || opened != 0 {
		t.Errorf("state read: %v fdb %+v, opened %d VLAN contexts", err, d.FDB, opened)
	}
}
