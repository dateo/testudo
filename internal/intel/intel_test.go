package intel

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

func TestRangePrefixes(t *testing.T) {
	for _, c := range []struct {
		lo, hi string
		want   []string
	}{
		{"1.0.0.0", "1.0.0.255", []string{"1.0.0.0/24"}},
		{"1.0.1.0", "1.0.3.255", []string{"1.0.1.0/24", "1.0.2.0/23"}},
		{"10.0.0.1", "10.0.0.1", []string{"10.0.0.1/32"}},
		{"0.0.0.0", "255.255.255.255", []string{"0.0.0.0/0"}},
		{"10.0.0.255", "10.0.1.0", []string{"10.0.0.255/32", "10.0.1.0/32"}},
		{"2a00:1450::", "2a00:1450:ffff:ffff:ffff:ffff:ffff:ffff", []string{"2a00:1450::/32"}},
		{"::", "ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff", []string{"::/0"}},
		{"2001:db8::ffff:ffff:ffff:ffff", "2001:db8:0:1::", []string{"2001:db8::ffff:ffff:ffff:ffff/128", "2001:db8:0:1::/128"}},
	} {
		var got []string
		for _, p := range RangePrefixes(netip.MustParseAddr(c.lo), netip.MustParseAddr(c.hi)) {
			got = append(got, p.String())
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s-%s: %v, want %v", c.lo, c.hi, got, c.want)
		}
	}
	if RangePrefixes(netip.MustParseAddr("10.0.0.2"), netip.MustParseAddr("10.0.0.1")) != nil {
		t.Error("a reversed range has prefixes")
	}
}

func TestNormalize(t *testing.T) {
	r := Record{Type: Network, Value: "10.1.2.3/8", Attrs: Attrs{Country: "de", Service: "AWS/S3", Tags: []string{"b", "a", "b"}}}
	if err := r.Normalize(); err != nil || r.Value != "10.0.0.0/8" || r.Country != "DE" || r.Service != "aws/s3" || !slices.Equal(r.Tags, []string{"a", "b"}) {
		t.Errorf("%+v %v", r, err)
	}
	for _, bad := range []Record{{Type: Network, Value: "x"}, {Type: Domain, Value: "1.2.3.4"}, {Type: Domain, Value: "nodot"},
		{Type: Domain, Value: "a b.example"}, {Type: Network, Value: "10.0.0.1", Attrs: Attrs{Category: "evil"}}, {Type: "zz", Value: "x"}} {
		if err := bad.Normalize(); err == nil {
			t.Errorf("%+v was accepted", bad)
		}
	}
	d := Record{Type: Domain, Value: "*.Example.COM."}
	if d.Normalize(); d.Value != "example.com" {
		t.Errorf("domain %q", d.Value)
	}
}

func parse(t *testing.T, importer, file string) []Record {
	t.Helper()
	imp, ok := ImporterNamed(importer)
	if !ok {
		t.Fatalf("no importer %s", importer)
	}
	f, err := os.Open("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []Record
	if err := imp.Read(f, Options{}, func(r Record) error { out = append(out, r); return nil }); err != nil {
		t.Fatalf("%s: %v", importer, err)
	}
	return out
}

func values(rs []Record) []string {
	var out []string
	for _, r := range rs {
		out = append(out, r.Value)
	}
	return out
}

func TestImporters(t *testing.T) {
	check := func(name string, got, want []string) {
		t.Helper()
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
	check("addresses", values(parse(t, "addresses", "addresses.txt")), []string{"192.0.2.10/32", "198.51.100.0/24", "2001:db8::1/128"})
	check("domains", values(parse(t, "domains", "domains.txt")), []string{"ads.example.com", "tracker.example.net", "adblock.example.org", "plain.example"})
	check("urls", values(parse(t, "urls", "urls.txt")), []string{"http://bad.example/payload.exe", "https://phish.example/login"})
	drop := parse(t, "spamhaus-drop", "drop_v4.json")
	check("spamhaus", values(drop), []string{"203.0.113.0/24", "198.18.0.0/15"})
	if !slices.Contains(drop[0].Tags, "sbl1") {
		t.Errorf("spamhaus tags %v", drop[0].Tags)
	}
	geo := parse(t, "dbip-country-csv", "dbip-country.csv")
	check("dbip-country", values(geo), []string{"1.0.0.0/24", "1.0.1.0/24", "1.0.2.0/23", "2a00:1450::/32"})
	if geo[1].Country != "CN" {
		t.Errorf("dbip country %+v", geo[1])
	}
	asn := parse(t, "dbip-asn-csv", "dbip-asn.csv")
	if len(asn) != 1 || asn[0].ASN != 13335 || asn[0].Org != "Cloudflare, Inc." {
		t.Errorf("dbip asn %+v", asn)
	}
	ip2asn := parse(t, "iptoasn", "iptoasn.tsv")
	if len(ip2asn) != 1 || ip2asn[0].ASN != 13335 || ip2asn[0].Country != "US" {
		t.Errorf("iptoasn %+v", ip2asn)
	}
	aws := parse(t, "aws", "aws.json")
	check("aws", values(aws), []string{"3.5.140.0/22", "52.219.0.0/20", "2a05:d07a:a000::/40"})
	if aws[1].Service != "aws/s3" || aws[1].Region != "eu-central-1" || aws[0].Service != "aws/amazon" {
		t.Errorf("aws %+v", aws)
	}
	gcp := parse(t, "gcp", "gcp.json")
	if len(gcp) != 2 || gcp[0].Service != "google/cloud" || gcp[0].Region != "africa-south1" {
		t.Errorf("gcp %+v", gcp)
	}
	az := parse(t, "azure", "azure.json")
	if len(az) != 2 || az[0].Service != "azure/azurestorage" || az[0].Region != "westeurope" {
		t.Errorf("azure %+v", az)
	}
	m365 := parse(t, "m365", "m365.json")
	check("m365", values(m365), []string{"13.107.6.152/31", "2603:1006::/40", "outlook.office.com", "outlook.com"})
	if m365[0].Service != "microsoft365/exchange" {
		t.Errorf("m365 %+v", m365[0])
	}
	gh := parse(t, "github", "github.json")
	check("github", values(gh), []string{"192.30.252.0/22", "140.82.112.0/20", "2a0a:a440::/29"})
	check("fastly", values(parse(t, "fastly", "fastly.json")), []string{"23.235.32.0/20", "2a04:4e40::/32"})

	// A page that is not a list fails rather than importing nothing.
	imp, _ := ImporterNamed("addresses")
	html := strings.Repeat("<html><body>not a list</body></html>\n", 50)
	if err := imp.Parse(strings.NewReader(html), func(Record) error { return nil }); err == nil {
		t.Error("an HTML page was imported as an address list")
	}
}

func TestIndex(t *testing.T) {
	geo := newBuilder("g", "dbip", KindGeo, 10)
	for _, r := range parse(t, "dbip-country-csv", "dbip-country.csv") {
		geo.add(r)
	}
	geo2 := newBuilder("g2", "other-geo", KindGeo, 20)
	geo2.add(Record{Type: Network, Value: "1.0.0.0/8", Attrs: Attrs{Country: "JP"}})
	threats := newBuilder("t", "feodo", KindThreat, 0)
	threats.add(Record{Type: Network, Value: "1.0.0.0/16", Attrs: Attrs{Category: "botnet", Confidence: 50}})
	threats.add(Record{Type: Network, Value: "1.0.1.7/32", Attrs: Attrs{Category: "c2", Confidence: 90}})
	threats.add(Record{Type: Domain, Value: "evil.example", Attrs: Attrs{Category: "malware", Confidence: 80}})
	svc := newBuilder("s", "aws", KindService, 0)
	for _, r := range parse(t, "aws", "aws.json") {
		svc.add(r)
	}
	x := newIndex([]*table{geo.done(), geo2.done(), threats.done(), svc.done()})

	info := x.Lookup(netip.MustParseAddr("1.0.1.7"))
	if info.Country != "CN" || len(info.Threats) != 2 {
		t.Errorf("1.0.1.7: %+v", info)
	}
	// Overlapping ranges inside one source are all found.
	cats := []Category{info.Threats[0].Category, info.Threats[1].Category}
	if !slices.Contains(cats, "c2") || !slices.Contains(cats, "botnet") {
		t.Errorf("threats %+v", info.Threats)
	}
	if info := x.Lookup(netip.MustParseAddr("1.200.0.1")); info.Country != "JP" || len(info.Threats) != 0 {
		t.Errorf("1.200.0.1 (only the second geo source): %+v", info)
	}
	if info := x.Lookup(netip.MustParseAddr("52.219.1.1")); !slices.Equal(info.Services, []string{"aws/s3"}) || info.Region != "eu-central-1" {
		t.Errorf("s3: %+v", info)
	}
	if info := x.Lookup(netip.MustParseAddr("2a00:1450:4001::1")); info.Country != "US" {
		t.Errorf("v6: %+v", info)
	}
	if info := x.Lookup(netip.MustParseAddr("::ffff:1.0.1.7")); info.Country != "CN" {
		t.Errorf("mapped: %+v", info)
	}
	if info := x.LookupDomain("www.Evil.example."); len(info.Threats) != 1 || info.Threats[0].Category != "malware" {
		t.Errorf("domain: %+v", info)
	}
	if info := x.LookupDomain("notevil.example"); !info.Empty() {
		t.Errorf("a sibling domain matched: %+v", info)
	}

	str := func(ps []netip.Prefix) []string {
		var out []string
		for _, p := range ps {
			out = append(out, p.String())
		}
		slices.Sort(out)
		return out
	}
	if got := str(x.Networks([]Filter{{Country: "cn"}})); !slices.Equal(got, []string{"1.0.1.0/24", "1.0.2.0/23"}) {
		t.Errorf("country cn: %v", got)
	}
	if got := str(x.Networks([]Filter{{Service: "aws", Region: "eu-central-1"}})); !slices.Equal(got, []string{"52.219.0.0/20"}) {
		t.Errorf("aws eu-central-1: %v", got)
	}
	if got := str(x.Networks([]Filter{{Category: "c2"}, {Category: "botnet", MinConfidence: 60}})); !slices.Equal(got, []string{"1.0.1.7/32"}) {
		t.Errorf("c2 or confident botnet: %v", got)
	}
	if got := str(x.Networks([]Filter{{Sources: []string{"other-geo"}}})); !slices.Equal(got, []string{"1.0.0.0/8"}) {
		t.Errorf("by source: %v", got)
	}
	if got := x.Domains([]Filter{{Category: "malware"}}); !slices.Equal(got, []string{"evil.example"}) {
		t.Errorf("domains: %v", got)
	}
}

func tarGz(t *testing.T, name string, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	tw.WriteHeader(&tar.Header{Name: "GeoLite2-Country_20260101/COPYRIGHT.txt", Mode: 0o644, Size: 2, Typeflag: tar.TypeReg})
	tw.Write([]byte("(c)"[:2]))
	tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
	tw.Write(body)
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func TestStore(t *testing.T) {
	var hits, conditional atomic.Int32
	body := atomic.Pointer[string]{}
	list := "192.0.2.1\n192.0.2.2\n"
	body.Store(&list)
	var auth atomic.Pointer[string]
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		a := r.Header.Get("Authorization") + r.URL.Query().Get("key")
		auth.Store(&a)
		b := *body.Load()
		etag := fmt.Sprintf("%q", fmt.Sprint(len(b)))
		switch r.URL.Path {
		case "/list.txt":
			if r.Header.Get("If-None-Match") == etag {
				conditional.Add(1)
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", etag)
			w.Write([]byte(b))
		case "/list.tar.gz":
			w.Write(tarGz(t, "dir/list.csv", []byte("1.0.0.0,1.0.0.255,AU\n")))
		case "/dbip-2026-11.csv":
			http.NotFound(w, r) // not out yet
		case "/dbip-2026-10.csv":
			w.Write([]byte("1.0.0.0,1.0.0.255,AU\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	now := time.Date(2026, 11, 1, 3, 0, 0, 0, time.UTC)
	dir := t.TempDir() + "/intel" // not there yet
	s := NewStore(dir)
	s.Now = func() time.Time { return now }
	ctx := context.Background()
	src := Source{ID: "s1", Name: "bad", Importer: "addresses", URL: srv.URL + "/list.txt", Defaults: Attrs{Category: "c2", Confidence: 90}}
	if !s.Sync(ctx, []Source{src}) {
		t.Fatal("the first sync changed nothing")
	}
	if info := s.Index().Lookup(netip.MustParseAddr("192.0.2.2")); len(info.Threats) != 1 || info.Threats[0].Category != "c2" || info.Threats[0].Source != "bad" {
		t.Fatalf("lookup: %+v", info)
	}
	// Not due: nobody is asked.
	s.Sync(ctx, []Source{src})
	if hits.Load() != 1 {
		t.Errorf("asked %d times before it was due", hits.Load())
	}
	// Due: asked with the validator, nothing changed.
	now = now.Add(2 * time.Hour)
	if s.Sync(ctx, []Source{src}) || conditional.Load() != 1 {
		t.Errorf("the conditional request: %d", conditional.Load())
	}
	// A restart loads the kept records without asking.
	s2 := NewStore(dir)
	s2.Now = s.Now
	if !s2.Sync(ctx, []Source{src}) || hits.Load() != 2 {
		t.Errorf("after a restart: %d requests", hits.Load())
	}
	if info := s2.Index().Lookup(netip.MustParseAddr("192.0.2.1")); len(info.Threats) != 1 {
		t.Errorf("kept records: %+v", info)
	}
	// A broken download keeps the last version and says why.
	big := ""
	for i := range 2000 {
		big += fmt.Sprintf("10.0.%d.%d\n", i/256, i%256)
	}
	body.Store(&big)
	now = now.Add(2 * time.Hour)
	s.Sync(ctx, []Source{src})
	small := "10.9.9.9\n"
	body.Store(&small)
	now = now.Add(2 * time.Hour)
	s.Sync(ctx, []Source{src})
	st := s.Statuses()[0]
	if st.Records != 2000 || !strings.Contains(st.Error, "kept") {
		t.Errorf("after a shrunken list: %+v", st)
	}
	if info := s.Index().Lookup(netip.MustParseAddr("10.0.1.1")); len(info.Threats) != 1 {
		t.Error("the last good list is gone")
	}
	if st.Next.Sub(now) > 2*time.Minute {
		t.Errorf("a failed source is retried at %v", st.Next.Sub(now))
	}
	// A member of an archive; the month that is not out yet; a token.
	geo := Source{ID: "s2", Name: "geo", Importer: "dbip-country-csv", URL: srv.URL + "/list.tar.gz"}
	month := Source{ID: "s3", Name: "month", Importer: "dbip-country-csv", URL: srv.URL + "/dbip-{yyyy}-{mm}.csv?key={token}", Token: "sekret"}
	s.Sync(ctx, []Source{src, geo, month})
	for _, st := range s.Statuses() {
		if st.ID == "s1" {
			continue
		}
		if st.Error != "" || st.Records == 0 {
			t.Errorf("%s: %+v", st.Name, st)
		}
		if strings.Contains(st.URL, "sekret") {
			t.Errorf("the token is in the status: %s", st.URL)
		}
	}
	if a := *auth.Load(); a != "sekret" {
		t.Errorf("the token was sent as %q", a)
	}
	// A source that goes is forgotten, on disk too.
	if !s.Sync(ctx, []Source{geo}) {
		t.Error("removing sources changed nothing")
	}
	if _, err := os.Stat(dir + "/s1"); !os.IsNotExist(err) {
		t.Errorf("the removed source's records stayed: %v", err)
	}
}

func TestMMDB(t *testing.T) {
	w, err := mmdbwriter.New(mmdbwriter.Options{DatabaseType: "test", IPVersion: 6, RecordSize: 28})
	if err != nil {
		t.Fatal(err)
	}
	add := func(cidr string, rec mmdbtype.Map) {
		_, n, _ := net.ParseCIDR(cidr)
		if err := w.Insert(n, rec); err != nil {
			t.Fatal(err)
		}
	}
	// MaxMind's and DB-IP's shape, and IPinfo Lite's.
	add("81.2.69.0/24", mmdbtype.Map{"country": mmdbtype.Map{"iso_code": mmdbtype.String("GB")},
		"autonomous_system_number": mmdbtype.Uint32(20712), "autonomous_system_organization": mmdbtype.String("Andrews & Arnold")})
	add("2a01:4f8::/32", mmdbtype.Map{"country_code": mmdbtype.String("DE"), "asn": mmdbtype.String("AS3320"), "as_name": mmdbtype.String("Telekom")})
	add("5.9.10.0/24", mmdbtype.Map{"is_hosting_provider": mmdbtype.Bool(true)})
	add("45.33.0.0/24", mmdbtype.Map{"country_code": mmdbtype.String("US"), "hosting": mmdbtype.Bool(true)})
	var buf bytes.Buffer
	if _, err := w.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	imp, _ := ImporterNamed("mmdb")
	var got []Record
	if err := imp.Parse(&buf, func(r Record) error { got = append(got, r); return nil }); err != nil {
		t.Fatal(err)
	}
	byValue := map[string]Record{}
	for _, r := range got {
		byValue[r.Value] = r
	}
	if r := byValue["81.2.69.0/24"]; r.Country != "GB" || r.ASN != 20712 || r.Org != "Andrews & Arnold" {
		t.Errorf("maxmind shape: %+v (all: %v)", r, values(got))
	}
	if r := byValue["2a01:4f8::/32"]; r.Country != "DE" || r.ASN != 3320 || r.Org != "Telekom" {
		t.Errorf("ipinfo shape: %+v", r)
	}
	// Hosting flags of licensed databases (ADR 0032, E5).
	if r := byValue["5.9.10.0/24"]; len(r.Tags) != 1 || r.Tags[0] != "hosting" {
		t.Errorf("maxmind hosting: %+v", r)
	}
	if r := byValue["45.33.0.0/24"]; len(r.Tags) != 1 || r.Country != "US" {
		t.Errorf("ipinfo hosting: %+v", r)
	}
	if r := byValue["81.2.69.0/24"]; len(r.Tags) != 0 {
		t.Errorf("no flag, no tag: %+v", r)
	}
	if err := imp.Parse(strings.NewReader("not a database"), func(Record) error { return nil }); err == nil {
		t.Error("a text file was taken for a database")
	}
}

func TestCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range Catalog {
		if seen[e.Name] {
			t.Errorf("%s twice", e.Name)
		}
		seen[e.Name] = true
		if _, ok := ImporterNamed(e.Importer); !ok {
			t.Errorf("%s: no importer %s", e.Name, e.Importer)
		}
		if !strings.HasPrefix(e.URL, "https://") || e.License == "" || e.Homepage == "" {
			t.Errorf("%s: %+v", e.Name, e)
		}
		if e.Category != "" && !ValidCategory(e.Category) {
			t.Errorf("%s: category %s", e.Name, e.Category)
		}
		if strings.Contains(e.URL, "{token}") && e.Token == "" {
			t.Errorf("%s needs a token but does not say which", e.Name)
		}
	}
}

func TestParseSelector(t *testing.T) {
	f, err := ParseSelector("service:AWS & region:eu-central-1")
	if err != nil || f.Service != "aws" || f.Region != "eu-central-1" {
		t.Errorf("%+v %v", f, err)
	}
	if f, err := ParseSelector("asn:AS3320"); err != nil || f.ASN != 3320 {
		t.Errorf("%+v %v", f, err)
	}
	if f, err := ParseSelector("category:c2&confidence:80&source:feodo"); err != nil || f.Category != "c2" || f.MinConfidence != 80 || f.Sources[0] != "feodo" {
		t.Errorf("%+v %v", f, err)
	}
	for _, bad := range []string{"", "DE", "country:Germany", "asn:x", "category:evil", "confidence:0", "colour:red", "service:"} {
		if _, err := ParseSelector(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

// A cluster member copies the leader's records; when it leads itself it
// asks the source.
func TestStoreFromLeader(t *testing.T) {
	ctx := context.Background()
	leader := NewStore(t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("192.0.2.7\n")) }))
	defer srv.Close()
	src := Source{ID: "s1", Name: "list", Importer: "addresses", URL: srv.URL, Defaults: Attrs{Category: "scanner"}}
	leader.Sync(ctx, []Source{src})
	leads := false
	asked := 0
	member := NewStore(t.TempDir())
	member.Fetch = func(_ context.Context, s Source, st Status) (io.ReadCloser, string, error) {
		if leads {
			return nil, "", ErrFromSource
		}
		asked++
		path, sha, ok := leader.RecordsFile(s.ID)
		if !ok {
			return nil, "", errors.New("the leader has nothing")
		}
		if sha == st.SHA256 {
			return nil, "", nil
		}
		f, err := os.Open(path)
		return f, sha, err
	}
	if !member.Sync(ctx, []Source{src}) || asked != 1 {
		t.Fatalf("the member did not take the leader's records (%d)", asked)
	}
	if info := member.Index().Lookup(netip.MustParseAddr("192.0.2.7")); len(info.Threats) != 1 || info.Threats[0].Category != "scanner" {
		t.Errorf("member lookup: %+v", info)
	}
	if a, b := member.Statuses()[0].SHA256, leader.Statuses()[0].SHA256; a != b {
		t.Errorf("hashes differ: %s %s", a, b)
	}
	leads = true
	member.Now = func() time.Time { return time.Now().Add(48 * time.Hour) }
	member.Sync(ctx, []Source{src})
	if st := member.Statuses()[0]; st.Error != "" || st.URL == "" {
		t.Errorf("leading, the member did not ask the source: %+v", st)
	}
}

// The importers keep what the source says of each entry and of the file
// (ADR 0032, E2).
func TestImportersKeepTheSourcesFields(t *testing.T) {
	drop := parse(t, "spamhaus-drop", "drop_v4.json")
	if drop[0].Extra["rir"] != "arin" {
		t.Errorf("spamhaus rir: %+v", drop[0])
	}
	feodo := parse(t, "feodo-json", "feodo.json")
	if len(feodo) != 2 || feodo[0].Family != "emotet" || feodo[0].Status != "offline" ||
		feodo[0].FirstListed != "2022-06-04T21:24:53Z" || feodo[1].Extra["port"] != "443" || feodo[1].Extra["hostname"] != "host.example" {
		t.Errorf("feodo: %+v", feodo)
	}
	m365 := parse(t, "m365", "m365.json")
	if len(m365) == 0 || m365[0].Extra["endpoint_set"] != "1" {
		t.Errorf("m365: %+v", m365)
	}
	// What the file says of itself comes as a meta record, kept apart.
	imp, _ := ImporterNamed("spamhaus-drop")
	f, _ := os.Open("testdata/drop_v4.json")
	defer f.Close()
	var meta map[string]string
	_ = imp.ReadWithMeta(f, Options{}, func(r Record) error {
		if r.Type == Meta {
			meta = r.Extra
		}
		return nil
	})
	if meta["built"] != "2023-11-14T22:13:20Z" || meta["terms"] != "y" {
		t.Errorf("spamhaus meta: %v", meta)
	}
}

// Extra fields are bounded, whatever a source sends.
func TestRecordExtraIsBounded(t *testing.T) {
	x := map[string]string{}
	for i := 0; i < 20; i++ {
		x[fmt.Sprintf("k%02d", i)] = strings.Repeat("v", 500)
	}
	x[strings.Repeat("k", 40)] = "too long a key"
	r := Record{Type: Network, Value: "192.0.2.1", Extra: x, FirstListed: "2024-01-02"}
	if err := r.Normalize(); err != nil {
		t.Fatal(err)
	}
	if len(r.Extra) != maxExtra || len(r.Extra["k00"]) != maxExtraValue || r.FirstListed != "2024-01-02T00:00:00Z" {
		t.Errorf("bounded: %d fields, %d bytes, %q", len(r.Extra), len(r.Extra["k00"]), r.FirstListed)
	}
}

// The records file carries its format and the file's meta; a file of an
// older format is rebuilt from the source at once, without validators.
func TestRecordsFormatAndRebuild(t *testing.T) {
	body, _ := os.ReadFile("testdata/drop_v4.json")
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		if r.Header.Get("If-None-Match") != "" {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Write(body)
	}))
	defer srv.Close()
	dir := t.TempDir()
	src := Source{ID: "drop", Name: "drop", Importer: "spamhaus-drop", URL: srv.URL, Defaults: Attrs{Category: "attacker"}}
	s := NewStore(dir)
	s.Sync(context.Background(), []Source{src})
	st := s.Statuses()[0]
	if st.Records != 2 || st.Meta["built"] != "2023-11-14T22:13:20Z" {
		t.Fatalf("status: %+v", st)
	}
	f, _ := os.Open(s.recordsPath("drop"))
	h, err := readRecords(f, func(Record) error { return nil })
	f.Close()
	if err != nil || h.Format != RecordsFormat || h.Meta["terms"] != "y" {
		t.Fatalf("header %+v %v", h, err)
	}
	// An old file: the same records without a header.
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write([]byte(`{"t":"net","v":"203.0.113.0/24"}` + "\n"))
	zw.Close()
	if err := os.WriteFile(s.recordsPath("drop"), buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	s2 := NewStore(dir)
	s2.Sync(context.Background(), []Source{src})
	if asked != 2 || s2.Statuses()[0].Records != 2 || len(s2.Index().Lookup(netip.MustParseAddr("198.18.0.1")).Threats) == 0 {
		t.Fatalf("not rebuilt: asked %d, %+v", asked, s2.Statuses()[0])
	}
}

// Every catalogue entry has its curated publisher, attribution and
// description (ADR 0032, E1), and nothing is curated for no entry.
func TestCatalogueIsCurated(t *testing.T) {
	names := map[string]bool{}
	for _, e := range Catalog {
		names[e.Name] = true
		if e.Publisher == "" || e.Attribution == "" || e.Description == "" {
			t.Errorf("%s: publisher, attribution and description are curated", e.Name)
		}
	}
	for n := range curated {
		if !names[n] {
			t.Errorf("curated text for %s, which is no catalogue entry", n)
		}
	}
}
