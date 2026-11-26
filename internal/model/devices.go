package model

// Devices of the inventory (docs/integration/adr-journeys.md, I1 and I2):
// what sources say about a device stays on the node that heard it; what
// a person decides about devices is a model object and replicates.

// KindDeviceMerge is a decision that several devices of the inventory are
// one machine.
const KindDeviceMerge Kind = "device_merge"

func init() {
	register("device-merges", "Device merge", "inventory/merges", globalOny, func() Entity { return &DeviceMerge{} })
}

// DeviceMerge says that the inventory's devices listed are one machine: a
// laptop on Wi-Fi and wired, a phone whose private address rotated. The
// devices keep their own evidence, so deleting the merge separates them
// again with nothing lost.
type DeviceMerge struct {
	_       KindDesc `kind:"name=device_merge,label=Device merge,group=discovery,perm=discovery.device_merge,ai=read+propose,risk=low" doc:"DeviceMerge says that the inventory's devices listed are one machine: a laptop on Wi-Fi and wired, a phone whose private address rotated. The devices keep their own evidence, so deleting the merge separates them again with nothing lost."`
	Meta    `yaml:",inline"`
	Devices []string          `json:"devices" yaml:"devices" validate:"min=2,max=16,dive,deviceid" ui:"label=Devices,widget=list,list=text,order=10,help=The inventory's device IDs; the first names the merged device,fact=1" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" format:"uuid" doc:"The inventory's device IDs; the first names the merged device."`
	Choices map[string]string `json:"choices,omitempty" yaml:"choices,omitempty" validate:"max=32,dive,keys,max=32,endkeys,deviceid" ui:"label=Field choices,widget=key-value,order=20,help=Per field (os or name) the device whose value the merged device shows; a field not listed follows the usual precedence" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"Per field (os or name) the device whose value the merged device shows; a field not listed follows the usual precedence."`
}

func (DeviceMerge) Kind() Kind { return KindDeviceMerge }
