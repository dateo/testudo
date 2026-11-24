package web

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/anomaly"
	"github.com/noahzmr/testudo/internal/logstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/overview"
	"github.com/noahzmr/testudo/internal/tsdb"
)

// Generic sources keep area overviews data: a definition names one of
// these families with its arguments after colons, and no code is written
// for it.
//
//	count:<kind>[:enabled]            KPI: objects of a kind in the model
//	metric:<series>:<fmt>[:sum|per]   KPI: the latest five minutes, with the
//	                                  usual range when the series has one;
//	                                  panel: the series over the range
//	logcount:<category>[:<terms>]     KPI: records in the range
//	logtop:<category>:<field>[:<terms>]  panel: the ten most frequent values
//	loghist:<category>:<by>[:<terms>] panel: records per second, by a field
//	objects:<kind>                    panel: the kind's objects as a table
//	anomalies:<area>                  attention: the area's open anomalies
//
// fmt is bits (bit/s), pct, ms, rate (per second) or num.

// addGeneric registers every generic source the definitions name.
func (o *ovCtx) addGeneric(src overview.Sources) {
	for _, d := range o.s.overviewDefs() {
		for _, a := range d.Attention {
			if strings.HasPrefix(a, "anomalies:") && src.Attention[a] == nil {
				area := strings.TrimPrefix(a, "anomalies:")
				src.Attention[a] = func(overview.Env) ([]overview.Item, error) { return o.attAreaAnomalies(area), nil }
			}
		}
		for _, k := range d.KPIs {
			if src.KPI[k.Source] != nil {
				continue
			}
			if f := o.genericKPI(k.Source); f != nil {
				src.KPI[k.Source] = f
			}
		}
		for _, rows := range [][][]overview.Panel{d.Rows, d.Quiet} {
			for _, row := range rows {
				for _, p := range row {
					if src.Panel[p.Source] != nil {
						continue
					}
					if f := o.genericPanel(p.Source); f != nil {
						src.Panel[p.Source] = f
					}
				}
			}
		}
	}
}

func parts(name string) (string, []string) {
	p := strings.Split(name, ":")
	return p[0], p[1:]
}

func arg(a []string, i int) string {
	if i < len(a) {
		return a[i]
	}
	return ""
}

func (o *ovCtx) genericKPI(name string) func(overview.Env) (overview.KPIValue, error) {
	fam, a := parts(name)
	switch fam {
	case "count":
		return func(overview.Env) (overview.KPIValue, error) { return o.kpiCount(arg(a, 0), arg(a, 1) == "enabled") }
	case "metric":
		return func(env overview.Env) (overview.KPIValue, error) { return o.kpiMetric(arg(a, 0), arg(a, 1), env) }
	case "logcount":
		return func(env overview.Env) (overview.KPIValue, error) {
			return o.kpiLogCount(arg(a, 0), strings.Join(a[min(1, len(a)):], ":"), env)
		}
	}
	return nil
}

func (o *ovCtx) genericPanel(name string) func(overview.Env) (overview.PanelAnswer, error) {
	fam, a := parts(name)
	switch fam {
	case "metric":
		return func(env overview.Env) (overview.PanelAnswer, error) { return o.panelMetric(arg(a, 0), arg(a, 2), env) }
	case "logtop":
		return func(env overview.Env) (overview.PanelAnswer, error) {
			return o.panelLogTop(arg(a, 0), arg(a, 1), strings.Join(a[min(2, len(a)):], ":"), env)
		}
	case "loghist":
		return func(env overview.Env) (overview.PanelAnswer, error) {
			return o.panelLogHist(arg(a, 0), arg(a, 1), strings.Join(a[min(2, len(a)):], ":"), env)
		}
	case "objects":
		return func(overview.Env) (overview.PanelAnswer, error) { return o.panelObjects(arg(a, 0)) }
	}
	return nil
}

// ---- counts of the model ----

func (o *ovCtx) kpiCount(kind string, enabled bool) (overview.KPIValue, error) {
	info, ok := model.Lookup(kind)
	cs := o.s.Engine.ConfigStore()
	if !ok || cs == nil {
		return overview.KPIValue{}, fmt.Errorf("no kind %q", kind)
	}
	list := cs.Current().List(info.Kind)
	n, off := len(list), 0
	for _, e := range list {
		if on, ok := enabledOf(e); ok && !on {
			off++
		}
	}
	foot := strings.ToLower(info.Title) + " in the model"
	if enabled && off > 0 {
		return overview.KPIValue{Value: strconv.Itoa(n - off), Foot: fmt.Sprintf("of %d; %d switched off", n, off)}, nil
	}
	return overview.KPIValue{Value: strconv.Itoa(n), Foot: foot}, nil
}

// ---- series ----

// formatted writes a figure in its fmt, answering value and unit.
func formatted(v float64, f string) (string, string) {
	switch f {
	case "bits":
		return bits(v)
	case "pct":
		return strconv.FormatFloat(v, 'f', decimals(v), 64), "%"
	case "ms":
		return strconv.FormatFloat(v, 'f', decimals(v), 64), "ms"
	case "rate":
		return strconv.FormatFloat(v, 'f', decimals(v), 64), "/s"
	}
	if math.Abs(v) >= 1000 {
		return thousands(int64(math.Round(v))), ""
	}
	return strconv.FormatFloat(v, 'f', decimals(v), 64), ""
}

func decimals(v float64) int {
	switch a := math.Abs(v); {
	case a >= 100:
		return 0
	case a >= 10:
		return 1
	}
	return 2
}

// countedLine leaves out lines of interfaces that repeat the uplinks.
func countedLine(l tsdb.Line) bool { return l.Labels["iface"] == "" || counted(l.Labels["iface"]) }

func (o *ovCtx) kpiMetric(series, f string, env overview.Env) (overview.KPIValue, error) {
	db := o.s.Engine.SeriesStore()
	if db == nil {
		return overview.KPIValue{Value: "–", Foot: "This node keeps no history"}, nil
	}
	now := time.Now()
	lines, _, err := db.Query(series, nil, now.Add(-5*time.Minute), now, 5*time.Minute)
	if err != nil {
		return overview.KPIValue{}, err
	}
	var sum float64
	got, n := false, 0
	var one tsdb.Labels
	for _, l := range lines {
		if !countedLine(l) || len(l.Points) == 0 {
			continue
		}
		sum += l.Points[len(l.Points)-1].Avg
		got, one = true, l.Labels
		n++
	}
	if !got {
		return overview.KPIValue{Value: "–", Foot: "Nothing recorded yet"}, nil
	}
	v, unit := formatted(sum, f)
	kv := overview.KPIValue{Value: v, Unit: unit, Foot: "last five minutes"}
	// One line has a usual range; a sum of several is said as it is.
	if n == 1 {
		if b, ok, err := anomaly.BandAt(db, series, one, now); err == nil && ok {
			lo, _ := formatted(b.Low, f)
			hi, hu := formatted(b.High, f)
			kv.Foot = fmt.Sprintf("usual %s–%s %s for %s %s", lo, hi, hu, now.Weekday(), now.Format("15:00"))
			if sum > b.High*3 || sum < b.Low/3 {
				kv.Tone = "down"
			}
		} else {
			kv.Foot = "last 5 min; a usual range after 2 weeks"
		}
	}
	return kv, nil
}

func (o *ovCtx) panelMetric(series, mode string, env overview.Env) (overview.PanelAnswer, error) {
	db := o.s.Engine.SeriesStore()
	if db == nil {
		return overview.PanelAnswer{State: "empty", Note: "This node keeps no history."}, nil
	}
	lines, _, err := db.Query(series, nil, env.From, env.To, 0)
	if err != nil {
		return overview.PanelAnswer{}, err
	}
	var out []map[string]any
	var first time.Time
	if mode == "sum" {
		sum := map[int64]float64{}
		for _, l := range lines {
			if !countedLine(l) {
				continue
			}
			for _, p := range l.Points {
				sum[p.T.UnixMilli()] += p.Avg
				if first.IsZero() || p.T.Before(first) {
					first = p.T
				}
			}
		}
		ts := make([]int64, 0, len(sum))
		for t := range sum {
			ts = append(ts, t)
		}
		sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })
		pts := make([][2]float64, 0, len(ts))
		for _, t := range ts {
			pts = append(pts, [2]float64{float64(t), sum[t]})
		}
		if len(pts) > 0 {
			out = append(out, map[string]any{"label": "all", "points": pts})
		}
	} else {
		for _, ml := range metricLines(lines, 0) {
			if !counted(ml.Labels["iface"]) && ml.Labels["iface"] != "" {
				continue
			}
			pts := make([][2]float64, 0, len(ml.Points))
			for _, p := range ml.Points {
				pts = append(pts, [2]float64{p[0], p[1]})
				if t := time.UnixMilli(int64(p[0])); first.IsZero() || t.Before(first) {
					first = t
				}
			}
			label := ml.Label
			if label == "" {
				label = series
			}
			if len(pts) > 0 {
				out = append(out, map[string]any{"label": label, "points": pts})
			}
		}
	}
	if len(out) == 0 {
		return overview.PanelAnswer{State: "empty", Note: "Nothing recorded in this range yet."}, nil
	}
	pa := overview.PanelAnswer{Data: map[string]any{"lines": out}}
	if first.Sub(env.From) > env.To.Sub(env.From)/5 {
		pa.Note = "Collecting since " + first.Local().Format("Jan 2 15:04") + "; the range reaches further back."
	}
	return pa, nil
}

// ---- the log store ----

func (o *ovCtx) logQuery(cat, terms string, env overview.Env) logstore.Query {
	return logstore.Query{Category: cat, Q: terms, From: env.From, To: env.To}
}

func (o *ovCtx) kpiLogCount(cat, terms string, env overview.Env) (overview.KPIValue, error) {
	ls := o.s.Engine.Logs()
	if ls == nil {
		return overview.KPIValue{Value: "–", Foot: "This node keeps no logs"}, nil
	}
	h, err := ls.Histogram(env.Ctx, o.logQuery(cat, terms, env), env.To.Sub(env.From)+time.Minute, "")
	if err != nil {
		return overview.KPIValue{}, err
	}
	n := 0
	for _, b := range h {
		for _, c := range b.Counts {
			n += c
		}
	}
	return overview.KPIValue{Value: thousands(int64(n)), Foot: "in the last " + rangeWords(env)}, nil
}

func rangeWords(env overview.Env) string {
	switch env.Range {
	case "1h":
		return "hour"
	case "24h":
		return "24 hours"
	case "7d":
		return "7 days"
	}
	return roundDur(env.To.Sub(env.From))
}

func (o *ovCtx) panelLogTop(cat, field, terms string, env overview.Env) (overview.PanelAnswer, error) {
	ls := o.s.Engine.Logs()
	if ls == nil {
		return overview.PanelAnswer{State: "empty", Note: "This node keeps no logs."}, nil
	}
	top, err := ls.Top(env.Ctx, o.logQuery(cat, terms, env), field, 10)
	if err != nil {
		return overview.PanelAnswer{}, err
	}
	if len(top) == 0 {
		return overview.PanelAnswer{State: "empty", Note: "No records in this range. Rules log what they match when logging is on."}, nil
	}
	rows := make([]map[string]any, 0, len(top))
	for _, c := range top {
		rows = append(rows, map[string]any{"label": c.Value, "value": c.Count, "href": "#/live/logs?q=" + field + "%3A" + c.Value})
	}
	return overview.PanelAnswer{Data: map[string]any{"rows": rows}}, nil
}

func (o *ovCtx) panelLogHist(cat, by, terms string, env overview.Env) (overview.PanelAnswer, error) {
	ls := o.s.Engine.Logs()
	if ls == nil {
		return overview.PanelAnswer{State: "empty", Note: "This node keeps no logs."}, nil
	}
	step := env.To.Sub(env.From) / 120
	if step < time.Minute {
		step = time.Minute
	}
	h, err := ls.Histogram(env.Ctx, o.logQuery(cat, terms, env), step, by)
	if err != nil {
		return overview.PanelAnswer{}, err
	}
	byKey := map[string][][2]float64{}
	for _, b := range h {
		for k, c := range b.Counts {
			if k == "" {
				k = "all"
			}
			byKey[k] = append(byKey[k], [2]float64{float64(b.Start.UnixMilli()), float64(c) / step.Seconds()})
		}
	}
	if len(byKey) == 0 {
		return overview.PanelAnswer{State: "empty", Note: "No records in this range."}, nil
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var lines []map[string]any
	for _, k := range keys {
		lines = append(lines, map[string]any{"label": k, "points": byKey[k]})
	}
	return overview.PanelAnswer{Data: map[string]any{"lines": lines}}, nil
}

// ---- objects ----

func (o *ovCtx) panelObjects(kind string) (overview.PanelAnswer, error) {
	info, ok := model.Lookup(kind)
	cs := o.s.Engine.ConfigStore()
	if !ok || cs == nil {
		return overview.PanelAnswer{}, fmt.Errorf("no kind %q", kind)
	}
	list := cs.Current().List(info.Kind)
	if len(list) == 0 {
		return overview.PanelAnswer{State: "empty", Note: "No " + strings.ToLower(info.Title) + " yet."}, nil
	}
	rows := make([]map[string]any, 0, len(list))
	for i, e := range list {
		if i == 50 {
			break
		}
		m := e.GetMeta()
		state := "On"
		if on, ok := enabledOf(e); ok && !on {
			state = "Off"
		}
		rows = append(rows, map[string]any{"href": "#/" + info.Plural + "?open=" + m.ID, "cells": []string{m.Name, state, m.Description}})
	}
	return overview.PanelAnswer{Data: map[string]any{"columns": []string{"Name", "State", "Description"}, "rows": rows}}, nil
}

// ---- anomalies of an area ----

func (o *ovCtx) attAreaAnomalies(area string) []overview.Item {
	var out []overview.Item
	for _, a := range o.detected("open") {
		if a.Area == area {
			out = append(out, overview.Item{Severity: anomalySev[a.Severity], Icon: "circle-alert", Text: a.Title, Href: "#/live/anomalies?open=" + a.ID, Rank: 50 + rank(a.Severity)})
		}
	}
	return out
}

// enabledOf reads an object's Enabled field, for the kinds that have one.
func enabledOf(e model.Entity) (on, ok bool) {
	v := reflect.ValueOf(e)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return false, false
	}
	f := v.FieldByName("Enabled")
	if !f.IsValid() || f.Kind() != reflect.Bool {
		return false, false
	}
	return f.Bool(), true
}
