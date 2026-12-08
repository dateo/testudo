package web

import (
	"encoding/json"
	"fmt"
	"github.com/dateo/testudo/internal/units"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/invsnap"
	"github.com/dateo/testudo/internal/localauth"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/overview"
)

// The area overviews' own sources: what no generic family answers. Data
// the node does not collect yet is said so ("notyet:<key>"), never filled
// with a figure.

// notYet are the sentences for figures not collected yet.
var notYet = map[string]string{
	"dns_stats":      "Resolver statistics (queries, cache, blocks) are not collected yet.",
	"lb_metrics":     "The proxy's request and error figures are not collected yet.",
	"nat_reach":      "Reachability checks of the published services are not built yet.",
	"guest_online":   "Guests online are not counted per portal yet.",
	"guest_bw":       "Bandwidth per guest network is not counted yet.",
	"categories":     "Blocked categories need a category list for the resolver.",
	"backlog":        "Delivery backlogs are not counted yet.",
	"intel_matches":  "Matches per list are not counted yet.",
	"setup_rate":     "The rate of new sessions is not counted yet.",
	"dhcp_pools":     "Pool use per scope is not worked out yet.",
	"denied_reasons": "Denials are not grouped by reason yet.",
	"top_domains":    "Queried domains are not counted yet.",
}

func kv(value, unit, foot string) overview.KPIValue {
	return overview.KPIValue{Value: value, Unit: unit, Foot: foot}
}

func emptyPanel(note string) (overview.PanelAnswer, error) {
	return overview.PanelAnswer{State: "empty", Note: note}, nil
}

func barsPanel(rows []map[string]any, empty string) (overview.PanelAnswer, error) {
	if len(rows) == 0 {
		return emptyPanel(empty)
	}
	sort.SliceStable(rows, func(i, j int) bool { return toF(rows[i]["value"]) > toF(rows[j]["value"]) })
	if len(rows) > 10 {
		rows = rows[:10]
	}
	return overview.PanelAnswer{Data: map[string]any{"rows": rows}}, nil
}

func toF(v any) float64 {
	switch x := v.(type) {
	case int:
		return float64(x)
	case uint64:
		return float64(x)
	case int64:
		return float64(x)
	case float64:
		return x
	}
	return 0
}

func tablePanel(cols []string, rows []map[string]any, empty string) (overview.PanelAnswer, error) {
	if len(rows) == 0 {
		return emptyPanel(empty)
	}
	return overview.PanelAnswer{Data: map[string]any{"columns": cols, "rows": rows}}, nil
}

func listPanel(items []overview.Item, empty string) (overview.PanelAnswer, error) {
	if len(items) == 0 {
		return emptyPanel(empty)
	}
	total := len(items)
	if len(items) > 4 {
		items = items[:4]
	}
	return overview.PanelAnswer{Data: map[string]any{"items": items, "total": total}}, nil
}

func row(href, tone string, cells ...string) map[string]any {
	return map[string]any{"href": href, "tone": tone, "cells": cells}
}

func (o *ovCtx) list(kind model.Kind) []model.Entity {
	if cs := o.s.Engine.ConfigStore(); cs != nil {
		return cs.Current().List(kind)
	}
	return nil
}

// areaSources are the named sources of the area overviews.
func (o *ovCtx) areaSources(src overview.Sources) {
	a, k, p := src.Attention, src.KPI, src.Panel
	for key, text := range notYet {
		t := text
		k["notyet:"+key] = func(overview.Env) (overview.KPIValue, error) { return kv("–", "", t), nil }
		p["notyet:"+key] = func(overview.Env) (overview.PanelAnswer, error) { return emptyPanel(t) }
	}

	// ---- Firewall ----
	a["firewall.not_applied"] = func(overview.Env) ([]overview.Item, error) {
		fp := o.snapshot().FirewallPolicy
		if fp != nil && fp.Error != "" {
			return []overview.Item{{Severity: "bad", Icon: "circle-x", Text: "The rules are not applied on this node", Href: "#/filter-rules", Rank: 60}}, nil
		}
		return nil, nil
	}
	a["firewall.unused"] = func(overview.Env) ([]overview.Item, error) {
		n := 0
		for _, r := range o.snapshot().ModelRules {
			if r.Enabled && r.Packets == 0 {
				n++
			}
		}
		if n == 0 {
			return nil, nil
		}
		return []overview.Item{{Severity: "info", Icon: "shield", Text: plural(n, "rule never matched", "rules never matched"), Href: "#/filter-rules", Rank: 5}}, nil
	}
	a["firewall.temporary"] = func(overview.Env) ([]overview.Item, error) {
		var out []overview.Item
		for _, e := range o.list(model.KindFilterRule) {
			r := e.(*model.FilterRule)
			if !r.Enabled || r.EndsAt == nil {
				continue
			}
			href := "#/filter-rules?open=" + r.ID
			switch left := time.Until(*r.EndsAt); {
			case left <= 0:
				out = append(out, overview.Item{Severity: "info", Icon: "clock", Text: "Temporary rule " + r.Name + " ended; delete or extend it", Href: href, Rank: 8})
			case left < 24*time.Hour:
				out = append(out, overview.Item{Severity: "warn", Icon: "clock", Text: "Temporary rule " + r.Name + " ends at " + r.EndsAt.Local().Format("15:04"), Href: href, Rank: 22})
			}
		}
		return out, nil
	}
	k["firewall.applied"] = func(overview.Env) (overview.KPIValue, error) {
		fp := o.snapshot().FirewallPolicy
		if fp == nil {
			return kv("–", "", "No firewall policy in the model"), nil
		}
		v := kv(strconv.Itoa(fp.RuleCount), "rules", "applied on this node")
		if fp.Error != "" || !fp.InSync {
			v.Foot, v.Tone = "not applied: the last applied rules stay active", "down"
		}
		return v, nil
	}
	k["firewall.hygiene"] = func(overview.Env) (overview.KPIValue, error) {
		n := len(o.hygiene())
		v := kv(strconv.Itoa(n), "", "rules worth a look")
		if n == 0 {
			v.Foot = "every rule matched and says what it is for"
		}
		return v, nil
	}
	p["firewall.top_rules"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, r := range o.snapshot().ModelRules {
			if r.Packets > 0 {
				rows = append(rows, map[string]any{"label": r.Name, "value": r.Packets, "href": "#/filter-rules?open=" + r.ID})
			}
		}
		return barsPanel(rows, "No rule has matched yet.")
	}
	p["firewall.hygiene_list"] = func(overview.Env) (overview.PanelAnswer, error) {
		return listPanel(o.hygiene(), "Every rule matched and says what it is for.")
	}
	k["firewall.blocked_share"] = func(env overview.Env) (overview.KPIValue, error) {
		ls := o.s.Engine.Logs()
		if ls == nil {
			return kv("–", "", "This node keeps no logs"), nil
		}
		top, err := ls.Top(env.Ctx, o.logQuery("traffic", "", env), "action", 10)
		if err != nil {
			return overview.KPIValue{}, err
		}
		var all, blocked int
		for _, c := range top {
			all += c.Count
			if c.Value == "drop" || c.Value == "reject" {
				blocked += c.Count
			}
		}
		if all == 0 {
			return kv("–", "", "No logged traffic in this range"), nil
		}
		return kv(strconv.FormatFloat(100*float64(blocked)/float64(all), 'f', 1, 64), "%", "of the logged connections"), nil
	}

	// ---- Traffic ----
	newDest := func(env overview.Env) []invsnap.Entry {
		c, _, err := o.changes(env)
		if err != nil {
			return nil
		}
		var out []invsnap.Entry
		for _, e := range c.New {
			if e.Kind == "country" || e.Kind == "network" {
				out = append(out, e)
			}
		}
		return out
	}
	a["traffic.new_destinations"] = func(env overview.Env) ([]overview.Item, error) {
		var out []overview.Item
		for _, e := range newDest(env) {
			out = append(out, overview.Item{Severity: "info", Icon: "globe", Text: "First " + strings.ToLower(e.Label[:1]) + e.Label[1:], Href: e.Href, Rank: 12})
		}
		return out, nil
	}
	k["traffic.new_dest"] = func(env overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(newDest(env))), "", "countries and networks new since your last visit"), nil
	}
	k["traffic.top_app"] = func(overview.Env) (overview.KPIValue, error) {
		ts := o.snapshot().TopServices
		if len(ts) == 0 {
			return kv("–", "", "No service counted yet"), nil
		}
		best := ts[0]
		for _, s := range ts {
			if s.Bytes > best.Bytes {
				best = s
			}
		}
		name := best.Service
		if name == "" {
			name = fmt.Sprintf("%s/%d", strings.ToUpper(best.Proto), best.Port)
		}
		return kv(name, "", fmt.Sprintf("%s in %d flows now", bytesWords(best.Bytes), best.Flows)), nil
	}
	p["traffic.talkers"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, h := range o.snapshot().TopHosts {
			label := h.DNS
			if label == "" {
				label = h.Host
			}
			rows = append(rows, map[string]any{"label": label, "value": h.Bytes, "href": "#/live/flows?q=" + h.Host})
		}
		return barsPanel(rows, "No traffic counted yet.")
	}
	p["traffic.services"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, s := range o.snapshot().TopServices {
			label := s.Service
			if label == "" {
				label = fmt.Sprintf("%d/%s", s.Port, strings.ToUpper(s.Proto))
			}
			rows = append(rows, map[string]any{"label": label, "value": s.Bytes, "href": "#/live/talkers"})
		}
		return barsPanel(rows, "No service counted yet.")
	}
	p["traffic.protocols"] = func(overview.Env) (overview.PanelAnswer, error) {
		by := map[string]uint64{}
		for _, f := range o.snapshot().Flows {
			by[strings.ToUpper(f.Proto)] += f.Bytes
		}
		var rows []map[string]any
		for k, v := range by {
			rows = append(rows, map[string]any{"label": k, "value": v, "href": "#/live/flows?q=proto%3A" + strings.ToLower(k)})
		}
		return barsPanel(rows, "No flows yet.")
	}

	// ---- Threat prevention ----
	a["threat.feeds_stale"] = func(overview.Env) ([]overview.Item, error) {
		var out []overview.Item
		for _, st := range o.intelStatuses() {
			if st.err != "" {
				out = append(out, overview.Item{Severity: "warn", Icon: "list-filter", Text: "List " + st.name + " failed to update", Href: "#/intel-sources", Rank: 25})
			}
		}
		return out, nil
	}
	k["threat.sig_age"] = func(overview.Env) (overview.KPIValue, error) {
		var newest time.Time
		for _, st := range o.intelStatuses() {
			if st.updated.After(newest) {
				newest = st.updated
			}
		}
		if newest.IsZero() {
			return kv("–", "", "No list updated yet"), nil
		}
		age := time.Since(newest)
		v := kv(roundDur(age), "", "since the newest list update")
		if age > 48*time.Hour {
			v.Tone = "down"
		}
		return v, nil
	}

	// ---- Interfaces ----
	a["ifaces.down"] = func(overview.Env) ([]overview.Item, error) {
		var out []overview.Item
		for _, i := range o.snapshot().Ifaces {
			if counted(i.Name) && !i.Up {
				out = append(out, overview.Item{Severity: "bad", Icon: "ethernet-port", Text: i.Name + " is down", Href: "#/interfaces", Rank: 45})
			}
		}
		return out, nil
	}
	k["ifaces.up"] = func(overview.Env) (overview.KPIValue, error) {
		up, n := 0, 0
		for _, i := range o.snapshot().Ifaces {
			if counted(i.Name) {
				n++
				if i.Up && i.Running {
					up++
				}
			}
		}
		v := kv(fmt.Sprintf("%d of %d", up, n), "up", "links with carrier")
		if up < n {
			v.Tone = "down"
		}
		return v, nil
	}
	k["ifaces.utilisation"] = func(overview.Env) (overview.KPIValue, error) {
		speed := map[string]int64{}
		for _, i := range o.snapshot().Ifaces {
			speed[i.Name] = i.SpeedMbps
		}
		best, name := 0.0, ""
		for _, b := range o.snapshot().Bandwidth {
			if sp := speed[b.Iface]; sp > 0 && counted(b.Iface) {
				u := 100 * 8 * max(b.CurrentRx, b.CurrentTx) / (float64(sp) * 1e6)
				if u >= best {
					best, name = u, b.Iface
				}
			}
		}
		if name == "" {
			return kv("–", "", "No link reports its speed"), nil
		}
		v := kv(strconv.FormatFloat(best, 'f', 1, 64), "%", "the busiest link, "+name)
		if best > 80 {
			v.Tone = "down"
		}
		return v, nil
	}
	k["ifaces.errors"] = func(overview.Env) (overview.KPIValue, error) {
		var n uint64
		for _, i := range o.snapshot().Ifaces {
			if counted(i.Name) {
				n += i.RxErrors + i.TxErrors
			}
		}
		v := kv(thousands(int64(n)), "", "errors since the links came up")
		if n > 0 {
			v.Tone = "down"
		}
		return v, nil
	}
	p["ifaces.ports"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, i := range o.snapshot().Ifaces {
			if !counted(i.Name) {
				continue
			}
			state, tone := "Up", "ok"
			if !i.Up || !i.Running {
				state, tone = "Down", "bad"
			}
			speed := "–"
			if i.SpeedMbps > 0 {
				speed = fmt.Sprintf("%d Mbit/s", i.SpeedMbps)
			}
			rows = append(rows, row("#/interfaces?q="+i.Name, tone, i.Name, state, speed, strings.Join(i.Addrs, ", "), thousands(int64(i.RxErrors+i.TxErrors))))
		}
		return tablePanel([]string{"Interface", "State", "Speed", "Addresses", "Errors"}, rows, "No interface found.")
	}
	p["ifaces.error_bars"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, i := range o.snapshot().Ifaces {
			if counted(i.Name) && i.RxErrors+i.TxErrors > 0 {
				rows = append(rows, map[string]any{"label": i.Name, "value": i.RxErrors + i.TxErrors, "href": "#/interfaces?q=" + i.Name})
			}
		}
		return barsPanel(rows, "No link has counted an error.")
	}

	// ---- VPN ----
	a["vpn.stale_peers"] = func(overview.Env) ([]overview.Item, error) {
		n := 0
		for _, d := range o.snapshot().WireGuard {
			for _, pr := range d.Peers {
				if !pr.ConfiguredOnly && (pr.Severity == "ERROR" || pr.Severity == "CRITICAL") {
					n++
				}
			}
		}
		if n == 0 {
			return nil, nil
		}
		return []overview.Item{{Severity: "warn", Icon: "lock-keyhole", Text: plural(n, "peer without a recent handshake", "peers without a recent handshake"), Href: "#/wg-peers", Rank: 30}}, nil
	}
	k["vpn.tunnels"] = func(overview.Env) (overview.KPIValue, error) {
		sn := o.snapshot()
		n := len(sn.WireGuard) + len(sn.IPsec)
		down := len(o.tunnelsDown())
		if n == 0 {
			return kv("0", "", "No tunnel configured"), nil
		}
		v := kv(fmt.Sprintf("%d of %d", n-down, n), "up", "WireGuard and IPsec")
		if down > 0 {
			v.Tone = "down"
		}
		return v, nil
	}
	k["vpn.peers_online"] = func(overview.Env) (overview.KPIValue, error) {
		on, n := 0, 0
		for _, d := range o.snapshot().WireGuard {
			for _, pr := range d.Peers {
				if pr.ConfiguredOnly {
					continue
				}
				n++
				if pr.HandshakeAgeS > 0 && pr.HandshakeAgeS < 180 {
					on++
				}
			}
		}
		return kv(fmt.Sprintf("%d of %d", on, n), "", "peers with a handshake in the last 3 minutes"), nil
	}
	k["vpn.throughput"] = func(overview.Env) (overview.KPIValue, error) {
		var v float64
		for _, b := range o.snapshot().Bandwidth {
			if strings.HasPrefix(b.Iface, "wg") {
				v += (b.CurrentRx + b.CurrentTx) * 8
			}
		}
		val, unit := bits(v)
		return kv(val, unit, "through the WireGuard tunnels now"), nil
	}
	k["vpn.stale"] = func(overview.Env) (overview.KPIValue, error) {
		n := 0
		for _, d := range o.snapshot().WireGuard {
			for _, pr := range d.Peers {
				if !pr.ConfiguredOnly && pr.Severity != "" && pr.Severity != "OK" && pr.Severity != "INFO" {
					n++
				}
			}
		}
		v := kv(strconv.Itoa(n), "", "peers whose handshake is stale or never came")
		if n > 0 {
			v.Tone = "down"
		}
		return v, nil
	}
	p["vpn.tunnel_table"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, d := range o.snapshot().WireGuard {
			state, tone := "Up", "ok"
			if !d.Up {
				state, tone = "Down", "bad"
			}
			name := d.Label
			if name == "" {
				name = d.Name
			}
			rows = append(rows, row("#/wg-tunnels", tone, name, "WireGuard", state, strconv.Itoa(len(d.Peers))+" peers", bytesWords(d.RxBytes+d.TxBytes)))
		}
		for _, sa := range o.snapshot().IPsec {
			state, tone := "Up", "ok"
			if sa.State != "ESTABLISHED" {
				state, tone = "Down", "bad"
			}
			rows = append(rows, row("#/ipsec-tunnels", tone, sa.Name, "IPsec", state, sa.Remote, bytesWords(sa.BytesIn+sa.BytesOut)))
		}
		return tablePanel([]string{"Tunnel", "Kind", "State", "Peers / far end", "Carried"}, rows, "No tunnel configured.")
	}
	p["vpn.peer_list"] = func(overview.Env) (overview.PanelAnswer, error) {
		var items []overview.Item
		for _, d := range o.snapshot().WireGuard {
			for _, pr := range d.Peers {
				if pr.ConfiguredOnly {
					continue
				}
				name := pr.Name
				if name == "" {
					name = pr.Short
				}
				sev := "ok"
				if pr.Severity == "ERROR" || pr.Severity == "CRITICAL" {
					sev = "bad"
				} else if pr.Severity == "WARN" {
					sev = "warn"
				}
				items = append(items, overview.Item{Severity: sev, Icon: "users", Text: name, Context: "Handshake " + pr.Handshake + " · " + d.Name, Href: "#/wg-peers"})
			}
		}
		return listPanel(items, "No remote peer connected.")
	}
	p["vpn.throughput_series"] = func(env overview.Env) (overview.PanelAnswer, error) {
		db := o.s.Engine.SeriesStore()
		if db == nil {
			return emptyPanel("This node keeps no history.")
		}
		var lines []map[string]any
		for _, name := range []string{"throughput_rx", "throughput_tx"} {
			ls, _, err := db.Query(name, nil, env.From, env.To, 0)
			if err != nil {
				return overview.PanelAnswer{}, err
			}
			for _, l := range metricLines(ls, 0) {
				if !strings.HasPrefix(l.Labels["iface"], "wg") {
					continue
				}
				pts := make([][2]float64, 0, len(l.Points))
				for _, pt := range l.Points {
					pts = append(pts, [2]float64{pt[0], pt[1]})
				}
				dir := "received"
				if name == "throughput_tx" {
					dir = "sent"
				}
				lines = append(lines, map[string]any{"label": l.Labels["iface"] + " " + dir, "points": pts})
			}
		}
		if len(lines) == 0 {
			return emptyPanel("No tunnel carried traffic in this range.")
		}
		return overview.PanelAnswer{Data: map[string]any{"lines": lines}}, nil
	}

	// ---- Devices ----
	devChanges := func(env overview.Env, gone bool) []invsnap.Entry {
		c, _, err := o.changes(env)
		if err != nil {
			return nil
		}
		l := c.New
		if gone {
			l = c.Gone
		}
		var out []invsnap.Entry
		for _, e := range l {
			if e.Kind == "device" {
				out = append(out, e)
			}
		}
		return out
	}
	hostAddrs := func() map[string]bool {
		out := map[string]bool{}
		for _, e := range o.list(model.KindHost) {
			for _, ad := range e.(*model.Host).Addresses {
				out[ad] = true
			}
		}
		return out
	}
	k["devices.count"] = func(overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(o.snapshot().Devices)), "", "seen on the networks"), nil
	}
	k["devices.new_count"] = func(env overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(devChanges(env, false))), "", "new since your last visit"), nil
	}
	k["devices.gone_count"] = func(env overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(devChanges(env, true))), "", "not seen since your last visit"), nil
	}
	k["devices.managed"] = func(overview.Env) (overview.KPIValue, error) {
		hosts := hostAddrs()
		n, m := len(o.snapshot().Devices), 0
		for _, d := range o.snapshot().Devices {
			if hosts[d.IP] {
				m++
			}
		}
		return kv(fmt.Sprintf("%d of %d", m, n), "", "devices that are a host object"), nil
	}
	p["devices.newgone"] = func(env overview.Env) (overview.PanelAnswer, error) {
		var items []overview.Item
		for _, e := range devChanges(env, false) {
			items = append(items, entryItem(e, false))
		}
		for _, e := range devChanges(env, true) {
			items = append(items, entryItem(e, true))
		}
		return listPanel(items, "No device came or went since your last visit.")
	}
	p["devices.by_type"] = func(overview.Env) (overview.PanelAnswer, error) {
		by := map[string]int{}
		for _, d := range o.snapshot().Devices {
			t := d.DeviceType
			if t == "" {
				t = "Not classified"
			}
			by[t]++
		}
		var rows []map[string]any
		for t, n := range by {
			rows = append(rows, map[string]any{"label": t, "value": n, "href": "#/live/devices"})
		}
		return barsPanel(rows, "No device seen yet.")
	}
	p["devices.by_iface"] = func(overview.Env) (overview.PanelAnswer, error) {
		by := map[string]int{}
		for _, d := range o.snapshot().Devices {
			by[d.Iface]++
		}
		var rows []map[string]any
		for t, n := range by {
			if t == "" {
				t = "Unknown segment"
			}
			rows = append(rows, map[string]any{"label": t, "value": n, "href": "#/live/devices?q=" + t})
		}
		return barsPanel(rows, "No device seen yet.")
	}

	// ---- Logs ----
	stats := func() (bytes int64, days int, dropped uint64, written uint64) {
		if ls := o.s.Engine.Logs(); ls != nil {
			for _, s := range ls.Stats() {
				bytes += s.Bytes
				days = max(days, s.Days)
				dropped += s.Dropped
				written += s.Written
			}
		}
		return
	}
	a["logs.dropped"] = func(overview.Env) ([]overview.Item, error) {
		if _, _, dropped, _ := stats(); dropped > 0 {
			return []overview.Item{{Severity: "warn", Icon: "logs", Text: thousands(int64(dropped)) + " records dropped: the log store could not keep up", Href: "#/live/logs", Rank: 30}}, nil
		}
		return nil, nil
	}
	a["logs.exports_failing"] = func(overview.Env) ([]overview.Item, error) {
		var out []overview.Item
		for _, e := range o.snapshot().LogExports {
			if e.LastError != "" {
				out = append(out, overview.Item{Severity: "warn", Icon: "logs", Text: "Export to " + e.Name + " fails", Href: "#/log-exports", Rank: 28})
			}
		}
		return out, nil
	}
	k["logs.rate"] = func(env overview.Env) (overview.KPIValue, error) {
		ls := o.s.Engine.Logs()
		if ls == nil {
			return kv("–", "", "This node keeps no logs"), nil
		}
		n := 0
		for _, cat := range []string{"traffic", "threat", "alert", "system", "audit"} {
			h, err := ls.Histogram(env.Ctx, o.logQuery(cat, "", env), env.To.Sub(env.From)+time.Minute, "")
			if err != nil {
				continue
			}
			for _, b := range h {
				for _, c := range b.Counts {
					n += c
				}
			}
		}
		return kv(strconv.FormatFloat(float64(n)/env.To.Sub(env.From).Seconds(), 'f', 2, 64), "/s", "records, average of the range"), nil
	}
	k["logs.storage"] = func(overview.Env) (overview.KPIValue, error) {
		b, _, _, _ := stats()
		return kv(bytesWords(uint64(b)), "", "on disk, all categories"), nil
	}
	k["logs.retention"] = func(overview.Env) (overview.KPIValue, error) {
		_, d, _, _ := stats()
		return kv(strconv.Itoa(d), "days", "the oldest category reaches back"), nil
	}
	k["logs.exports"] = func(overview.Env) (overview.KPIValue, error) {
		ex := o.snapshot().LogExports
		ok := 0
		for _, e := range ex {
			if e.LastError == "" {
				ok++
			}
		}
		if len(ex) == 0 {
			return kv("None", "", "No export to a SIEM configured"), nil
		}
		v := kv(fmt.Sprintf("%d of %d", ok, len(ex)), "", "exports delivering")
		if ok < len(ex) {
			v.Tone = "down"
		}
		return v, nil
	}
	p["logs.export_table"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, e := range o.snapshot().LogExports {
			state, tone := "Delivering", "ok"
			if e.LastError != "" {
				state, tone = "Failing: "+e.LastError, "bad"
			}
			rows = append(rows, row("#/log-exports", tone, e.Name, state))
		}
		return tablePanel([]string{"Export", "State"}, rows, "No export to a SIEM configured.")
	}

	// ---- Routing ----
	a["routing.gateways_down"] = func(overview.Env) ([]overview.Item, error) {
		var out []overview.Item
		for _, s := range o.s.Engine.Metrics() {
			if s.Name == "testudo_gateway_up" && s.Value == 0 {
				out = append(out, overview.Item{Severity: "bad", Icon: "route", Text: "Gateway " + s.Labels["gateway"] + " does not answer", Href: "#/gateways", Rank: 46})
			}
		}
		return out, nil
	}
	k["routing.gateways"] = func(overview.Env) (overview.KPIValue, error) {
		up, n := 0, 0
		for _, s := range o.s.Engine.Metrics() {
			if s.Name == "testudo_gateway_up" {
				n++
				if s.Value == 1 {
					up++
				}
			}
		}
		if n == 0 {
			return kv("None", "", "No monitored gateway"), nil
		}
		v := kv(fmt.Sprintf("%d of %d", up, n), "", "gateways answering")
		if up < n {
			v.Tone = "down"
		}
		return v, nil
	}
	k["routing.neighbours"] = func(overview.Env) (overview.KPIValue, error) {
		ok, n := 0, 0
		for _, nb := range o.snapshot().Neighbours {
			n++
			if nb.State == "REACHABLE" || nb.State == "STALE" || nb.State == "PERMANENT" || nb.State == "DELAY" {
				ok++
			}
		}
		return kv(fmt.Sprintf("%d of %d", ok, n), "", "neighbours reachable"), nil
	}
	k["routing.routes"] = func(overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(o.snapshot().Routes)), "", "routes in the main table"), nil
	}
	p["routing.neighbour_list"] = func(overview.Env) (overview.PanelAnswer, error) {
		var items []overview.Item
		for _, nb := range o.snapshot().Neighbours {
			if !nb.Router {
				continue
			}
			sev := "ok"
			if nb.State == "FAILED" || nb.State == "INCOMPLETE" {
				sev = "bad"
			}
			items = append(items, overview.Item{Severity: sev, Icon: "router", Text: nb.IP, Context: strings.ToLower(nb.State) + " · " + nb.Dev, Href: "#/live/neighbours"})
		}
		return listPanel(items, "No router among the neighbours.")
	}

	// ---- DHCP ----
	k["dhcp.conflicts"] = func(overview.Env) (overview.KPIValue, error) {
		n := len(o.snapshot().Conflicts)
		v := kv(strconv.Itoa(n), "", "addresses answered by two devices")
		if n > 0 {
			v.Tone = "down"
		}
		return v, nil
	}

	// ---- DNS ----
	k["dns.latency"] = func(overview.Env) (overview.KPIValue, error) {
		var sum, n float64
		for _, d := range o.snapshot().DNS {
			if d.AvgUs > 0 {
				sum += float64(d.AvgUs) / 1000
				n++
			}
		}
		if n == 0 {
			return kv("–", "", "No DNS probe has answered yet"), nil
		}
		return kv(strconv.FormatFloat(sum/n, 'f', 1, 64), "ms", "average answer of the probed names"), nil
	}
	p["dns.upstreams"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, d := range o.snapshot().DNS {
			rows = append(rows, map[string]any{"label": d.Name, "value": float64(d.AvgUs) / 1000, "href": "#/live/probes"})
		}
		return barsPanel(rows, "No DNS probe yet.")
	}

	// ---- NAT ----
	k["nat.hits"] = func(overview.Env) (overview.KPIValue, error) {
		var n uint64
		for _, r := range o.snapshot().ModelNAT {
			n += r.Packets
		}
		return kv(thousands(int64(n)), "", "packets the NAT rules matched"), nil
	}
	p["nat.forwards"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, r := range o.snapshot().ModelNAT {
			tone := "ok"
			if r.Enabled && r.Packets == 0 {
				tone = "warn"
			}
			rows = append(rows, row("#/nat-rules?open="+r.ID, tone, r.Name, r.Match, thousands(int64(r.Packets))))
		}
		return tablePanel([]string{"Rule", "Match", "Packets"}, rows, "No NAT rule on this node.")
	}
	p["nat.hits_bars"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, r := range o.snapshot().ModelNAT {
			rows = append(rows, map[string]any{"label": r.Name, "value": r.Packets, "href": "#/nat-rules?open=" + r.ID})
		}
		return barsPanel(rows, "No NAT rule on this node.")
	}

	// ---- Hosts ----
	seenIPs := func() map[string]bool {
		out := map[string]bool{}
		for _, d := range o.snapshot().Devices {
			out[d.IP] = true
		}
		return out
	}
	used := o.usedIDs()
	k["hosts.managed"] = func(overview.Env) (overview.KPIValue, error) {
		seen := seenIPs()
		hs := o.list(model.KindHost)
		m := 0
		for _, e := range hs {
			for _, ad := range e.(*model.Host).Addresses {
				if seen[ad] {
					m++
					break
				}
			}
		}
		return kv(fmt.Sprintf("%d of %d", m, len(hs)), "", "hosts seen on the network now"), nil
	}
	drift := func() []overview.Item {
		seen := seenIPs()
		var out []overview.Item
		for _, e := range o.list(model.KindHost) {
			h := e.(*model.Host)
			if len(h.Addresses) == 0 {
				continue
			}
			found := false
			for _, ad := range h.Addresses {
				if seen[ad] || strings.Contains(ad, "/") {
					found = true
				}
			}
			if !found {
				out = append(out, overview.Item{Severity: "warn", Icon: "server", Text: "Host " + h.Name + " is not seen at " + strings.Join(h.Addresses, ", "),
					Context: "Its address may have changed", Href: "#/hosts?open=" + h.ID, Action: &overview.Link{Label: "Open the host", Href: "#/hosts?open=" + h.ID}})
			}
		}
		return out
	}
	k["hosts.drift"] = func(overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(drift())), "", "hosts not seen at their address"), nil
	}
	p["hosts.drift_list"] = func(overview.Env) (overview.PanelAnswer, error) {
		return listPanel(drift(), "Every host is seen at its address.")
	}
	unused := func(kind model.Kind, href string) []overview.Item {
		var out []overview.Item
		for _, e := range o.list(kind) {
			m := e.GetMeta()
			if !used[m.ID] {
				out = append(out, overview.Item{Severity: "info", Icon: "trash-2", Text: m.Name + " is used nowhere", Href: href + "?open=" + m.ID})
			}
		}
		return out
	}
	k["hosts.unused"] = func(overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(unused(model.KindHost, "#/hosts"))+len(unused(model.KindHostGroup, "#/host-groups"))), "", "hosts and groups no rule or group uses"), nil
	}
	p["hosts.unused_list"] = func(overview.Env) (overview.PanelAnswer, error) {
		return listPanel(append(unused(model.KindHost, "#/hosts"), unused(model.KindHostGroup, "#/host-groups")...), "Every host and group is used.")
	}

	// ---- Services ----
	defined := func() map[string]bool {
		out := map[string]bool{}
		for _, e := range o.list(model.KindService) {
			s := e.(*model.Service)
			out[strings.ToLower(s.Name)] = true
			for _, pt := range s.Ports {
				out[pt] = true
			}
		}
		return out
	}
	undefinedServices := func() []overview.Item {
		def := defined()
		var out []overview.Item
		for _, s := range o.snapshot().TopServices {
			key := strconv.Itoa(int(s.Port))
			if def[strings.ToLower(s.Service)] || def[key] || s.Port == 0 {
				continue
			}
			label := s.Service
			if label == "" {
				label = fmt.Sprintf("%d/%s", s.Port, strings.ToUpper(s.Proto))
			}
			out = append(out, overview.Item{Severity: "info", Icon: "plug", Text: label + " is seen in traffic and not defined",
				Context: fmt.Sprintf("%s in %d flows", bytesWords(s.Bytes), s.Flows), Href: "#/services", Action: &overview.Link{Label: "Add service", Href: "#/services?new=1"}})
		}
		return out
	}
	k["services.undefined"] = func(overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(undefinedServices())), "", "seen in traffic, not defined"), nil
	}
	k["services.unused"] = func(overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(unused(model.KindService, "#/services"))), "", "services no rule uses"), nil
	}
	k["services.custom"] = func(overview.Env) (overview.KPIValue, error) {
		n := 0
		for _, e := range o.list(model.KindService) {
			if e.GetMeta().Labels["template"] == "" {
				n++
			}
		}
		return kv(strconv.Itoa(n), "", "made here, not from a template"), nil
	}
	p["services.undefined_list"] = func(overview.Env) (overview.PanelAnswer, error) {
		return listPanel(undefinedServices(), "Every service seen in traffic is defined.")
	}

	// ---- Dynamic lists ----
	k["lists.healthy"] = func(overview.Env) (overview.KPIValue, error) {
		st := o.intelStatuses()
		ok := 0
		for _, s := range st {
			if s.err == "" {
				ok++
			}
		}
		v := kv(fmt.Sprintf("%d of %d", ok, len(st)), "", "lists updating")
		if ok < len(st) {
			v.Tone = "down"
		}
		return v, nil
	}
	k["lists.records"] = func(overview.Env) (overview.KPIValue, error) {
		var n int
		for _, s := range o.intelStatuses() {
			n += s.records
		}
		return kv(thousands(int64(n)), "", "addresses and networks in all lists"), nil
	}
	p["lists.health_table"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, s := range o.intelStatuses() {
			state, tone := "Updated "+roundDur(time.Since(s.updated))+" ago", "ok"
			if s.updated.IsZero() {
				state, tone = "Not fetched yet", "warn"
			}
			if s.err != "" {
				state, tone = "Failed: "+s.err, "bad"
			}
			rows = append(rows, row("#/intel-sources?open="+s.id, tone, s.name, state, thousands(int64(s.records))))
		}
		return tablePanel([]string{"List", "State", "Records"}, rows, "No list configured.")
	}

	// ---- Sessions ----
	p["sessions.by_proto"] = func(overview.Env) (overview.PanelAnswer, error) {
		by := map[string]int{}
		for _, f := range o.snapshot().Flows {
			by[strings.ToUpper(f.Proto)]++
		}
		var rows []map[string]any
		for k, v := range by {
			rows = append(rows, map[string]any{"label": k, "value": v, "href": "#/live/sessions"})
		}
		return barsPanel(rows, "No session seen yet.")
	}
	p["sessions.biggest"] = func(overview.Env) (overview.PanelAnswer, error) {
		fl := append([]flowView(nil), o.snapshot().Flows...)
		sort.Slice(fl, func(i, j int) bool { return fl[i].Bytes > fl[j].Bytes })
		var rows []map[string]any
		for i, f := range fl {
			if i == 10 {
				break
			}
			rows = append(rows, row("#/live/flows?q="+f.B, "", f.A, f.B, strings.ToUpper(f.Proto), f.Service, bytesWords(f.Bytes)))
		}
		return tablePanel([]string{"From", "To", "Protocol", "Service", "Carried"}, rows, "No session seen yet.")
	}

	// ---- Load balancing ----
	upOfMetric := func(name, noun string) overview.KPIValue {
		up, n := 0, 0
		for _, s := range o.s.Engine.Metrics() {
			if s.Name == name {
				n++
				if s.Value == 1 {
					up++
				}
			}
		}
		if n == 0 {
			return kv("None", "", "No "+noun+" configured")
		}
		v := kv(fmt.Sprintf("%d of %d", up, n), "", noun+" up")
		if up < n {
			v.Tone = "down"
		}
		return v
	}
	k["lb.services"] = func(overview.Env) (overview.KPIValue, error) {
		return upOfMetric("testudo_service_up", "services"), nil
	}
	k["lb.backends"] = func(overview.Env) (overview.KPIValue, error) {
		return upOfMetric("testudo_lb_backend_up", "backends"), nil
	}

	// ---- Users ----
	users := func() (all, admins, noMFA []*model.User) {
		cs := o.s.Engine.ConfigStore()
		if cs == nil {
			return
		}
		sec := o.s.Engine.LocalSecrets()
		adminRole := map[string]bool{}
		for _, e := range o.list(model.KindRole) {
			r := e.(*model.Role)
			for _, p := range r.Permissions {
				if p == "*:write" {
					adminRole[r.ID] = true
				}
			}
		}
		for _, e := range o.list(model.KindUser) {
			u := e.(*model.User)
			all = append(all, u)
			isAdmin := false
			for _, r := range u.Roles {
				if adminRole[r.ID] {
					isAdmin = true
				}
			}
			if isAdmin {
				admins = append(admins, u)
				if sec != nil && !localauth.MFAEnrolled(sec, u.ID) {
					noMFA = append(noMFA, u)
				}
			}
		}
		return
	}
	k["users.mfa"] = func(overview.Env) (overview.KPIValue, error) {
		all, _, _ := users()
		sec := o.s.Engine.LocalSecrets()
		if len(all) == 0 || sec == nil {
			return kv("–", "", "No local user"), nil
		}
		n := 0
		for _, u := range all {
			if localauth.MFAEnrolled(sec, u.ID) {
				n++
			}
		}
		v := kv(fmt.Sprintf("%d of %d", n, len(all)), "", "users with a second factor")
		if n < len(all) {
			v.Tone = "down"
		}
		return v, nil
	}
	k["users.admins"] = func(overview.Env) (overview.KPIValue, error) {
		_, ad, no := users()
		v := kv(strconv.Itoa(len(ad)), "", plural(len(no), "without a second factor", "without a second factor"))
		if len(no) > 0 {
			v.Tone = "down"
		}
		return v, nil
	}
	p["users.no_mfa"] = func(overview.Env) (overview.PanelAnswer, error) {
		_, _, no := users()
		var items []overview.Item
		for _, u := range no {
			items = append(items, overview.Item{Severity: "warn", Icon: "user", Text: u.Name + " administers without a second factor",
				Href: "#/users?open=" + u.ID, Action: &overview.Link{Label: "Open the user", Href: "#/users?open=" + u.ID}})
		}
		return listPanel(items, "Every administrator has a second factor.")
	}

	// ---- Health ----
	k["health.services"] = func(overview.Env) (overview.KPIValue, error) {
		ok, n := 0, 0
		for _, s := range o.snapshot().Subsystems {
			n++
			if s.State == "ok" {
				ok++
			}
		}
		v := kv(fmt.Sprintf("%d of %d", ok, n), "", "subsystems working")
		if ok < n {
			v.Tone = "down"
		}
		return v, nil
	}
	p["health.subsystems"] = func(overview.Env) (overview.PanelAnswer, error) {
		var items []overview.Item
		for _, s := range o.snapshot().Subsystems {
			if s.State == "ok" {
				continue
			}
			items = append(items, overview.Item{Severity: "warn", Icon: "heart-pulse", Text: s.Name + " is " + s.State, Context: s.LastErr, Href: "#/live/health"})
		}
		return listPanel(items, "Every subsystem works.")
	}
	p["health.resources"] = func(env overview.Env) (overview.PanelAnswer, error) {
		db := o.s.Engine.SeriesStore()
		if db == nil {
			return emptyPanel("This node keeps no history.")
		}
		var lines []map[string]any
		for _, m := range []struct{ name, label string }{{"host_cpu_pct", "CPU"}, {"host_mem_pct", "memory"}, {"host_disk_pct", "disk"}} {
			ls, _, err := db.Query(m.name, nil, env.From, env.To, 0)
			if err != nil || len(ls) == 0 {
				continue
			}
			pts := make([][2]float64, 0, len(ls[0].Points))
			for _, pt := range ls[0].Points {
				pts = append(pts, [2]float64{float64(pt.T.UnixMilli()), pt.Avg})
			}
			lines = append(lines, map[string]any{"label": m.label, "points": pts})
		}
		if len(lines) == 0 {
			return emptyPanel("Nothing recorded yet.")
		}
		return overview.PanelAnswer{Data: map[string]any{"lines": lines}}, nil
	}

	// ---- Certificates & credentials ----
	certs := func() []overview.Item {
		names := map[string]string{}
		for _, e := range o.list(model.KindCertificate) {
			m := e.GetMeta()
			names[m.ID] = m.Name
		}
		var out []overview.Item
		if cr, ok := o.s.Engine.ConfigRuntime()["certificates"].(map[string]any); ok {
			for id, c := range cr {
				m, _ := c.(map[string]any)
				days, ok := m["days_left"].(int)
				it := overview.Item{Text: "Certificate " + names[id], Href: "#/certificates?open=" + id}
				switch {
				case !ok:
					it.Severity, it.Context, it.Rank = "bad", "cannot be read", 1000
				case days < 0:
					it.Severity, it.Context, it.Rank = "bad", "expired", 999
				default:
					it.Severity, it.Context, it.Rank = "ok", "expires in "+plural(days, "day", "days"), 500-days
					if days <= 30 {
						it.Severity = "warn"
					}
				}
				out = append(out, it)
			}
		}
		sort.SliceStable(out, func(i, j int) bool { return out[i].Rank > out[j].Rank })
		return out
	}
	k["certs.expiring"] = func(overview.Env) (overview.KPIValue, error) {
		n := 0
		for _, c := range certs() {
			if c.Severity != "ok" {
				n++
			}
		}
		v := kv(strconv.Itoa(n), "", "expire within 30 days or have")
		if n > 0 {
			v.Tone = "down"
		}
		return v, nil
	}
	p["certs.calendar"] = func(overview.Env) (overview.PanelAnswer, error) {
		var rows []map[string]any
		for _, c := range certs() {
			rows = append(rows, row(c.Href, map[string]string{"ok": "ok", "warn": "warn", "bad": "bad"}[c.Severity], strings.TrimPrefix(c.Text, "Certificate "), c.Context))
		}
		return tablePanel([]string{"Certificate", "Expiry"}, rows, "No certificate in the model.")
	}
	credFailing := func() []overview.Item {
		var out []overview.Item
		cr, _ := o.s.Engine.ConfigRuntime()["credentials"].(map[string]any)
		names := map[string]string{}
		for _, e := range o.list(model.KindCredential) {
			m := e.GetMeta()
			names[m.ID] = m.Name
		}
		for id, c := range cr {
			m, _ := c.(map[string]any)
			if e, _ := m["error"].(string); e != "" {
				out = append(out, overview.Item{Severity: "bad", Icon: "key-round", Text: "Credential " + names[id] + " fails", Context: e, Href: "#/credentials?open=" + id})
			}
		}
		return out
	}
	k["certs.cred_failing"] = func(overview.Env) (overview.KPIValue, error) {
		n := len(credFailing())
		v := kv(strconv.Itoa(n), "", "credentials whose last use failed")
		if n > 0 {
			v.Tone = "down"
		}
		return v, nil
	}
	p["certs.failed"] = func(overview.Env) (overview.PanelAnswer, error) {
		var items []overview.Item
		for _, c := range certs() {
			if c.Severity == "bad" {
				items = append(items, c)
			}
		}
		return listPanel(append(items, credFailing()...), "No certificate or credential fails.")
	}

	// ---- Integrations ----
	integrations := func() []map[string]any {
		var rows []map[string]any
		for _, e := range o.snapshot().LogExports {
			tone, st := "ok", "Delivering"
			if e.LastError != "" {
				tone, st = "bad", "Failing: "+e.LastError
			}
			rows = append(rows, row("#/log-exports", tone, e.Name, "Log export", st))
		}
		if ip := o.snapshot().IPFIX; ip.Enabled {
			tone, st := "ok", "Sending"
			if ip.LastErr != "" {
				tone, st = "bad", "Failing: "+ip.LastErr
			}
			rows = append(rows, row("#/node-settings", tone, ip.Endpoint, "IPFIX flow export", st))
		}
		return rows
	}
	k["integ.count"] = func(overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(integrations())), "", "exports and connections"), nil
	}
	k["integ.healthy"] = func(overview.Env) (overview.KPIValue, error) {
		rows := integrations()
		ok := 0
		for _, r := range rows {
			if r["tone"] == "ok" {
				ok++
			}
		}
		v := kv(fmt.Sprintf("%d of %d", ok, len(rows)), "", "delivering")
		if ok < len(rows) {
			v.Tone = "down"
		}
		return v, nil
	}
	p["integ.table"] = func(overview.Env) (overview.PanelAnswer, error) {
		return tablePanel([]string{"Name", "Kind", "State"}, integrations(), "No export or connection configured.")
	}

	// ---- Zero-trust access ----
	// Grants in force are objects of the model; requests are not: they wait
	// in the access manager, and the caller sees those they may decide,
	// as the Access tab and the approver's phone do.
	// A grant that waits behind another one is not in force (#143).
	grants := func() (active, breakglass []*model.AccessGrant) {
		now := time.Now()
		var live []*model.AccessGrant
		for _, e := range o.list(model.KindAccessGrant) {
			g := e.(*model.AccessGrant)
			if g.Ends == nil || g.Ends.After(now) {
				live = append(live, g)
			}
		}
		var policies []*model.AccessPolicy
		for _, e := range o.list(model.KindAccessPolicy) {
			policies = append(policies, e.(*model.AccessPolicy))
		}
		inForce := model.GrantsInForce(live, policies)
		for _, g := range live {
			if !inForce[g.ID] {
				continue
			}
			active = append(active, g)
			if g.BreakGlass {
				breakglass = append(breakglass, g)
			}
		}
		return
	}
	k["access.active"] = func(overview.Env) (overview.KPIValue, error) {
		ac, _ := grants()
		return kv(strconv.Itoa(len(ac)), "", "grants in force now"), nil
	}
	k["access.pending"] = func(env overview.Env) (overview.KPIValue, error) {
		pe, err := o.decidable(env)
		if err != nil {
			return overview.KPIValue{}, err
		}
		v := kv(strconv.Itoa(len(pe)), "", "requests waiting for your decision")
		if len(pe) > 0 {
			v.Tone = "down"
		}
		return v, nil
	}
	k["access.breakglass"] = func(overview.Env) (overview.KPIValue, error) {
		_, bg := grants()
		v := kv(strconv.Itoa(len(bg)), "", "break-glass grants in force")
		if len(bg) > 0 {
			v.Tone = "down"
		}
		return v, nil
	}
	a["access.waiting"] = func(env overview.Env) ([]overview.Item, error) {
		pe, err := o.decidable(env)
		if err != nil {
			return nil, err
		}
		_, bg := grants()
		var out []overview.Item
		if len(pe) > 0 {
			out = append(out, overview.Item{Severity: "warn", Icon: "key-round", Text: plural(len(pe), "access request waits", "access requests wait"), Href: "#/live/access", Rank: 32})
		}
		if len(bg) > 0 {
			out = append(out, overview.Item{Severity: "warn", Icon: "key-round", Text: plural(len(bg), "break-glass grant in force", "break-glass grants in force"), Href: "#/live/access", Rank: 40})
		}
		return out, nil
	}
	p["access.queue"] = func(env overview.Env) (overview.PanelAnswer, error) {
		pe, err := o.decidable(env)
		if err != nil {
			return overview.PanelAnswer{}, err
		}
		var items []overview.Item
		for _, g := range pe {
			items = append(items, overview.Item{Severity: "warn", Icon: "key-round", Text: g.User + " → " + g.Resource, Context: g.Justification, Href: "#/live/access",
				Action: &overview.Link{Label: "Decide", Href: "#/live/access"}})
		}
		return listPanel(items, "No request waits.")
	}
	p["access.expiring"] = func(overview.Env) (overview.PanelAnswer, error) {
		ac, _ := grants()
		var items []overview.Item
		for _, g := range ac {
			if g.Ends != nil && time.Until(*g.Ends) < 24*time.Hour {
				items = append(items, overview.Item{Severity: "info", Icon: "clock", Text: g.Name, Context: "ends " + g.Ends.Local().Format("Mon 15:04"), Href: "#/live/access"})
			}
		}
		return listPanel(items, "No grant ends in the next 24 hours.")
	}

	// ---- Guest access ----
	k["guest.vouchers"] = func(overview.Env) (overview.KPIValue, error) {
		return kv(strconv.Itoa(len(o.list(model.KindVoucherBatch))), "", "voucher batches"), nil
	}
}

// intelStatus is one list's state from the runtime.
type intelStatus struct {
	id, name, err string
	records       int
	updated       time.Time
}

func (o *ovCtx) intelStatuses() []intelStatus {
	names := map[string]string{}
	for _, e := range o.list(model.KindIntelSource) {
		m := e.GetMeta()
		names[m.ID] = m.Name
	}
	var out []intelStatus
	b, _ := jsonRoundTrip(o.s.Engine.ConfigRuntime()["intel"])
	for id, st := range b {
		s := intelStatus{id: id, name: names[id]}
		if s.name == "" {
			s.name = id
		}
		if v, ok := st["error"].(string); ok {
			s.err = v
		}
		if v, ok := st["records"].(float64); ok {
			s.records = int(v)
		} else if v, ok := st["entries"].(float64); ok {
			s.records = int(v)
		}
		for _, k := range []string{"updated", "updated_at", "fetched_at", "last_fetch"} {
			if v, ok := st[k].(string); ok {
				if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
					s.updated = t
					break
				}
			}
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

// usedIDs are the ids some rule, group or other object refers to.
func (o *ovCtx) usedIDs() map[string]bool {
	out := map[string]bool{}
	cs := o.s.Engine.ConfigStore()
	if cs == nil {
		return out
	}
	for _, info := range model.Kinds() {
		for _, e := range cs.Current().List(info.Kind) {
			b, err := jsonMarshal(e)
			if err != nil {
				continue
			}
			for _, m := range idRe.FindAllString(string(b), -1) {
				if m != `"`+e.GetMeta().ID+`"` {
					out[strings.Trim(m, `"`)] = true
				}
			}
		}
	}
	return out
}

func bytesWords(b uint64) string { return units.Bytes(b) }

var idRe = regexp.MustCompile(`"[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}"`)

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

// jsonRoundTrip reads a runtime map of id -> fields through JSON.
func jsonRoundTrip(v any) (map[string]map[string]any, error) {
	out := map[string]map[string]any{}
	b, err := json.Marshal(v)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(b, &out)
	return out, err
}
