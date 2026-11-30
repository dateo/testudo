// Package diagnose answers "why can't A reach B": it follows one
// connection through the node as the kernel and the model see it, step by
// step, each with its evidence and where to look further
// (docs/references/history/webui-concept-3.md §9).
//
// The steps: the route the kernel takes, the zones, a destination NAT,
// the rule that decides, a source NAT on the way out, IPS inspection,
// what the intelligence sources know of both ends, packets logged for
// the pair, and the connections the kernel tracks for it now.
package diagnose

import (
	"context"
	"fmt"
	"github.com/noahzmr/testudo/internal/lanid"
	"net/netip"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/policylookup"
)

// Query is the connection to follow.
type Query struct {
	Src   string `json:"src"`
	Dst   string `json:"dst"`
	Proto string `json:"proto,omitempty"` // tcp (default), udp, icmp, any
	Port  int    `json:"port,omitempty"`
	// Iif is the interface the connection comes in on, when known.
	Iif string `json:"iif,omitempty"`
}

// States of a step.
const (
	Pass    = "pass"    // lets it through
	Block   = "block"   // stops it here
	Warn    = "warn"    // lets it through, with something to look at
	Info    = "info"    // a fact on the way
	Unknown = "unknown" // could not be found out
)

// Step is one stage the connection passes.
type Step struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	State string   `json:"state"`
	Text  string   `json:"text"`
	Items []string `json:"items,omitempty"`
	// Link is where the evidence is in the console.
	Link string `json:"link,omitempty"`
}

// Report is the answer: a verdict and the steps.
type Report struct {
	Query     Query  `json:"query"`
	Direction string `json:"direction"`
	Verdict   string `json:"verdict"` // pass or block
	// Where names the step that stops it, if one does.
	Where string `json:"where,omitempty"`
	Steps []Step `json:"steps"`
}

// LogRecord is one packet a rule logged.
type LogRecord struct {
	Time            time.Time
	Src, Dst, Proto string
	DstPort         int
	Action, Rule    string
	RuleID          string
}

// Deps is what the node knows; each may be nil, and its step then says
// it could not be found out.
type Deps struct {
	State          *confstore.State
	SiteID, NodeID string
	Protected      []int
	Cluster        []int // of Protected, the cluster's own: open from every zone
	Route          func(dst, src netip.Addr, iif string) (netops.RouteDecision, error)
	Intel          *intel.Index
	// Identify tells who is at an address (ADR I3); nil leaves a rule's
	// users and groups conditions.
	Identify func(netip.Addr) (lanid.Binding, bool)
	Log      func() []LogRecord
	Conns    func(src, dst netip.Addr) ([]netops.ConntrackFlow, error)
}

// Run follows q through the node.
func Run(ctx context.Context, d Deps, q Query) (Report, error) {
	src, err1 := netip.ParseAddr(strings.TrimSpace(q.Src))
	dst, err2 := netip.ParseAddr(strings.TrimSpace(q.Dst))
	if err1 != nil || err2 != nil {
		return Report{}, fmt.Errorf("source and destination are addresses")
	}
	if src.Is4() != dst.Is4() {
		return Report{}, fmt.Errorf("source and destination are of one family")
	}
	if q.Proto == "" {
		q.Proto = "tcp"
	}
	if q.Port < 0 || q.Port > 65535 {
		return Report{}, fmt.Errorf("port is 1 to 65535")
	}
	rep := Report{Query: q, Direction: "forward", Verdict: Pass}
	add := func(s Step) {
		rep.Steps = append(rep.Steps, s)
		if s.State == Block && rep.Where == "" {
			rep.Verdict, rep.Where = Block, s.ID
		}
	}

	// 1. The route.
	var route netops.RouteDecision
	if d.Route == nil {
		add(Step{ID: "route", Title: "Route", State: Unknown, Text: "This node cannot ask the kernel for routes."})
	} else if r, err := d.Route(dst, src, q.Iif); err != nil {
		add(Step{ID: "route", Title: "Route", State: Unknown, Text: "The kernel did not answer: " + err.Error()})
	} else {
		route = r
		switch r.Kind {
		case "local":
			rep.Direction = "in"
			add(Step{ID: "route", Title: "Route", State: Info, Text: dst.String() + " is this node: the connection is to the firewall itself.", Link: "#/live/kroutes"})
		case "unicast":
			via := "directly"
			if r.Gateway != "" {
				via = "via " + r.Gateway
			}
			t := fmt.Sprintf("Out on %s %s", r.Iface, via)
			if r.Table != 0 && r.Table != 254 {
				t += fmt.Sprintf(" (table %d)", r.Table)
			}
			add(Step{ID: "route", Title: "Route", State: Pass, Text: t + ".", Link: "#/live/kroutes?q=" + escape("iface:"+r.Iface)})
		default:
			add(Step{ID: "route", Title: "Route", State: Block, Text: fmt.Sprintf("The kernel has no way to %s (%s): add a route or a gateway.", dst, r.Kind), Link: "#/routes"})
		}
	}
	if isLocal(d, src) {
		rep.Direction = "out"
	}

	// 2–5. Zones, destination NAT, the deciding rule, source NAT.
	if d.State == nil {
		add(Step{ID: "rules", Title: "Rule base", State: Unknown, Text: "The configuration model is not available on this node."})
	} else {
		srcZone := zoneOfDevice(d, q.Iif)
		dstZone := ""
		if rep.Direction == "forward" && route.Iface != "" {
			dstZone = zoneOfDevice(d, route.Iface)
		}
		res, err := policylookup.Lookup(d.State, policylookup.Query{Locate: locator(d.Intel), Identify: d.Identify, Src: src, Dst: dst, Proto: q.Proto, Port: q.Port, Direction: rep.Direction,
			SrcZone: srcZone, DstZone: dstZone, SiteID: d.SiteID, NodeID: d.NodeID, ProtectedTCPPorts: d.Protected, ClusterTCPPorts: d.Cluster})
		if err != nil {
			add(Step{ID: "rules", Title: "Rule base", State: Unknown, Text: err.Error()})
		} else {
			zs := Step{ID: "zones", Title: "Zones", State: Info}
			switch {
			case res.SrcZone == "" && rep.Direction != "out":
				zs.State, zs.Text = Warn, fmt.Sprintf("No interface network holds %s, so it is in no zone; give the interface it arrives on a zone.", src)
				zs.Link = "#/interfaces"
			default:
				zs.Text = "From " + orDash(res.SrcZone, "this node") + " to " + orDash(res.DstZone, map[bool]string{true: "this node", false: "no zone"}[rep.Direction == "in"]) + "."
				zs.Link = "#/zones"
			}
			add(zs)
			if res.NAT != nil {
				add(Step{ID: "dnat", Title: "Destination NAT", State: Info, Text: fmt.Sprintf("%s sends it to %s.", res.NAT.Name, res.NAT.To),
					Link: "#/nat-rules/" + res.NAT.ID})
			}
			rs := Step{ID: "rules", Title: "Rule base", Link: "#/filter-rules"}
			switch {
			case res.Rule != nil:
				rs.Text = fmt.Sprintf("Rule %s (%d) %s it.", res.Rule.Name, res.Rule.Sequence, verb(res.Verdict))
				rs.Link = "#/filter-rules/" + res.Rule.ID
				// The interfaces and locations that decided (ADR P6).
				for _, why := range res.Because {
					rs.Items = append(rs.Items, "It matches because "+why+".")
				}
			default:
				rs.Text = "No rule matches: " + orDash(res.Default, "the default applies") + ", so it is " + done(res.Verdict) + "."
			}
			rs.State = Pass
			if res.Verdict != "accept" {
				rs.State = Block
			}
			for _, m := range res.Maybe {
				rs.Items = append(rs.Items, fmt.Sprintf("%s (%d) %s it if %s", m.Rule.Name, m.Rule.Sequence, verb(m.Rule.Action), m.If))
			}
			add(rs)
			if rep.Direction == "forward" && rs.State != Block {
				if s := sourceNAT(d, src, route.Iface, res.DstZone, q.Proto); s != nil {
					add(*s)
				}
				if s := inspection(d, res.SrcZone, res.DstZone); s != nil {
					add(*s)
				}
			}
		}
	}

	// 6. What the sources know of both ends.
	if d.Intel != nil {
		var hits []string
		for _, a := range []netip.Addr{src, dst} {
			for _, t := range d.Intel.Lookup(a).Threats {
				hits = append(hits, fmt.Sprintf("%s: %s (%s, confidence %d)", a, t.Category, t.Source, t.Confidence))
			}
		}
		if len(hits) > 0 {
			add(Step{ID: "intel", Title: "Intelligence", State: Warn, Text: "A threat list names an end of it; a rule that reads the list may drop it.", Items: hits, Link: "#/intel-sources"})
		} else {
			add(Step{ID: "intel", Title: "Intelligence", State: Info, Text: "No threat list names either end."})
		}
	}

	// 7. Packets logged for the pair.
	if d.Log != nil {
		var n int
		var last LogRecord
		for _, r := range d.Log() {
			if r.Src != src.String() || r.Dst != dst.String() || (q.Port != 0 && r.DstPort != q.Port) {
				continue
			}
			if n == 0 {
				last = r
			}
			n++
		}
		link := "#/live/logs?q=" + escape("src:"+src.String()+" dst:"+dst.String())
		if n == 0 {
			add(Step{ID: "log", Title: "Logged packets", State: Info, Text: "None for this pair lately; switch logging on for the rule to see its packets.", Link: link})
		} else {
			st := Info
			if a := strings.ToLower(last.Action); a == "drop" || a == "reject" {
				st = Warn
			}
			add(Step{ID: "log", Title: "Logged packets", State: st, Link: link,
				Text: fmt.Sprintf("%d lately; the last at %s, %s by %s.", n, last.Time.Format("15:04:05"), strings.ToLower(orDash(last.Action, "logged")), orDash(last.Rule, "a rule"))})
		}
	}

	// 8. Connections the kernel tracks now.
	if d.Conns != nil {
		flows, err := d.Conns(src, dst)
		if err != nil {
			add(Step{ID: "conns", Title: "Connections", State: Unknown, Text: "The connection table could not be read: " + err.Error()})
		} else {
			var items []string
			for _, f := range flows {
				if q.Port != 0 && int(f.OrigDport) != q.Port {
					continue
				}
				if q.Proto != "any" && q.Proto != "" && !strings.EqualFold(f.Proto, q.Proto) {
					continue
				}
				items = append(items, fmt.Sprintf("%s %s:%d → %s:%d %s", f.Proto, f.OrigSrc, f.OrigSport, f.OrigDst, f.OrigDport, f.State))
			}
			link := "#/live/sessions?q=" + escape("src:"+src.String()+" dst:"+dst.String())
			if len(items) == 0 {
				add(Step{ID: "conns", Title: "Connections", State: Info, Text: "None tracked now.", Link: link})
			} else {
				if len(items) > 10 {
					items = append(items[:10], strconv.Itoa(len(items)-10)+" more")
				}
				add(Step{ID: "conns", Title: "Connections", State: Info, Text: fmt.Sprintf("%d tracked now.", len(flows)), Items: items, Link: link})
			}
		}
	}
	_ = ctx
	return rep, nil
}

func verb(action string) string {
	switch action {
	case "accept":
		return "accepts"
	case "reject":
		return "rejects"
	}
	return "drops"
}

func done(action string) string {
	switch action {
	case "accept":
		return "accepted"
	case "reject":
		return "rejected"
	}
	return "dropped"
}

func orDash(s, alt string) string {
	if s == "" {
		return alt
	}
	return s
}

func escape(s string) string {
	r := strings.NewReplacer("%", "%25", " ", "%20", ":", "%3A", "&", "%26", "#", "%23", "?", "%3F")
	return r.Replace(s)
}

// interfaces are the model's interfaces that apply to this node.
func interfaces(d Deps) []*model.Interface {
	var out []*model.Interface
	for _, o := range d.State.List(model.KindInterface) {
		if !model.AppliesTo(o, d.SiteID, d.NodeID) {
			continue
		}
		if eff, _, err := model.Effective(o, d.SiteID, d.NodeID); err == nil {
			out = append(out, eff.(*model.Interface))
		}
	}
	return out
}

// isLocal reports whether a is an address of one of this node's
// interfaces in the model.
func isLocal(d Deps, a netip.Addr) bool {
	if d.State == nil {
		return false
	}
	for _, i := range interfaces(d) {
		for _, c := range i.Addresses {
			if p, err := netip.ParsePrefix(c); err == nil && p.Addr() == a {
				return true
			}
		}
	}
	return false
}

// zoneOfDevice is the zone (ID) of the model interface on device dev.
func zoneOfDevice(d Deps, dev string) string {
	if dev == "" || d.State == nil {
		return ""
	}
	for _, i := range interfaces(d) {
		if i.Zone.ID != "" && d.State.Device(i.ID, d.SiteID, d.NodeID) == dev {
			return i.Zone.ID
		}
	}
	return ""
}

// sourceNAT is the first source translation the connection meets on its
// way out: by the interface it leaves on or the zone it goes to.
func sourceNAT(d Deps, src netip.Addr, outDev, dstZone, proto string) *Step {
	var nats []*model.NATRule
	for _, o := range d.State.List(model.KindNATRule) {
		if !model.AppliesTo(o, d.SiteID, d.NodeID) {
			continue
		}
		if eff, _, err := model.Effective(o, d.SiteID, d.NodeID); err == nil {
			nats = append(nats, d.State.FollowNAT(eff.(*model.NATRule)))
		}
	}
	sort.SliceStable(nats, func(i, j int) bool { return nats[i].Sequence < nats[j].Sequence })
	zoneName := func(id string) string {
		if z, ok := d.State.Get(model.KindZone, id); ok {
			return z.(*model.Zone).Name
		}
		return id
	}
	for _, n := range nats {
		if !n.Enabled || (n.Type != "snat" && n.Type != "masquerade") || (n.Protocol != "any" && proto != "any" && n.Protocol != proto) {
			continue
		}
		on := n.Interface.ID == "" && n.Zone.ID == ""
		if n.Interface.ID != "" && d.State.Device(n.Interface.ID, d.SiteID, d.NodeID) == outDev {
			on = true
		}
		if n.Zone.ID != "" && zoneName(n.Zone.ID) == dstZone && dstZone != "" {
			on = true
		}
		if !on {
			continue
		}
		if len(n.SourceNets) > 0 && !slices.ContainsFunc(n.SourceNets, func(c string) bool { return within(c, src) }) {
			continue
		}
		to := n.TranslateTo
		if n.Type == "masquerade" {
			to = "the address of " + orDash(outDev, "the way out")
		}
		return &Step{ID: "snat", Title: "Source NAT", State: Info, Text: fmt.Sprintf("%s rewrites the source to %s.", n.Name, to), Link: "#/nat-rules/" + n.ID}
	}
	return &Step{ID: "snat", Title: "Source NAT", State: Info, Text: "None: the source address is kept. Replies find their way back only if the far side routes " + src.String() + " to this node.", Link: "#/nat-rules"}
}

func within(cidr string, a netip.Addr) bool {
	if p, err := netip.ParsePrefix(cidr); err == nil {
		return p.Masked().Contains(a)
	}
	b, err := netip.ParseAddr(cidr)
	return err == nil && b == a
}

// inspection says whether an IPS policy inspects the pair of zones.
func inspection(d Deps, srcZone, dstZone string) *Step {
	for _, o := range d.State.List(model.KindIPSPolicy) {
		if !model.AppliesTo(o, d.SiteID, d.NodeID) {
			continue
		}
		eff, _, err := model.Effective(o, d.SiteID, d.NodeID)
		if err != nil {
			continue
		}
		p := eff.(*model.IPSPolicy)
		if !p.Enabled {
			continue
		}
		for _, z := range p.Zones {
			zo, ok := d.State.Get(model.KindZone, z.ID)
			if !ok {
				continue
			}
			if n := zo.(*model.Zone).Name; n == srcZone || n == dstZone {
				what := "inspected; what its rules drop is dropped"
				if p.Mode == "ids" {
					what = "inspected as a copy; nothing is dropped"
				}
				return &Step{ID: "ips", Title: "Inspection", State: Info, Text: fmt.Sprintf("%s: %s (zone %s).", p.Name, what, n), Link: "#/ips-policies/" + p.ID}
			}
		}
	}
	return &Step{ID: "ips", Title: "Inspection", State: Info, Text: "No IPS policy covers these zones."}
}

// locator locates an address from the intelligence index (its country
// and AS data) for the policy lookup's location matches.
func locator(x *intel.Index) func(netip.Addr) (string, uint32) {
	if x == nil {
		return nil
	}
	return func(a netip.Addr) (string, uint32) {
		i := x.Lookup(a)
		return i.Country, i.ASN
	}
}
