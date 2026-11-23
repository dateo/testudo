package intel

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func addrs(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "10.%d.%d.1\n", i/256, i%256)
	}
	return b.String()
}

// A version less than half or more than four times the last good one
// keeps the last one and says why; one within the bounds replaces it.
func TestSanityBounds(t *testing.T) {
	var body atomic.Pointer[string]
	first := addrs(2000)
	body.Store(&first)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(*body.Load())) }))
	defer srv.Close()
	now := time.Date(2026, 11, 23, 3, 0, 0, 0, time.UTC)
	s := NewStore(t.TempDir())
	s.Now = func() time.Time { return now }
	src := Source{ID: "s1", Name: "list", Importer: "addresses", URL: srv.URL}
	ctx := context.Background()
	s.Sync(ctx, []Source{src})
	records := func() (int, string) { st := s.Statuses()[0]; return st.Records, st.Error }
	for _, c := range []struct {
		n       int
		records int
		err     string
	}{
		{900, 2000, "less than half"},
		{9000, 2000, "more than four times"},
		{1500, 1500, ""},
	} {
		b := addrs(c.n)
		body.Store(&b)
		now = now.Add(48 * time.Hour)
		s.Sync(ctx, []Source{src})
		if got, err := records(); got != c.records || !strings.Contains(err, c.err) || (c.err == "" && err != "") {
			t.Fatalf("%d lines: %d records kept, error %q", c.n, got, err)
		}
	}
}
