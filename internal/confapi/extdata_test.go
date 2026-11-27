package confapi

import (
	"context"
	"io"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/aliasfeed"
	"github.com/noahzmr/testudo/internal/dnstap"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/storage"
)

// The catalogue lists the model's data objects with their stores' status,
// one entry answers by key, and both need firewall.extdata:view (ADR 0032).
func TestExtDataCatalogue(t *testing.T) {
	r := newRig(t)
	src := r.mustCreate("admin", "intel-sources", map[string]any{"name": "our-list", "enabled": true, "importer": "lines",
		"transport": "local", "entries": []string{"192.0.2.7"}, "category": "attacker", "description": "What the SOC blocks."})
	id := src["id"].(string)
	r.api.ExtDataStatus = func() (map[string]intel.Status, map[string]aliasfeed.Status, map[string]ips.SourceStatus) {
		return map[string]intel.Status{id: {Records: 1}}, nil, nil
	}
	list := r.do("viewer", "GET", "/api/v1/extdata", nil).json(t)
	entries, _ := list["entries"].([]any)
	if len(entries) != 2 { // the source and its category
		t.Fatalf("entries: %v", list)
	}
	one := r.do("fwonly", "GET", "/api/v1/extdata/source:"+id, nil).json(t)
	if one["entries"].(float64) != 1 || one["description_origin"] != "operator" {
		t.Errorf("entry: %v", one)
	}
	for path, want := range map[string]int{
		"/api/v1/extdata/country:DEU": 400, "/api/v1/extdata/source:00000000-0000-4000-8000-0000000000ff": 404,
		"/api/v1/extdata?kind=planet": 400, "/api/v1/extdata?kind=category": 200,
	} {
		if got := r.do("viewer", "GET", path, nil).status; got != want {
			t.Errorf("%s: %d, want %d", path, got, want)
		}
	}
	users["nofw"] = Identity{Name: "nofw", Permissions: []string{"routing:read"}}
	defer delete(users, "nofw")
	if got := r.do("nofw", "GET", "/api/v1/extdata", nil).status; got != 403 {
		t.Errorf("without firewall: %d", got)
	}
}

type fakeHistory struct {
	hits     map[string]uint64
	held     map[string]bool
	accepted []string
}

func (f *fakeHistory) ExtUpdates(_ context.Context, source string, _ int) ([]storage.ExtUpdate, error) {
	return []storage.ExtUpdate{{ID: 7, Update: intel.Update{Source: source, Result: intel.ResultApplied, Added: 1}}}, nil
}

func (f *fakeHistory) ExtUpdate(_ context.Context, id int64) (storage.ExtUpdate, error) {
	if id != 7 {
		return storage.ExtUpdate{}, storage.ErrNoExtUpdate
	}
	return storage.ExtUpdate{ID: 7, Update: intel.Update{Source: "other", Result: intel.ResultApplied}}, nil
}

func (f *fakeHistory) HeldBack(source string) (intel.Held, bool) {
	return intel.Held{Records: 3, Reason: "less than half"}, f.held[source]
}

func (f *fakeHistory) ExtMatches(_ context.Context, key string, _ time.Time) ([]storage.ExtMatch, error) {
	return []storage.ExtMatch{{Key: key, Day: "2026-11-27", Source: "flows", Allowed: 4}}, nil
}

func (f *fakeHistory) RuleHits() map[string]uint64 { return f.hits }

func (f *fakeHistory) AcceptHeld(_ context.Context, source, actor string) error {
	if !f.held[source] {
		return intel.ErrNothingHeld
	}
	f.held[source] = false
	f.accepted = append(f.accepted, actor)
	return nil
}

// A source's history lists its updates and the version held back; an
// update of another source is not this one's; accepting needs update on
// the source and answers 409 when nothing is held (ADR 0032, E3).
func TestExtDataHistoryAPI(t *testing.T) {
	r := newRig(t)
	src := r.mustCreate("admin", "intel-sources", map[string]any{"name": "our-list", "enabled": true, "importer": "lines",
		"transport": "local", "entries": []string{"192.0.2.7"}})
	id := src["id"].(string)
	h := &fakeHistory{held: map[string]bool{id: true}}
	r.api.ExtDataHistory = h
	got := r.do("viewer", "GET", "/api/v1/extdata/source:"+id+"/history", nil).json(t)
	if us, _ := got["updates"].([]any); len(us) != 1 || got["held"] == nil {
		t.Fatalf("history: %v", got)
	}
	if st := r.do("viewer", "GET", "/api/v1/extdata/source:"+id+"/history/7", nil).status; st != 404 {
		t.Errorf("another source's update: %d", st)
	}
	if st := r.do("viewer", "POST", "/api/v1/extdata/source:"+id+"/accept", nil).status; st != 403 {
		t.Errorf("viewer accepts: %d", st)
	}
	if st := r.do("bob", "POST", "/api/v1/extdata/source:"+id+"/accept", nil).status; st != 204 || len(h.accepted) != 1 || h.accepted[0] != "bob" {
		t.Errorf("bob accepts: %d %v", st, h.accepted)
	}
	if st := r.do("bob", "POST", "/api/v1/extdata/source:"+id+"/accept", nil).status; st != 409 {
		t.Errorf("accept twice: %d", st)
	}
}

// Matches per day, and a rule's hits only where the key is its only
// external data object (E7).
func TestExtDataMatchesAPI(t *testing.T) {
	r := newRig(t)
	only := r.mustCreate("admin", "filter-rules", map[string]any{"name": "from-de", "enabled": true, "sequence": 10, "action": "drop",
		"protocol": "any", "from_locations": map[string]any{"mode": "include", "countries": []string{"DE"}}})
	r.mustCreate("admin", "filter-rules", map[string]any{"name": "de-and-fr", "enabled": true, "sequence": 20, "action": "drop",
		"protocol": "any", "from_locations": map[string]any{"mode": "include", "countries": []string{"DE", "FR"}}})
	r.api.ExtDataHistory = &fakeHistory{hits: map[string]uint64{only["id"].(string): 42}}
	got := r.do("viewer", "GET", "/api/v1/extdata/country:DE/matches?range=7d", nil).json(t)
	days, _ := got["days"].([]any)
	rules, _ := got["rules"].([]any)
	if len(days) != 1 || len(rules) != 1 || rules[0].(map[string]any)["packets"].(float64) != 42 || got["range_days"].(float64) != 7 {
		t.Fatalf("matches: %v", got)
	}
	if st := r.do("viewer", "GET", "/api/v1/extdata/country:DE/matches?range=1y", nil).status; st != 400 {
		t.Errorf("bad range: %d", st)
	}
}

// A lookup of an address carries what the answers said of it, if anything.
func TestExtDataLookupNames(t *testing.T) {
	r := newRig(t)
	r.api.AddressNames = func(a netip.Addr) (dnstap.Seen, bool) {
		return dnstap.Seen{PTR: "edge.example.net", Resolved: []string{"example.com"}}, a.String() == "93.184.215.14"
	}
	got := r.do("viewer", "GET", "/api/v1/extdata/lookup?q=93.184.215.14", nil).json(t)
	if n, _ := got["names"].(map[string]any); n["ptr"] != "edge.example.net" {
		t.Errorf("names: %v", got)
	}
	if got := r.do("viewer", "GET", "/api/v1/extdata/lookup?q=192.0.2.1", nil).json(t); got["names"] != nil {
		t.Errorf("no names: %v", got)
	}
}

type fakeStore struct{}

func (fakeStore) ExtEntries(id, q, typ string, cursor, limit int) (intel.EntryPage, error) {
	return intel.EntryPage{Entries: []intel.Record{{Type: intel.Network, Value: "192.0.2.1/32", Family: "emotet"}}, Total: 3, Next: 1}, nil
}
func (fakeStore) ListElements(string) []string { return []string{"192.0.2.0/24", "198.51.100.0/24"} }
func (fakeStore) ExtExport(w io.Writer, id, name, format string) error {
	_, err := io.WriteString(w, "192.0.2.1\n")
	return err
}

// Entries page a data object; an export carries its source's attribution
// in headers and a first comment line, and needs export.
func TestExtDataEntriesAndExport(t *testing.T) {
	r := newRig(t)
	var feodo string
	for _, e := range intel.Catalog {
		if e.Name == "feodo-tracker" {
			feodo = e.URL
		}
	}
	src := r.mustCreate("admin", "intel-sources", map[string]any{"name": "feodo-tracker", "enabled": true, "importer": "feodo-json", "url": feodo})
	list := r.mustCreate("admin", "aliases", map[string]any{"name": "partner", "type": "url_table", "url": "https://example.com/l.txt"})
	r.api.ExtDataStore = fakeStore{}
	got := r.do("viewer", "GET", "/api/v1/extdata/source:"+src["id"].(string)+"/entries?limit=1", nil).json(t)
	if es, _ := got["entries"].([]any); len(es) != 1 || got["total"].(float64) != 3 || es[0].(map[string]any)["fam"] != "emotet" {
		t.Errorf("entries: %v", got)
	}
	got = r.do("viewer", "GET", "/api/v1/extdata/list:"+list["id"].(string)+"/entries?q=198", nil).json(t)
	if es, _ := got["entries"].([]any); len(es) != 1 || got["total"].(float64) != 1 {
		t.Errorf("list entries: %v", got)
	}
	users["exporter"] = Identity{Name: "exporter", Permissions: []string{"*:read", "firewall.extdata:export"}}
	defer delete(users, "exporter")
	res := r.do("exporter", "GET", "/api/v1/extdata/source:"+src["id"].(string)+"/export?format=plain", nil)
	if res.status != 200 || !strings.HasPrefix(string(res.body), "# Feodo Tracker by abuse.ch · CC0\n192.0.2.1") || res.header.Get("X-Attribution") == "" {
		t.Errorf("export: %d %q %v", res.status, res.body, res.header)
	}
	users["noexport"] = Identity{Name: "noexport", Permissions: []string{"firewall.extdata:view"}}
	defer delete(users, "noexport")
	if st := r.do("noexport", "GET", "/api/v1/extdata/source:"+src["id"].(string)+"/export", nil).status; st != 403 {
		t.Errorf("export without the permission: %d", st)
	}
}
