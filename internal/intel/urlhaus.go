package intel

import (
	"encoding/csv"
	"errors"
	"io"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// URLhaus exports since abuse.ch asks for an Auth-Key (June 2025): a CSV
// with the key in the download's path, one row per URL:
//
//	# id,dateadded,url,url_status,last_online,threat,tags,urlhaus_link,reporter
//	"3061234","2025-07-01 10:00:00","http://198.51.100.7/x.sh","online",...
//
// Only URLs reported online are kept. "urlhaus-csv" yields the URLs,
// "urlhaus-csv-hosts" the hosts they are on: names as domains, addresses
// as networks.
func init() {
	register(Importer{Name: "urlhaus-csv", Kind: KindThreat, Refresh: time.Hour, MinRefresh: 5 * time.Minute,
		Doc: "URLhaus export (CSV, with the Auth-Key in the path): the URLs online",
		Parse: func(r io.Reader, emit func(Record) error) error {
			return urlhausRows(r, emit, func(u *url.URL, raw string, tags []string, row []string, t *tolerant) error {
				return t.add(urlhausRecord(Record{Type: URL, Value: raw, Attrs: Attrs{Tags: tags}}, row), raw)
			})
		}})
	register(Importer{Name: "urlhaus-csv-hosts", Kind: KindThreat, Refresh: time.Hour, MinRefresh: 5 * time.Minute,
		Doc: "URLhaus export (CSV, with the Auth-Key in the path): the hosts of the URLs online",
		Parse: func(r io.Reader, emit func(Record) error) error {
			seen := map[string]bool{}
			return urlhausRows(r, emit, func(u *url.URL, raw string, _ []string, row []string, t *tolerant) error {
				h := u.Hostname()
				if h == "" || seen[h] {
					return nil
				}
				seen[h] = true
				if a, err := netip.ParseAddr(h); err == nil {
					return t.add(urlhausRecord(Record{Type: Network, Value: a.String()}, row), raw)
				}
				return t.add(urlhausRecord(Record{Type: Domain, Value: h}, row), raw)
			})
		}})
}

// urlhausRecord keeps what URLhaus says of an entry (ADR 0032, E2): the
// columns are id, dateadded, url, url_status, last_online, threat, tags,
// urlhaus_link, reporter.
func urlhausRecord(rec Record, row []string) Record {
	rec.FirstListed, rec.Status = row[1], row[3]
	x := map[string]string{"urlhaus_id": row[0]}
	if len(row) > 5 {
		x["threat"] = row[5]
	}
	if len(row) > 7 {
		x["urlhaus_link"] = row[7]
	}
	rec.Extra = x
	return rec
}

func urlhausRows(r io.Reader, emit func(Record) error, fn func(u *url.URL, raw string, tags []string, row []string, t *tolerant) error) error {
	cr := csv.NewReader(r)
	cr.Comment = '#'
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	cr.ReuseRecord = true
	t := &tolerant{emit: emit}
	var emitErr error
	for {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.bad++
			if t.firstBad == "" {
				t.firstBad = err.Error()
			}
			if e := t.check(); e != nil {
				return e
			}
			continue
		}
		if len(row) < 4 {
			t.bad++
			if t.firstBad == "" {
				t.firstBad = strings.Join(row, ",")
			}
			continue
		}
		if row[3] != "online" {
			continue
		}
		raw := strings.TrimSpace(row[2])
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			t.bad++
			if t.firstBad == "" {
				t.firstBad = raw
			}
			continue
		}
		var tags []string
		if len(row) > 6 && row[6] != "" && row[6] != "None" {
			tags = strings.Split(row[6], ",")
		}
		if emitErr = fn(u, raw, tags, row, t); emitErr != nil {
			return emitErr
		}
	}
	return t.done()
}
