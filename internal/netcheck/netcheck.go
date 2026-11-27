// Package netcheck finds where the network devices and Testudo disagree,
// and what on a device needs a look (N8 of docs/development/design-system/network-devices/
// adr-network-devices.md). Every finding names both sides, says what
// follows from it, and offers a fix of Testudo's side, a command to copy
// for the device (Testudo never sends it) and "Mark as intended".
//
// The checks are pure: the engine gathers what they read.
package netcheck

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/infra"
)

// The checks (their ids are check_exception's).
const (
	VLANMissingOnTrunk   = "vlan-missing-on-trunk"
	VLANOnlyOnSwitch     = "vlan-only-on-switch"
	HostVLANMismatch     = "host-vlan-mismatch"
	WLANVLANUnreachable  = "wlan-vlan-unreachable"
	UnknownMAC           = "unknown-mac"
	SeveralMACs          = "several-macs"
	MACMoved             = "mac-moved"
	HalfDuplex           = "half-duplex"
	SpeedBelowCapability = "speed-below-capability"
	ErrorsRising         = "errors-rising"
	PoEBudget            = "poe-budget"
	SNMPPublic           = "snmp-public"
	FirmwareBehind       = "firmware-behind"
	FirmwareEndOfSupport = "firmware-end-of-support"
)

// Severities.
const (
	Info  = "info"
	Warn  = "warn"
	Error = "error"
)

// Input is what the checks read.
type Input struct {
	Devices []infra.Device
	Map     infra.Map
	Roles   map[string]map[int]infra.PortRole
	// Self is Testudo's own device of the map.
	Self string
	// Testudo's VLAN interfaces and interfaces with their networks.
	VLANs      []TVLAN
	Interfaces []TInterface
	Hosts      []THost
	// Moves are MAC moves of the last day.
	Moves []Move
	// ErrorRate is errors per frame over the last 15 minutes, per device
	// and ifIndex.
	ErrorRate  map[string]map[int]float64
	Baselines  []Baseline
	Exceptions []Exception
	// WLANs are wireless networks with their VLAN (from a controller, N9).
	WLANs []WLAN
	Now   time.Time
}

// TVLAN is a Testudo VLAN interface.
type TVLAN struct {
	Port   string // the parent device, such as eth3
	VID    int
	Device string // eth3.40
	Zone   string
}

// TInterface is a Testudo interface with its networks.
type TInterface struct {
	Device   string
	Networks []netip.Prefix
	Zone     string
	// VLAN is its VLAN id when it is a VLAN interface.
	VLAN int
}

// THost is a host object.
type THost struct {
	ID, Name  string
	MAC       string
	Addresses []netip.Addr
}

// Move is a MAC that moved to another port.
type Move struct {
	Device, MAC, From, To string
	VLAN                  int
	At                    time.Time
}

// Baseline is a firmware baseline.
type Baseline struct {
	Vendor, Models, MinimumVersion string
	EndOfSupport                   time.Time
}

// Exception is "Mark as intended".
type Exception struct {
	ID, Check, Subject, Reason string
	Until                      time.Time
}

// WLAN is a wireless network of an access point.
type WLAN struct {
	AP, SSID string
	VLAN     int
}

// Action is what a finding offers.
type Action struct {
	Label string `json:"label"`
	// Kind: testudo (a change of Testudo's side, Href opens it), fix (the
	// change itself, Write; the console applies it as one change), copy
	// (a command for the device, never sent) or intended.
	Kind    string `json:"kind"`
	Href    string `json:"href,omitempty"`
	Command string `json:"command,omitempty"`
	Write   *Write `json:"write,omitempty"`
}

// Write is one object a fix writes: created (POST), updated (PUT, with
// the version it is based on) or deleted.
type Write struct {
	Plural  string          `json:"plural"`
	Method  string          `json:"method"`
	ID      string          `json:"id"`
	Version int64           `json:"version,omitempty"`
	Object  json.RawMessage `json:"object,omitempty"`
}

// Finding is one thing a check found.
type Finding struct {
	ID          string   `json:"id"`
	Check       string   `json:"check"`
	Severity    string   `json:"severity"`
	Device      string   `json:"device,omitempty"`
	DeviceName  string   `json:"device_name,omitempty"`
	Port        string   `json:"port,omitempty"`
	Subject     string   `json:"subject"`
	Title       string   `json:"title"`
	Testudo     string   `json:"testudo,omitempty"` // Testudo's side
	Other       string   `json:"other,omitempty"`   // the device's side
	Consequence string   `json:"consequence"`
	Actions     []Action `json:"actions"`
	// Intended is set when someone marked it as intended.
	Intended *Exception `json:"intended,omitempty"`
}

// Run runs every check, worst first.
func Run(in Input) []Finding {
	var out []Finding
	for _, c := range []func(Input) []Finding{
		vlanMissingOnTrunk, vlanOnlyOnSwitch, hostVLANMismatch, wlanVLANUnreachable,
		macFindings, portFindings, poeBudget, snmpPublic, firmware,
	} {
		out = append(out, c(in)...)
	}
	return finish(out, in.Exceptions, in.Now)
}

// finish gives findings their IDs, "Mark as intended", the exceptions that
// hold, and the order: open first, worst first.
func finish(out []Finding, exceptions []Exception, now time.Time) []Finding {
	for i := range out {
		f := &out[i]
		f.ID = f.Check + "|" + f.Subject
		f.Actions = append(f.Actions, Action{Label: "Mark as intended", Kind: "intended"})
		for _, e := range exceptions {
			if e.Check == f.Check && e.Subject == f.Subject && (e.Until.IsZero() || now.Before(e.Until)) {
				ex := e
				f.Intended = &ex
			}
		}
	}
	rank := map[string]int{Error: 0, Warn: 1, Info: 2}
	sort.SliceStable(out, func(i, j int) bool {
		if (out[i].Intended == nil) != (out[j].Intended == nil) {
			return out[i].Intended == nil
		}
		if rank[out[i].Severity] != rank[out[j].Severity] {
			return rank[out[i].Severity] < rank[out[j].Severity]
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func byID(in Input) map[string]*infra.Device {
	m := map[string]*infra.Device{}
	for i := range in.Devices {
		m[in.Devices[i].ID] = &in.Devices[i]
	}
	return m
}

func name(d *infra.Device) string {
	if d.System.Name != "" {
		return d.System.Name
	}
	if d.Address != "" {
		return d.Address
	}
	return d.ID
}

func portByName(d *infra.Device, n string) *infra.Port {
	for i := range d.Ports {
		if d.Ports[i].Name == n {
			return &d.Ports[i]
		}
	}
	return nil
}

// carries says whether a port carries a VLAN (tagged, or untagged as its
// PVID).
func carries(p *infra.Port, vid int) bool {
	if p.PVID == vid {
		return true
	}
	for _, v := range append(p.Tagged, p.Untagged...) {
		if v == vid {
			return true
		}
	}
	return false
}

// trunkToTestudo is, per Testudo port, the device port on the other end of
// its link.
func trunkToTestudo(in Input) map[string]struct {
	dev  *infra.Device
	port *infra.Port
} {
	devs := byID(in)
	out := map[string]struct {
		dev  *infra.Device
		port *infra.Port
	}{}
	for _, l := range in.Map.Links {
		var tPort, other, oPort string
		switch in.Self {
		case l.A:
			tPort, other, oPort = l.APort, l.B, l.BPort
		case l.B:
			tPort, other, oPort = l.BPort, l.A, l.APort
		default:
			continue
		}
		if d := devs[other]; d != nil {
			if p := portByName(d, oPort); p != nil {
				out[tPort] = struct {
					dev  *infra.Device
					port *infra.Port
				}{d, p}
			}
		}
	}
	return out
}

func vlanMissingOnTrunk(in Input) []Finding {
	trunks := trunkToTestudo(in)
	var out []Finding
	for _, v := range in.VLANs {
		t, ok := trunks[v.Port]
		if !ok || carries(t.port, v.VID) {
			continue
		}
		vid := strconv.Itoa(v.VID)
		out = append(out, Finding{
			Check: VLANMissingOnTrunk, Severity: Error, Device: t.dev.ID, DeviceName: name(t.dev), Port: t.port.Name,
			Subject: t.dev.ID + "|" + t.port.Name + "|vlan " + vid,
			Title:   fmt.Sprintf("VLAN %s is not allowed on the trunk %s to %s", vid, t.port.Name, firstNonEmpty(selfName(in), "this firewall")),
			Testudo: fmt.Sprintf("%s (VLAN %s, zone %s)", v.Device, vid, orDash(v.Zone)),
			Other:   fmt.Sprintf("%s %s carries %s", name(t.dev), t.port.Name, orDash(vlanList(t.port))),
			Consequence: fmt.Sprintf("Nothing in VLAN %s on %s reaches %s; its zone %s sees no traffic from there.",
				vid, name(t.dev), v.Device, orDash(v.Zone)),
			Actions: []Action{{Label: "Copy switch command", Kind: "copy", Command: allowVLANCommand(t.dev, t.port.Name, v.VID)}},
		})
	}
	return out
}

func selfName(in Input) string {
	if d := byID(in)[in.Self]; d != nil {
		return name(d)
	}
	return ""
}

func vlanList(p *infra.Port) string {
	var vs []string
	if p.PVID > 0 {
		vs = append(vs, strconv.Itoa(p.PVID)+" untagged")
	}
	for _, v := range p.Tagged {
		vs = append(vs, strconv.Itoa(v))
	}
	return strings.Join(vs, ", ")
}

func vlanOnlyOnSwitch(in Input) []Finding {
	// What the trunks to Testudo carry: natively (it arrives untagged on
	// Testudo's port itself) or tagged.
	native, tagged := map[int]bool{}, map[int]bool{}
	for _, t := range trunkToTestudo(in) {
		if t.port.PVID > 0 {
			native[t.port.PVID] = true
		}
		for _, v := range t.port.Tagged {
			tagged[v] = true
		}
	}
	have := map[int]bool{}
	for _, v := range in.VLANs {
		have[v.VID] = true
	}
	for _, i := range in.Interfaces {
		if i.VLAN > 0 {
			have[i.VLAN] = true
		}
	}
	var out []Finding
	for i := range in.Devices {
		d := &in.Devices[i]
		if d.ID == in.Self {
			continue
		}
		for _, v := range d.VLANs {
			if v.ID <= 1 || have[v.ID] || native[v.ID] {
				continue
			}
			var ports []string
			for _, p := range d.Ports {
				if p.PVID == v.ID && len(p.Tagged) == 0 {
					ports = append(ports, p.Name)
				}
			}
			if len(ports) == 0 {
				continue // defined, used by no access port: not worth a finding
			}
			vid := strconv.Itoa(v.ID)
			f := Finding{
				Check: VLANOnlyOnSwitch, Severity: Info, Device: d.ID, DeviceName: name(d),
				Subject:     d.ID + "|vlan " + vid,
				Title:       fmt.Sprintf("VLAN %s %s exists only on the switch", vid, v.Name),
				Testudo:     "no interface for VLAN " + vid,
				Other:       fmt.Sprintf("access ports %s", strings.Join(ports, ", ")),
				Consequence: "Traffic of this VLAN stays on the switch; the firewall neither sees nor filters it.",
				Actions:     []Action{{Label: "Create a segment", Kind: "testudo", Href: "#/vlans/new?vid=" + vid}},
			}
			if tagged[v.ID] {
				// It reaches the firewall, which has nowhere to put it.
				f.Severity = Warn
				f.Title = fmt.Sprintf("VLAN %s %s reaches the firewall, but Testudo has no interface for it", vid, v.Name)
				f.Consequence = "Its packets arrive tagged and are dropped: nothing in it gets an address, a route or a rule from the firewall."
			}
			out = append(out, f)
		}
	}
	return out
}

func hostVLANMismatch(in Input) []Finding {
	var out []Finding
	for _, h := range in.Hosts {
		var expect *TInterface
		for _, a := range h.Addresses {
			for i := range in.Interfaces {
				for _, n := range in.Interfaces[i].Networks {
					if n.Contains(a) && (expect == nil || n.Bits() > 0) {
						expect = &in.Interfaces[i]
					}
				}
			}
		}
		if expect == nil || h.MAC == "" {
			continue
		}
		loc, ok := infra.Locate(in.Devices, in.Map, in.Roles, h.MAC, in.Self)
		if !ok || loc.VLAN == 0 || expect.VLAN == 0 || loc.VLAN == expect.VLAN {
			continue
		}
		var arrive *TVLAN
		for i := range in.VLANs {
			if in.VLANs[i].VID == loc.VLAN {
				arrive = &in.VLANs[i]
			}
		}
		zone := "no zone"
		if arrive != nil {
			zone = orDash(arrive.Zone)
		}
		out = append(out, Finding{
			Check: HostVLANMismatch, Severity: Warn, Device: loc.Device, DeviceName: loc.Name, Port: loc.Port,
			Subject: "host " + h.ID,
			Title:   fmt.Sprintf("%s sits in VLAN %d but is a %s host", h.Name, loc.VLAN, orDash(expect.Zone)),
			Testudo: fmt.Sprintf("host %s in %s (VLAN %d, zone %s)", h.Name, expect.Device, expect.VLAN, orDash(expect.Zone)),
			Other:   fmt.Sprintf("%s %s puts it in VLAN %d", loc.Name, loc.Port, loc.VLAN),
			Consequence: fmt.Sprintf("It reaches the firewall in %s, so the rules for %s no longer apply to it.",
				zone, orDash(expect.Zone)),
			Actions: []Action{
				{Label: "Update the host", Kind: "testudo", Href: "#/hosts?open=" + h.ID},
				{Label: "Open the port", Kind: "testudo", Href: "#/live/infrastructure?device=" + loc.Device + "&port=" + loc.Port},
			},
		})
	}
	return out
}

func wlanVLANUnreachable(in Input) []Finding {
	trunks := trunkToTestudo(in)
	var out []Finding
	for _, w := range in.WLANs {
		reaches := false
		for _, t := range trunks {
			if carries(t.port, w.VLAN) {
				reaches = true
			}
		}
		if reaches || w.VLAN == 0 {
			continue
		}
		out = append(out, Finding{
			Check: WLANVLANUnreachable, Severity: Warn, Subject: w.AP + "|" + w.SSID,
			Title:       fmt.Sprintf("Wireless network %s uses VLAN %d, which never reaches the firewall", w.SSID, w.VLAN),
			Testudo:     fmt.Sprintf("no trunk to the firewall carries VLAN %d", w.VLAN),
			Other:       fmt.Sprintf("%s maps %s to VLAN %d", w.AP, w.SSID, w.VLAN),
			Consequence: "Its clients get no address from the firewall and reach nothing beyond the switch.",
			Actions:     []Action{{Label: "Create a segment", Kind: "testudo", Href: "#/vlans/new?vid=" + strconv.Itoa(w.VLAN)}},
		})
	}
	return out
}

func macFindings(in Input) []Finding {
	known := map[string]bool{}
	for _, h := range in.Hosts {
		if h.MAC != "" {
			known[infra.NormMAC(h.MAC)] = true
		}
	}
	var out []Finding
	for i := range in.Devices {
		d := &in.Devices[i]
		if d.ID == in.Self {
			continue
		}
		perPort := map[int][]string{}
		for _, e := range d.FDB {
			if e.Status == "self" || e.Status == "mgmt" || e.IfIndex == 0 {
				continue
			}
			if r := in.Roles[d.ID][e.IfIndex]; r.Role != infra.RoleEdge || r.Trunk {
				continue
			}
			perPort[e.IfIndex] = append(perPort[e.IfIndex], e.MAC)
		}
		unknown := 0
		var ports []int
		for p := range perPort {
			ports = append(ports, p)
		}
		sort.Ints(ports)
		for _, ifx := range ports {
			macs := perPort[ifx]
			p := d.Port(ifx)
			for _, m := range macs {
				if !known[m] {
					unknown++
				}
			}
			allowed := 1
			if p != nil && p.VoiceVLAN > 0 {
				allowed = 2 // a phone and the computer behind it
			}
			if len(macs) > allowed && p != nil {
				out = append(out, Finding{
					Check: SeveralMACs, Severity: Warn, Device: d.ID, DeviceName: name(d), Port: p.Name,
					Subject:     d.ID + "|" + p.Name,
					Title:       fmt.Sprintf("%d MACs on the access port %s", len(macs), p.Name),
					Other:       fmt.Sprintf("%s %s learns %s", name(d), p.Name, strings.Join(macs, ", ")),
					Consequence: "A switch or an access point nobody knows of may be plugged in here.",
					Actions:     []Action{{Label: "Open the port", Kind: "testudo", Href: "#/live/infrastructure?device=" + d.ID + "&port=" + p.Name}},
				})
			}
		}
		if unknown > 0 {
			out = append(out, Finding{
				Check: UnknownMAC, Severity: Info, Device: d.ID, DeviceName: name(d), Subject: d.ID,
				Title:       fmt.Sprintf("%d %s on %s no host object names", unknown, plural(unknown, "device", "devices"), name(d)),
				Consequence: "Rules can name them only by address.",
				Actions:     []Action{{Label: "Show them", Kind: "testudo", Href: "#/live/infrastructure?device=" + d.ID + "&tab=addresses&filter=unknown"}},
			})
		}
	}
	for _, m := range in.Moves {
		if in.Now.Sub(m.At) > 24*time.Hour {
			continue
		}
		out = append(out, Finding{
			Check: MACMoved, Severity: Info, Device: m.Device, Subject: m.Device + "|" + m.MAC,
			Title:       fmt.Sprintf("%s moved from %s to %s", m.MAC, m.From, m.To),
			Other:       fmt.Sprintf("VLAN %d, %s", m.VLAN, m.At.Format("15:04")),
			Consequence: "A device was replugged, or something answers with another's address.",
			Actions:     []Action{{Label: "Where is it now", Kind: "testudo", Href: "#/live/infrastructure?tab=topology&q=" + m.MAC}},
		})
	}
	return out
}

// Ports that are slower than their name says they can be.
var capability = []struct {
	re   *regexp.Regexp
	mbps uint64
}{
	{regexp.MustCompile(`(?i)^(hu|hundredgig)`), 100000},
	{regexp.MustCompile(`(?i)^(fo|fortygig)`), 40000},
	{regexp.MustCompile(`(?i)^(twe|twentyfivegig)`), 25000},
	{regexp.MustCompile(`(?i)^(te|tengig)`), 10000},
	{regexp.MustCompile(`(?i)^(tw|twogig)`), 2500},
	{regexp.MustCompile(`(?i)^(gi|gigabitethernet)`), 1000},
}

func portFindings(in Input) []Finding {
	var out []Finding
	for i := range in.Devices {
		d := &in.Devices[i]
		if d.ID == in.Self {
			continue
		}
		for _, p := range d.Ports {
			if p.Oper != "up" || p.Position == nil {
				continue
			}
			subj := d.ID + "|" + p.Name
			if p.Duplex == "half" {
				out = append(out, Finding{
					Check: HalfDuplex, Severity: Warn, Device: d.ID, DeviceName: name(d), Port: p.Name, Subject: subj,
					Title:       fmt.Sprintf("%s runs at half duplex", p.Name),
					Other:       fmt.Sprintf("%s %s: %s, half duplex", name(d), p.Name, speed(p.SpeedMbps)),
					Consequence: "Collisions and retransmissions slow everything on this port; usually one end is set and the other negotiates.",
					Actions:     []Action{{Label: "Copy switch command", Kind: "copy", Command: autoNegCommand(d, p.Name)}},
				})
			}
			for _, c := range capability {
				if c.re.MatchString(p.Name) && p.SpeedMbps > 0 && p.SpeedMbps < c.mbps {
					out = append(out, Finding{
						Check: SpeedBelowCapability, Severity: Warn, Device: d.ID, DeviceName: name(d), Port: p.Name, Subject: subj,
						Title:       fmt.Sprintf("%s runs at %s; it can do %s", p.Name, speed(p.SpeedMbps), speed(c.mbps)),
						Other:       fmt.Sprintf("%s %s", name(d), p.Name),
						Consequence: "A cable, a module or the other end holds the link back.",
					})
					break
				}
			}
			if r := in.ErrorRate[d.ID][p.IfIndex]; r > 0.001 {
				out = append(out, Finding{
					Check: ErrorsRising, Severity: Warn, Device: d.ID, DeviceName: name(d), Port: p.Name, Subject: subj,
					Title:       fmt.Sprintf("%s: %.2f %% of frames had errors in the last 15 minutes", p.Name, r*100),
					Other:       fmt.Sprintf("%s %s: %d CRC errors", name(d), p.Name, p.FCSErrors),
					Consequence: "Frames are dropped and resent; a cable, a module or a duplex mismatch is the usual cause.",
				})
			}
		}
	}
	return out
}

func speed(mbps uint64) string {
	if mbps >= 1000 && mbps%1000 == 0 {
		return strconv.FormatUint(mbps/1000, 10) + " Gbit/s"
	}
	if mbps >= 1000 {
		return strconv.FormatFloat(float64(mbps)/1000, 'f', 1, 64) + " Gbit/s"
	}
	return strconv.FormatUint(mbps, 10) + " Mbit/s"
}

func poeBudget(in Input) []Finding {
	var out []Finding
	for i := range in.Devices {
		d := &in.Devices[i]
		for _, b := range d.PoE {
			if b.PowerW <= 0 {
				continue
			}
			limit := 80
			if b.ThresholdPct > 0 && b.ThresholdPct < 100 {
				limit = b.ThresholdPct
			}
			pct := b.ConsumptionW * 100 / b.PowerW
			if pct < limit {
				continue
			}
			out = append(out, Finding{
				Check: PoEBudget, Severity: Warn, Device: d.ID, DeviceName: name(d), Subject: d.ID + "|poe " + strconv.Itoa(b.Group),
				Title:       fmt.Sprintf("PoE budget of %s at %d %%", name(d), pct),
				Other:       fmt.Sprintf("%d of %d W drawn", b.ConsumptionW, b.PowerW),
				Consequence: "The next device that asks for power may get none, or a lower-priority one loses it.",
			})
		}
	}
	return out
}

func snmpPublic(in Input) []Finding {
	var out []Finding
	for i := range in.Devices {
		d := &in.Devices[i]
		if d.PublicCommunity != "open" {
			continue
		}
		out = append(out, Finding{
			Check: SNMPPublic, Severity: Error, Device: d.ID, DeviceName: name(d), Subject: d.ID,
			Title:       fmt.Sprintf("%s answers SNMPv2c with the community public", name(d)),
			Other:       "checked " + d.PublicCheckedAt.Format("2006-01-02 15:04"),
			Consequence: "Anyone who reaches its management address can read its configuration, tables and neighbours.",
			Actions:     []Action{{Label: "Copy switch command", Kind: "copy", Command: noPublicCommand(d)}},
		})
	}
	return out
}

func firmware(in Input) []Finding {
	var out []Finding
	for i := range in.Devices {
		d := &in.Devices[i]
		model := firstNonEmpty(d.Chassis.Model, d.System.Descr)
		vendor := strings.ToLower(d.Chassis.Vendor + " " + d.System.Descr + " " + d.Adapter)
		have := version(d)
		for _, b := range in.Baselines {
			if !strings.Contains(vendor, strings.ToLower(b.Vendor)) || !globMatch(b.Models, model) {
				continue
			}
			if !b.EndOfSupport.IsZero() && in.Now.After(b.EndOfSupport) {
				out = append(out, Finding{
					Check: FirmwareEndOfSupport, Severity: Error, Device: d.ID, DeviceName: name(d), Subject: d.ID,
					Title:       fmt.Sprintf("%s (%s) is past its end of support", name(d), model),
					Other:       "end of support " + b.EndOfSupport.Format("2006-01-02"),
					Consequence: "It gets no security updates.",
				})
			}
			if b.MinimumVersion != "" && have != "" && compareVersions(have, b.MinimumVersion) < 0 {
				out = append(out, Finding{
					Check: FirmwareBehind, Severity: Warn, Device: d.ID, DeviceName: name(d), Subject: d.ID,
					Title:       fmt.Sprintf("%s runs %s; the baseline is %s", name(d), have, b.MinimumVersion),
					Other:       model,
					Consequence: "Fixes and security updates of later releases are missing.",
				})
			}
		}
	}
	return out
}

var reVersion = regexp.MustCompile(`(?i)version\s+([0-9][0-9A-Za-z.()_-]*)`)

// version is a device's firmware version: ENTITY-MIB's software or
// firmware revision, else "Version x" in its description.
func version(d *infra.Device) string {
	if v := firstNonEmpty(d.Chassis.Software, d.Chassis.Firmware); v != "" {
		return v
	}
	if m := reVersion.FindStringSubmatch(d.System.Descr); m != nil {
		return strings.TrimRight(m[1], ",")
	}
	return ""
}

// compareVersions compares dotted versions number by number ("17.9.4" <
// "17.12.1"); text after a number compares as text.
var reVersionSep = regexp.MustCompile(`[.()_-]`)

func compareVersions(a, b string) int {
	split := func(s string) []string { return reVersionSep.Split(s, -1) }
	as, bs := split(a), split(b)
	for i := 0; i < len(as) || i < len(bs); i++ {
		var x, y string
		if i < len(as) {
			x = as[i]
		}
		if i < len(bs) {
			y = bs[i]
		}
		xn, e1 := strconv.Atoi(x)
		yn, e2 := strconv.Atoi(y)
		switch {
		case e1 == nil && e2 == nil && xn != yn:
			if xn < yn {
				return -1
			}
			return 1
		case (e1 != nil || e2 != nil) && x != y:
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func globMatch(pattern, s string) bool {
	ok, err := path.Match(strings.ToLower(pattern), strings.ToLower(s))
	return err == nil && ok
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

func orDash(s string) string {
	if s == "" {
		return "–"
	}
	return s
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
