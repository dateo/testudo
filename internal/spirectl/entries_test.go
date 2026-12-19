package spirectl

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spiffe/go-spiffe/v2/spiffeid"
)

var td = spiffeid.RequireTrustDomainFromString("fw.example.com")

const n1, n2 = "5e0c9f1a-2b3c-4d5e-8f70-112233445566", "6f1d0a2b-3c4d-4e5f-8a70-223344556677"

func TestBuild(t *testing.T) {
	d, err := Build(td, []Node{{n1}, {n2}}, 12*time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Entries) != 2 {
		t.Fatalf("%d entries", len(d.Entries))
	}
	e := d.Entries[EntryID("c0re", "core", n1)]
	if e.SPIFFEID.String() != "spiffe://fw.example.com/testudo/node/"+n1+"/core" ||
		e.ParentID.String() != "spiffe://fw.example.com/spire/agent/x509pop/node/"+n1 ||
		e.X509TTL != 12*time.Hour || e.Hint != "core" {
		t.Errorf("core entry: %+v", e)
	}
	got := []string{}
	for _, s := range e.Selectors {
		got = append(got, s.String())
	}
	if want := []string{"systemd:id:testudo.service", "unix:path:/usr/bin/testudo", "unix:uid:0"}; !slices.Equal(got, want) {
		t.Errorf("selectors %v, want %v", got, want)
	}
	if _, err := Build(td, []Node{{"fw1"}}, time.Hour, nil); err == nil {
		t.Error("a node without a UUID built")
	}
}

func TestEntryIDStable(t *testing.T) {
	a, b := EntryID("c0re", "core", n1), EntryID("c0re", "core", n1)
	if a != b || !strings.HasPrefix(a, "testudo-c0re-") || len(a) != len("testudo-c0re-")+16 {
		t.Fatalf("%s %s", a, b)
	}
	if a == EntryID("c0re", "core", n2) {
		t.Fatal("two nodes, one ID")
	}
}

func TestDiff(t *testing.T) {
	want, _ := Build(td, []Node{{n1}, {n2}}, time.Hour, nil)
	e1 := want.Entries[EntryID("c0re", "core", n1)]
	e2 := want.Entries[EntryID("c0re", "core", n2)]

	// The server's copy lists selectors in another order: no change.
	shuffled := e1
	shuffled.Selectors = []Selector{e1.Selectors[2], e1.Selectors[0], e1.Selectors[1]}
	changed := e2
	changed.X509TTL = 2 * time.Hour
	stray := Entry{ID: "made-by-hand", SPIFFEID: spiffeid.RequireFromString("spiffe://fw.example.com/x"), ParentID: e1.ParentID}

	p := Diff(want, []Entry{shuffled, changed, stray})
	if len(p.Create) != 0 || len(p.Update) != 1 || p.Update[0].ID != e2.ID || p.Update[0].X509TTL != time.Hour ||
		!slices.Equal(p.Delete, []string{"made-by-hand"}) {
		t.Fatalf("plan: %+v", p)
	}
	p = Diff(want, nil)
	if len(p.Create) != 2 || p.Create[0].ID > p.Create[1].ID {
		t.Fatalf("create from nothing: %+v", p)
	}
	if !Diff(want, []Entry{e1, e2}).Empty() {
		t.Fatal("in step, but a plan")
	}
}

type fakeServer struct {
	entries map[string]Entry
	failOn  string
}

func (f *fakeServer) ListEntries(context.Context) ([]Entry, error) {
	var out []Entry
	for _, e := range f.entries {
		out = append(out, e)
	}
	return out, nil
}
func (f *fakeServer) CreateEntries(_ context.Context, es []Entry) error {
	var errs []error
	for _, e := range es {
		if e.ID == f.failOn {
			errs = append(errs, errors.New("refused"))
			continue
		}
		f.entries[e.ID] = e
	}
	return errors.Join(errs...)
}
func (f *fakeServer) UpdateEntries(ctx context.Context, es []Entry) error {
	return f.CreateEntries(ctx, es)
}
func (f *fakeServer) DeleteEntries(_ context.Context, ids []string) error {
	for _, id := range ids {
		delete(f.entries, id)
	}
	return nil
}

func TestReconcile(t *testing.T) {
	want, _ := Build(td, []Node{{n1}, {n2}}, time.Hour, nil)
	srv := &fakeServer{entries: map[string]Entry{"stray": {ID: "stray"}}, failOn: EntryID("c0re", "core", n2)}
	p, err := Reconcile(context.Background(), srv, want)
	if err == nil || len(p.Create) != 2 || len(p.Delete) != 1 {
		t.Fatalf("first round: %+v %v", p, err)
	}
	if _, ok := srv.entries[EntryID("c0re", "core", n1)]; !ok {
		t.Fatal("one failure stopped the others")
	}
	srv.failOn = ""
	if p, err = Reconcile(context.Background(), srv, want); err != nil || len(p.Create) != 1 {
		t.Fatalf("second round: %+v %v", p, err)
	}
	if p, err = Reconcile(context.Background(), srv, want); err != nil || !p.Empty() {
		t.Fatalf("third round: %+v %v", p, err)
	}
}

func TestAPIRoundTrip(t *testing.T) {
	want, _ := Build(td, []Node{{n1}}, time.Hour, nil)
	e := want.Entries[EntryID("c0re", "core", n1)]
	e.DNSNames = []string{"b.example", "a.example"}
	got, err := fromAPI(toAPI(e))
	if err != nil || !same(e, got) {
		t.Fatalf("%+v %v", got, err)
	}
}
