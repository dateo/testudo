// Command cmd writes internal/web/assets/tokens.css from the dateo tokens
// (designtokens/dateo/, copied from @dateo/tokens by designtokens/fetch.sh;
// go generate ./internal/web).
package main

import (
	"log"
	"os"

	"github.com/dateo/testudo/internal/web/designtokens"
)

func main() {
	css, err := os.ReadFile("designtokens/dateo/tokens.css")
	if err != nil {
		log.Fatal(err)
	}
	js, err := os.ReadFile("designtokens/dateo/tokens.json")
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
