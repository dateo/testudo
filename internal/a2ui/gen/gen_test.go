package main

import (
	"os"
	"path/filepath"
	"testing"
)

// dateo.json is current: what the generator makes of index.d.ts now.
func TestCatalogIsCurrent(t *testing.T) {
	ts, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "development", "design-system", "components", "index.d.ts"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := Generate(string(ts))
	if err != nil {
		t.Fatal(err)
	}
	have, _ := os.ReadFile(filepath.Join("..", "dateo.json"))
	if string(have) != string(want) {
		t.Fatal("internal/a2ui/dateo.json is not current: run go generate ./internal/a2ui")
	}
}

// Every component of index.d.ts the generator meets is read or refused
// with a reason: a callback must be omitted.
func TestUnsupportedTypesAreRefused(t *testing.T) {
	p := &parser{ifaces: map[string]string{}, aliases: map[string]string{}}
	if _, err := p.object(" onClick(): void; ", nil, nil); err == nil {
		t.Error("a callback passed")
	}
	if _, err := p.object(" store: Store<unknown, unknown>; ", nil, nil); err == nil {
		t.Error("a store passed")
	}
	s, err := p.object(` a: "x" | "y"; b?: number[]; c: { d: boolean } `, nil, nil)
	if err != nil || s.Properties["a"].Enum[1] != "y" || s.Properties["b"].Items.Type != "number" || s.Properties["c"].Properties["d"].Type != "boolean" || len(s.Required) != 2 {
		t.Fatalf("%+v %v", s, err)
	}
}
