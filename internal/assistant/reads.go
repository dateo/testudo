package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/anomaly"
	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/ddns"
	"github.com/noahzmr/testudo/internal/diagnose"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/policylookup"
)

// Reads are the node's read-only paths the troubleshooting tools use
// (ADR 0034, AI2, slice 3): the same code as the console's routes. Each
// may be nil; its tool then says it cannot be checked on this node.
type Reads struct {
	State func() *confstore.State
	// Where is the node's site and node in a state.
	Where     func(st *confstore.State) (site, node string)
	Protected func() []int
	// Cluster are those of Protected that are the cluster's own.
	Cluster   func() []int
	Diagnose  func(ctx context.Context, q diagnose.Query) (diagnose.Report, error)
	Log       func(n int) []diagnose.LogRecord
	Anomalies func() []anomaly.Anomaly
	// Preview validates ops against a copy of the store and answers the
	// state they would make; Plan renders it and runs the stages' dry runs
	// (slice 4). Nothing is committed by either.
	Preview func(actor string, ops []confstore.Op) (*confstore.State, []confstore.Change, error)
	Plan    func(ctx context.Context, actor string, ops []confstore.Op) error
	// NACImpact is the sessions a candidate state would answer differently
	// (slice 5).
	NACImpact func(st *confstore.State) ([]NACChange, error)
	// DynamicDNS is each dynamic DNS entry's state on this node, by id
	// (ADR 0035, DD3).
	DynamicDNS func() map[string]ddns.Status
}

// evidence is a tool result a surface may show: only what a tool returned
// in the turn becomes a DiagnoseResult or an EvidenceList item.
type evidence struct {
	ID, Kind, Title, Detail, State string
	Time                           time.Time
	Diag                           *diagnose.Report
	Lookup                         *policylookup.Result
	Query                          diagnose.Query
}

func (t *turn) keep(e evidence) string {
	t.evidence[e.ID] = e
	return e.ID
}

// readTools are the troubleshooting tools: the model's objects (as the
// person, narrowed by what each kind shows to AI) and the diagnostics.
func readTools(s *Service) []Tool {
	reads := func() *Reads {
		if s.Reads == nil {
			return &Reads{}
		}
		return s.Reads
	}
	state := func() (*confstore.State, error) {
		r := reads()
		if r.State == nil {
			return nil, fmt.Errorf("the configuration model is not available on this node")
		}
		return r.State(), nil
	}
	feature := authz.Feature{Name: "assistant", MaxRisk: "high"}
	siteOf := func(st *confstore.State) func(string) string {
		return func(node string) string {
			if n, ok := st.Get(model.KindClusterNode, node); ok {
				return n.(*model.ClusterNode).Site.ID
			}
			return ""
		}
	}
	// visible decides one object as the person; personal says whether its
	// personal fields may be shown.
	visible := func(t *turn, st *confstore.State, e model.Entity) (ok, personal bool) {
		info, found := model.Lookup(string(e.Kind()))
		if !found {
			return false, false
		}
		m := e.GetMeta()
		req := authz.Request{Resource: info.Desc.Perm, Action: "view", Scope: m.Scope, Object: e, Principal: t.p.Name}
		if !authz.DecideAI(t.p.Perms, feature, info, req, siteOf(st)).Allow {
			return false, false
		}
		req.Action = "view.personal"
		return true, authz.Decide(t.p.Perms, req, siteOf(st)).Allow
	}
	kindsShown := func() []string {
		var out []string
		for _, k := range model.Kinds() {
			if k.Desc.AI != "" && k.Desc.AI != "none" {
				out = append(out, string(k.Kind))
			}
		}
		sort.Strings(out)
		return out
	}
	enum, _ := json.Marshal(kindsShown())

	search := Tool{
		Name:        "search_objects",
		Description: "Find objects of the configuration (hosts, rules, zones, interfaces, scopes…) by name, address or description. Returns obj:<id> with kind and name.",
		Params: json.RawMessage(`{"type":"object","properties":{"query":{"type":"string","description":"A name, address or words of the description"},` +
			`"kind":{"type":"string","enum":` + string(enum) + `}},"required":["query"],"additionalProperties":false}`),
		Resource: "settings.assistant", Action: "view", Sensitivity: "personal", Risk: "low", Intents: []string{"troubleshoot", "troubleshoot-core", "explain"}, TextArgs: []string{"query"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct{ Query, Kind string }
			if err := json.Unmarshal(args, &a); err != nil || strings.TrimSpace(a.Query) == "" {
				return Result{}, fmt.Errorf("search_objects needs a query")
			}
			st, err := state()
			if err != nil {
				return Result{}, err
			}
			q := strings.ToLower(strings.TrimSpace(a.Query))
			var b strings.Builder
			var ids []string
			for _, k := range model.Kinds() {
				if (a.Kind != "" && string(k.Kind) != a.Kind) || k.Desc.AI == "" || k.Desc.AI == "none" {
					continue
				}
				for _, e := range st.List(k.Kind) {
					if len(ids) == 12 {
						break
					}
					if !matches(e, q) {
						continue
					}
					if ok, _ := visible(t, st, e); !ok {
						continue
					}
					m := e.GetMeta()
					id := t.keep(evidence{ID: "obj:" + m.ID, Kind: "object", Title: string(k.Kind) + " " + m.Name, Detail: firstSentences(m.Description, 1)})
					t.objKind[m.ID] = k.Kind
					fmt.Fprintf(&b, "- %s | %s | %s\n", id, k.Kind, m.Name)
					ids = append(ids, id)
				}
			}
			if len(ids) == 0 {
				b.WriteString("Nothing found that the person may see.\n")
			}
			return Result{ForModel: t.data("search_objects", b.String()), IDs: ids, Label: fmt.Sprintf("Searched the configuration for %q", a.Query)}, nil
		},
	}

	get := Tool{
		Name:        "get_object",
		Description: "Read one object of the configuration by its ID (obj:<id> from search_objects or another tool), with secrets and fields hidden from AI left out.",
		Params:      json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"],"additionalProperties":false}`),
		Resource:    "settings.assistant", Action: "view", Sensitivity: "personal", Risk: "low", Intents: []string{"troubleshoot", "explain"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct{ ID string }
			if err := json.Unmarshal(args, &a); err != nil || a.ID == "" {
				return Result{}, fmt.Errorf("get_object needs an id")
			}
			st, err := state()
			if err != nil {
				return Result{}, err
			}
			id := strings.TrimPrefix(a.ID, "obj:")
			e := findObject(st, id)
			if e == nil {
				return Result{ForModel: t.data("get_object", "No object "+a.ID+"."), Label: "Looked for " + a.ID}, nil
			}
			ok, personal := visible(t, st, e)
			if !ok {
				return Result{ForModel: t.data("get_object", "The person may not see "+a.ID+"."), Label: "Not permitted: " + a.ID}, nil
			}
			b, _ := json.Marshal(model.Redact(e, model.ForAI, personal))
			body := string(b)
			if len(body) > t.limits.docChars/2 {
				body = body[:t.limits.docChars/2] + "…[cut]"
			}
			m := e.GetMeta()
			t.objKind[m.ID] = e.Kind()
			t.keep(evidence{ID: "obj:" + m.ID, Kind: "object", Title: string(e.Kind()) + " " + m.Name, Detail: firstSentences(m.Description, 1)})
			return Result{ForModel: t.data("obj:"+m.ID, "result obj:"+m.ID+"\n"+string(e.Kind())+" "+body), IDs: []string{"obj:" + m.ID}, Label: "Read " + string(e.Kind()) + " " + m.Name}, nil
		},
	}

	refs := Tool{
		Name:        "references",
		Description: "What an object uses (direction uses) or what uses it (used_by): rules that name a host, the zone of an interface, objects made with it.",
		Params: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","description":"obj:<id>"},"direction":{"type":"string","enum":["uses","used_by"]}},` +
			`"required":["id","direction"],"additionalProperties":false}`),
		Resource: "settings.assistant", Action: "view", Sensitivity: "none", Risk: "low", Intents: []string{"troubleshoot", "explain"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct{ ID, Direction string }
			if err := json.Unmarshal(args, &a); err != nil || a.ID == "" {
				return Result{}, fmt.Errorf("references needs an id and a direction")
			}
			st, err := state()
			if err != nil {
				return Result{}, err
			}
			id := strings.TrimPrefix(a.ID, "obj:")
			e := findObject(st, id)
			if e == nil {
				return Result{ForModel: t.data("references", "No object "+a.ID+"."), Label: "Looked for " + a.ID}, nil
			}
			if ok, _ := visible(t, st, e); !ok {
				return Result{ForModel: t.data("references", "The person may not see "+a.ID+"."), Label: "Not permitted: " + a.ID}, nil
			}
			if a.Direction != "uses" {
				a.Direction = "used_by"
			}
			list, err := st.References(e.Kind(), id, a.Direction, 1)
			if err != nil {
				return Result{}, err
			}
			var b strings.Builder
			var ids []string
			hidden := 0
			for _, r := range list {
				o := findObject(st, r.ID)
				if o == nil {
					continue
				}
				if ok, _ := visible(t, st, o); !ok {
					hidden++
					continue
				}
				if len(ids) == 20 {
					break
				}
				rid := t.keep(evidence{ID: "obj:" + r.ID, Kind: "object", Title: string(r.Kind) + " " + r.Name, Detail: strings.TrimSpace(r.Field + " " + r.Via)})
				t.objKind[r.ID] = r.Kind
				fmt.Fprintf(&b, "- %s | %s %s | field %s %s\n", rid, r.Kind, r.Name, r.Field, r.Via)
				ids = append(ids, rid)
			}
			if hidden > 0 {
				fmt.Fprintf(&b, "%d more the person may not see.\n", hidden)
			}
			if len(ids) == 0 && hidden == 0 {
				b.WriteString("None.\n")
			}
			return Result{ForModel: t.data("references", b.String()), IDs: ids, Label: "Looked up what " + a.Direction + " " + e.GetMeta().Name}, nil
		},
	}

	connParams := json.RawMessage(`{"type":"object","properties":{"src":{"type":"string","description":"Source address"},"dst":{"type":"string","description":"Destination address"},` +
		`"proto":{"type":"string","enum":["tcp","udp","icmp","any"]},"port":{"type":"integer","minimum":0,"maximum":65535}},"required":["src","dst"],"additionalProperties":false}`)
	type conn struct {
		Src, Dst, Proto string
		Port            int
	}
	parseConn := func(args json.RawMessage) (conn, netip.Addr, netip.Addr, error) {
		var c conn
		if err := json.Unmarshal(args, &c); err != nil {
			return c, netip.Addr{}, netip.Addr{}, fmt.Errorf("src and dst are addresses")
		}
		src, err1 := netip.ParseAddr(strings.TrimSpace(c.Src))
		dst, err2 := netip.ParseAddr(strings.TrimSpace(c.Dst))
		if err1 != nil || err2 != nil {
			return c, src, dst, fmt.Errorf("src and dst are addresses such as 10.1.0.20; find a host's address with search_objects first")
		}
		if c.Proto == "" {
			c.Proto = "tcp"
		}
		return c, src, dst, nil
	}

	lookupParams := json.RawMessage(strings.Replace(string(connParams), `"port":{"type":"integer","minimum":0,"maximum":65535}}`,
		`"port":{"type":"integer","minimum":0,"maximum":65535},"src_zone":{"type":"string","description":"The source zone's name, when the address lies in no interface's network"},`+
			`"dst_zone":{"type":"string","description":"The destination zone's name, such as wan for the internet"}}`, 1))
	lookup := Tool{
		Name:        "policy_lookup",
		Description: "Which filter rule a new connection meets, from the configuration: verdict, the rule, why, rules that might match, zones and NAT. Name the zone of an address outside the firewall's networks (wan for the internet).",
		Params:      lookupParams,
		Resource:    "firewall.filter_rule", Action: "view", Sensitivity: "none", Risk: "low", Intents: []string{"troubleshoot", "troubleshoot-core"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			c, src, dst, err := parseConn(args)
			if err != nil {
				return Result{}, err
			}
			st, err := state()
			if err != nil {
				return Result{}, err
			}
			var z struct {
				SrcZone string `json:"src_zone"`
				DstZone string `json:"dst_zone"`
			}
			_ = json.Unmarshal(args, &z)
			q := policylookup.Query{Src: src, Dst: dst, Proto: c.Proto, Port: c.Port, SrcZone: z.SrcZone, DstZone: z.DstZone}
			if r := reads(); r.Where != nil {
				q.SiteID, q.NodeID = r.Where(st)
			}
			if r := reads(); r.Protected != nil {
				q.ProtectedTCPPorts = r.Protected()
				if r.Cluster != nil {
					q.ClusterTCPPorts = r.Cluster()
				}
			}
			res, err := policylookup.Lookup(st, q)
			if err != nil {
				return Result{}, err
			}
			t.n++
			id := fmt.Sprintf("lookup:%d", t.n)
			var b strings.Builder
			fmt.Fprintf(&b, "result %s: verdict %s", id, res.Verdict)
			if res.Rule != nil {
				fmt.Fprintf(&b, ", by rule %q (obj:%s)", res.Rule.Name, res.Rule.ID)
			}
			if res.Default != "" {
				fmt.Fprintf(&b, ", by default: %s", res.Default)
			}
			fmt.Fprintf(&b, "\nzones: %s → %s\n", or(res.SrcZone, "?"), or(res.DstZone, "?"))
			for _, w := range res.Because {
				fmt.Fprintf(&b, "because: %s\n", w)
			}
			for _, m := range res.Maybe {
				fmt.Fprintf(&b, "might match: %q (obj:%s) if %s\n", m.Rule.Name, m.Rule.ID, m.If)
			}
			if res.NAT != nil {
				fmt.Fprintf(&b, "nat: %q translates to %s\n", res.NAT.Name, res.NAT.To)
			}
			t.keep(evidence{ID: id, Kind: "lookup", Lookup: &res, Query: diagnose.Query{Src: c.Src, Dst: c.Dst, Proto: c.Proto, Port: c.Port},
				Title: fmt.Sprintf("Policy lookup %s → %s", c.Src, portOf(c.Dst, c.Port)), State: res.Verdict})
			return Result{ForModel: t.data("policy_lookup", b.String()), IDs: []string{id}, Label: fmt.Sprintf("Looked up the policy for %s → %s", c.Src, portOf(c.Dst, c.Port))}, nil
		},
	}

	diag := Tool{
		Name:        "diagnose",
		Description: "Follow one connection through the node as the kernel and the configuration see it: route, zones, NAT, the deciding rule, inspection, threat lists, logged packets, tracked connections. Returns a verdict and the step that stops it.",
		Params:      connParams,
		Resource:    "firewall.filter_rule", Action: "view", Sensitivity: "none", Risk: "low", Intents: []string{"troubleshoot", "troubleshoot-core"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			c, _, _, err := parseConn(args)
			if err != nil {
				return Result{}, err
			}
			r := reads()
			if r.Diagnose == nil {
				return Result{}, fmt.Errorf("this node cannot diagnose connections")
			}
			q := diagnose.Query{Src: c.Src, Dst: c.Dst, Proto: c.Proto, Port: c.Port}
			rep, err := r.Diagnose(ctx, q)
			if err != nil {
				return Result{}, err
			}
			t.n++
			id := fmt.Sprintf("diag:%d", t.n)
			var b strings.Builder
			fmt.Fprintf(&b, "result %s: verdict %s", id, rep.Verdict)
			if rep.Where != "" {
				fmt.Fprintf(&b, ", stopped at %s", rep.Where)
			}
			b.WriteString("\n")
			for _, s := range rep.Steps {
				fmt.Fprintf(&b, "- %s [%s]: %s\n", s.Title, s.State, s.Text)
				for _, it := range s.Items {
					if len(it) > 200 {
						it = it[:200]
					}
					fmt.Fprintf(&b, "    %s\n", it)
				}
			}
			t.keep(evidence{ID: id, Kind: "diagnose", Diag: &rep, Query: q, Title: fmt.Sprintf("Diagnose %s → %s", c.Src, portOf(c.Dst, c.Port)), State: rep.Verdict})
			return Result{ForModel: t.data("diagnose", b.String()), IDs: []string{id}, Label: fmt.Sprintf("Diagnosed %s → %s", c.Src, portOf(c.Dst, c.Port))}, nil
		},
	}

	logs := Tool{
		Name:        "logs_query",
		Description: "Packets the firewall logged, newest first, filtered by address, port, rule name or action (accept, drop, reject). Returns log:<n> records.",
		Params: json.RawMessage(`{"type":"object","properties":{"address":{"type":"string","description":"Source or destination address"},"port":{"type":"integer"},` +
			`"rule":{"type":"string"},"action":{"type":"string","enum":["accept","drop","reject"]},"limit":{"type":"integer","minimum":1,"maximum":20}},"additionalProperties":false}`),
		Resource: "firewall.filter_rule", Action: "view", Sensitivity: "none", Risk: "low", Intents: []string{"troubleshoot", "troubleshoot-core"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct {
				Address, Rule, Action string
				Port, Limit           int
			}
			if err := json.Unmarshal(args, &a); err != nil {
				return Result{}, fmt.Errorf("logs_query: %v", err)
			}
			r := reads()
			if r.Log == nil {
				return Result{}, fmt.Errorf("the firewall log is not available on this node")
			}
			if a.Limit <= 0 || a.Limit > 20 {
				a.Limit = 10
			}
			var b strings.Builder
			var ids []string
			total := 0
			for _, rec := range r.Log(2000) {
				if (a.Address != "" && rec.Src != a.Address && rec.Dst != a.Address) || (a.Port != 0 && rec.DstPort != a.Port) ||
					(a.Rule != "" && !strings.EqualFold(rec.Rule, a.Rule)) || (a.Action != "" && !strings.EqualFold(rec.Action, a.Action)) {
					continue
				}
				total++
				if len(ids) == a.Limit {
					continue
				}
				t.n++
				id := t.keep(evidence{ID: fmt.Sprintf("log:%d", t.n), Kind: "log", Time: rec.Time, State: rec.Action,
					Title:  fmt.Sprintf("%s %s %s → %s", strings.ToUpper(rec.Action), rec.Proto, rec.Src, portOf(rec.Dst, rec.DstPort)),
					Detail: "rule " + or(rec.Rule, "default")})
				fmt.Fprintf(&b, "- %s | %s | %s %s %s → %s | rule %s\n", id, rec.Time.UTC().Format(time.RFC3339), rec.Action, rec.Proto, rec.Src, portOf(rec.Dst, rec.DstPort), or(rec.Rule, "default"))
				ids = append(ids, id)
			}
			if total > len(ids) {
				fmt.Fprintf(&b, "%d records match; %d shown.\n", total, len(ids))
			}
			if total == 0 {
				b.WriteString("No logged packets match. Only rules that log, and drops of zones that log, appear here.\n")
			}
			return Result{ForModel: t.data("logs_query", b.String()), IDs: ids, Label: "Searched the firewall log"}, nil
		},
	}

	anoms := Tool{
		Name:        "anomalies",
		Description: "What the engine detected as unusual now: latency, jitter, packet loss, DNS timing, retransmissions, drops, route changes, gateway loss. Returns anomaly:<id> records.",
		Params:      json.RawMessage(`{"type":"object","properties":{"area":{"type":"string","description":"An area such as interfaces, routing, dns, firewall"}},"additionalProperties":false}`),
		Resource:    "settings.assistant", Action: "view", Sensitivity: "none", Risk: "low", Intents: []string{"troubleshoot", "troubleshoot-core"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct{ Area string }
			_ = json.Unmarshal(args, &a)
			r := reads()
			if r.Anomalies == nil {
				return Result{}, fmt.Errorf("anomaly detection is not available on this node")
			}
			var b strings.Builder
			var ids []string
			for _, an := range r.Anomalies() {
				if an.State == "closed" || (a.Area != "" && !strings.EqualFold(an.Area, a.Area)) || len(ids) == 15 {
					continue
				}
				detail := an.Severity
				if an.Usual != 0 || an.Value != 0 {
					detail += fmt.Sprintf(", now %s where %s is usual", num(an.Value), num(an.Usual))
				}
				id := t.keep(evidence{ID: "anomaly:" + an.ID, Kind: "anomaly", Title: an.Title, Detail: detail, State: an.Severity, Time: an.Start})
				fmt.Fprintf(&b, "- %s | %s | %s | %s | since %s\n", id, an.Severity, or(an.Area, "-"), an.Title, an.Start.UTC().Format(time.RFC3339))
				ids = append(ids, id)
			}
			if len(ids) == 0 {
				b.WriteString("Nothing unusual is open.\n")
			}
			return Result{ForModel: t.data("anomalies", b.String()), IDs: ids, Label: "Looked at the anomalies"}, nil
		},
	}
	ddnsState := Tool{
		Name: "dynamic_dns_state",
		Description: "The dynamic DNS entries (names kept pointed at a line whose address changes) and what each did on this node: the address published, the address the line has now, " +
			"the last update, the provider's answer, failures and back-off, whether the provider stopped it, and whether the HA partner updates instead. Returns obj:<id> records of the entries.",
		Params:   json.RawMessage(`{"type":"object","properties":{"name":{"type":"string","description":"Part of an entry's name or of a host name it keeps; empty is all"}},"additionalProperties":false}`),
		Resource: "services.dynamic_dns", Action: "view", Sensitivity: "none", Risk: "low", Intents: []string{"troubleshoot-names", "troubleshoot"}, TextArgs: []string{"name"},
		Run: func(ctx context.Context, t *turn, args json.RawMessage) (Result, error) {
			var a struct{ Name string }
			_ = json.Unmarshal(args, &a)
			st, err := state()
			if err != nil {
				return Result{}, err
			}
			r := reads()
			status := map[string]ddns.Status{}
			if r.DynamicDNS != nil {
				status = r.DynamicDNS()
			}
			q := strings.ToLower(strings.TrimSpace(a.Name))
			var b strings.Builder
			var ids []string
			for _, o := range st.List(model.KindDynamicDNS) {
				ok, personal := visible(t, st, o)
				if !ok {
					continue
				}
				// What an AI feature may see of the entry, and nothing more.
				red, _ := model.Redact(o, model.ForAI, personal).(*model.DynamicDNS)
				if red == nil {
					continue
				}
				if q != "" && !strings.Contains(strings.ToLower(red.Name+" "+strings.Join(red.Hostnames, " ")), q) {
					continue
				}
				s, known := status[red.ID]
				state := "not looked at on this node yet"
				switch {
				case !red.Enabled:
					state = "disabled"
				case known && s.Stopped:
					state = "stopped: the provider refused; nothing is sent until the entry or its credential changes"
				case known && s.Role == "partner":
					state = "the HA partner holds the address and updates"
				case known && s.Role == "no address":
					state = "no address: " + s.Error
				case known && s.Failures > 0:
					state = fmt.Sprintf("%d updates failed in a row, next try %s", s.Failures, s.NextTry.UTC().Format(time.RFC3339))
				case known && s.Published != "" && s.Published != s.Current:
					state = "the published address is not the current one"
				case known:
					state = "current"
				}
				detail := fmt.Sprintf("published %s, now %s", or(s.Published, "nothing"), or(s.Current, "unknown"))
				// An entry is an object of the model: its evidence opens its
				// sheet, with its state on this node.
				id := t.keep(evidence{ID: "obj:" + red.ID, Kind: "object", Title: string(model.KindDynamicDNS) + " " + red.Name, Detail: detail, State: state, Time: s.UpdatedAt})
				fmt.Fprintf(&b, "- %s | %s | provider %s | names %s | %s | published %s | current %s | last update %s | answer %s | %s\n",
					id, red.Name, red.Provider, strings.Join(red.Hostnames, ", "), state, or(s.Published, "-"), or(s.Current, "-"),
					when(s.UpdatedAt), or(s.Answer, "-"), or(s.Warning, ""))
				ids = append(ids, id)
			}
			if len(ids) == 0 {
				b.WriteString("No dynamic DNS entry matches, or none the person may see.\n")
			}
			return Result{ForModel: t.data("dynamic_dns_state", b.String()), IDs: ids, Label: "Looked at dynamic DNS"}, nil
		},
	}
	return []Tool{search, get, refs, lookup, diag, logs, anoms, ddnsState}
}

// matches: a name, an address or words of the description.
func matches(e model.Entity, q string) bool {
	m := e.GetMeta()
	if strings.Contains(strings.ToLower(m.Name), q) || strings.Contains(strings.ToLower(m.Description), q) {
		return true
	}
	if h, ok := e.(*model.Host); ok {
		for _, a := range h.Addresses {
			if a == q {
				return true
			}
		}
	}
	return false
}

// findObject finds an object by its ID whatever its kind.
func findObject(st *confstore.State, id string) model.Entity {
	for _, k := range model.Kinds() {
		if e, ok := st.Get(k.Kind, id); ok {
			return e
		}
	}
	return nil
}

func or(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func portOf(addr string, port int) string {
	if port == 0 {
		return addr
	}
	if strings.Contains(addr, ":") {
		return "[" + addr + "]:" + strconv.Itoa(port)
	}
	return addr + ":" + strconv.Itoa(port)
}

func num(f float64) string { return strconv.FormatFloat(f, 'g', 4, 64) }

// when is a time for the model, or "-".
func when(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.UTC().Format(time.RFC3339)
}
