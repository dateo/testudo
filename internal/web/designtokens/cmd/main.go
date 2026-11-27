// Command cmd writes internal/web/assets/tokens.css from the design guide
// (go generate ./internal/web).
package main

import (
	"log"
	"os"

	"github.com/noahzmr/testudo/internal/web/designtokens"
)

func main() {
	css, err := os.ReadFile("../../docs/development/design-system/tokens.css")
	if err != nil {
		log.Fatal(err)
	}
	js, err := os.ReadFile("../../docs/development/design-system/tokens.json")
	if err != nil {
		log.Fatal(err)
	}
	out, err := designtokens.Generate(css, js)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("assets/tokens.css", out, 0o644); err != nil {
		log.Fatal(err)
	}
}
