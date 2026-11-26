package model

import "time"

// ScanSchedule runs a discovery scan on a node at an interval (ADR 0012).
// It is scoped to the node that runs it; each run is a scan like any
// other, kept and compared with the one before.
type ScanSchedule struct {
	_       KindDesc `kind:"name=scan_schedule,label=Scan schedule,group=discovery,perm=discovery.scan_schedule,actions=scan.start,ai=read+propose,risk=low" doc:"ScanSchedule runs a discovery scan on a node at an interval (ADR 0012). It is scoped to the node that runs it; each run is a scan like any other, kept and compared with the one before."`
	Meta    `yaml:",inline"`
	Enabled bool   `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled schedule starts no scans."`
	Target  string `json:"target" yaml:"target" validate:"required,scantarget" ui:"label=Target,order=10,help=An address or a network of at most a /16 (IPv6 a /112); an interface such as eth0; or zone:lan for the networks of a zone's interfaces" doc:"An address or a network of at most a /16 (IPv6 a /112); an interface such as eth0; or zone:lan for the networks of a zone's interfaces." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Profile string `json:"profile" yaml:"profile" validate:"required,oneof=ping quick services os ports" ui:"label=Profile,widget=select,order=20,help=ping: who is there; quick: common ports; services: and what answers; os: and the operating system; ports: the ports below" doc:"Ping: who is there; quick: common ports; services: and what answers; os: and the operating system; ports: the ports below." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Ports   string `json:"ports,omitempty" yaml:"ports,omitempty" validate:"max=512" ui:"label=Ports,order=30,help=For the ports profile such as 22;80;443;8000-8100 (commas work too)" doc:"For the ports profile such as 22;80;443;8000-8100 (commas work too)." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Every   string `json:"every" yaml:"every" validate:"required,duration" ui:"label=Every,order=40,help=Such as 24h; at least 1h" doc:"Such as 24h; at least 1h." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (ScanSchedule) Kind() Kind { return KindScanSchedule }

// KindScanSchedule is the scan schedule's kind.
const KindScanSchedule Kind = "scan_schedule"

// Rules: a schedule runs at most once an hour, and the ports profile
// needs its ports.
func (s *ScanSchedule) Rules() []FieldError {
	var out []FieldError
	if d, err := time.ParseDuration(s.Every); err == nil && d.Hours() < 1 {
		out = append(out, FieldError{Field: "every", Rule: "min", Message: "a schedule runs at most once an hour"})
	}
	if s.Profile == "ports" && s.Ports == "" {
		out = append(out, FieldError{Field: "ports", Rule: "required", Message: "the ports profile needs its ports"})
	}
	return out
}

func init() {
	register("scan-schedules", "Scan schedule", "discovery/schedules", nodeOnly, func() Entity { return &ScanSchedule{} })
}
