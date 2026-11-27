package model

// GeoRegion is a named set of countries a firewall rule's location can
// name (ADR P3 in docs/development/design-system/policy): EU, DACH, a continent, or one an
// operator makes. Changing it changes every rule that names it.
type GeoRegion struct {
	_         KindDesc `kind:"name=geo_region,label=Region,group=firewall,perm=firewall.geo_region,ai=read+propose,risk=low" doc:"GeoRegion is a named set of countries a firewall rule's location can name (ADR P3 in docs/development/design-system/policy): EU, DACH, a continent, or one an operator makes. Changing it changes every rule that names it."`
	Meta      `yaml:",inline"`
	Countries []string `json:"countries" yaml:"countries" validate:"required,min=1,max=256,dive,country" ui:"label=Countries,widget=list,list=text,order=10,help=ISO 3166-1 codes such as DE" doc:"ISO 3166-1 codes such as DE." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	BuiltIn   bool     `json:"built_in,omitempty" yaml:"built_in,omitempty" validate:"-" ui:"label=Shipped with Testudo,widget=readonly,order=20,help=Written on first start; it may be changed like any region" doc:"Written on first start; it may be changed like any region." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" readonly:"true" generated:"server"`
}

// KindGeoRegion names a region of countries.
const KindGeoRegion Kind = "geo_region"

func (GeoRegion) Kind() Kind { return KindGeoRegion }

func init() {
	register("geo-regions", "Region", "firewall/aliases", globalOny, func() Entity { return &GeoRegion{} })
}
