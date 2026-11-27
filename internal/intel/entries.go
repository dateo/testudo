package intel

import (
	"os"
	"strings"
)

// Entries of a source (ADR 0032, E9): its records in the order of its
// file, those holding q (a prefix or any part of the value, or of its
// family or tags) and of type typ, from cursor on. A page is limit long;
// next is the cursor of the page after it, -1 when there is none; total
// counts every match.
type EntryPage struct {
	Entries []Record `json:"entries"`
	Total   int      `json:"total"`
	Next    int      `json:"next"`
}

// Entries pages through a source's records.
func (s *Store) Entries(id, q string, typ Type, cursor, limit int) (EntryPage, error) {
	page := EntryPage{Next: -1}
	path, _, ok := s.RecordsFile(id)
	if !ok {
		return page, ErrNoRecords
	}
	f, err := os.Open(path)
	if err != nil {
		return page, err
	}
	defer f.Close()
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	q = strings.ToLower(strings.TrimSpace(q))
	_, err = readRecords(f, func(r Record) error {
		if typ != "" && r.Type != typ {
			return nil
		}
		if q != "" && !strings.Contains(strings.ToLower(r.Value), q) && !strings.Contains(r.Family, q) &&
			!strings.Contains(strings.ToLower(strings.Join(r.Tags, " ")), q) {
			return nil
		}
		if page.Total >= cursor && len(page.Entries) < limit {
			page.Entries = append(page.Entries, r)
		} else if page.Total >= cursor && page.Next < 0 {
			page.Next = page.Total
		}
		page.Total++
		return nil
	})
	return page, err
}

// RangesOf a country or an AS in the enrichment, as prefixes, from cursor
// on (a page of at most limit), with the total.
func (e *Enrichment) RangesOf(country string, asn uint32, cursor, limit int) (out []string, total, next int) {
	next = -1
	if e == nil {
		return nil, 0, -1
	}
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	cc := 0
	if country != "" {
		for i, c := range e.ccs {
			if c == strings.ToUpper(country) {
				cc = i
			}
		}
		if cc == 0 {
			return nil, 0, -1
		}
	}
	as := 0
	if asn != 0 {
		for i, a := range e.ases {
			if a == asn {
				as = i
			}
		}
		if as == 0 {
			return nil, 0, -1
		}
	}
	take := func(lo, hi u128, v4 bool) {
		if total >= cursor && len(out) < limit {
			out = append(out, rangeText(lo, hi, v4))
		} else if total >= cursor && next < 0 {
			next = total
		}
		total++
	}
	for _, r := range e.v4 {
		if (cc == 0 || int(r.cc) == cc) && (as == 0 || int(r.as) == as) {
			take(u128{0, uint64(r.lo)}, u128{0, uint64(r.hi)}, true)
		}
	}
	for _, r := range e.v6 {
		if (cc == 0 || int(r.cc) == cc) && (as == 0 || int(r.as) == as) {
			take(r.lo, r.hi, false)
		}
	}
	return out, total, next
}
