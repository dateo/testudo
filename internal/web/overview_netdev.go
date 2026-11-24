package web

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netcheck"
	"github.com/noahzmr/testudo/internal/overview"
)

// The Network devices overview (network devices ADR N10,
// internal/overview/defs/netdev.json): what the switches and access points
// report, read from the newest record of each, their health, and the
// checks against Testudo.

// netdevView is what one overview request reads, once.
type netdevView struct {
	devs     []infra.Device
	m        infra.Map
	class    map[string]string
	findings []netcheck.Finding
}

func (o *ovCtx) netdev(env overview.Env) *netdevView {
	o.ndOnce.Do(func() {
		v := &netdevView{class: map[string]string{}}
		if devs, err := o.s.Engine.InfraDevices(env.Ctx); err == nil {
			for _, d := range devs {
				if d.Profile != "local" {
					v.devs = append(v.devs, d)
				}
			}
			v.m = infra.Build(devs)
			for _, n := range v.m.Devices {
				v.class[n.ID] = n.Class
			}
		}
		v.findings, _ = o.s.Engine.InfraFindings(env.Ctx, "")
		o.nd = v
	})
	return o.nd
}

// worst is how badly a device does: unreachable, then its worst finding.
func (v *netdevView) worst(o *ovCtx, d infra.Device) (int, string) {
	if h, ok := o.s.Engine.InfraHealth(d.ID); ok && h.Unreachable() {
		return 3, "unreachable"
	}
	rank, why := 0, ""
	for _, f := range v.findings {
		if f.Device != d.ID || f.Intended != nil {
			continue
		}
		r := map[string]int{netcheck.Error: 2, netcheck.Warn: 1}[f.Severity]
		if r > rank {
			rank, why = r, f.Title
		}
	}
	return rank, why
}

func methodOf(d infra.Device) string {
	switch {
	case d.Profile == "":
		return "LLDP only"
	case strings.Contains(strings.ToLower(d.Profile), "v2c"):
		return "SNMPv2c"
	}
	return "SNMP"
}

func (o *ovCtx) netdevSources(src overview.Sources) {
	a, k, p := src.Attention, src.KPI, src.Panel
	a["netdev.unreachable"] = func(env overview.Env) ([]overview.Item, error) {
		var out []overview.Item
		for _, d := range o.netdev(env).devs {
			if h, ok := o.s.Engine.InfraHealth(d.ID); ok && h.Unreachable() {
				out = append(out, overview.Item{Severity: "bad", Icon: "circle-x", Rank: 40,
					Text: fmt.Sprintf("%s does not answer since %s", nameOf(d), h.UnreachableSince.Local().Format("15:04")),
					Href: "#/live/netdev-device?id=" + d.ID})
			}
		}
		return out, nil
	}
	a["netdev.findings"] = func(env overview.Env) ([]overview.Item, error) {
		var out []overview.Item
		for _, f := range o.netdev(env).findings {
			if f.Intended != nil || f.Severity == netcheck.Info {
				continue
			}
			sev, rank := "warn", 20
			if f.Severity == netcheck.Error {
				sev, rank = "bad", 30
			}
			href := "#/live/netdev-device?id=" + f.Device + "&tab=configuration"
			if f.Device == "" {
				href = "#/live/netdev-devices"
			}
			out = append(out, overview.Item{Severity: sev, Icon: map[string]string{"bad": "circle-x", "warn": "triangle-alert"}[sev], Rank: rank, Text: f.Title, Href: href})
		}
		return out, nil
	}
	k["netdev.count"] = func(env overview.Env) (overview.KPIValue, error) {
		v := o.netdev(env)
		if len(v.devs) == 0 {
			return kv("0", "", "No device found yet; a discovery finds them"), nil
		}
		count := map[string]int{}
		for _, d := range v.devs {
			count[v.class[d.ID]]++
		}
		var parts []string
		for _, c := range []struct{ class, one, many string }{{"switch", "switch", "switches"}, {"access-point", "AP", "APs"}, {"router", "router", "routers"}, {"firewall", "firewall", "firewalls"}} {
			if n := count[c.class]; n > 0 {
				parts = append(parts, plural(n, c.one, c.many))
			}
		}
		return kv(strconv.Itoa(len(v.devs)), "", strings.Join(parts, " · ")), nil
	}
	k["netdev.reachable"] = func(env overview.Env) (overview.KPIValue, error) {
		v := o.netdev(env)
		var down []string
		for _, d := range v.devs {
			if h, ok := o.s.Engine.InfraHealth(d.ID); ok && h.Unreachable() {
				down = append(down, nameOf(d))
			}
		}
		val := kv(fmt.Sprintf("%d of %d", len(v.devs)-len(down), len(v.devs)), "", "all answer")
		if len(down) > 0 {
			val.Foot, val.Tone = strings.Join(down, ", "), "down"
		}
		return val, nil
	}
	k["netdev.firmware"] = func(env overview.Env) (overview.KPIValue, error) {
		v := o.netdev(env)
		if !o.hasBaselines() {
			return kv("–", "", "No firmware baseline yet: add one under Network devices, Firmware"), nil
		}
		behind, eos := map[string]bool{}, map[string]bool{}
		for _, f := range v.findings {
			switch f.Check {
			case netcheck.FirmwareBehind:
				behind[f.Device] = true
			case netcheck.FirmwareEndOfSupport:
				eos[f.Device] = true
			}
		}
		bad := map[string]bool{}
		for d := range behind {
			bad[d] = true
		}
		for d := range eos {
			bad[d] = true
		}
		val := kv(fmt.Sprintf("%d of %d", len(v.devs)-len(bad), len(v.devs)), "", fmt.Sprintf("%d behind · %d end of support", len(behind), len(eos)))
		if len(bad) > 0 {
			val.Tone = "down"
		}
		return val, nil
	}
	k["netdev.ports"] = func(env overview.Env) (overview.KPIValue, error) {
		v := o.netdev(env)
		used, total, errs := 0, 0, 0
		for _, d := range v.devs {
			for _, p := range d.Ports {
				if p.Position == nil {
					continue
				}
				total++
				if p.Oper == "up" {
					used++
				}
			}
		}
		for _, f := range v.findings {
			if f.Check == netcheck.ErrorsRising || f.Check == netcheck.HalfDuplex {
				errs++
			}
		}
		if total == 0 {
			return kv("–", "", "No port read yet"), nil
		}
		return kv(fmt.Sprintf("%d of %d", used, total), "", fmt.Sprintf("%d %% · %s", used*100/total, plural(errs, "port with errors", "ports with errors"))), nil
	}
	p["netdev.devices"] = func(env overview.Env) (overview.PanelAnswer, error) {
		v := o.netdev(env)
		type ranked struct {
			d    infra.Device
			r    int
			why  string
			name string
		}
		var rs []ranked
		for _, d := range v.devs {
			r, why := v.worst(o, d)
			rs = append(rs, ranked{d, r, why, nameOf(d)})
		}
		sort.SliceStable(rs, func(i, j int) bool {
			if rs[i].r != rs[j].r {
				return rs[i].r > rs[j].r
			}
			return rs[i].name < rs[j].name
		})
		var rows []map[string]any
		for _, x := range rs {
			up, n := 0, 0
			for _, p := range x.d.Ports {
				if p.Position != nil {
					n++
					if p.Oper == "up" {
						up++
					}
				}
			}
			ports := "–"
			if n > 0 {
				ports = fmt.Sprintf("%d of %d", up, n)
			}
			tone := map[int]string{3: "bad", 2: "bad", 1: "warn"}[x.r]
			model := strings.TrimSpace(strings.Join([]string{x.d.Chassis.Model, firmwareOf(x.d)}, " · "))
			rows = append(rows, row("#/live/netdev-device?id="+x.d.ID, tone, x.name, kindWords(v.class[x.d.ID]), strings.Trim(model, " ·"),
				firstNonEmptyStr(x.why, "–"), ports, methodOf(x.d)+" · "+agoWords(x.d.PolledAt)))
			if len(rows) == 8 {
				break
			}
		}
		return tablePanel([]string{"Device", "Kind", "Model · firmware", "Worst", "Ports", "Data"}, rows, "No network device found yet")
	}
	p["netdev.kinds"] = func(env overview.Env) (overview.PanelAnswer, error) {
		v := o.netdev(env)
		count := map[string]int{}
		for _, d := range v.devs {
			count[v.class[d.ID]]++
		}
		var rows []map[string]any
		for c, n := range count {
			rows = append(rows, map[string]any{"label": kindWords(c), "value": n, "href": "#/live/netdev-devices?kind=" + c})
		}
		return barsPanel(rows, "No network device found yet")
	}
	p["netdev.changes"] = func(env overview.Env) (overview.PanelAnswer, error) {
		ch, err := o.s.Engine.InfraChanges(env.Ctx, time.Now().Add(-24*time.Hour), "")
		if err != nil {
			return overview.PanelAnswer{}, err
		}
		var items []overview.Item
		for _, c := range ch {
			sev := "info"
			if c.Severity == "warning" {
				sev = "warn"
			}
			items = append(items, overview.Item{Severity: sev, Icon: "git-compare", Text: c.Name + " · " + c.Detail,
				Context: c.Time.Local().Format("15:04"), Href: "#/live/netdev-device?id=" + c.Device + "&tab=history"})
		}
		return listPanel(items, "Nothing changed on the devices since yesterday")
	}
	p["netdev.firmware_list"] = func(env overview.Env) (overview.PanelAnswer, error) {
		v := o.netdev(env)
		if !o.hasBaselines() {
			return emptyPanel("Testudo knows no current release by itself: add a baseline per vendor and model (Network devices, Firmware), and devices below it show here")
		}
		var items []overview.Item
		current := len(v.devs)
		for _, f := range v.findings {
			if f.Check != netcheck.FirmwareBehind && f.Check != netcheck.FirmwareEndOfSupport {
				continue
			}
			current--
			sev := "warn"
			if f.Check == netcheck.FirmwareEndOfSupport {
				sev = "bad"
			}
			items = append(items, overview.Item{Severity: sev, Icon: "refresh-cw", Text: f.Title, Context: f.Consequence,
				Href: "#/live/netdev-device?id=" + f.Device + "&tab=configuration"})
		}
		if len(v.devs) > 0 && len(items) > 0 && current > 0 {
			items = append(items, overview.Item{Severity: "ok", Icon: "circle-check", Text: plural(current, "device current", "devices current")})
		}
		if len(items) == 0 && len(v.devs) > 0 {
			return emptyPanel("Every device runs firmware at or above your baselines (Firmware baselines, under Network devices)")
		}
		return listPanel(items, "No network device found yet")
	}
}

// hasBaselines says whether the admin keeps any firmware baseline; without
// one nobody can say what is current.
func (o *ovCtx) hasBaselines() bool {
	cs := o.s.Engine.ConfigStore()
	return cs != nil && len(cs.Current().List(model.KindFirmwareBaseline)) > 0
}

func nameOf(d infra.Device) string { return firstNonEmptyStr(d.System.Name, d.Address, d.ID) }

func firmwareOf(d infra.Device) string {
	return firstNonEmptyStr(d.Chassis.Software, d.Chassis.Firmware)
}

func kindWords(c string) string {
	if w, ok := map[string]string{"switch": "Switch", "access-point": "Access point", "router": "Router", "firewall": "Firewall",
		"wireless-controller": "Wireless controller"}[c]; ok {
		return w
	}
	if c == "" {
		return "Unknown"
	}
	return strings.ToUpper(c[:1]) + strings.ReplaceAll(c[1:], "-", " ")
}

func agoWords(t time.Time) string {
	d := time.Since(t)
	switch {
	case t.IsZero():
		return "not read"
	case d < 2*time.Minute:
		return "just now"
	case d < 2*time.Hour:
		return strconv.Itoa(int(d.Minutes())) + " min ago"
	case d < 48*time.Hour:
		return strconv.Itoa(int(d.Hours())) + " h ago"
	}
	return strconv.Itoa(int(d.Hours()/24)) + " days ago"
}

func firstNonEmptyStr(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}
