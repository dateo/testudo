package confapi

import (
	"context"
	"io"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// A preview makes the node fetch, so readers may not ask for one; the
// content goes to the node as sent.
func TestIntelPreviewNeedsWrite(t *testing.T) {
	r := newRig(t)
	var got string
	r.api.IntelPreview = func(_ context.Context, src *model.IntelSource, content io.Reader) (any, error) {
		b, _ := io.ReadAll(content)
		got = src.Importer + ":" + string(b)
		return map[string]any{"records": 1}, nil
	}
	body := map[string]any{"source": map[string]any{"name": "x", "importer": "lines"}, "content": "198.51.100.7\n"}
	if res := r.do("viewer", "POST", "/api/v1/intel/preview", body); res.status != 403 {
		t.Fatalf("a reader: %d", res.status)
	}
	if res := r.do("bob", "POST", "/api/v1/intel/preview", body); res.status != 200 || got != "lines:198.51.100.7\n" {
		t.Fatalf("a writer: %d %q", res.status, got)
	}
}
