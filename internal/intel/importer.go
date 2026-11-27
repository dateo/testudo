package intel

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// Kind is what an importer's records are about.
type Kind string

const (
	KindGeo     Kind = "geo"     // countries of networks
	KindASN     Kind = "asn"     // autonomous systems of networks
	KindService Kind = "service" // networks and domains of cloud and SaaS services
	KindThreat  Kind = "threat"  // hostile addresses, domains, URLs
	KindNetwork Kind = "network" // what kind of network an AS is (ADR 0032, E5)
)

// Importer turns one format into records.
type Importer struct {
	Name string
	Kind Kind
	Doc  string
	// Member picks the file of an archive (by suffix), such as ".mmdb".
	Member string
	// Refresh is how often its sources are fetched unless they say
	// otherwise; MinRefresh is the least interval they may ask for.
	Refresh, MinRefresh time.Duration
	// Parse reads the download (decompressed) and emits its records.
	Parse func(r io.Reader, emit func(Record) error) error
	// ParseOpts, for a generic format, reads it as the source's Options
	// say; such an importer has no Parse.
	ParseOpts func(r io.Reader, o Options, emit func(Record) error) error
}

// Read parses r as the importer reads it, with o for a generic format:
// the records only.
func (i Importer) Read(r io.Reader, o Options, emit func(Record) error) error {
	return i.ReadWithMeta(r, o, func(rec Record) error {
		if rec.Type == Meta {
			return nil
		}
		return emit(rec)
	})
}

// ReadWithMeta is Read with what the file says about itself, as Meta
// records: the store keeps them on the source's status.
func (i Importer) ReadWithMeta(r io.Reader, o Options, emit func(Record) error) error {
	if i.ParseOpts != nil {
		return i.ParseOpts(r, o, emit)
	}
	return i.Parse(r, emit)
}

var importers = map[string]Importer{}

func register(i Importer) {
	if i.Refresh == 0 {
		i.Refresh = 24 * time.Hour
	}
	if i.MinRefresh == 0 {
		i.MinRefresh = time.Hour
	}
	importers[i.Name] = i
}

// Lookup returns the importer of that name.
func ImporterNamed(name string) (Importer, bool) {
	i, ok := importers[name]
	return i, ok
}

// ImporterNames lists the importers, sorted.
func ImporterNames() []string {
	out := make([]string, 0, len(importers))
	for n := range importers {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// ErrStop ends a parse early without an error (used by tests).
var ErrStop = errors.New("intel: stop")

// lines calls fn for each line without comments (# and, when semicolon
// is set, ;) and surrounding blanks.
func lines(r io.Reader, semicolon bool, fn func(n int, line string) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		cut := "#"
		if semicolon {
			cut = "#;"
		}
		if i := strings.IndexAny(line, cut); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if err := fn(n, line); err != nil {
			return err
		}
	}
	return sc.Err()
}

// tolerant wraps emit so that a few bad lines are skipped but a download
// that is mostly not of the format fails: a wrong URL must not quietly
// become an empty or partial list.
type tolerant struct {
	emit      func(Record) error
	good, bad int
	firstBad  string
}

func (t *tolerant) add(r Record, raw string) error {
	if err := r.Normalize(); err != nil {
		t.bad++
		if t.firstBad == "" {
			t.firstBad = raw
		}
		return t.check()
	}
	t.good++
	return t.emit(r)
}

func (t *tolerant) check() error {
	if t.bad > 20 && t.bad*10 > t.good {
		return fmt.Errorf("intel: too many lines are not of the format (first: %q)", t.firstBad)
	}
	return nil
}

func (t *tolerant) done() error {
	if t.good == 0 && t.bad > 0 {
		return fmt.Errorf("intel: no line is of the format (first: %q)", t.firstBad)
	}
	return t.check()
}
