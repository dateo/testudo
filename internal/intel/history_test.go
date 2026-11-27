package intel

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func geoTable(kind Kind, recs ...Record) *table {
	b := newBuilder("geo", "geo", kind, 0)
	for _, r := range recs {
		if err := r.Normalize(); err != nil {
			panic(err)
		}
		b.add(r)
	}
	return b.done()
}

func net4(v, cc string) Record { return Record{Type: Network, Value: v, Attrs: Attrs{Country: cc}} }

// A reference source's update is summarised per country, with the moves
// between countries and their examples (Q2).
func TestDiffAreasMoves(t *testing.T) {
	old := geoTable(KindGeo, net4("192.0.2.0/24", "DE"), net4("198.51.100.0/24", "NL"), net4("2001:db8::/32", "DE"))
	cur := geoTable(KindGeo, net4("192.0.2.0/25", "DE"), net4("192.0.2.128/25", "FR"), net4("203.0.113.0/24", "US"), net4("2001:db8::/32", "DE"))
	var u Update
	diff(old, cur, &u)
	areas := map[string]AreaChange{}
	for _, a := range u.Areas {
		areas[a.Key] = a
	}
	if a := areas["country:NL"]; a.V4Removed != 256 || a.RangesRemoved != 1 {
		t.Errorf("NL: %+v", a)
	}
	if a := areas["country:US"]; a.V4Added != 256 {
		t.Errorf("US: %+v", a)
	}
	if a := areas["country:FR"]; a.V4Added != 128 {
		t.Errorf("FR: %+v", a)
	}
	if a := areas["country:DE"]; a.V4Removed != 128 || a.V6Removed != 0 {
		t.Errorf("DE: %+v", a)
	}
	if len(u.Moves) != 1 || u.Moves[0].From != "country:DE" || u.Moves[0].To != "country:FR" || u.Moves[0].V4 != 128 ||
		len(u.Moves[0].Examples) != 1 || u.Moves[0].Examples[0] != "192.0.2.128/25" {
		t.Errorf("moves: %+v", u.Moves)
	}
}

// Every attempt that read a version is reported: applied with what was
// added and removed, unchanged, held back with its file kept, and accepted.
func TestHistoryOfAList(t *testing.T) {
	var mu sync.Mutex
	body := "192.0.2.1\n192.0.2.2\nbad.example\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Write([]byte(body))
	}))
	defer srv.Close()
	set := func(b string) { mu.Lock(); body = b; mu.Unlock() }
	s := NewStore(t.TempDir())
	var got []Update
	s.OnUpdate = func(u Update) { got = append(got, u) }
	src := Source{ID: "l", Name: "list", Importer: "addresses", URL: srv.URL, Defaults: Attrs{Category: "attacker"}}
	sync1 := func() {
		s.mu.Lock()
		st := s.status["l"]
		st.Next = st.Checked // ask again now
		s.status["l"] = st
		s.mu.Unlock()
		s.Sync(context.Background(), []Source{src})
	}
	sync1()
	set("192.0.2.2\n192.0.2.3\n")
	sync1()
	sync1()
	if len(got) != 3 {
		t.Fatalf("%d updates: %+v", len(got), got)
	}
	if got[0].Result != ResultApplied || got[0].Added != 2 || got[0].Source != "l" {
		t.Errorf("first: %+v", got[0])
	}
	u := got[1]
	if u.Result != ResultApplied || u.Added != 1 || u.Removed != 1 || len(u.Changes) != 2 ||
		u.Changes[0] != (Change{Op: "add", Type: Network, Value: "192.0.2.3/32", Facet: "attacker"}) ||
		u.Changes[1].Op != "remove" || u.ByFacet["attacker"] != [2]int{1, 1} {
		t.Errorf("second: %+v", u)
	}
	if got[2].Result != ResultUnchanged {
		t.Errorf("third: %+v", got[2])
	}

	// Grow it past the guard, then cut it to a tenth: held back.
	var big strings.Builder
	for i := 0; i < 1200; i++ {
		fmt.Fprintf(&big, "10.0.%d.%d\n", i/250, i%250+1)
	}
	set(big.String())
	sync1()
	set("10.0.0.1\n")
	sync1()
	last := got[len(got)-1]
	if last.Result != ResultHeldBack || last.Records != 1 || !strings.Contains(last.Reason, "less than half") {
		t.Fatalf("held back: %+v", last)
	}
	h, ok := s.HeldBack("l")
	if !ok || h.Records != 1 || s.Statuses()[0].Records != 1200 {
		t.Fatalf("held: %+v %v; status %+v", h, ok, s.Statuses()[0])
	}
	if err := s.AcceptHeld(src, "alice"); err != nil {
		t.Fatal(err)
	}
	last = got[len(got)-1]
	if last.Result != ResultApplied || last.Removed != 1199 || !strings.Contains(last.Reason, "accepted by alice") ||
		s.Statuses()[0].Records != 1 {
		t.Errorf("accepted: %+v; status %+v", last, s.Statuses()[0])
	}
	if _, ok := s.HeldBack("l"); ok {
		t.Errorf("still held")
	}
	if err := s.AcceptHeld(src, "alice"); err != ErrNothingHeld {
		t.Errorf("accept twice: %v", err)
	}
}
