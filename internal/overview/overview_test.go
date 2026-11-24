package overview

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEmbeddedDefinitionsAreValid(t *testing.T) {
	defs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := defs["home"]; !ok {
		t.Fatal("no home overview")
	}
}

func TestValidateCatchesBrokenDefinitions(t *testing.T) {
	ok := Def{Area: "x", Title: "X", Question: "?", Href: "#/x",
		KPIs: []KPI{{ID: "a", Label: "A", Source: "s", Href: "#/a"}, {ID: "b", Label: "B", Source: "s", Href: "#/b"},
			{ID: "c", Label: "C", Source: "s", Href: "#/c"}, {ID: "d", Label: "D", Source: "s", Href: "#/d"}},
		Rows: [][]Panel{{{ID: "p", Kind: "list", Title: "P", Source: "s", Span: 8}, {ID: "q", Kind: "bars", Title: "Q", Source: "s", Span: 4}}}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(*Def){
		"three KPIs":   func(d *Def) { d.KPIs = d.KPIs[:3] },
		"spans to 10":  func(d *Def) { d.Rows[0][1].Span = 2 },
		"unknown kind": func(d *Def) { d.Rows[0][0].Kind = "pie" },
		"outside link": func(d *Def) { d.KPIs[0].Href = "https://example.com" },
		"three rows":   func(d *Def) { d.Rows = append(d.Rows, d.Rows[0], d.Rows[0]) },
		"duplicate id": func(d *Def) { d.Rows[0][1].ID = "a" },
		"KPI no link":  func(d *Def) { d.KPIs[2].Href = "" },
		"bad height":   func(d *Def) { d.Rows[0][0].Height = "huge" },
	} {
		d := ok
		d.KPIs = append([]KPI(nil), ok.KPIs...)
		d.Rows = [][]Panel{append([]Panel(nil), ok.Rows[0]...)}
		mut(&d)
		if err := d.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestBuildFillsFailuresAndCollecting(t *testing.T) {
	d := Def{Area: "x", Title: "X", Question: "?", Href: "#/x", Attention: []string{"a1", "missing"},
		KPIs: []KPI{{ID: "ok", Source: "k.ok"}, {ID: "err", Source: "k.err"}, {ID: "col", Source: "k.col"}, {ID: "none", Source: "k.none"}},
		Rows: [][]Panel{{{ID: "p1", Source: "p.ok", Span: 6}, {ID: "p2", Source: "p.col", Span: 6}}}}
	since := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	src := Sources{
		Attention: map[string]func(Env) ([]Item, error){"a1": func(Env) ([]Item, error) {
			return []Item{{Text: "low", Rank: 1}, {Text: "high", Rank: 5}}, nil
		}},
		KPI: map[string]func(Env) (KPIValue, error){
			"k.ok":  func(Env) (KPIValue, error) { return KPIValue{Value: "3", Foot: "of 4"}, nil },
			"k.err": func(Env) (KPIValue, error) { return KPIValue{}, errors.New("down") },
			"k.col": func(Env) (KPIValue, error) { return KPIValue{}, Collecting{Since: since} },
		},
		Panel: map[string]func(Env) (PanelAnswer, error){
			"p.ok":  func(Env) (PanelAnswer, error) { return PanelAnswer{Data: []int{1}}, nil },
			"p.col": func(Env) (PanelAnswer, error) { return PanelAnswer{}, Collecting{Since: since} },
		},
	}
	a := Build(d, src, Env{})
	if len(a.Attention) != 2 || a.Attention[0].Text != "high" {
		t.Fatalf("attention %+v", a.Attention)
	}
	if a.KPIs[0].Value != "3" || a.KPIs[0].ID != "ok" || a.KPIs[1].Value != "–" || !strings.HasPrefix(a.KPIs[2].Foot, "Collecting since") || a.KPIs[3].Value != "–" {
		t.Fatalf("kpis %+v", a.KPIs)
	}
	if a.Rows[0][0].State != "ok" || a.Rows[0][1].State != "collecting" {
		t.Fatalf("rows %+v", a.Rows)
	}
}

func TestQuietRowsReplaceRowsWhenNothingIsWrong(t *testing.T) {
	d := Def{Area: "x", Attention: []string{"a"}, Rows: [][]Panel{{{ID: "busy", Source: "p", Span: 12}}}, Quiet: [][]Panel{{{ID: "calm", Source: "p", Span: 12}}}}
	quiet := true
	src := Sources{
		Attention: map[string]func(Env) ([]Item, error){"a": func(Env) ([]Item, error) {
			if quiet {
				return nil, nil
			}
			return []Item{{Text: "wrong"}}, nil
		}},
		Panel: map[string]func(Env) (PanelAnswer, error){"p": func(Env) (PanelAnswer, error) { return PanelAnswer{}, nil }},
	}
	if a := Build(d, src, Env{}); !a.Quiet || a.Rows[0][0].ID != "calm" {
		t.Fatalf("quiet: %+v", a.Rows)
	}
	quiet = false
	if a := Build(d, src, Env{}); a.Quiet || a.Rows[0][0].ID != "busy" {
		t.Fatalf("busy: %+v", a.Rows)
	}
}

// Every KPI icon a definition names is in the console's Lucide catalogue
// (the web lint reads scripts and pages, not definitions).
func TestDefinitionIconsAreInTheCatalogue(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "web", "assets", "vendor", "lucide", "icons.txt"))
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if n := strings.TrimSpace(strings.SplitN(l, "#", 2)[0]); n != "" {
			have[n] = true
		}
	}
	defs, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range defs {
		for _, k := range d.KPIs {
			if !have[k.Icon] {
				t.Errorf("%s: KPI %s uses icon %q, not in icons.txt", d.Area, k.ID, k.Icon)
			}
		}
	}
}
