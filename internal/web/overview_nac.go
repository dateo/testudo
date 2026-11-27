package web

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/noahzmr/testudo/internal/logstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/overview"
)

// The Network access overview (docs/development/design-system/nac, NAC-Overview;
// internal/overview/defs/nac.json): where network access applies and how
// strictly, who is on the network now and how, what Monitor would have
// done, and the recent rejects with their reason.

var modeWords = map[string]string{model.NACOff: "Off", model.NACMonitor: "Monitor", model.NACEnforce: "Enforce"}

func (o *ovCtx) nacSources(src overview.Sources) {
	a, k, p := src.Attention, src.KPI, src.Panel
	e := o.s.Engine
	a["nac.attention"] = func(env overview.Env) ([]overview.Item, error) {
		var out []overview.Item
		plan := e.NACPlan()
		if plan == nil {
			return nil, nil
		}
		if q := len(plan.Quarantined()); q > 0 {
			out = append(out, overview.Item{Severity: "bad", Icon: "shield-alert", Rank: 40, Text: plural(q, "endpoint", "endpoints") + " in quarantine",
				Href: "#/nac-endpoints"})
		}
		wouldRegister := 0
		for _, s := range e.NACSessionsAll() {
			if s.Decision.Mode == model.NACMonitor && s.Decision.WouldHave == "registration" {
				wouldRegister++
			}
		}
		if wouldRegister > 0 {
			out = append(out, overview.Item{Severity: "warn", Icon: "triangle-alert", Rank: 25,
				Text: plural(wouldRegister, "unknown device", "unknown devices") + " on Monitor ports would be sent to registration", Href: "#/live/nac-sessions"})
		}
		seen := map[string]bool{}
		for _, s := range e.NACSessionsAll() {
			seen[s.Decision.Client] = true
		}
		for _, c := range plan.Clients {
			if !c.AccountingOnly && plan.AccessEnabled() && !seen[c.Name] {
				out = append(out, overview.Item{Severity: "info", Icon: "radio", Rank: 10, Text: c.Name + " has no session on this node",
					Href: "#/radius-clients/" + c.ID})
			}
		}
		for _, f := range plan.Findings {
			out = append(out, overview.Item{Severity: "warn", Icon: "triangle-alert", Rank: 20, Text: f.Message})
		}
		if eng := e.NACEngine(); eng["build"] != "ok" && plan.Enabled() {
			out = append(out, overview.Item{Severity: "bad", Icon: "circle-x", Rank: 50, Text: fmt.Sprint(eng["build"]), Href: "#/live/nac-settings"})
		}
		return out, nil
	}
	k["nac.authenticated"] = func(env overview.Env) (overview.KPIValue, error) {
		ss := e.NACSessionsAll()
		by := map[string]int{}
		for _, s := range ss {
			by[s.Decision.Method]++
		}
		foot := "no session yet"
		if len(ss) > 0 {
			foot = fmt.Sprintf("EAP-TLS %d%% · MAB %d%%", by["eap-tls"]*100/len(ss), by["mab"]*100/len(ss))
		}
		return kv(strconv.Itoa(len(ss)), "sessions now", foot), nil
	}
	k["nac.quarantined"] = func(env overview.Env) (overview.KPIValue, error) {
		plan := e.NACPlan()
		n := 0
		if plan != nil {
			n = len(plan.Quarantined())
		}
		return kv(strconv.Itoa(n), "", "endpoints Testudo has quarantined"), nil
	}
	k["nac.enforced"] = func(env overview.Env) (overview.KPIValue, error) {
		plan := e.NACPlan()
		if plan == nil || len(plan.Scopes) == 0 {
			return kv("–", "", "no scope yet: network access is off everywhere"), nil
		}
		by := map[string]int{}
		for _, s := range plan.Scopes {
			by[s.Mode]++
		}
		n := len(plan.Scopes)
		return kv(fmt.Sprintf("%d%%", by[model.NACEnforce]*100/n), "of scopes",
			fmt.Sprintf("Monitor %d%% · Off %d%%", by[model.NACMonitor]*100/n, by[model.NACOff]*100/n)), nil
	}
	p["nac.scopes"] = func(env overview.Env) (overview.PanelAnswer, error) {
		plan := e.NACPlan()
		if plan == nil || len(plan.Scopes) == 0 {
			return emptyPanel("No scope yet. Network access is Off until a scope sets Monitor or Enforce.")
		}
		count := map[string]int{}
		for _, s := range e.NACSessionsAll() {
			count[s.Decision.Scope]++
		}
		var rows []map[string]any
		for _, s := range plan.Scopes {
			tone := map[string]string{model.NACEnforce: "ok", model.NACMonitor: "warn"}[s.Mode]
			rows = append(rows, row("#/nac-scopes/"+s.ID, tone, s.Name, appliesWords(s.Applies), modeWords[s.Mode], strconv.Itoa(count[s.Name])))
		}
		return tablePanel([]string{"Scope", "Kind", "Mode", "Sessions"}, rows, "")
	}
	p["nac.methods"] = func(env overview.Env) (overview.PanelAnswer, error) {
		by := map[string]int{}
		for _, s := range e.NACSessionsAll() {
			by[s.Decision.Method]++
		}
		var rows []map[string]any
		for _, m := range []struct{ key, label string }{{"eap-tls", "EAP-TLS"}, {"mab", "MAB"}, {"peap", "PEAP"}, {"ttls", "EAP-TTLS"}} {
			if by[m.key] > 0 || m.key == "eap-tls" || m.key == "mab" {
				rows = append(rows, map[string]any{"label": m.label, "value": by[m.key]})
			}
		}
		return barsPanel(rows, "No session yet.")
	}
	p["nac.monitor"] = func(env overview.Env) (overview.PanelAnswer, error) {
		would := map[string]int{}
		same := 0
		for _, s := range e.NACSessionsAll() {
			if s.Decision.Mode != model.NACMonitor {
				continue
			}
			if s.Decision.WouldHave == "role "+s.Decision.Role {
				same++
				continue
			}
			would[s.Decision.WouldHave]++
		}
		var items []overview.Item
		keys := make([]string, 0, len(would))
		for w := range would {
			keys = append(keys, w)
		}
		sort.Strings(keys)
		for _, w := range keys {
			sev := "warn"
			if w == "reject" {
				sev = "bad"
			}
			items = append(items, overview.Item{Severity: sev, Text: fmt.Sprintf("%s would get %s", plural(would[w], "session", "sessions"), w), Href: "#/live/nac-sessions"})
		}
		if same > 0 {
			items = append(items, overview.Item{Severity: "ok", Text: plural(same, "session", "sessions") + " would get the same role as today"})
		}
		return listPanel(items, "No port or Wi-Fi network is in Monitor mode.")
	}
	p["nac.rejects"] = func(env overview.Env) (overview.PanelAnswer, error) {
		ls := e.Logs()
		if ls == nil {
			return emptyPanel("This node keeps no logs.")
		}
		recs, _, err := ls.Find(env.Ctx, logstore.Query{Category: "nac", Q: "action:reject", From: env.From, To: env.To, Limit: 8})
		if err != nil {
			return overview.PanelAnswer{}, err
		}
		var items []overview.Item
		for _, r := range recs {
			who := r.Src
			if id, _ := r.Extra["identity"].(string); id != "" {
				who = id
			}
			items = append(items, overview.Item{Severity: "bad", Text: who + " · " + r.InIface, Context: r.Message,
				Since: r.Time.Local().Format(time.Kitchen), Href: "#/live/logs?category=nac&q=action%3Areject"})
		}
		return listPanel(items, "No reject in this range.")
	}
}

func appliesWords(a string) string {
	return map[string]string{"site": "Site", "zone": "Zone", "ssid": "Wi-Fi network", "switch": "Switch", "ports": "Switch ports"}[a]
}
