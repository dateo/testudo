package intel

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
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

// Each download from a provider goes through Around, which hears what it
// brought; an error inside stays the download's error.
func TestAroundWrapsDownloads(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("192.0.2.1\n192.0.2.2\n")) }))
	defer srv.Close()
	s := NewStore(t.TempDir())
	var seen []string
	s.Around = func(ctx context.Context, src Source, fn func(context.Context) (string, error)) error {
		sum, err := fn(ctx)
		seen = append(seen, src.Name+": "+sum)
		return err
	}
	s.Sync(context.Background(), []Source{{ID: "a", Name: "two", Importer: "addresses", URL: srv.URL}})
	if len(seen) != 1 || seen[0] != "two: 2 records" || s.Statuses()[0].Records != 2 {
		t.Fatalf("%v %+v", seen, s.Statuses())
	}
}

// A local source is its entries; an upload source waits for a file, then
// takes it whatever its size, and keeps the last five files.
func TestLocalAndUpload(t *testing.T) {
	s := NewStore(t.TempDir())
	ctx := context.Background()
	local := Source{ID: "l", Name: "mine", Importer: "lines", Transport: "local", Entries: []string{"198.51.100.7", "bad.example"}}
	up := Source{ID: "u", Name: "drop", Importer: "lines", Transport: "upload", Defaults: Attrs{Category: "c2"}}
	s.Sync(ctx, []Source{local, up})
	st := map[string]Status{}
	for _, x := range s.Statuses() {
		st[x.ID] = x
	}
	if st["l"].Records != 2 || !strings.Contains(st["u"].Error, "no file") {
		t.Fatalf("%+v", st)
	}
	for i := 0; i < 7; i++ {
		body := addrs(2000)
		if i == 6 {
			body = "198.51.100.9\n" // far smaller: taken, it was sent
		}
		if _, err := s.Upload(up, strings.NewReader(body)); err != nil {
			t.Fatal(err)
		}
	}
	s.Sync(ctx, []Source{local, up})
	for _, x := range s.Statuses() {
		if x.ID == "u" && (x.Records != 1 || x.Error != "") {
			t.Fatalf("after the uploads: %+v", x)
		}
	}
	if len(s.Index().Lookup(netip.MustParseAddr("198.51.100.9")).Threats) != 1 {
		t.Fatal("the uploaded record is not looked up")
	}
	files, _ := os.ReadDir(filepath.Join(s.Dir, "u", "uploads"))
	if len(files) != keepUploads {
		t.Fatalf("%d uploads kept", len(files))
	}
}
