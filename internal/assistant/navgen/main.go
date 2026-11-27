// Command navgen writes the console's navigation as the assistant knows it
// (internal/assistant/nav.json) from index.html and config.js (navsrc).
// Run by go generate in internal/assistant; a test fails when nav.json is
// not current.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/noahzmr/testudo/internal/assistant/navsrc"
)

func main() {
	assets := filepath.Join("..", "web", "assets")
	ih, err := os.ReadFile(filepath.Join(assets, "index.html"))
	if err != nil {
		fail(err)
	}
	cj, err := os.ReadFile(filepath.Join(assets, "config.js"))
	if err != nil {
		fail(err)
	}
	n, err := navsrc.Generate(string(ih), string(cj))
	if err != nil {
		fail(err)
	}
	b, _ := json.MarshalIndent(n, "", "  ")
	if err := os.WriteFile("nav.json", append(b, '\n'), 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "navgen:", err)
	os.Exit(1)
}
