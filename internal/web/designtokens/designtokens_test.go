package designtokens

import (
	"bytes"
	"os"
	"testing"
)

// TestTokensCSSCurrent fails when assets/tokens.css no longer matches the
// design guide's tokens: run go generate ./internal/web.
func TestTokensCSSCurrent(t *testing.T) {
	css, err := os.ReadFile("../../../docs/development/design-system/tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	js, err := os.ReadFile("../../../docs/development/design-system/tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := Generate(css, js)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../assets/tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("internal/web/assets/tokens.css is stale: run go generate ./internal/web")
	}
}
