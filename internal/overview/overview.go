// Package overview holds the overview dashboards as data (ADR O5,
// docs/decisions/0021-overview-dashboards.md): one definition per area names
// its question, the sources of its attention line, exactly four KPIs and
// at most two rows of panels. Build answers a definition from named
// sources in one call, so the console renders every overview with one
// template (OverviewPage) and the TUI can render the same definitions as
// text. Adding an area means adding a definition (defs/<area>.json) and,
// where its data is new, its sources; no page code.
package overview

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"path"
	"sort"
	"strings"
	"time"
)

//go:embed defs/*.json
var defsFS embed.FS

// Def is one overview.
type Def struct {
	Area     string `json:"area"`
	Title    string `json:"title"`
	Group    string `json:"group"`
	Question string `json:"question"`
	// Href is the overview's own address in the console.
	Href string `json:"href"`
	// Action is the area's main action (optional).
	Action *Link `json:"action,omitempty"`
	// Attention are the sources of the attention line, most urgent first.
	Attention []string `json:"attention"`
	// Normal is what the attention line says when it is empty.
	Normal string    `json:"normal"`
	KPIs   []KPI     `json:"kpis"`
	Rows   [][]Panel `json:"rows"`
	// Quiet are the rows shown instead when the attention line is empty
	// (the Overview's quiet state: what is coming up, what resolved).
	Quiet [][]Panel `json:"quiet,omitempty"`
	// Order places the area in the Overview's list of areas.
	Order int `json:"order"`
}

// Link is an action or a drill-down.
type Link struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

// KPI is one tile: what it measures and where it leads.
type KPI struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Icon   string `json:"icon"`
	Source string `json:"source"`
	Href   string `json:"href"`
}

// Panel is one panel of a row.
type Panel struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Unit   string `json:"unit,omitempty"`
	Source string `json:"source"`
	Span   int    `json:"span"`
	Height string `json:"height,omitempty"`
	Href   string `json:"href,omitempty"`
}

// Kinds are the panel kinds the template draws.
var Kinds = map[string]bool{
	"timeseries": true, "bars": true, "table": true, "list": true, "matrix": true,
	"sankey": true, "map": true, "grid": true, "tabs": true, "status": true, "sites": true,
}

// Validate checks the rules every overview keeps: four KPIs, one or two
// rows whose spans add up to 12, known panel kinds, unique ids, links
// inside the console.
func (d Def) Validate() error {
	var errs []string
	add := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	if d.Area == "" || d.Title == "" || d.Question == "" {
		add("area, title and question are required")
	}
	if !strings.HasPrefix(d.Href, "#/") {
		add("href %q is not a console address", d.Href)
	}
	if len(d.KPIs) != 4 {
		add("%d KPIs, want exactly 4", len(d.KPIs))
	}
	// The home Overview carries three rows (its draft and the prompt list
	// five panels; audit D11); every other overview at most two.
	maxRows := 2
	if d.Area == "home" {
		maxRows = 3
	}
	if len(d.Rows) == 0 || len(d.Rows) > maxRows {
		add("%d rows, want 1 to %d", len(d.Rows), maxRows)
	}
	ids := map[string]bool{}
	link := func(what, h string) {
		if h != "" && !strings.HasPrefix(h, "#/") {
			add("%s: link %q is not a console address", what, h)
		}
	}
	for _, k := range d.KPIs {
		if k.ID == "" || k.Label == "" || k.Source == "" || ids[k.ID] {
			add("KPI %q: id, label and source are required and the id unique", k.ID)
		}
		ids[k.ID] = true
		if k.Href == "" {
			add("KPI %q leads nowhere", k.ID)
		}
		link("KPI "+k.ID, k.Href)
	}
	if len(d.Quiet) > 2 {
		add("%d quiet rows, want at most 2", len(d.Quiet))
	}
	for i, row := range append(append([][]Panel{}, d.Rows...), d.Quiet...) {
		sum := 0
		for _, p := range row {
			sum += p.Span
			if !Kinds[p.Kind] {
				add("panel %q: unknown kind %q", p.ID, p.Kind)
			}
			if p.ID == "" || p.Title == "" || p.Source == "" || (ids[p.ID] && i < len(d.Rows)) {
				add("panel %q: id, title and source are required and the id unique", p.ID)
			}
			if i < len(d.Rows) {
				ids[p.ID] = true
			}
			if p.Height != "" && p.Height != "chart" && p.Height != "tall" {
				add("panel %q: height %q is chart or tall", p.ID, p.Height)
			}
			link("panel "+p.ID, p.Href)
		}
		if sum != 12 {
			add("row %d spans %d, want 12", i+1, sum)
		}
	}
	if d.Action != nil {
		link("action", d.Action.Href)
	}
	if len(errs) > 0 {
		return fmt.Errorf("overview %s: %s", d.Area, strings.Join(errs, "; "))
	}
	return nil
}

// Load reads the embedded definitions, validated, by area.
func Load() (map[string]Def, error) {
	ents, err := defsFS.ReadDir("defs")
	if err != nil {
		return nil, err
	}
	out := map[string]Def{}
	for _, e := range ents {
		b, err := defsFS.ReadFile(path.Join("defs", e.Name()))
		if err != nil {
			return nil, err
		}
		var d Def
		dec := json.NewDecoder(strings.NewReader(string(b)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&d); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		if err := d.Validate(); err != nil {
			return nil, err
		}
		if strings.TrimSuffix(e.Name(), ".json") != d.Area {
			return nil, fmt.Errorf("%s: area %q differs from the file name", e.Name(), d.Area)
		}
		out[d.Area] = d
	}
	return out, nil
}

// Sorted lists definitions in their order.
func Sorted(defs map[string]Def) []Def {
	out := make([]Def, 0, len(defs))
	for _, d := range defs {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Order < out[j].Order || out[i].Order == out[j].Order && out[i].Area < out[j].Area
	})
	return out
}

// Env is what every source gets: the scope (one site, or "" for all),
// the range and who asks.
type Env struct {
	Ctx   context.Context
	Scope string
	Range string
	From  time.Time
	To    time.Time
	User  string
}

// Ranges are the named time ranges.
var Ranges = map[string]time.Duration{"1h": time.Hour, "24h": 24 * time.Hour, "7d": 7 * 24 * time.Hour}

// Item is one entry of an attention line or of a list panel.
type Item struct {
	// Severity is ok, info, warn or bad.
	Severity string `json:"severity"`
	Text     string `json:"text"`
	Context  string `json:"context,omitempty"`
	Href     string `json:"href,omitempty"`
	Icon     string `json:"icon,omitempty"`
	Since    string `json:"since,omitempty"`
	Action   *Link  `json:"action,omitempty"`
	// Rank orders items: higher is more urgent.
	Rank int `json:"-"`
}

// KPIValue is a KPI's answer: its figure with unit and what it compares
// with (a baseline or a limit), and its tone.
type KPIValue struct {
	KPI
	Value string `json:"value"`
	Unit  string `json:"unit,omitempty"`
	Foot  string `json:"foot"`
	// Tone is up (good), down (bad) or empty.
	Tone string `json:"tone,omitempty"`
}

// PanelAnswer is a panel with its data and state: ok, empty (with the
// reason in Note), collecting (history too short) or error.
type PanelAnswer struct {
	Panel
	State string `json:"state"`
	Note  string `json:"note,omitempty"`
	Data  any    `json:"data,omitempty"`
}

// Answer is one overview answered.
type Answer struct {
	Def       Def             `json:"def"`
	Scope     string          `json:"scope"`
	Range     string          `json:"range"`
	From      int64           `json:"from"`
	To        int64           `json:"to"`
	Generated time.Time       `json:"generated"`
	Attention []Item          `json:"attention"`
	KPIs      []KPIValue      `json:"kpis"`
	Rows      [][]PanelAnswer `json:"rows"`
	// Quiet is true when the attention line is empty and the rows are the
	// definition's quiet rows.
	Quiet bool `json:"quiet,omitempty"`
}

// Sources answer named parts of overviews.
type Sources struct {
	Attention map[string]func(Env) ([]Item, error)
	KPI       map[string]func(Env) (KPIValue, error)
	Panel     map[string]func(Env) (PanelAnswer, error)
}

// ErrCollecting says a source has too little history yet; Note says
// since when it collects.
var ErrCollecting = errors.New("collecting")

// Collecting is the error for a source whose history is too short.
type Collecting struct{ Since time.Time }

func (c Collecting) Error() string     { return "collecting since " + c.Since.Format(time.RFC3339) }
func (c Collecting) Is(err error) bool { return err == ErrCollecting }

// Build answers d from src. A source that fails leaves its part in an
// error state (a KPI shows "–" and says it could not be read); a missing
// source is a programming error, logged, and shown the same way.
func Build(d Def, src Sources, env Env) Answer {
	a := Answer{Def: d, Scope: env.Scope, Range: env.Range, From: env.From.UnixMilli(), To: env.To.UnixMilli(), Generated: time.Now().UTC(),
		Attention: []Item{}, KPIs: []KPIValue{}, Rows: [][]PanelAnswer{}}
	for _, name := range d.Attention {
		f := src.Attention[name]
		if f == nil {
			log.Printf("overview %s: no attention source %q", d.Area, name)
			continue
		}
		items, err := f(env)
		if err != nil {
			log.Printf("overview %s: attention %s: %v", d.Area, name, err)
			continue
		}
		a.Attention = append(a.Attention, items...)
	}
	sort.SliceStable(a.Attention, func(i, j int) bool { return a.Attention[i].Rank > a.Attention[j].Rank })
	for _, k := range d.KPIs {
		v := KPIValue{KPI: k, Value: "–", Foot: "Could not be read"}
		if f := src.KPI[k.Source]; f == nil {
			log.Printf("overview %s: no KPI source %q", d.Area, k.Source)
		} else if got, err := f(env); err != nil {
			var c Collecting
			if errors.As(err, &c) {
				v.Foot = "Collecting since " + c.Since.Local().Format("Jan 2 15:04")
			} else {
				log.Printf("overview %s: KPI %s: %v", d.Area, k.ID, err)
			}
		} else {
			got.KPI = k
			v = got
		}
		a.KPIs = append(a.KPIs, v)
	}
	rows := d.Rows
	if len(a.Attention) == 0 && len(d.Quiet) > 0 {
		rows, a.Quiet = d.Quiet, true
	}
	for _, row := range rows {
		var out []PanelAnswer
		for _, p := range row {
			pa := PanelAnswer{Panel: p, State: "error", Note: "This panel could not be read."}
			if f := src.Panel[p.Source]; f == nil {
				log.Printf("overview %s: no panel source %q", d.Area, p.Source)
			} else if got, err := f(env); err != nil {
				var c Collecting
				if errors.As(err, &c) {
					pa.State, pa.Note = "collecting", "Collecting since "+c.Since.Local().Format("Jan 2 15:04")+"; the range reaches further back."
				} else {
					log.Printf("overview %s: panel %s: %v", d.Area, p.ID, err)
				}
			} else {
				got.Panel = p
				if got.State == "" {
					got.State = "ok"
				}
				pa = got
			}
			out = append(out, pa)
		}
		a.Rows = append(a.Rows, out)
	}
	return a
}
