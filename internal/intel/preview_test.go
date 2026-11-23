package intel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A preview counts, samples and rejects with reasons, says which sources
// already name the same networks, and keeps nothing.
func TestPreview(t *testing.T) {
	s := NewStore(t.TempDir())
	ctx := context.Background()
	s.Sync(ctx, []Source{{ID: "k", Name: "known", Importer: "lines", Transport: "local", Entries: []string{"198.51.100.7"}, Defaults: Attrs{Category: "c2"}}})
	p := s.Preview(ctx, Source{ID: "new", Importer: "csv", Options: Options{Column: 2}},
		strings.NewReader("a,198.51.100.7\nb,198.51.100.8\nc,not an address\nd,bad.example\n"))
	if p.Error != "" || p.Records != 3 || p.ByType[Network] != 2 || p.ByType[Domain] != 1 || len(p.Samples) != 3 {
		t.Fatalf("%+v", p)
	}
	if p.Rejected != 1 || p.Rejects[0].Raw != "c,not an address" || p.Rejects[0].Why == "" {
		t.Fatalf("rejects: %+v", p.Rejects)
	}
	if len(p.Overlap) != 1 || p.Overlap[0].Source != "known" || p.Overlap[0].Count != 1 {
		t.Fatalf("overlap: %+v", p.Overlap)
	}
	if len(s.Statuses()) != 1 {
		t.Fatal("the preview was kept")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"data":[{"ip":"192.0.2.1"}]}`)) }))
	defer srv.Close()
	p = s.Preview(ctx, Source{ID: "web", Importer: "json", URL: srv.URL, Options: Options{Path: "data.ip"}}, nil)
	if p.Error != "" || p.Records != 1 {
		t.Fatalf("fetched: %+v", p)
	}
}
