package engine

import (
	"reflect"
	"testing"

	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/nac"
)

// TestNACSwitchIndex: a client's switch is the network device it names,
// else the polled device with one of its addresses (also on another
// interface); ports carry every name and their access VLAN; the VLANs it
// carries are its VLAN table, else what its ports have.
func TestNACSwitchIndex(t *testing.T) {
	nd := &model.NetworkDevice{Meta: model.Meta{ID: "nd1", Name: "sw-core"}, Match: "00:04:96:aa:bb:cc", Address: "10.0.0.2"}
	netdev := func(id string) *model.NetworkDevice {
		if id == nd.ID {
			return nd
		}
		return nil
	}
	devs := []infra.Device{
		{ID: "00:04:96:aa:bb:cc", Address: "192.0.2.10", VLANs: []infra.VLAN{{ID: 20}, {ID: 900}},
			Ports: []infra.Port{{Name: "1:7", Descr: "Port 7", Alias: "desk 3.12", PVID: 20}, {Name: "1:8", Untagged: []int{900}}, {Name: "1:49", Tagged: []int{20, 900}}}},
		{ID: "floor2", Address: "10.0.0.3", Addresses: []infra.IfAddress{{Address: "10.20.0.3/24"}},
			Ports: []infra.Port{{Name: "Gi1/0/1", PVID: 30}, {Name: "Gi1/0/48", Tagged: []int{30, 40}}}},
		{ID: "self", Address: "10.20.0.1", Profile: "local"},
	}
	clients := []*model.RADIUSClient{
		{Meta: model.Meta{ID: "c1", Name: "core"}, Addresses: []string{"10.0.0.99"}, Device: model.Ref[model.NetworkDevice]{ID: nd.ID}},
		{Meta: model.Meta{ID: "c2", Name: "floor2"}, Addresses: []string{"10.20.0.3"}},
		{Meta: model.Meta{ID: "c3", Name: "unpolled"}, Addresses: []string{"10.99.0.1"}},
	}
	idx := nacSwitchIndex(netdev, clients, devs)
	want := map[string]nac.SwitchData{
		"c1": {Ports: []nac.SwitchPort{{Names: []string{"1:7", "Port 7", "desk 3.12"}, VID: 20}, {Names: []string{"1:8"}, VID: 900}, {Names: []string{"1:49"}}},
			Carried: []int{20, 900}},
		"c2": {Ports: []nac.SwitchPort{{Names: []string{"Gi1/0/1"}, VID: 30}, {Names: []string{"Gi1/0/48"}}}, Carried: []int{30, 40}},
	}
	if !reflect.DeepEqual(idx, want) {
		t.Errorf("index:\n got %+v\nwant %+v", idx, want)
	}
}
