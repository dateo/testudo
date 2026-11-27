package intel

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ErrFromSource tells the store to ask the source itself.
var ErrFromSource = errors.New("intel: ask the source")

// Source is where records come from: one of the model's intel sources.
type Source struct {
	ID, Name string
	Importer string
	// URL may hold {token} for Token and {yyyy} and {mm} for the current
	// month (DB-IP names its monthly files so).
	URL   string
	Token string
	Auth  Auth
	// Refresh is how often the source is asked; zero is the importer's.
	Refresh time.Duration
	// Defaults fill the facets a record leaves empty: a threat list's
	// category, a range list's service.
	Defaults Attrs
	Priority int
	License  string
	// Options describe a generic format (csv, json, lines, stix21).
	Options Options
	// Transport is https (empty), upload or local; Entries are a local
	// source's records.
	Transport string
	Entries   []string
}

func (s Source) config() string {
	raw, _ := json.Marshal([]any{s.Importer, s.URL, s.Defaults, s.Priority, s.Auth, s.Options, s.Transport, s.Entries})
	h := sha256.Sum256(append(raw, s.Token...))
	return hex.EncodeToString(h[:8])
}

// Status is what is known about a source's records.
type Status struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Importer string    `json:"importer"`
	Kind     Kind      `json:"kind"`
	License  string    `json:"license,omitempty"`
	Records  int       `json:"records"`
	Updated  time.Time `json:"updated,omitzero"` // when the records last changed
	Checked  time.Time `json:"checked,omitzero"` // when the source was last asked
	Next     time.Time `json:"next,omitzero"`
	Error    string    `json:"error,omitempty"`
	SHA256   string    `json:"sha256,omitempty"` // of the stored records

	Config       string `json:"config"`
	ETag         string `json:"etag,omitempty"`
	LastModified string `json:"last_modified,omitempty"`
	URL          string `json:"url,omitempty"` // as asked, without the token
	Failures     int    `json:"failures,omitempty"`
	// Meta is what the file said about itself (its build date, a sync
	// token), as the importer read it (ADR 0032, E2).
	Meta map[string]string `json:"meta,omitempty"`
	// Types counts the records per type; Fields are the fields of its
	// own the source fills (family, first_listed, status and the extra
	// fields' names), for the catalogue (ADR 0032, E1).
	Types  map[Type]int `json:"types,omitempty"`
	Fields []string     `json:"fields,omitempty"`

	// update is the last attempt's history entry, handed to OnUpdate.
	update *Update
}

// RecordsFormat is the version of the records file. A file of an older
// version is rebuilt from the source on the next sync; nothing on disk is
// migrated.
const RecordsFormat = 2

// fileHeader is the first line of a records file.
type fileHeader struct {
	Format int               `json:"format"`
	Meta   map[string]string `json:"meta,omitempty"`
}

var errOldFormat = errors.New("intel: the records file is of an older format")

// readRecords reads a records file (gzipped JSON lines): its header and
// every record. A file without a header is of format 1.
func readRecords(r io.Reader, fn func(Record) error) (fileHeader, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return fileHeader{}, err
	}
	dec := json.NewDecoder(bufio.NewReader(zr))
	h := fileHeader{Format: 1}
	first := true
	for {
		var raw json.RawMessage
		if err := dec.Decode(&raw); errors.Is(err, io.EOF) {
			return h, nil
		} else if err != nil {
			return h, err
		}
		if first {
			first = false
			var fh fileHeader
			if json.Unmarshal(raw, &fh) == nil && fh.Format > 0 {
				h = fh
				continue
			}
		}
		var rec Record
		if err := json.Unmarshal(raw, &rec); err != nil {
			return h, err
		}
		if err := fn(rec); err != nil {
			return h, err
		}
	}
}

const (
	maxDownload = 1 << 30
	// A list of at least shrinkGuard records is held to the sanity
	// bounds: a new version may not be less than half or more than four
	// times as long (smaller lists move too much to judge).
	shrinkGuard = 1000
)

// Store keeps every source's records under Dir and the index over them.
type Store struct {
	Dir    string
	Client *http.Client
	Now    func() time.Time
	// Fetch, when set, replaces the download from the source: a cluster
	// member takes the records its leader already has (gzipped JSON lines,
	// with their hash). Nil records and a nil error mean nothing changed;
	// ErrFromSource sends the store to the source itself.
	Fetch func(ctx context.Context, src Source, st Status) (records io.ReadCloser, sha string, err error)
	// Around, when set, runs each download from a provider: the engine
	// makes it a job (ADR 0012), shown while it runs and stoppable. It
	// returns what the download returned.
	Around func(ctx context.Context, src Source, fn func(ctx context.Context) (string, error)) error
	// OnUpdate, when set, gets every attempt that read a version of a
	// source: applied, unchanged, held back or failed, with what changed
	// (ADR 0032, E3). It is called without the store's lock held.
	OnUpdate func(Update)

	mu     sync.Mutex
	tables map[string]*table
	status map[string]Status
	idx    atomic.Pointer[Index]

	// The enrichment index (ADR 0032, E4), rebuilt off the request path
	// when a reference table changes.
	enrich      atomic.Pointer[Enrichment]
	enrichBusy  atomic.Bool
	enrichDirty atomic.Bool
	enrichKey   string // the reference tables it was built from
}

// Enrichment is the current enrichment index, or nil before the first.
func (s *Store) Enrichment() *Enrichment { return s.enrich.Load() }

// refKey names the reference and network tables by the hash of their
// records, so that a change of a threat list, or a table becoming a stub,
// does not rebuild the enrichment.
func (s *Store) refKey() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var parts []string
	for id, t := range s.tables {
		if t.kind == KindGeo || t.kind == KindASN || t.kind == KindNetwork {
			parts = append(parts, id+"@"+s.status[id].SHA256)
		}
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

// full is a reference table with its ranges: the table itself, or its
// records read from disk when it is a stub.
func (s *Store) full(t *table) *table {
	if !t.stub() {
		return t
	}
	f, err := s.load(Source{ID: t.id, Name: t.name, Priority: t.priority}, Importer{Kind: t.kind})
	if err != nil {
		return t
	}
	return f
}

// stubOf is a reference table without its ranges.
func stubOf(t *table) *table {
	return &table{id: t.id, name: t.name, kind: t.kind, priority: t.priority, count: t.count}
}

// scheduleEnrich builds the enrichment in the background; changes during a
// build start another one after it.
func (s *Store) scheduleEnrich() {
	s.enrichDirty.Store(true)
	if !s.enrichBusy.CompareAndSwap(false, true) {
		return
	}
	go func() {
		for {
			s.enrichDirty.Store(false)
			if key := s.refKey(); key != s.enrichKey || s.enrich.Load() == nil {
				// The reference tables in full, from disk where they are
				// stubs, only for the build.
				var ts []*table
				for _, t := range s.Index().tables {
					if t.kind == KindGeo || t.kind == KindASN || t.kind == KindNetwork {
						ts = append(ts, s.full(t))
					}
				}
				x := newIndex(ts)
				// Wall time: the build runs beside the store, never with its clock.
				e := BuildEnrichment(x, x.NetKinds(), time.Now())
				at := map[string]time.Time{}
				for _, st := range s.Statuses() {
					at[st.ID] = st.Updated
				}
				e.SetUpdated(at)
				s.enrichKey = key
				s.enrich.Store(e)
				// From now on the enrichment is the one resident copy of
				// the reference data: the tables keep their names and counts.
				s.mu.Lock()
				for id, t := range s.tables {
					if (t.kind == KindGeo || t.kind == KindASN) && !t.stub() {
						s.tables[id] = stubOf(t)
					}
				}
				s.publishLocked()
				s.mu.Unlock()
			}
			s.enrichBusy.Store(false)
			if !s.enrichDirty.Load() || !s.enrichBusy.CompareAndSwap(false, true) {
				return
			}
		}
	}()
}

// NewStore opens the store, loading what was kept.
func NewStore(dir string) *Store {
	s := &Store{Dir: dir, tables: map[string]*table{}, status: map[string]Status{},
		Client: &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 5 || req.URL.Scheme != "https" && req.URL.Scheme != "http" {
				return http.ErrUseLastResponse
			}
			return nil
		}}}
	s.idx.Store(newIndex(nil))
	_ = os.MkdirAll(dir, 0o700)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name(), "status.json"))
		if err != nil {
			continue
		}
		var st Status
		if json.Unmarshal(raw, &st) == nil && st.ID == e.Name() {
			s.status[st.ID] = st
		}
	}
	return s
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Index is the current view of the records.
func (s *Store) Index() *Index { return s.idx.Load() }

// Statuses reports every source.
func (s *Store) Statuses() []Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Status, 0, len(s.status))
	for _, st := range s.status {
		out = append(out, st)
	}
	return out
}

func (s *Store) recordsPath(id string) string { return filepath.Join(s.Dir, id, "records.jsonl.gz") }

// RecordsFile is where a source's records are kept, with their hash: what
// a cluster member asks its leader for.
func (s *Store) RecordsFile(id string) (path, sha string, ok bool) {
	s.mu.Lock()
	st, ok := s.status[id]
	s.mu.Unlock()
	if !ok || st.SHA256 == "" {
		return "", "", false
	}
	return s.recordsPath(id), st.SHA256, true
}

func (s *Store) saveStatus(st Status) {
	_ = os.MkdirAll(filepath.Join(s.Dir, st.ID), 0o700)
	raw, _ := json.MarshalIndent(st, "", " ")
	tmp := filepath.Join(s.Dir, st.ID, "status.json.tmp")
	if os.WriteFile(tmp, raw, 0o600) == nil {
		_ = os.Rename(tmp, filepath.Join(s.Dir, st.ID, "status.json"))
	}
}

// Sync brings the store in line with the sources: loads kept records,
// asks the sources that are due and forgets the sources that are gone. It
// reports whether any records changed.
func (s *Store) Sync(ctx context.Context, sources []Source) bool {
	changed := false
	live := map[string]bool{}
	for _, src := range sources {
		live[src.ID] = true
		if s.syncOne(ctx, src) {
			changed = true
		}
	}
	s.mu.Lock()
	for id := range s.status {
		if !live[id] {
			delete(s.status, id)
			if _, ok := s.tables[id]; ok {
				delete(s.tables, id)
				changed = true
			}
			_ = os.RemoveAll(filepath.Join(s.Dir, id))
		}
	}
	if changed {
		s.rebuildLocked()
	}
	s.mu.Unlock()
	return changed
}

func (s *Store) rebuildLocked() {
	s.publishLocked()
	s.scheduleEnrich()
}

// publishLocked makes the current tables and enrichment the index.
func (s *Store) publishLocked() {
	ts := make([]*table, 0, len(s.tables))
	for _, t := range s.tables {
		ts = append(ts, t)
	}
	x := newIndex(ts)
	x.enrich = s.enrich.Load()
	s.idx.Store(x)
}

func (s *Store) syncOne(ctx context.Context, src Source) bool {
	imp, ok := ImporterNamed(src.Importer)
	s.mu.Lock()
	st, known := s.status[src.ID]
	_, loaded := s.tables[src.ID]
	s.mu.Unlock()
	if !ok {
		st = Status{ID: src.ID, Name: src.Name, Importer: src.Importer, Error: "unknown importer " + src.Importer}
		s.mu.Lock()
		s.status[src.ID] = st
		s.mu.Unlock()
		return false
	}
	cfg := src.config()
	changed := false
	rebuild := false
	// Records kept from before are used until the source is asked again.
	// A file of an older format is asked for again now, without the
	// validators that would let the source answer "unchanged".
	if known && !loaded && st.Config == cfg && st.SHA256 != "" {
		if t, err := s.load(src, imp); err == nil {
			s.mu.Lock()
			s.tables[src.ID] = t
			s.mu.Unlock()
			changed = true
		} else if errors.Is(err, errOldFormat) && src.Transport == "" {
			rebuild = true
			st.ETag, st.LastModified, st.SHA256 = "", "", ""
		}
	}
	now := s.now()
	st.ID, st.Name, st.Importer, st.Kind, st.License = src.ID, src.Name, src.Importer, imp.Kind, src.License
	if known && st.Config == cfg && now.Before(st.Next) && !rebuild {
		s.mu.Lock()
		s.status[src.ID] = st
		s.mu.Unlock()
		return changed
	}
	if st.Config != cfg {
		// Another URL, importer or defaults: the kept records and their
		// validators are not this source's.
		st.ETag, st.LastModified, st.Failures = "", "", 0
	}
	refresh := imp.Refresh
	if src.Refresh > 0 {
		refresh = src.Refresh
	}
	refresh = max(refresh, imp.MinRefresh)
	t, err := s.update(ctx, src, imp, &st)
	st.Checked, st.Config = now, cfg
	if err != nil {
		st.Error = err.Error()
		st.Failures++
		st.Next = now.Add(min(refresh, time.Duration(1<<min(st.Failures, 10))*time.Minute))
	} else {
		st.Error, st.Failures = "", 0
		st.Next = now.Add(refresh)
	}
	u := st.update
	st.update = nil
	s.mu.Lock()
	if t != nil {
		s.tables[src.ID] = t
		changed = true
	}
	s.status[src.ID] = st
	s.mu.Unlock()
	s.saveStatus(st)
	s.report(u, src, imp, now)
	return changed
}

// report hands an update's history entry to OnUpdate.
func (s *Store) report(u *Update, src Source, imp Importer, at time.Time) {
	if u == nil || s.OnUpdate == nil {
		return
	}
	u.Source, u.Name, u.Kind, u.At = src.ID, src.Name, imp.Kind, at
	s.OnUpdate(*u)
}

// load reads kept records back into a table.
func (s *Store) load(src Source, imp Importer) (*table, error) {
	f, err := os.Open(s.recordsPath(src.ID))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b := newBuilder(src.ID, src.Name, imp.Kind, src.Priority)
	h, err := readRecords(f, func(r Record) error { b.add(r); return nil })
	if err != nil {
		return nil, err
	}
	if h.Format < RecordsFormat {
		return nil, errOldFormat
	}
	return b.done(), nil
}

// update asks the source and imports a new version. A nil table with a
// nil error means nothing changed.
func (s *Store) update(ctx context.Context, src Source, imp Importer, st *Status) (*table, error) {
	switch src.Transport {
	case "local":
		// The entries are the list; nobody is asked.
		body := strings.Join(src.Entries, "\n")
		return s.storeTrusted(src, imp, st, func(emit func(Record) error) error {
			return imp.ReadWithMeta(strings.NewReader(body), src.Options, emit)
		})
	case "upload":
		// The records come with each upload (Upload).
		if st.SHA256 == "" {
			return nil, errors.New("intel: no file has been uploaded yet")
		}
		return nil, nil
	}
	if s.Fetch != nil {
		rc, etag, err := s.Fetch(ctx, src, *st)
		if errors.Is(err, ErrFromSource) {
			return s.download(ctx, src, imp, st)
		}
		if err != nil || rc == nil {
			return nil, err
		}
		defer rc.Close()
		return s.store(src, imp, st, func(emit func(Record) error) error {
			// The leader's file: its header's meta travels as a meta record.
			h, err := readRecords(rc, emit)
			if err == nil && len(h.Meta) > 0 {
				err = emit(Record{Type: Meta, Extra: h.Meta})
			}
			return err
		}, etag)
	}
	return s.download(ctx, src, imp, st)
}

// download asks the source itself, through Around when it is set.
func (s *Store) download(ctx context.Context, src Source, imp Importer, st *Status) (*table, error) {
	if s.Around == nil {
		return s.downloadNow(ctx, src, imp, st)
	}
	var t *table
	err := s.Around(ctx, src, func(ctx context.Context) (string, error) {
		var err error
		t, err = s.downloadNow(ctx, src, imp, st)
		switch {
		case err != nil:
			return "", err
		case t == nil:
			return "unchanged", nil
		}
		return fmt.Sprintf("%d records", t.count), nil
	})
	return t, err
}

func (s *Store) downloadNow(ctx context.Context, src Source, imp Importer, st *Status) (*table, error) {
	d := Download{URL: src.URL, Token: src.Token, Auth: src.Auth, Dir: s.Dir, Client: s.Client, Now: s.now()}
	if st.SHA256 != "" {
		d.ETag, d.LastModified = st.ETag, st.LastModified
	}
	got, err := Fetch(ctx, d)
	if err != nil {
		return nil, err
	}
	defer got.Close()
	if got.NotModified {
		return nil, nil
	}
	body, err := got.Open(imp.Member)
	if err != nil {
		return nil, err
	}
	t, err := s.store(src, imp, st, func(emit func(Record) error) error { return imp.ReadWithMeta(body, src.Options, emit) }, "")
	if err != nil {
		return nil, err
	}
	st.ETag, st.LastModified, st.URL = got.ETag, got.LastModified, got.URL
	return t, nil
}

// store imports records into a new file and table, checks them against
// the last version and puts them in place.
func (s *Store) store(src Source, imp Importer, st *Status, parse func(func(Record) error) error, sha string) (*table, error) {
	dir := filepath.Join(s.Dir, src.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(dir, "records-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	zw := gzip.NewWriter(io.MultiWriter(f, h))
	bw := bufio.NewWriterSize(zw, 1<<16)
	enc := json.NewEncoder(bw)
	b := newBuilder(src.ID, src.Name, imp.Kind, src.Priority)
	d := src.Defaults
	// The records go to a temporary file first: the header, which carries
	// what the file said about itself, is known only at the end.
	body, err := os.CreateTemp(dir, "body-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(body.Name())
	defer body.Close()
	bodyW := bufio.NewWriterSize(body, 1<<16)
	enc = json.NewEncoder(bodyW)
	meta := map[string]string{}
	types := map[Type]int{}
	fields := map[string]bool{}
	err = parse(func(r Record) error {
		if r.Type == Meta {
			for k, v := range r.Extra {
				meta[k] = v
			}
			return nil
		}
		if r.Country == "" {
			r.Country = d.Country
		}
		if r.Service == "" {
			r.Service, r.Region = d.Service, d.Region
		}
		if r.Category == "" {
			r.Category = d.Category
		}
		if r.Confidence == 0 {
			r.Confidence = d.Confidence
		}
		if len(d.Tags) > 0 {
			r.Tags = append(r.Tags, d.Tags...)
		}
		if err := r.Normalize(); err != nil {
			return nil // the importer's tolerance counted it already
		}
		b.add(r)
		types[r.Type]++
		if r.Family != "" {
			fields["family"] = true
		}
		if r.FirstListed != "" {
			fields["first_listed"] = true
		}
		if r.Status != "" {
			fields["status"] = true
		}
		if len(fields) < 64 {
			for k := range r.Extra {
				fields[k] = true
			}
		}
		return enc.Encode(r)
	})
	if err != nil {
		st.update = &Update{Result: ResultFailed, Reason: err.Error()}
		return nil, err
	}
	meta = boundExtra(meta)
	if err := json.NewEncoder(bw).Encode(fileHeader{Format: RecordsFormat, Meta: meta}); err != nil {
		return nil, err
	}
	if err := bodyW.Flush(); err != nil {
		return nil, err
	}
	if _, err := body.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	if _, err := io.Copy(bw, body); err != nil {
		return nil, err
	}
	if err := bw.Flush(); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	t := b.done()
	sum := hex.EncodeToString(h.Sum(nil))
	// Sanity (ADR 0016): an empty version, or one less than half or more
	// than four times the last good one, is more likely a provider's error
	// page, a cut download or a changed format than the list; the last one
	// is kept, the new one is held back with the reason (E3), and an
	// operator may accept it.
	// A copy of the leader's records (sha set) was judged by the leader:
	// what it accepted, a member takes.
	var held error
	switch {
	case sha != "":
	case t.count == 0 && st.Records > 0:
		held = fmt.Errorf("intel: the new version has no records; the last one is kept")
	case st.Records >= shrinkGuard && (t.count*2 < st.Records || t.count > st.Records*4):
		what := "less than half"
		if t.count > st.Records {
			what = "more than four times"
		}
		held = fmt.Errorf("intel: the new version has %d records, %s the last good one (%d); the last one is kept", t.count, what, st.Records)
	}
	if held != nil {
		if err := f.Close(); err == nil {
			s.holdBack(src.ID, f.Name(), Held{At: s.now(), Reason: held.Error(), Records: t.count, SHA256: sum, Types: types})
		}
		st.update = &Update{Result: ResultHeldBack, Reason: held.Error(), Records: t.count, SHA256: sum, Types: types}
		return nil, held
	}
	if sha != "" && sha != sum {
		st.update = &Update{Result: ResultFailed, Reason: "the records do not match their hash"}
		return nil, errors.New("intel: the records do not match their hash")
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := os.Chmod(f.Name(), 0o600); err != nil {
		return nil, err
	}
	unchanged := st.SHA256 == sum
	// The version before, in full, for the history: a stub is read from
	// its file before the new one takes its place.
	var old *table
	if !unchanged {
		s.mu.Lock()
		old = s.tables[src.ID]
		s.mu.Unlock()
		if old != nil {
			old = s.full(old)
		}
	}
	if err := os.Rename(f.Name(), s.recordsPath(src.ID)); err != nil {
		return nil, err
	}
	u := &Update{Result: ResultUnchanged, Records: t.count, SHA256: sum, Types: types}
	if !unchanged {
		u.Result = ResultApplied
		diff(old, t, u)
	}
	st.update = u
	s.dropHeld(src.ID) // a good version makes the held one moot
	st.Records, st.SHA256, st.Meta, st.Types = t.count, sum, meta, types
	st.Fields = nil // a new slice: the old one may be read elsewhere
	for f := range fields {
		st.Fields = append(st.Fields, f)
	}
	sort.Strings(st.Fields)
	if unchanged {
		return nil, nil
	}
	st.Updated = s.now()
	return t, nil
}

// keepUploads is how many uploaded files a source keeps.
const keepUploads = 5

// Upload reads a file sent to an upload source: it becomes the source's
// records as its format says, and the file is kept with the last few.
func (s *Store) Upload(src Source, r io.Reader) (Status, error) {
	imp, ok := ImporterNamed(src.Importer)
	if !ok {
		return Status{}, fmt.Errorf("intel: unknown format %s", src.Importer)
	}
	dir := filepath.Join(s.Dir, src.ID, "uploads")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Status{}, err
	}
	f, err := os.CreateTemp(dir, s.now().UTC().Format("20060102T150405")+"-*")
	if err != nil {
		return Status{}, err
	}
	keep := false
	defer func() {
		f.Close()
		if !keep {
			os.Remove(f.Name())
		}
	}()
	s.mu.Lock()
	st := s.status[src.ID]
	s.mu.Unlock()
	st.ID, st.Name, st.Importer, st.Kind, st.License = src.ID, src.Name, src.Importer, imp.Kind, src.License
	body := io.TeeReader(io.LimitReader(r, maxDownload), f)
	t, err := s.storeTrusted(src, imp, &st, func(emit func(Record) error) error { return imp.ReadWithMeta(body, src.Options, emit) })
	now := s.now()
	st.Checked, st.Config = now, src.config()
	if err != nil {
		st.Error = err.Error()
	} else {
		st.Error, st.Updated = "", now
		keep = true
		_ = os.Chmod(f.Name(), 0o600)
	}
	u := st.update
	st.update = nil
	s.mu.Lock()
	if t != nil {
		s.tables[src.ID] = t
		s.rebuildLocked()
	}
	s.status[src.ID] = st
	s.mu.Unlock()
	s.saveStatus(st)
	s.report(u, src, imp, now)
	// The last few files stay, the oldest go.
	if ents, _ := os.ReadDir(dir); len(ents) > keepUploads {
		for _, e := range ents[:len(ents)-keepUploads] {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	return st, err
}

// storeTrusted stores what an operator gave (an upload, local entries):
// the size bounds meant for providers do not apply.
func (s *Store) storeTrusted(src Source, imp Importer, st *Status, parse func(func(Record) error) error) (*table, error) {
	prev := st.Records
	st.Records = 0
	t, err := s.store(src, imp, st, parse, "")
	if err != nil {
		st.Records = prev
	}
	return t, err
}
