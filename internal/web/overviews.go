package web

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/anomaly"
	"github.com/dateo/testudo/internal/invsnap"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/overview"
	"github.com/dateo/testudo/internal/pam"
)

// The overview dashboards (ADR O5): GET /api/v1/overviews lists the
// definitions, GET /api/v1/overviews/{area}?scope=&range= answers one
// overview in one request: its attention line, its four KPIs and every
// panel's data. The sources below read the live snapshot, the series
// store, the cluster and the model; each says when it has too little
// history ("collecting") instead of inventing a figure.

func (s *Server) overviewDefs() map[string]overview.Def {
	s.ovOnce.Do(func() {
		defs, err := overview.Load()
		if err != nil {
			// The definitions are embedded and tested; a broken one is a
			// build defect, so the endpoints say so instead of guessing.
			s.ovErr = err
			return
		}
		s.ovDefs = defs
	})
	return s.ovDefs
}

func (s *Server) handleOverviewList(w http.ResponseWriter, r *http.Request) {
	defs := s.overviewDefs()
	if s.ovErr != nil {
		http.Error(w, s.ovErr.Error(), http.StatusInternalServerError)
		return
	}
	// Only the overviews the caller may open (the same check as the
	// overview's own route); a wall display lists all its token's.
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	out := []overview.Def{}
	for _, d := range overview.Sorted(defs) {
		if rec == nil || s.mayOpenOverview(rec, d.Area) {
			out = append(out, d)
		}
	}
	writeJSONResp(w, out)
}

// mayOpenOverview: the overview of area is open to the session (areas
// not listed in overviewAreas are everyone's).
func (s *Server) mayOpenOverview(rec *sessionRecord, area string) bool {
	areas, listed := overviewAreas[area]
	return !listed || s.mayHere(rec.principal, "view", areas...)
}

// openOverviews says for each overview named in overviewAreas whether
// the session may open it; the unlisted ones are everyone's.
func (s *Server) openOverviews(rec *sessionRecord) map[string]bool {
	out := make(map[string]bool, len(overviewAreas))
	for area := range overviewAreas {
		out[area] = s.mayOpenOverview(rec, area)
	}
	return out
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	defs := s.overviewDefs()
	if s.ovErr != nil {
		http.Error(w, s.ovErr.Error(), http.StatusInternalServerError)
		return
	}
	d, ok := defs[r.PathValue("area")]
	if !ok {
		http.Error(w, "no overview "+strconv.Quote(r.PathValue("area")), http.StatusNotFound)
		return
	}
	q := r.URL.Query()
	env := overview.Env{Ctx: r.Context(), Scope: q.Get("scope"), Range: q.Get("range"), To: time.Now()}
	if !wallScope(r, d.Area, &env.Scope) {
		http.Error(w, "this wall display does not show "+d.Area, http.StatusForbidden)
		return
	}
	oc := &ovCtx{s: s, caller: s.subjectFrom(r)}
	if rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord); rec != nil {
		env.User = rec.user
	}
	if span, ok := overview.Ranges[env.Range]; ok {
		env.From = env.To.Add(-span)
	} else if from, err := strconv.ParseInt(q.Get("from"), 10, 64); err == nil && q.Get("to") != "" {
		to, _ := strconv.ParseInt(q.Get("to"), 10, 64)
		env.Range, env.From, env.To = "custom", time.UnixMilli(from), time.UnixMilli(to)
		if !env.To.After(env.From) {
			http.Error(w, "from must be before to", http.StatusBadRequest)
			return
		}
	} else {
		env.Range, env.From = "24h", env.To.Add(-24*time.Hour)
	}
	writeJSONResp(w, overview.Build(d, oc.sources(), env))
}

func writeJSONResp(w http.ResponseWriter, v any) { writeJSONStatus(w, http.StatusOK, v) }

func writeJSONStatus(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// ovCtx answers one overview request; the snapshot and the cluster are
// read at most once for it.
type ovCtx struct {
	s *Server
	// caller is who asked; the zero subject (a viewer) for a wall display
	// or the morning summary, which then see no one's request to decide.
	caller   pam.Subject
	chOnce   sync.Once
	ch       invsnap.Changes
	chBack   bool
	chErr    error
	snapOnce sync.Once
	snap     snapshot
	clOnce   sync.Once
	cl       clusterView
	ndOnce   sync.Once
	nd       *netdevView
}

// decidable are the access requests the caller may decide; none while
// the access manager is off.
func (o *ovCtx) decidable(env overview.Env) ([]approvalView, error) {
	m := o.s.accessManager()
	if m == nil {
		return nil, nil
	}
	return decidable(env.Ctx, m, o.caller)
}

func (o *ovCtx) snapshot() *snapshot {
	o.snapOnce.Do(func() { o.snap = o.s.buildSnapshot() })
	return &o.snap
}

// clusterView is the part of the cluster status the overviews read.
type clusterView struct {
	Enabled bool   `json:"enabled"`
	Leader  string `json:"leader"`
	Quorum  bool   `json:"quorum"`
	Members []struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Role    string `json:"role"`
		InGroup bool   `json:"in_group"`
		State   string `json:"state"`
		Build   string `json:"build"`
		Raft    string `json:"raft"`
	} `json:"members"`
	Rollout *struct {
		Phase  string `json:"phase"`
		Canary string `json:"canary"`
	} `json:"rollout"`
}

func (o *ovCtx) cluster() *clusterView {
	o.clOnce.Do(func() {
		b, err := json.Marshal(o.s.Engine.ClusterStatus())
		if err == nil {
			_ = json.Unmarshal(b, &o.cl)
		}
	})
	return &o.cl
}

func (o *ovCtx) sources() overview.Sources {
	src := o.namedSources()
	o.areaSources(src)
	o.netdevSources(src)
	o.nacSources(src)
	o.addGeneric(src)
	return src
}

func (o *ovCtx) namedSources() overview.Sources {
	return overview.Sources{
		Attention: map[string]func(overview.Env) ([]overview.Item, error){
			"anomalies.open": o.attAnomalies,
			"tunnels.down":   o.attTunnels,
			"changes.recent": o.attChanges,
			"devices.new":    o.attNewDevices,
			"sites.down":     o.attSitesDown,
			"sites.drift":    o.attDrift,
			"sites.rollout":  o.attRollout,
		},
		KPI: map[string]func(overview.Env) (overview.KPIValue, error){
			"health.grade":              o.kpiGrade,
			"traffic.throughput":        o.kpiThroughput,
			"firewall.blocked_per_hour": o.kpiBlocked,
			"sites.healthy":             o.kpiSites,
			"sites.members_up":          o.kpiMembers,
			"anomalies.count":           o.kpiAnomalies,
			"sites.rollouts":            o.kpiRollouts,
		},
		Panel: map[string]func(overview.Env) (overview.PanelAnswer, error){
			"home.needs":                o.panelNeeds,
			"sites.list":                o.panelSites,
			"traffic.throughput_series": o.panelThroughput,
			"sites.compare":             o.panelCompare,
			"sites.drift_list":          o.panelDrift,
			"sites.members":             o.panelMembers,
			"home.coming_up":            o.panelComingUp,
			"home.resolved":             o.panelResolved,
			"home.different":            o.panelDifferent,
			"home.areas":                o.panelAreas,
		},
	}
}

// ---- figures in words ----

// bits writes a rate in bit/s with three significant figures.
func bits(v float64) (string, string) {
	units := []string{"bit/s", "kbit/s", "Mbit/s", "Gbit/s", "Tbit/s"}
	i := 0
	for v >= 1000 && i < len(units)-1 {
		v /= 1000
		i++
	}
	switch {
	case v >= 100:
		return strconv.FormatFloat(v, 'f', 0, 64), units[i]
	case v >= 10:
		return strconv.FormatFloat(v, 'f', 1, 64), units[i]
	default:
		return strconv.FormatFloat(v, 'f', 2, 64), units[i]
	}
}

// thousands writes an integer with thousands separators.
func thousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// counted leaves out the interfaces that carry what the uplinks carry
// again (containers, bridges, loopback).
func counted(iface string) bool {
	for _, p := range []string{"lo", "docker", "br-", "veth", "virbr", "cni", "flannel", "cilium", "kube"} {
		if strings.HasPrefix(iface, p) {
			return false
		}
	}
	return true
}

var sevRank = map[string]int{"CRITICAL": 4, "ERROR": 3, "WARN": 2}

// ---- attention ----

// detected are the detector's anomalies in a state (ADR O2), nil when
// the node has no detector.
func (o *ovCtx) detected(state string) []anomaly.Anomaly {
	d := o.s.Engine.Anomalies()
	if d == nil {
		return nil
	}
	return d.List(state)
}

var anomalySev = map[string]string{"warn": "warn", "error": "bad", "critical": "bad"}

func anomalyContext(a anomaly.Anomaly) string {
	ctx := "Since " + a.Start.Local().Format("15:04")
	if len(a.Causes) > 0 {
		c := a.Causes[0]
		ctx += fmt.Sprintf(" · likely caused by change %d by %s", c.Index, c.Actor)
		if c.Note != "" {
			ctx += " (" + c.Note + ")"
		}
	}
	return ctx
}

func (o *ovCtx) openAnomalies() []anomalyView {
	var out []anomalyView
	for _, a := range o.snapshot().Anomalies {
		if sevRank[a.Severity] >= 2 {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return sevRank[out[i].Severity] > sevRank[out[j].Severity] })
	return out
}

func (o *ovCtx) attAnomalies(overview.Env) ([]overview.Item, error) {
	if o.s.Engine.Anomalies() != nil {
		open := o.detected("open")
		if len(open) == 0 {
			return nil, nil
		}
		sev, rank := "warn", 50
		for _, a := range open {
			if anomalySev[a.Severity] == "bad" {
				sev, rank = "bad", 55
			}
		}
		text := plural(len(open), "open anomaly", "open anomalies")
		if len(open) == 1 {
			text = open[0].Title
		}
		return []overview.Item{{Severity: sev, Icon: "circle-alert", Text: text, Href: "#/live/anomalies", Rank: rank}}, nil
	}
	an := o.openAnomalies()
	if len(an) == 0 {
		return nil, nil
	}
	sev := "warn"
	if sevRank[an[0].Severity] >= 4 {
		sev = "bad"
	}
	return []overview.Item{{Severity: sev, Icon: "circle-alert", Text: plural(len(an), "open alert", "open alerts"), Href: "#/live/alerts", Rank: 50 + sevRank[an[0].Severity]}}, nil
}

func (o *ovCtx) tunnelsDown() []string {
	var out []string
	sn := o.snapshot()
	for _, d := range sn.WireGuard {
		if !d.Up {
			n := d.Label
			if n == "" {
				n = d.Name
			}
			out = append(out, n)
		}
	}
	for _, sa := range sn.IPsec {
		if sa.State != "ESTABLISHED" {
			out = append(out, sa.Name)
		}
	}
	return out
}

func (o *ovCtx) attTunnels(overview.Env) ([]overview.Item, error) {
	var out []overview.Item
	for _, n := range o.tunnelsDown() {
		out = append(out, overview.Item{Severity: "bad", Icon: "lock-keyhole", Text: "Tunnel " + n + " down", Href: "#/wg-tunnels", Rank: 45})
	}
	return out, nil
}

func (o *ovCtx) attChanges(env overview.Env) ([]overview.Item, error) {
	st := o.s.Engine.ConfigStore()
	if st == nil {
		return nil, nil
	}
	recs, err := st.History(0, 200)
	if err != nil {
		return nil, err
	}
	// Since the caller's last visit when there is one, else in the range.
	from, words := env.From, " in this range"
	if t, ok := o.s.lastVisit(env.User); ok {
		from, words = t, " since your last visit"
	}
	n := 0
	for _, r := range recs {
		if r.Time.After(from) && r.Time.Before(env.To) {
			n++
		}
	}
	if n == 0 {
		return nil, nil
	}
	return []overview.Item{{Severity: "info", Icon: "git-compare-arrows", Text: plural(n, "change", "changes") + words, Href: "#/live/changes", Rank: 10}}, nil
}

func (o *ovCtx) attSitesDown(overview.Env) ([]overview.Item, error) {
	cl := o.cluster()
	var out []overview.Item
	if id := o.s.Engine.LoginIdentity(); !cl.Enabled && !id.Healthy {
		out = append(out, overview.Item{Severity: "warn", Icon: "server", Text: id.Node + " is degraded", Href: "#/live/health", Rank: 35})
	}
	for _, m := range cl.Members {
		if cl.Enabled && (!m.InGroup || m.State == "unknown") {
			out = append(out, overview.Item{Severity: "bad", Icon: "server", Text: memberName(m.Name, m.ID) + " does not answer", Href: "#/live/cluster", Rank: 48})
		}
	}
	return out, nil
}

func memberName(name, id string) string {
	if name != "" {
		return name
	}
	return id
}

func (o *ovCtx) attDrift(overview.Env) ([]overview.Item, error) {
	cl := o.cluster()
	var out []overview.Item
	for _, m := range cl.Members {
		switch m.State {
		case "drift":
			out = append(out, overview.Item{Severity: "warn", Icon: "git-compare-arrows", Text: memberName(m.Name, m.ID) + " runs a different configuration", Href: "#/live/cluster", Rank: 30})
		case "failed":
			out = append(out, overview.Item{Severity: "bad", Icon: "circle-x", Text: "The configuration failed on " + memberName(m.Name, m.ID), Href: "#/live/cluster", Rank: 40})
		}
	}
	return out, nil
}

func (o *ovCtx) attRollout(overview.Env) ([]overview.Item, error) {
	cl := o.cluster()
	if cl.Rollout != nil && cl.Rollout.Phase == "canary" {
		return []overview.Item{{Severity: "info", Icon: "git-compare-arrows", Text: "A rollout waits: only " + cl.Rollout.Canary + " has the new configuration", Href: "#/live/cluster", Rank: 20}}, nil
	}
	return nil, nil
}

// ---- KPIs ----

func (o *ovCtx) kpiGrade(overview.Env) (overview.KPIValue, error) {
	g := o.snapshot().Grade
	if !g.HasData {
		return overview.KPIValue{Value: "–", Foot: "Waiting for the first probes"}, nil
	}
	v := overview.KPIValue{Value: g.Letter, Unit: fmt.Sprintf("%d/100", g.Score), Foot: g.Verdict}
	switch strings.TrimRight(g.Letter, "+-") {
	case "A", "B":
		v.Tone = "up"
	case "D", "F":
		v.Tone = "down"
	}
	return v, nil
}

func (o *ovCtx) kpiThroughput(overview.Env) (overview.KPIValue, error) {
	var rx, tx float64
	n := 0
	for _, b := range o.snapshot().Bandwidth {
		if counted(b.Iface) {
			rx += b.CurrentRx * 8
			tx += b.CurrentTx * 8
			n++
		}
	}
	if n == 0 {
		return overview.KPIValue{Value: "–", Foot: "No interface counted yet"}, nil
	}
	val, unit := bits(rx + tx)
	r, ru := bits(rx)
	t, tu := bits(tx)
	return overview.KPIValue{Value: val, Unit: unit, Foot: "received " + r + " " + ru + " · sent " + t + " " + tu}, nil
}

// lastHour is the average of a series over the last hour, summed over its
// lines; ok is false when the store holds nothing for it.
func (o *ovCtx) lastHour(name string) (float64, time.Time, bool) {
	db := o.s.Engine.SeriesStore()
	if db == nil {
		return 0, time.Time{}, false
	}
	to := time.Now()
	lines, _, err := db.Query(name, nil, to.Add(-time.Hour), to, time.Hour)
	if err != nil || len(lines) == 0 {
		return 0, time.Time{}, false
	}
	var sum float64
	var first time.Time
	got := false
	for _, l := range lines {
		for _, p := range l.Points {
			sum += p.Avg
			got = true
			if first.IsZero() || p.T.Before(first) {
				first = p.T
			}
		}
	}
	return sum, first, got
}

func (o *ovCtx) kpiBlocked(overview.Env) (overview.KPIValue, error) {
	perSec, _, ok := o.lastHour("drops")
	if !ok {
		return overview.KPIValue{Value: "–", Foot: "No blocking rule has counted yet"}, nil
	}
	return overview.KPIValue{Value: thousands(int64(math.Round(perSec * 3600))), Unit: "/ hour", Foot: "packets the rules stopped, last hour"}, nil
}

func (o *ovCtx) kpiSites(overview.Env) (overview.KPIValue, error) {
	cl := o.cluster()
	if !cl.Enabled {
		id := o.s.Engine.LoginIdentity()
		v := overview.KPIValue{Value: "1 of 1", Unit: "healthy", Foot: "This node, no cluster", Tone: "up"}
		if !id.Healthy {
			v.Value, v.Tone, v.Foot = "0 of 1", "down", "This node is degraded"
		}
		return v, nil
	}
	sites := o.siteRows()
	ok := 0
	for _, s := range sites {
		if s.tone != "bad" {
			ok++
		}
	}
	v := overview.KPIValue{Value: fmt.Sprintf("%d of %d", ok, len(sites)), Unit: "healthy", Foot: "every member answers", Tone: "up"}
	if ok < len(sites) {
		v.Tone, v.Foot = "down", plural(len(sites)-ok, "site needs a look", "sites need a look")
	}
	return v, nil
}

func (o *ovCtx) kpiMembers(overview.Env) (overview.KPIValue, error) {
	cl := o.cluster()
	if !cl.Enabled {
		return overview.KPIValue{Value: "1 of 1", Foot: "This node, no cluster", Tone: "up"}, nil
	}
	up := 0
	for _, m := range cl.Members {
		if m.InGroup && m.State != "unknown" {
			up++
		}
	}
	v := overview.KPIValue{Value: fmt.Sprintf("%d of %d", up, len(cl.Members)), Foot: "members that answer", Tone: "up"}
	if up < len(cl.Members) {
		v.Tone = "down"
	}
	return v, nil
}

func (o *ovCtx) kpiAnomalies(overview.Env) (overview.KPIValue, error) {
	n := len(o.openAnomalies())
	if o.s.Engine.Anomalies() != nil {
		n = len(o.detected("open"))
	}
	v := overview.KPIValue{Value: strconv.Itoa(n), Foot: "warning or worse"}
	if n > 0 {
		v.Tone = "down"
	}
	return v, nil
}

func (o *ovCtx) kpiRollouts(overview.Env) (overview.KPIValue, error) {
	cl := o.cluster()
	n := 0
	if cl.Rollout != nil && cl.Rollout.Phase == "canary" {
		n = 1
	}
	foot := "none waiting"
	if n > 0 {
		foot = "only " + cl.Rollout.Canary + " so far"
	}
	return overview.KPIValue{Value: strconv.Itoa(n), Foot: foot}, nil
}

// ---- panels ----

func (o *ovCtx) panelNeeds(overview.Env) (overview.PanelAnswer, error) {
	var items []overview.Item
	for _, a := range o.detected("open") {
		items = append(items, overview.Item{Severity: anomalySev[a.Severity], Text: a.Title, Context: anomalyContext(a),
			Href: "#/live/anomalies?open=" + a.ID, Action: &overview.Link{Label: "Open the anomaly", Href: "#/live/anomalies?open=" + a.ID},
			Rank: 50 + rank(a.Severity)})
	}
	alerts := o.openAnomalies()
	if o.s.Engine.Anomalies() != nil {
		alerts = nil // the detector groups the alerts into its anomalies
	}
	for _, a := range alerts {
		sev := "warn"
		if sevRank[a.Severity] >= 3 {
			sev = "bad"
		}
		items = append(items, overview.Item{Severity: sev, Text: a.Message, Context: "Since " + shortTime(a.TS), Href: "#/live/alerts",
			Action: &overview.Link{Label: "Open the alerts", Href: "#/live/alerts"}, Rank: 50 + sevRank[a.Severity]})
	}
	for _, n := range o.tunnelsDown() {
		items = append(items, overview.Item{Severity: "bad", Text: "Tunnel " + n + " is down", Context: "Traffic to its far end does not pass",
			Href: "#/wg-tunnels", Action: &overview.Link{Label: "Open the tunnel", Href: "#/wg-tunnels"}, Rank: 49})
	}
	if certs, ok := o.s.Engine.ConfigRuntime()["certificates"].(map[string]any); ok {
		for id, c := range certs {
			m, _ := c.(map[string]any)
			days, ok := m["days_left"].(int)
			if !ok || days > 14 {
				continue
			}
			text := "A certificate expires in " + plural(days, "day", "days")
			if days < 0 {
				text = "A certificate has expired"
			}
			items = append(items, overview.Item{Severity: "warn", Text: text, Context: "Renew it before it stops connections",
				Href: "#/certificates?open=" + id, Action: &overview.Link{Label: "Open the certificate", Href: "#/certificates?open=" + id}, Rank: 30 - days})
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Rank > items[j].Rank })
	total := len(items)
	if len(items) > 3 {
		items = items[:3]
	}
	if total == 0 {
		return overview.PanelAnswer{State: "empty", Note: "Nothing needs you: no alerts, no tunnel down, no certificate about to expire."}, nil
	}
	return overview.PanelAnswer{Data: map[string]any{"items": items, "total": total}}, nil
}

func shortTime(ts string) string {
	if t, err := time.Parse(time.RFC3339Nano, ts); err == nil {
		return t.Local().Format("15:04")
	}
	return ts
}

// siteRow is one site's line on the Overview and on Sites.
type siteRow struct {
	name, grade, state, tone, context, href string
	members, up                             int
}

func (o *ovCtx) siteRows() []siteRow {
	cl := o.cluster()
	id := o.s.Engine.LoginIdentity()
	g := o.snapshot().Grade
	grade := "–"
	if g.HasData {
		grade = g.Letter
	}
	if !cl.Enabled {
		r := siteRow{name: id.Node, grade: grade, state: "Up", tone: "ok", context: "Single node · " + strings.ToLower(id.Role), href: "#/live/health", members: 1, up: 1}
		if !id.Healthy {
			r.state, r.tone, r.context = "Degraded", "warn", "Single node · a subsystem is degraded"
		}
		return []siteRow{r}
	}
	// One row per member until members carry their site (the leader's
	// member summary, ADR O1/Sites, gathers them per site).
	var out []siteRow
	for _, m := range cl.Members {
		r := siteRow{name: memberName(m.Name, m.ID), grade: "–", state: "Up", tone: "ok", context: m.Role, href: "#/live/cluster", members: 1, up: 1}
		switch {
		case !m.InGroup || m.State == "unknown":
			r.state, r.tone, r.up = "Down", "bad", 0
		case m.State == "failed" || m.State == "drift":
			r.state, r.tone = "Degraded", "warn"
		}
		if m.ID == cl.Leader {
			r.grade = grade
		}
		out = append(out, r)
	}
	rank := map[string]int{"bad": 0, "warn": 1, "ok": 2}
	sort.SliceStable(out, func(i, j int) bool { return rank[out[i].tone] < rank[out[j].tone] })
	return out
}

func (o *ovCtx) panelSites(overview.Env) (overview.PanelAnswer, error) {
	var rows []map[string]string
	for _, r := range o.siteRows() {
		rows = append(rows, map[string]string{"name": r.name, "grade": r.grade, "state": r.state, "tone": r.tone, "context": r.context, "href": r.href})
	}
	return overview.PanelAnswer{Data: map[string]any{"rows": rows}}, nil
}

// panelThroughput sums received and sent over the counted interfaces.
func (o *ovCtx) panelThroughput(env overview.Env) (overview.PanelAnswer, error) {
	db := o.s.Engine.SeriesStore()
	if db == nil {
		return overview.PanelAnswer{State: "empty", Note: "This node keeps no history."}, nil
	}
	var lines []map[string]any
	var first time.Time
	for _, dir := range []struct{ name, label string }{{"throughput_rx", "received"}, {"throughput_tx", "sent"}} {
		ls, _, err := db.Query(dir.name, nil, env.From, env.To, 0)
		if err != nil {
			return overview.PanelAnswer{}, err
		}
		sum := map[int64]float64{}
		for _, l := range ls {
			if !counted(l.Labels["iface"]) {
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
			lines = append(lines, map[string]any{"label": dir.label, "points": pts})
		}
	}
	if len(lines) == 0 {
		return overview.PanelAnswer{}, overview.Collecting{Since: time.Now()}
	}
	pa := overview.PanelAnswer{Data: map[string]any{"lines": lines}}
	if first.Sub(env.From) > env.To.Sub(env.From)/5 {
		pa.Note = "Collecting since " + first.Local().Format("Jan 2 15:04") + "; the range reaches further back."
	}
	return pa, nil
}

func (o *ovCtx) panelCompare(overview.Env) (overview.PanelAnswer, error) {
	tunnels := len(o.snapshot().WireGuard) + len(o.snapshot().IPsec)
	down := len(o.tunnelsDown())
	an := len(o.openAnomalies())
	var rx float64
	for _, b := range o.snapshot().Bandwidth {
		if counted(b.Iface) {
			rx += (b.CurrentRx + b.CurrentTx) * 8
		}
	}
	tr, tu := bits(rx)
	cols := []string{"Site", "Grade", "State", "Firewalls", "Tunnels", "Alerts", "Traffic"}
	var rows []map[string]any
	for _, r := range o.siteRows() {
		rows = append(rows, map[string]any{"href": r.href, "tone": r.tone,
			"cells": []string{r.name, r.grade, r.state, fmt.Sprintf("%d of %d up", r.up, r.members),
				upOf(tunnels-down, tunnels), strconv.Itoa(an), tr + " " + tu}})
	}
	return overview.PanelAnswer{Data: map[string]any{"columns": cols, "rows": rows}}, nil
}

// upOf says how many of n are up, or None when there are none.
func upOf(up, n int) string {
	if n == 0 {
		return "None"
	}
	return fmt.Sprintf("%d of %d up", up, n)
}

func (o *ovCtx) panelDrift(env overview.Env) (overview.PanelAnswer, error) {
	items, _ := o.attDrift(env)
	if len(items) == 0 {
		note := "Every member runs the same configuration."
		if !o.cluster().Enabled {
			note = "One node: there is nothing to drift from."
		}
		return overview.PanelAnswer{State: "empty", Note: note}, nil
	}
	for i := range items {
		items[i].Action = &overview.Link{Label: "Open the cluster", Href: "#/live/cluster"}
	}
	return overview.PanelAnswer{Data: map[string]any{"items": items, "total": len(items)}}, nil
}

func (o *ovCtx) panelMembers(overview.Env) (overview.PanelAnswer, error) {
	cl := o.cluster()
	cols := []string{"Member", "Role", "Configuration", "Build"}
	words := map[string]string{"applied": "Applied", "pending": "Not there yet", "failed": "Failed", "drift": "Differs", "unknown": "No report"}
	var rows []map[string]any
	if !cl.Enabled {
		id := o.s.Engine.LoginIdentity()
		rows = append(rows, map[string]any{"href": "#/live/health", "tone": "ok", "cells": []string{id.Node, id.Role, "Applied", id.Version}})
	}
	for _, m := range cl.Members {
		tone := "ok"
		if m.State == "failed" || m.State == "unknown" {
			tone = "bad"
		} else if m.State == "drift" || m.State == "pending" {
			tone = "warn"
		}
		st := words[m.State]
		if st == "" {
			st = m.State
		}
		rows = append(rows, map[string]any{"href": "#/live/cluster", "tone": tone, "cells": []string{memberName(m.Name, m.ID), m.Role, st, m.Build}})
	}
	return overview.PanelAnswer{Data: map[string]any{"columns": cols, "rows": rows}}, nil
}

// panelComingUp lists what will happen in the next days without anyone
// acting: certificates that expire within 30 days. Temporary rules (ADR
// O7) and maintenance windows join it when they exist.
func (o *ovCtx) panelComingUp(overview.Env) (overview.PanelAnswer, error) {
	names := map[string]string{}
	if st := o.s.Engine.ConfigStore(); st != nil {
		for _, c := range st.Current().List(model.KindCertificate) {
			m := c.GetMeta()
			names[m.ID] = m.Name
		}
	}
	var items []overview.Item
	if certs, ok := o.s.Engine.ConfigRuntime()["certificates"].(map[string]any); ok {
		for id, c := range certs {
			m, _ := c.(map[string]any)
			days, ok := m["days_left"].(int)
			if !ok || days < 0 || days > 30 {
				continue
			}
			name := names[id]
			if name == "" {
				name = "A certificate"
			} else {
				name = "Certificate " + name
			}
			items = append(items, overview.Item{Severity: "info", Icon: "file-key", Text: name + " expires in " + plural(days, "day", "days"),
				Context: "Renew it or let it expire", Href: "#/certificates?open=" + id, Rank: 30 - days})
		}
	}
	// Temporary rules that end within seven days (ADR O7).
	for _, e := range o.list(model.KindFilterRule) {
		r := e.(*model.FilterRule)
		if !r.Enabled || r.EndsAt == nil {
			continue
		}
		left := time.Until(*r.EndsAt)
		if left <= 0 || left > 7*24*time.Hour {
			continue
		}
		href := "#/filter-rules?open=" + r.ID
		items = append(items, overview.Item{Severity: "info", Icon: "clock", Text: "Temporary rule " + r.Name + " ends",
			Context: r.EndsAt.Local().Format("Mon 15:04") + " · extend it or let it end", Href: href,
			Action: &overview.Link{Label: "Extend", Href: href}, Rank: 40 - int(left.Hours()/24)})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Rank > items[j].Rank })
	if len(items) == 0 {
		return overview.PanelAnswer{State: "empty", Note: "Nothing is due in the next 30 days."}, nil
	}
	return overview.PanelAnswer{Data: map[string]any{"items": items, "total": len(items)}}, nil
}

// panelResolved lists what went wrong and righted itself; the anomaly
// engine (ADR O2) records it, until then the panel says so.
func (o *ovCtx) panelResolved(env overview.Env) (overview.PanelAnswer, error) {
	var items []overview.Item
	for _, a := range o.detected("all") {
		if a.State != "closed" && a.State != "expected" || a.End.IsZero() && a.State == "closed" {
			continue
		}
		at := a.End
		if at.IsZero() {
			at = a.Last
		}
		if at.Before(env.From) || at.After(env.To) {
			continue
		}
		ctx := fmt.Sprintf("%s–%s (%s)", a.Start.Local().Format("15:04"), at.Local().Format("15:04"), roundDur(at.Sub(a.Start)))
		if a.State == "expected" && a.Expected != nil {
			ctx = "Marked expected by " + a.Expected.By
			if a.Expected.Reason != "" {
				ctx += ": " + a.Expected.Reason
			}
		}
		items = append(items, overview.Item{Severity: "ok", Icon: "circle-check", Text: a.Title, Context: ctx, Href: "#/live/anomalies?open=" + a.ID, Rank: int(at.Unix() / 60)})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Rank > items[j].Rank })
	if len(items) == 0 {
		return overview.PanelAnswer{State: "empty", Note: "Nothing went wrong and righted itself in this range."}, nil
	}
	total := len(items)
	if len(items) > 4 {
		items = items[:4]
	}
	return overview.PanelAnswer{Data: map[string]any{"items": items, "total": total}}, nil
}

func rank(sev string) int { return map[string]int{"warn": 1, "error": 2, "critical": 3}[sev] }

// roundDur says a duration the way a person would: 12 min, 3 h 5 min.
func roundDur(d time.Duration) string {
	m := int(d.Round(time.Minute).Minutes())
	if m < 60 {
		return fmt.Sprintf("%d min", max(m, 1))
	}
	if m%60 == 0 {
		return fmt.Sprintf("%d h", m/60)
	}
	return fmt.Sprintf("%d h %d min", m/60, m%60)
}

// changes compares the inventory since the caller's last visit (or a day
// ago), once per request.
func (o *ovCtx) changes(env overview.Env) (invsnap.Changes, bool, error) {
	o.chOnce.Do(func() {
		since := time.Now().Add(-24 * time.Hour)
		if t, ok := o.s.lastVisit(env.User); ok {
			since = t
		}
		o.ch, o.chBack, o.chErr = o.s.changesSince(since)
	})
	return o.ch, o.chBack, o.chErr
}

func (o *ovCtx) attNewDevices(env overview.Env) ([]overview.Item, error) {
	c, _, err := o.changes(env)
	if err != nil {
		return nil, nil // no snapshot yet: nothing to say
	}
	n := 0
	for _, e := range c.New {
		if e.Kind == "device" {
			n++
		}
	}
	if n == 0 {
		return nil, nil
	}
	return []overview.Item{{Severity: "info", Icon: "monitor", Text: plural(n, "new device", "new devices"), Href: "#/live/devices", Rank: 15}}, nil
}

// entryItem turns a difference into a list item with the one action that
// fits its kind.
func entryItem(e invsnap.Entry, gone bool) overview.Item {
	it := overview.Item{Severity: "info", Text: e.Label, Context: e.Detail, Href: e.Href}
	icons := map[string]string{"device": "monitor", "service": "plug", "tunnel": "lock-keyhole", "certificate": "file-key", "feed": "list-filter", "country": "globe", "network": "network"}
	it.Icon = icons[e.Kind]
	if gone {
		it.Severity = "warn"
		it.Context = "Not seen any more" + map[bool]string{true: " · " + e.Detail, false: ""}[e.Detail != ""]
		return it
	}
	switch e.Kind {
	case "device":
		it.Action = &overview.Link{Label: "Save as host", Href: "#/hosts?new=1&address=" + strings.SplitN(e.Detail, " ", 2)[0]}
	case "service":
		it.Action = &overview.Link{Label: "Add service", Href: "#/services?new=1"}
	case "country", "network":
		it.Action = &overview.Link{Label: "Show flows", Href: "#/live/flows"}
	}
	if e.Was != "" {
		it.Context = e.Was + " → " + e.Detail
	}
	return it
}

// panelDifferent is "What is different": new and gone since the last
// visit, and the rule base's hygiene.
func (o *ovCtx) panelDifferent(env overview.Env) (overview.PanelAnswer, error) {
	type tab struct {
		ID    string          `json:"id"`
		Label string          `json:"label"`
		Count int             `json:"count"`
		Items []overview.Item `json:"items"`
		Empty string          `json:"empty"`
	}
	top := func(items []overview.Item) []overview.Item {
		if len(items) > 3 {
			return items[:3]
		}
		return items
	}
	c, back, err := o.changes(env)
	var newItems, goneItems []overview.Item
	note := ""
	if err == nil {
		for _, e := range append(append([]invsnap.Entry{}, c.New...), c.Changed...) {
			newItems = append(newItems, entryItem(e, false))
		}
		for _, e := range c.Gone {
			goneItems = append(goneItems, entryItem(e, true))
		}
		note = "Compared with " + c.Since.Local().Format("Jan 2 15:04")
		if back {
			note += ", the oldest snapshot kept"
		}
	} else {
		note = "The first inventory snapshot is taken two minutes after the start; New and Gone fill from then."
	}
	hyg := o.hygiene()
	tabs := []tab{
		{ID: "new", Label: "New", Count: len(newItems), Items: top(newItems), Empty: "Nothing new since then."},
		{ID: "gone", Label: "Gone", Count: len(goneItems), Items: top(goneItems), Empty: "Nothing has gone missing."},
		{ID: "hygiene", Label: "Policy hygiene", Count: len(hyg), Items: top(hyg), Empty: "Every rule has matched and names what it is for."},
	}
	return overview.PanelAnswer{Note: note, Data: map[string]any{"tabs": tabs, "seen": "/api/v1/changes/seen"}}, nil
}

// hygiene lists rules worth a look: never matched (with counters on),
// allowing any service from any source, without a description.
func (o *ovCtx) hygiene() []overview.Item {
	cs := o.s.Engine.ConfigStore()
	if cs == nil {
		return nil
	}
	hits := map[string]uint64{}
	for _, r := range o.snapshot().ModelRules {
		hits[r.ID] = r.Packets
	}
	var out []overview.Item
	for _, e := range cs.Current().List(model.KindFilterRule) {
		r := e.(*model.FilterRule)
		if !r.Enabled {
			continue
		}
		href := "#/filter-rules?open=" + r.ID
		if p, ok := hits[r.ID]; ok && p == 0 {
			out = append(out, overview.Item{Severity: "info", Icon: "shield", Text: "Rule " + r.Name + " never matched", Context: "Since its counters started", Href: href,
				Action: &overview.Link{Label: "Open the rule", Href: href}})
		}
		if r.Action == "accept" && len(r.FromAddresses) == 0 && r.FromLocations.Empty() && len(r.Services) == 0 && (r.Protocol == "any" || r.Protocol == "") {
			out = append(out, overview.Item{Severity: "warn", Icon: "shield", Text: "Rule " + r.Name + " allows any service from anywhere", Context: "Name what it is for", Href: href,
				Action: &overview.Link{Label: "Open the rule", Href: href}})
		}
		if strings.TrimSpace(r.Description) == "" {
			out = append(out, overview.Item{Severity: "info", Icon: "shield", Text: "Rule " + r.Name + " says nothing about what it is for", Context: "No description", Href: href,
				Action: &overview.Link{Label: "Open the rule", Href: href}})
		}
	}
	return out
}

// panelAreas is one status line per area overview: its attention line's
// worst item, or that it is normal.
func (o *ovCtx) panelAreas(env overview.Env) (overview.PanelAnswer, error) {
	src := o.sources()
	var rows []overview.Item
	for _, d := range overview.Sorted(o.s.overviewDefs()) {
		if d.Area == "home" || d.Area == "sites" {
			continue
		}
		var worst *overview.Item
		for _, name := range d.Attention {
			f := src.Attention[name]
			if f == nil {
				continue
			}
			items, err := f(env)
			if err != nil {
				continue
			}
			for i := range items {
				if worst == nil || items[i].Rank > worst.Rank {
					worst = &items[i]
				}
			}
		}
		it := overview.Item{Severity: "ok", Icon: "circle-check", Text: d.Title, Context: d.Normal, Href: d.Href}
		if worst != nil {
			it.Severity, it.Context = worst.Severity, worst.Text
		}
		rows = append(rows, it)
	}
	if len(rows) == 0 {
		return overview.PanelAnswer{State: "empty", Note: "The area overviews list here as they are defined."}, nil
	}
	return overview.PanelAnswer{Data: map[string]any{"items": rows, "total": len(rows)}}, nil
}
