package model

// DataDefaults is the ledger of the default data sources (ADR 0016): the
// mode chosen at the first start, and every default ever offered, so a
// source the operator deleted or switched off is not made again and a
// default new in a later release is offered, not added. One per model,
// kept by the engine.
type DataDefaults struct {
	_       KindDesc `kind:"name=data_defaults,label=Default data,group=settings,perm=settings.data_defaults,ai=read+propose,risk=low" doc:"DataDefaults is the ledger of the default data sources (ADR 0016): the mode chosen at the first start, and every default ever offered, so a source the operator deleted or switched off is not made again and a default new in a later release is offered, not added. One per model, kept by the engine."`
	Meta    `yaml:",inline"`
	Mode    string         `json:"mode" yaml:"mode" validate:"required,oneof=all reference none" ui:"label=Default data,widget=select,order=10,help=all: reference data and threat lists; reference: countries and networks and services; none: nothing is fetched by default" doc:"All: reference data and threat lists; reference: countries and networks and services; none: nothing is fetched by default." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Offered []DefaultOffer `json:"offered,omitempty" yaml:"offered,omitempty" validate:"max=512,dive" ui:"label=Offered,widget=readonly,order=20,help=The defaults made or offered so far and the release that did" doc:"The defaults made or offered so far and the release that did." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server"`
}

// DefaultOffer is one default the engine made or offered.
type DefaultOffer struct {
	Name    string `json:"name" yaml:"name" validate:"required,max=64" ui:"label=Source,order=1" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The data source a default offers."`
	Release string `json:"release" yaml:"release" validate:"max=64" ui:"label=Release,order=2" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The release of the default data offered."`
	// Made says it was created; false: it was only offered.
	Made bool `json:"made,omitempty" yaml:"made,omitempty" validate:"-" ui:"label=Made,order=3" doc:"Made says it was created; false: it was only offered." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (DataDefaults) Kind() Kind { return KindDataDefaults }

// KindDataDefaults is the ledger's kind.
const KindDataDefaults Kind = "data_defaults"

// WasOffered reports whether a default of that name was made or offered.
func (d *DataDefaults) WasOffered(name string) bool {
	for _, o := range d.Offered {
		if o.Name == name {
			return true
		}
	}
	return false
}

func init() {
	register("data-defaults", "Default data", "system/settings", globalOny, func() Entity { return &DataDefaults{} })
}
