package a2ui

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func dateo(t *testing.T) *Catalog {
	t.Helper()
	c, err := Dateo()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func answer() *Surface {
	s := NewSurface("turn_1")
	text := s.Add("Text", map[string]any{"text": "Confirm within 60 s [1]. See [the pipeline](docs:architecture/config-pipeline) or [rules](#/filter-rules).",
		"sources": []any{map[string]any{"n": 1, "id": "architecture/config-pipeline", "title": "The configuration pipeline", "trust": "verified"}}})
	note := s.Add("Banner", map[string]any{"tone": "info", "title": "Not in the documentation", "text": "How long a rollback takes."})
	s.Root("Stack", map[string]any{"children": []string{text, note}})
	return s
}

func TestAValidSurface(t *testing.T) {
	m := answer().Create()
	if err := dateo(t).Validate(m); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(m)
	if !strings.Contains(string(b), `"component":"Stack"`) || !strings.Contains(string(b), `"id":"root"`) || !strings.Contains(string(b), `"version":"1.0"`) {
		t.Fatalf("%s", b)
	}
	var back Message
	if err := json.Unmarshal(b, &back); err != nil || back.CreateSurface.Components[0].ID != "root" || back.CreateSurface.Components[0].Type != "Stack" {
		t.Fatalf("round trip: %+v %v", back.CreateSurface, err)
	}
	if err := dateo(t).Validate(back); err != nil {
		t.Fatalf("decoded: %v", err)
	}
}

// Each of these is refused, and says why.
func TestRefusals(t *testing.T) {
	c := dateo(t)
	mk := func(edit func(cs []Component) []Component) Message {
		m := answer().Create()
		m.CreateSurface.Components = edit(m.CreateSurface.Components)
		return m
	}
	byType := func(cs []Component, typ string) *Component {
		for i := range cs {
			if cs[i].Type == typ {
				return &cs[i]
			}
		}
		return nil
	}
	cases := map[string]Message{
		"not in the catalog": mk(func(cs []Component) []Component { byType(cs, "Banner").Type = "Image"; return cs }),
		"no property":        mk(func(cs []Component) []Component { byType(cs, "Banner").Props["style"] = "x"; return cs }),
		"is missing":         mk(func(cs []Component) []Component { delete(byType(cs, "Banner").Props, "title"); return cs }),
		"is not one of":      mk(func(cs []Component) []Component { byType(cs, "Banner").Props["tone"] = "loud"; return cs }),
		"is not defined":     mk(func(cs []Component) []Component { byType(cs, "Stack").Props["children"] = []string{"c1", "ghost"}; return cs }),
		"contains itself":    mk(func(cs []Component) []Component { byType(cs, "Stack").Props["children"] = []string{"root"}; return cs }),
		"not under root":     mk(func(cs []Component) []Component { byType(cs, "Stack").Props["children"] = []string{"c1"}; return cs }),
		"no root":            mk(func(cs []Component) []Component { byType(cs, "Stack").ID = "top"; return cs }),
		"UAX #31":            mk(func(cs []Component) []Component { byType(cs, "Banner").ID = "user-card"; return cs }),
		"an image":           mk(func(cs []Component) []Component { byType(cs, "Text").Props["text"] = "![x](#/a)"; return cs }),
		"HTML":               mk(func(cs []Component) []Component { byType(cs, "Text").Props["text"] = "<script>x</script>"; return cs }),
		"only console":       mk(func(cs []Component) []Component { byType(cs, "Text").Props["text"] = "[x](https://evil.example/?q=secret)"; return cs }),
		"sources: [0]":       mk(func(cs []Component) []Component { byType(cs, "Text").Props["sources"] = []any{map[string]any{"n": 1, "id": "x", "title": "x", "trust": "maybe"}}; return cs }),
		"is not allowed":     mk(func(cs []Component) []Component { byType(cs, "Text").Props["@checks"] = []any{}; return cs }),
	}
	for want, m := range cases {
		if err := c.Validate(m); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", want, err)
		}
	}
	other := answer().Create()
	other.CreateSurface.CatalogID = "https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json"
	if err := c.Validate(other); err == nil {
		t.Error("another catalog passed")
	}
	old := answer().Create()
	old.Version = "0.9"
	if err := c.Validate(old); err == nil {
		t.Error("version 0.9 passed")
	}
	if err := c.Validate(Message{Version: Version}); err == nil {
		t.Error("an empty message passed")
	}
}

// The catalog file is what the generator makes of index.d.ts now, and is
// a catalog definition: it has the keys catalog_definition.json requires.
func TestCatalogIsCurrentAndShaped(t *testing.T) {
	want, err := os.ReadFile("dateo.json")
	if err != nil {
		t.Fatal(err)
	}
	def := schemaFile(t, "spec/catalog_definition.json")
	var got map[string]any
	_ = json.Unmarshal(want, &got)
	for _, r := range def["required"].([]any) {
		if _, ok := got[r.(string)]; !ok {
			t.Errorf("the catalog lacks %s", r)
		}
	}
	if got["protocolVersion"] != Version {
		t.Errorf("protocolVersion %v", got["protocolVersion"])
	}
	for _, e := range Entries {
		if _, ok := dateo(t).Components[e.Name]; !ok {
			t.Errorf("%s is not in dateo.json: run go generate ./internal/a2ui", e.Name)
		}
	}
}

// What we send carries every key the protocol's schema requires.
func TestMessagesHaveTheRequiredKeys(t *testing.T) {
	spec := schemaFile(t, "spec/agent_to_renderer.json")
	defs := spec["$defs"].(map[string]any)
	msgs := map[string]Message{
		"CreateSurfaceMessage":    answer().Create(),
		"UpdateComponentsMessage": {Version: Version, UpdateComponents: &UpdateComponents{SurfaceID: "s", Components: []Component{{ID: "c1", Type: "Text", Props: map[string]any{"text": "x"}}}}},
		"UpdateDataModelMessage":  {Version: Version, UpdateDataModel: &UpdateDataModel{SurfaceID: "s", Path: "/a", Value: 1}},
		"DeleteSurfaceMessage":    {Version: Version, DeleteSurface: &DeleteSurface{SurfaceID: "s"}},
	}
	for name, m := range msgs {
		if err := dateo(t).Validate(m); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		b, _ := json.Marshal(m)
		var got map[string]any
		_ = json.Unmarshal(b, &got)
		d := defs[name].(map[string]any)
		props := d["properties"].(map[string]any)
		for _, r := range d["required"].([]any) {
			if _, ok := got[r.(string)]; !ok {
				t.Errorf("%s lacks %s", name, r)
			}
		}
		if v := props["version"].(map[string]any)["const"]; got["version"] != v {
			t.Errorf("%s: version %v, the schema says %v", name, got["version"], v)
		}
		for key, p := range props {
			inner, ok := got[key].(map[string]any)
			pm := p.(map[string]any)
			if !ok || pm["required"] == nil {
				continue
			}
			for _, r := range pm["required"].([]any) {
				if _, ok := inner[r.(string)]; !ok {
					t.Errorf("%s.%s lacks %s", name, key, r)
				}
			}
		}
	}
}

func schemaFile(t *testing.T, path string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TestNavigateButton: a console route with the table's terms, an object
// and a view passes; any other address or query key is refused.
func TestNavigateButton(t *testing.T) {
	c := dateo(t)
	mk := func(props map[string]any) Message {
		s := NewSurface("turn_nav")
		nb := s.Add("NavigateButton", props)
		s.Root("Stack", map[string]any{"children": []string{nb}})
		return s.Create()
	}
	base := func(route, query string) map[string]any {
		p := map[string]any{"title": "Filter rules", "path": []any{"Policy", "Firewall rules", "Filter rules"}, "route": route, "primary": true}
		if query != "" {
			p["query"] = query
		}
		return p
	}
	for _, ok := range [][2]string{{"#/filter-rules", ""}, {"#/filter-rules", "q=action%3Aaccept%20web-01"}, {"#/hosts", "open=3f1c"}, {"#/live/topology", "q=sw-01&view=physical"}} {
		if err := c.Validate(mk(base(ok[0], ok[1]))); err != nil {
			t.Errorf("%s?%s: %v", ok[0], ok[1], err)
		}
	}
	for _, bad := range [][2]string{{"https://evil.example/", ""}, {"javascript:alert(1)", ""}, {"#/Filter Rules", ""}, {"#/hosts", "next=https://evil.example"},
		{"#/hosts", "q=%3Cscript%3E"}, {"/console", ""}} {
		if err := c.Validate(mk(base(bad[0], bad[1]))); err == nil {
			t.Errorf("%s?%s passed", bad[0], bad[1])
		}
	}
	if err := c.Validate(mk(map[string]any{"title": "x", "route": "#/hosts"})); err == nil {
		t.Error("a NavigateButton without a path passed")
	}
}
