package anomaly

import (
	"sort"
	"strings"
	"time"
)

// Correlation (ADR O3): the change sets applied in a window before an
// anomaly began are its candidate causes, ranked by how much of what they
// touched overlaps with what the anomaly is about. The console shows the
// best one as the likely cause, never as certainty.

// MinCauseScore is the least overlap a candidate needs: at least the
// anomaly's area and one more thing.
const MinCauseScore = 3

// CorrelationWindow is how long before an anomaly's start a change counts.
const CorrelationWindow = 15 * time.Minute

// ChangeRec is one committed change for correlation: when, by whom, and
// the objects it touched.
type ChangeRec struct {
	Index   int64
	Actor   string
	At      time.Time
	Note    string
	Objects []Obj
}

// Obj is one object a change touched: its kind, id, name and its fields
// as text (to find the anomaly's interface, zone or address in them).
type Obj struct {
	Kind, ID, Name, Text string
}

// kindArea says which anomaly area a kind of object bears on.
var kindArea = map[string]string{
	"filter_rule": "firewall", "firewall_policy": "firewall", "zone": "firewall", "policy_set": "firewall", "nat_rule": "firewall",
	"interface": "traffic", "route": "traffic", "gateway": "traffic", "policy_route": "traffic",
	"wg_tunnel": "traffic", "wg_peer": "traffic", "ipsec_tunnel": "traffic",
	"dns_resolver": "health", "ntp_server": "health", "lb_service": "traffic", "host": "firewall", "host_group": "firewall",
}

// Correlate ranks recs as causes of a. recs is the recent history,
// newest or oldest first; a change is a candidate when it was applied in
// the window before a began. Latest is true when no later change touched
// any of its objects, so rolling it back undoes only it.
func Correlate(a Anomaly, recs []ChangeRec, window time.Duration, skip map[int64]bool) []Cause {
	if window <= 0 {
		window = CorrelationWindow
	}
	var out []Cause
	for _, r := range recs {
		if skip[r.Index] || r.At.After(a.Start) || a.Start.Sub(r.At) > window {
			continue
		}
		c := Cause{Index: r.Index, Actor: r.Actor, At: r.At, Note: r.Note, Score: 1, Latest: true}
		seen := map[string]bool{}
		for _, o := range r.Objects {
			c.Objects = append(c.Objects, o.Kind+"/"+o.Name)
			for k, v := range a.Labels {
				if v == "" || seen[k+v] {
					continue
				}
				switch {
				case o.Name == v || o.ID == v:
					c.Score += 5
					c.Overlap = append(c.Overlap, "same "+labelWord(k)+" "+v)
					seen[k+v] = true
				case strings.Contains(o.Text, `"`+v+`"`) || strings.Contains(o.Text, v+`"`) || strings.Contains(o.Text, `"`+v):
					c.Score += 3
					c.Overlap = append(c.Overlap, o.Name+" names "+labelWord(k)+" "+v)
					seen[k+v] = true
				}
			}
			if a.Area != "" && kindArea[o.Kind] == a.Area && !seen["area"+o.Kind] {
				c.Score += 2
				c.Overlap = append(c.Overlap, "a "+strings.ReplaceAll(o.Kind, "_", " ")+" changed")
				seen["area"+o.Kind] = true
			}
		}
		// A later change to any of its objects makes rolling it back undo
		// more than it.
		for _, later := range recs {
			if later.Index <= r.Index {
				continue
			}
			for _, lo := range later.Objects {
				for _, o := range r.Objects {
					if lo.ID == o.ID {
						c.Latest = false
					}
				}
			}
		}
		// A change that shares nothing with the anomaly but the time is
		// not a likely cause.
		if c.Score >= MinCauseScore {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].At.After(out[j].At)
	})
	return out
}

func labelWord(k string) string {
	switch k {
	case "iface":
		return "interface"
	case "target":
		return "target"
	}
	return k
}
