// Package anomaly finds and keeps the anomalies the overviews show (ADR
// O2, docs/decisions/0021-overview-dashboards.md).
//
// A series' usual range at a moment is its band for that weekday and hour:
// the median and the 10th and 90th percentile of its 5-minute points in
// the same hour of the four weeks before. A series with less than two
// weeks of history has no band and raises nothing. An anomaly is a value
// outside the band by more than the series' threshold (a factor of the
// band's width, at least a minimum absolute change) for longer than its
// minimum duration; it closes after it has been back inside for as long.
// Alerts of the analyzers that share their source and target within 30
// minutes are grouped into one anomaly with a count; a series that opened
// and closed three times in a day is flapping and waits twice as long.
// Feedback ("Expected", "Not caused by this", "Useful", "Noise") changes
// the series' threshold; every decision is kept, with who and when, and
// can be undone.
package anomaly

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/tsdb"
)

// Band is a usual range: median and the 10th and 90th percentile.
type Band struct {
	Median, Low, High float64
	Samples           int
}

// Reader is what the detector reads: the series store.
type Reader interface {
	Query(name string, match tsdb.Labels, from, to time.Time, step time.Duration) ([]tsdb.Line, time.Duration, error)
}

// MinHistory is how much history a series needs before it has a band.
const MinHistory = 14 * 24 * time.Hour

// BandAt is the usual range of one series at t: its 5-minute points in
// the hour of t, one, two, three and four weeks before. ok is false with
// fewer than two weeks of points.
func BandAt(r Reader, name string, labels tsdb.Labels, t time.Time) (Band, bool, error) {
	hour := t.Truncate(time.Hour)
	var vals []float64
	weeks := 0
	for w := 1; w <= 4; w++ {
		from := hour.Add(-time.Duration(w) * 7 * 24 * time.Hour)
		lines, _, err := r.Query(name, labels, from, from.Add(time.Hour), 5*time.Minute)
		if err != nil {
			return Band{}, false, err
		}
		got := false
		for _, l := range lines {
			if !sameLabels(l.Labels, labels) {
				continue
			}
			for _, p := range l.Points {
				vals = append(vals, p.Avg)
				got = true
			}
		}
		if got {
			weeks++
		}
	}
	if weeks < 2 || len(vals) < 6 {
		return Band{}, false, nil
	}
	sort.Float64s(vals)
	return Band{Median: quantile(vals, 0.5), Low: quantile(vals, 0.1), High: quantile(vals, 0.9), Samples: len(vals)}, true, nil
}

func sameLabels(a, b tsdb.Labels) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range b {
		if a[k] != v {
			return false
		}
	}
	return true
}

// quantile of sorted values, interpolated.
func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	return sorted[lo] + (sorted[hi]-sorted[lo])*(pos-float64(lo))
}

// Watch is one series the detector watches and how it speaks of it.
type Watch struct {
	Name   string
	Labels tsdb.Labels
	// Noun names the figure in a title: "Blocked packets", "Latency to
	// 8.8.8.8".
	Noun string
	Unit string
	// MinDelta is the least absolute change that counts, so a quiet
	// series (a band of 0–1) does not open on noise.
	MinDelta float64
	// MinDuration is how long a value stays outside before it opens.
	MinDuration time.Duration
	// Area is the overview the anomaly belongs to; Href its list.
	Area string
	Href string
}

func (w Watch) key() string { return w.Labels.Key(w.Name) }

// Anomaly is one deviation or one group of alerts.
type Anomaly struct {
	ID     string      `json:"id"`
	Kind   string      `json:"kind"` // deviation or alerts
	Series string      `json:"series,omitempty"`
	Labels tsdb.Labels `json:"labels,omitempty"`
	Area   string      `json:"area,omitempty"`
	Href   string      `json:"href,omitempty"`
	Title  string      `json:"title"`
	// State is open, seen (acknowledged), expected or closed.
	State    string    `json:"state"`
	Severity string    `json:"severity"` // warn, error, critical
	Start    time.Time `json:"start"`
	Last     time.Time `json:"last"`
	End      time.Time `json:"end,omitzero"`
	Value    float64   `json:"value,omitempty"`
	Usual    float64   `json:"usual,omitempty"`
	Low      float64   `json:"low,omitempty"`
	High     float64   `json:"high,omitempty"`
	Unit     string    `json:"unit,omitempty"`
	Factor   float64   `json:"factor,omitempty"`
	// Count is how many alerts a group holds.
	Count    int       `json:"count,omitempty"`
	Assignee string    `json:"assignee,omitempty"`
	MuteTill time.Time `json:"mute_till,omitzero"`
	Expected *Reason   `json:"expected,omitempty"`
	Decided  []Reason  `json:"decisions,omitempty"`
	// Causes are the change sets that likely caused it (ADR O3), best
	// first; filled by the correlator.
	Causes []Cause `json:"causes,omitempty"`
}

// Reason is one decision on an anomaly: who, when, what and why.
type Reason struct {
	Action string    `json:"action"`
	By     string    `json:"by"`
	At     time.Time `json:"at"`
	Reason string    `json:"reason,omitempty"`
	Change int64     `json:"change,omitempty"`
	Value  string    `json:"value,omitempty"`
	// Undone marks a decision taken back.
	Undone bool `json:"undone,omitempty"`
}

// Cause is a change set that may have caused an anomaly.
type Cause struct {
	Index   int64     `json:"index"`
	Actor   string    `json:"actor"`
	At      time.Time `json:"at"`
	Note    string    `json:"note,omitempty"`
	Score   int       `json:"score"`
	Overlap []string  `json:"overlap,omitempty"`
	// Latest says the change is still the newest for every object it
	// touched, so it can be rolled back.
	Latest bool `json:"latest"`
	// Objects are the objects it touched, kind/name.
	Objects []string `json:"objects,omitempty"`
}

// tuning is what feedback changed for a series.
type tuning struct {
	Threshold float64     `json:"threshold"`
	Quiet     []quietHour `json:"quiet,omitempty"`
}

type quietHour struct {
	Weekday time.Weekday `json:"weekday"`
	Hour    int          `json:"hour"`
}

// DefaultThreshold is how many band widths outside counts.
const DefaultThreshold = 3

// MaxKept is how many anomalies the store keeps (closed ones go first).
const MaxKept = 10000

// state of one watched series between rounds.
type track struct {
	outSince time.Time // first round outside, zero when inside
	inSince  time.Time // first round back inside while open
	open     string    // id of its open anomaly
	opens    []time.Time
}

// Detector watches series, groups alerts and keeps anomalies.
type Detector struct {
	r    Reader
	path string
	now  func() time.Time
	mu   sync.Mutex
	list []*Anomaly
	byID map[string]*Anomaly
	tr   map[string]*track
	tune map[string]*tuning
	seq  int
}

// Open loads the detector's store from dir (created when missing).
func Open(r Reader, dir string, now func() time.Time) (*Detector, error) {
	if now == nil {
		now = time.Now
	}
	d := &Detector{r: r, now: now, byID: map[string]*Anomaly{}, tr: map[string]*track{}, tune: map[string]*tuning{}}
	if dir != "" {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, err
		}
		d.path = filepath.Join(dir, "anomalies.json")
		b, err := os.ReadFile(d.path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if len(b) > 0 {
			var f fileShape
			if err := json.Unmarshal(b, &f); err != nil {
				return nil, fmt.Errorf("anomaly: %w", err)
			}
			d.list, d.seq = f.Anomalies, f.Seq
			for k, t := range f.Tuning {
				d.tune[k] = t
			}
			for _, a := range d.list {
				d.byID[a.ID] = a
				if a.Kind == "deviation" && a.State != "closed" {
					d.tr[a.Labels.Key(a.Series)] = &track{open: a.ID, outSince: a.Start}
				}
			}
		}
	}
	return d, nil
}

type fileShape struct {
	Seq       int                `json:"seq"`
	Anomalies []*Anomaly         `json:"anomalies"`
	Tuning    map[string]*tuning `json:"tuning,omitempty"`
}

// save writes the store; the caller holds the lock.
func (d *Detector) save() error {
	if d.path == "" {
		return nil
	}
	b, err := json.Marshal(fileShape{Seq: d.seq, Anomalies: d.list, Tuning: d.tune})
	if err != nil {
		return err
	}
	tmp := d.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, d.path)
}

func (d *Detector) newID() string {
	d.seq++
	return fmt.Sprintf("a%d", d.seq)
}

func (d *Detector) threshold(key string) float64 {
	if t := d.tune[key]; t != nil && t.Threshold > 0 {
		return t.Threshold
	}
	return DefaultThreshold
}

func (d *Detector) quiet(key string, t time.Time) bool {
	if tn := d.tune[key]; tn != nil {
		for _, q := range tn.Quiet {
			if q.Weekday == t.Weekday() && q.Hour == t.Hour() {
				return true
			}
		}
	}
	return false
}

// Check runs one round over the watched series at now: the value is the
// average of the last five minutes.
func (d *Detector) Check(watches []Watch) error {
	now := d.now()
	var firstErr error
	for _, w := range watches {
		lines, _, err := d.r.Query(w.Name, w.Labels, now.Add(-5*time.Minute), now, 5*time.Minute)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		v, ok := latest(lines, w.Labels)
		if !ok {
			continue
		}
		band, has, err := BandAt(d.r, w.Name, w.Labels, now)
		if err != nil || !has {
			continue
		}
		d.observe(w, now, v, band)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.trim()
	if err := d.save(); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

func latest(lines []tsdb.Line, labels tsdb.Labels) (float64, bool) {
	for _, l := range lines {
		if sameLabels(l.Labels, labels) && len(l.Points) > 0 {
			return l.Points[len(l.Points)-1].Avg, true
		}
	}
	return 0, false
}

// Deviation is how far v lies outside the band, in band widths (positive
// above, negative below; 0 inside), and whether it counts at all given
// the least absolute change.
func Deviation(v float64, b Band, minDelta float64) float64 {
	width := b.High - b.Low
	// A flat band (a series that never moves) is measured against a tenth
	// of its median, or the least change, so it does not divide by zero.
	if floor := math.Max(math.Abs(b.Median)/10, minDelta); width < floor {
		width = floor
	}
	if width <= 0 {
		width = 1
	}
	switch {
	case v > b.High && v-b.High >= minDelta:
		return (v - b.High) / width
	case v < b.Low && b.Low-v >= minDelta:
		return -(b.Low - v) / width
	}
	return 0
}

// observe moves one series' state on by one round.
func (d *Detector) observe(w Watch, now time.Time, v float64, b Band) {
	d.mu.Lock()
	defer d.mu.Unlock()
	key := w.key()
	t := d.tr[key]
	if t == nil {
		t = &track{}
		d.tr[key] = t
	}
	dev := Deviation(v, b, w.MinDelta)
	thr := d.threshold(key)
	minDur := w.MinDuration
	if minDur == 0 {
		minDur = 10 * time.Minute
	}
	// Flapping: three opens in a day double the wait.
	recent := t.opens[:0]
	for _, o := range t.opens {
		if now.Sub(o) < 24*time.Hour {
			recent = append(recent, o)
		}
	}
	t.opens = recent
	if len(t.opens) >= 3 {
		minDur *= 2
	}
	outside := math.Abs(dev) >= thr && !d.quiet(key, now)
	if a := d.byID[t.open]; a != nil && a.State != "closed" {
		if outside {
			t.inSince = time.Time{}
			a.Last, a.Value = now, v
			if f := factor(v, b); math.Abs(f) > math.Abs(a.Factor) {
				a.Factor = f
				a.Severity = severity(dev)
				a.Title = title(w, v, b)
			}
			return
		}
		if t.inSince.IsZero() {
			t.inSince = now
		}
		if now.Sub(t.inSince) >= minDur {
			a.State, a.End = "closed", now
			t.open, t.outSince, t.inSince = "", time.Time{}, time.Time{}
		}
		return
	}
	if !outside {
		t.outSince = time.Time{}
		return
	}
	if t.outSince.IsZero() {
		t.outSince = now
	}
	if now.Sub(t.outSince) < minDur {
		return
	}
	a := &Anomaly{ID: d.newID(), Kind: "deviation", Series: w.Name, Labels: w.Labels, Area: w.Area, Href: w.Href,
		Title: title(w, v, b), State: "open", Severity: severity(dev), Start: t.outSince, Last: now,
		Value: v, Usual: b.Median, Low: b.Low, High: b.High, Unit: w.Unit, Factor: factor(v, b)}
	d.list = append(d.list, a)
	d.byID[a.ID] = a
	t.open = a.ID
	t.opens = append(t.opens, now)
}

// factor is v against the usual median: 41 for 41× above, -0.2 for a
// fifth of usual.
func factor(v float64, b Band) float64 {
	if b.Median <= 0 {
		if v > 0 && b.High > 0 {
			return v / b.High
		}
		return 0
	}
	if v >= b.Median {
		return v / b.Median
	}
	return -v / b.Median
}

func severity(dev float64) string {
	switch a := math.Abs(dev); {
	case a >= 12:
		return "critical"
	case a >= 6:
		return "error"
	}
	return "warn"
}

// title states the fact and the comparison ("Blocked packets are 41×
// above usual", "Latency to 8.8.8.8 is 180 ms, usual 9–14 ms").
func title(w Watch, v float64, b Band) string {
	f := factor(v, b)
	verb := "is"
	if strings.HasSuffix(w.Noun, "s") && !strings.HasSuffix(w.Noun, "ss") {
		verb = "are"
	}
	if f >= 3 {
		return fmt.Sprintf("%s %s %s× above usual", w.Noun, verb, trimNum(f))
	}
	return fmt.Sprintf("%s %s %s%s, usual %s–%s%s", w.Noun, verb, trimNum(v), unitSuffix(w.Unit), trimNum(b.Low), trimNum(b.High), unitSuffix(w.Unit))
}

func unitSuffix(u string) string {
	switch u {
	case "":
		return ""
	case "%":
		return " %"
	}
	return " " + u
}

func trimNum(v float64) string {
	switch a := math.Abs(v); {
	case a >= 100:
		return fmt.Sprintf("%.0f", v)
	case a >= 10:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", v), ".0")
	default:
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
	}
}

// Alert is one analyzer alert, to be grouped.
type Alert struct {
	At       time.Time
	Severity string // INFO, WARN, ERROR, CRITICAL
	Message  string
}

var maskRe = regexp.MustCompile(`\d+(\.\d+)?`)

// groupKey is an alert's source and target: its message with every
// figure masked, so "latency spike on 1.1.1.1: 24.5ms" and the next one
// on the same target with another figure share a group. Addresses keep
// their shape but not their value, so a group may hold several targets of
// one source; the group's title names how many.
func groupKey(m string) string { return maskRe.ReplaceAllString(m, "#") }

// GroupWindow is how close alerts must be to share a group.
const GroupWindow = 30 * time.Minute

// Alerts groups analyzer alerts into anomalies of kind "alerts": an alert
// joins the open group of its key when it came within GroupWindow of the
// group's last alert, else it opens a group. Groups without an alert for
// GroupWindow close.
func (d *Detector) Alerts(alerts []Alert) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	open := map[string]*Anomaly{}
	for _, a := range d.list {
		if a.Kind == "alerts" && a.State != "closed" {
			open[a.Series] = a
		}
	}
	sort.SliceStable(alerts, func(i, j int) bool { return alerts[i].At.Before(alerts[j].At) })
	for _, al := range alerts {
		sev := map[string]string{"WARN": "warn", "ERROR": "error", "CRITICAL": "critical"}[al.Severity]
		if sev == "" {
			continue
		}
		k := groupKey(al.Message)
		g := open[k]
		if g != nil && !al.At.After(g.Last) {
			continue // already counted
		}
		if g != nil && al.At.Sub(g.Last) <= GroupWindow {
			g.Count++
			g.Last = al.At
			if rank(sev) > rank(g.Severity) {
				g.Severity = sev
			}
			g.Title = groupTitle(al.Message, g.Count)
			continue
		}
		if g != nil {
			g.State, g.End = "closed", g.Last
		}
		g = &Anomaly{ID: d.newID(), Kind: "alerts", Series: k, Title: groupTitle(al.Message, 1), State: "open", Severity: sev,
			Start: al.At, Last: al.At, Count: 1, Area: "logs", Href: "#/live/alerts"}
		d.list = append(d.list, g)
		d.byID[g.ID] = g
		open[k] = g
	}
	for _, g := range open {
		if g.State != "closed" && now.Sub(g.Last) > GroupWindow {
			g.State, g.End = "closed", g.Last
		}
	}
	d.trim()
	_ = d.save()
}

func rank(sev string) int { return map[string]int{"warn": 1, "error": 2, "critical": 3}[sev] }

func groupTitle(msg string, n int) string {
	if n <= 1 {
		return msg
	}
	return fmt.Sprintf("%s (%d alerts grouped)", msg, n)
}

// trim keeps at most MaxKept anomalies, dropping the oldest closed first;
// the caller holds the lock.
func (d *Detector) trim() {
	if len(d.list) <= MaxKept {
		return
	}
	sort.SliceStable(d.list, func(i, j int) bool {
		ci, cj := d.list[i].State == "closed", d.list[j].State == "closed"
		if ci != cj {
			return ci
		}
		return d.list[i].Last.Before(d.list[j].Last)
	})
	drop := len(d.list) - MaxKept
	for _, a := range d.list[:drop] {
		delete(d.byID, a.ID)
	}
	d.list = append([]*Anomaly(nil), d.list[drop:]...)
}

// List answers anomalies by state ("" for all but closed, "all" for
// everything), newest first.
func (d *Detector) List(state string) []Anomaly {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	var out []Anomaly
	for _, a := range d.list {
		st := a.State
		if !a.MuteTill.IsZero() && now.Before(a.MuteTill) && st == "open" {
			st = "seen"
		}
		switch state {
		case "all":
		case "":
			if st == "closed" {
				continue
			}
		default:
			if st != state {
				continue
			}
		}
		c := *a
		c.State = st
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Last.After(out[j].Last) })
	return out
}

// Get answers one anomaly.
func (d *Detector) Get(id string) (Anomaly, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	a, ok := d.byID[id]
	if !ok {
		return Anomaly{}, false
	}
	return *a, true
}

// ErrNotFound says there is no such anomaly.
var ErrNotFound = errors.New("anomaly: not found")

// Decide records a decision: acknowledge, expected, not-caused, useful,
// noise, assign (Value: who), mute (Value: until, RFC 3339) or undo
// (Value: the index of the decision to take back). It changes the
// anomaly's state and, for feedback, the series' threshold.
func (d *Detector) Decide(id string, r Reason) (Anomaly, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	a, ok := d.byID[id]
	if !ok {
		return Anomaly{}, ErrNotFound
	}
	if r.At.IsZero() {
		r.At = d.now()
	}
	key := a.Labels.Key(a.Series)
	if a.Kind == "alerts" {
		key = "alerts:" + a.Series
	}
	tn := d.tune[key]
	if tn == nil {
		tn = &tuning{Threshold: DefaultThreshold}
		d.tune[key] = tn
	}
	switch r.Action {
	case "acknowledge":
		if a.State == "open" {
			a.State = "seen"
		}
	case "expected":
		a.State = "expected"
		cp := r
		a.Expected = &cp
		// An expected deviation at this weekday and hour is quiet next time.
		tn.Quiet = append(tn.Quiet, quietHour{Weekday: a.Start.Weekday(), Hour: a.Start.Hour()})
	case "not-caused":
		// The likely cause is set aside; the anomaly stays.
		if r.Change != 0 {
			kept := a.Causes[:0]
			for _, c := range a.Causes {
				if c.Index != r.Change {
					kept = append(kept, c)
				}
			}
			a.Causes = kept
		}
	case "useful":
		tn.Threshold = math.Max(2, tn.Threshold*0.9)
	case "noise":
		tn.Threshold = math.Min(12, tn.Threshold*1.5)
		if a.State == "open" {
			a.State = "seen"
		}
	case "assign":
		a.Assignee = r.Value
	case "mute":
		until, err := time.Parse(time.RFC3339, r.Value)
		if err != nil || !until.After(d.now()) {
			return Anomaly{}, errors.New("anomaly: mute needs a time in the future")
		}
		a.MuteTill = until
	case "undo":
		return d.undo(a, tn, r)
	default:
		return Anomaly{}, fmt.Errorf("anomaly: unknown decision %q", r.Action)
	}
	a.Decided = append(a.Decided, r)
	return *a, d.save()
}

// undo takes back decision number r.Value; the caller holds the lock.
func (d *Detector) undo(a *Anomaly, tn *tuning, r Reason) (Anomaly, error) {
	var i int
	if _, err := fmt.Sscanf(r.Value, "%d", &i); err != nil || i < 0 || i >= len(a.Decided) || a.Decided[i].Undone {
		return Anomaly{}, errors.New("anomaly: no such decision to undo")
	}
	prev := &a.Decided[i]
	switch prev.Action {
	case "acknowledge", "noise":
		if a.State == "seen" {
			a.State = "open"
		}
		if prev.Action == "noise" {
			tn.Threshold = math.Max(2, tn.Threshold/1.5)
		}
	case "expected":
		a.State, a.Expected = "open", nil
		for j, q := range tn.Quiet {
			if q.Weekday == a.Start.Weekday() && q.Hour == a.Start.Hour() {
				tn.Quiet = append(tn.Quiet[:j], tn.Quiet[j+1:]...)
				break
			}
		}
	case "useful":
		tn.Threshold = math.Min(12, tn.Threshold/0.9)
	case "assign":
		a.Assignee = ""
	case "mute":
		a.MuteTill = time.Time{}
	}
	prev.Undone = true
	a.Decided = append(a.Decided, r)
	return *a, d.save()
}

// SetCauses stores the likely causes of an anomaly (ADR O3).
func (d *Detector) SetCauses(id string, causes []Cause) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if a, ok := d.byID[id]; ok {
		a.Causes = causes
	}
}

// Threshold answers a series' current threshold (for the inspector).
func (d *Detector) Threshold(series string, labels tsdb.Labels) float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.threshold(labels.Key(series))
}
