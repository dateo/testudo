package intel

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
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
	// Refresh is how often the source is asked; zero is the importer's.
	Refresh time.Duration
	// Defaults fill the facets a record leaves empty: a threat list's
	// category, a range list's service.
	Defaults Attrs
	Priority int
	License  string
}

func (s Source) config() string {
	raw, _ := json.Marshal([]any{s.Importer, s.URL, s.Defaults, s.Priority})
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
}

const (
	maxDownload = 1 << 30
	// A list that shrinks to less than a tenth is more likely a broken
	// download than the truth.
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

	mu     sync.Mutex
	tables map[string]*table
	status map[string]Status
	idx    atomic.Pointer[Index]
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
	ts := make([]*table, 0, len(s.tables))
	for _, t := range s.tables {
		ts = append(ts, t)
	}
	s.idx.Store(newIndex(ts))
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
	// Records kept from before are used until the source is asked again.
	if known && !loaded && st.Config == cfg && st.SHA256 != "" {
		if t, err := s.load(src, imp); err == nil {
			s.mu.Lock()
			s.tables[src.ID] = t
			s.mu.Unlock()
			changed = true
		}
	}
	now := s.now()
	st.ID, st.Name, st.Importer, st.Kind, st.License = src.ID, src.Name, src.Importer, imp.Kind, src.License
	if known && st.Config == cfg && now.Before(st.Next) {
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
	s.mu.Lock()
	if t != nil {
		s.tables[src.ID] = t
		changed = true
	}
	s.status[src.ID] = st
	s.mu.Unlock()
	s.saveStatus(st)
	return changed
}

// load reads kept records back into a table.
func (s *Store) load(src Source, imp Importer) (*table, error) {
	f, err := os.Open(s.recordsPath(src.ID))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	b := newBuilder(src.ID, src.Name, imp.Kind, src.Priority)
	dec := json.NewDecoder(bufio.NewReader(zr))
	for {
		var r Record
		if err := dec.Decode(&r); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		b.add(r)
	}
	return b.done(), nil
}

func expand(u string, now time.Time, token string) string {
	return strings.NewReplacer("{yyyy}", now.Format("2006"), "{mm}", now.Format("01"), "{token}", token).Replace(u)
}

// update asks the source and imports a new version. A nil table with a
// nil error means nothing changed.
func (s *Store) update(ctx context.Context, src Source, imp Importer, st *Status) (*table, error) {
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
			zr, err := gzip.NewReader(rc)
			if err != nil {
				return err
			}
			dec := json.NewDecoder(bufio.NewReader(zr))
			for {
				var r Record
				if err := dec.Decode(&r); errors.Is(err, io.EOF) {
					return nil
				} else if err != nil {
					return err
				}
				if err := emit(r); err != nil {
					return err
				}
			}
		}, etag)
	}
	return s.download(ctx, src, imp, st)
}

// download asks the source itself.
func (s *Store) download(ctx context.Context, src Source, imp Importer, st *Status) (*table, error) {
	if !strings.HasPrefix(src.URL, "https://") && !strings.HasPrefix(src.URL, "http://") {
		return nil, errors.New("intel: only http and https sources are supported")
	}
	now := s.now().UTC()
	u := expand(src.URL, now, src.Token)
	res, err := s.get(ctx, src, u, st)
	if err == nil && res.StatusCode == http.StatusNotFound && strings.Contains(src.URL, "{mm}") {
		// The new month's file may not be out yet.
		res.Body.Close()
		u = expand(src.URL, now.AddDate(0, -1, 0), src.Token)
		res, err = s.get(ctx, src, u, st)
	}
	if err != nil {
		return nil, fmt.Errorf("intel: %s", strings.ReplaceAll(err.Error(), src.Token+"", "****"))
	}
	defer res.Body.Close()
	shown := expand(src.URL, now, "****")
	switch {
	case res.StatusCode == http.StatusNotModified && st.SHA256 != "":
		return nil, nil
	case res.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("intel: %s answered %s", shown, res.Status)
	}
	tmp, err := os.CreateTemp(s.Dir, "download-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	n, err := io.Copy(tmp, io.LimitReader(res.Body, maxDownload+1))
	if err != nil {
		return nil, fmt.Errorf("intel: download: %w", err)
	}
	if n > maxDownload {
		return nil, fmt.Errorf("intel: the download is larger than %d bytes", maxDownload)
	}
	body, err := unpack(tmp, n, imp.Member)
	if err != nil {
		return nil, err
	}
	t, err := s.store(src, imp, st, func(emit func(Record) error) error { return imp.Parse(body, emit) }, "")
	if err != nil {
		return nil, err
	}
	st.ETag, st.LastModified, st.URL = res.Header.Get("ETag"), res.Header.Get("Last-Modified"), shown
	return t, nil
}

func (s *Store) get(ctx context.Context, src Source, u string, st *Status) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "testudo-intel")
	if src.Token != "" && !strings.Contains(src.URL, "{token}") {
		if user, pass, ok := strings.Cut(src.Token, ":"); ok {
			req.SetBasicAuth(user, pass)
		} else {
			req.Header.Set("Authorization", "Bearer "+src.Token)
		}
	}
	if st.SHA256 != "" {
		if st.ETag != "" {
			req.Header.Set("If-None-Match", st.ETag)
		}
		if st.LastModified != "" {
			req.Header.Set("If-Modified-Since", st.LastModified)
		}
	}
	return s.Client.Do(req)
}

// unpack opens the download: gzip, tar (in gzip or not) and zip are taken
// apart, and the member that ends in member (or the first file) is read.
func unpack(f *os.File, size int64, member string) (io.Reader, error) {
	head := make([]byte, 512)
	n, _ := f.ReadAt(head, 0)
	head = head[:n]
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	var r io.Reader = bufio.NewReader(f)
	switch {
	case bytes.HasPrefix(head, []byte("PK\x03\x04")):
		zr, err := zip.NewReader(f, size)
		if err != nil {
			return nil, fmt.Errorf("intel: zip: %w", err)
		}
		for _, zf := range zr.File {
			if zf.FileInfo().IsDir() || member != "" && !strings.HasSuffix(zf.Name, member) {
				continue
			}
			rc, err := zf.Open()
			if err != nil {
				return nil, err
			}
			return io.LimitReader(rc, maxDownload*4), nil
		}
		return nil, fmt.Errorf("intel: no %s file in the zip", member)
	case bytes.HasPrefix(head, []byte{0x1f, 0x8b}):
		zr, err := gzip.NewReader(r)
		if err != nil {
			return nil, fmt.Errorf("intel: gzip: %w", err)
		}
		br := bufio.NewReaderSize(io.LimitReader(zr, maxDownload*4), 1<<16)
		if peek, _ := br.Peek(263); len(peek) == 263 && string(peek[257:262]) == "ustar" {
			return fromTar(br, member)
		}
		return br, nil
	case len(head) >= 262 && string(head[257:262]) == "ustar":
		return fromTar(r, member)
	}
	return r, nil
}

func fromTar(r io.Reader, member string) (io.Reader, error) {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err != nil {
			return nil, fmt.Errorf("intel: no %s file in the archive", member)
		}
		if h.Typeflag == tar.TypeReg && (member == "" || strings.HasSuffix(h.Name, member)) {
			return tr, nil
		}
	}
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
	err = parse(func(r Record) error {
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
		return enc.Encode(r)
	})
	if err != nil {
		return nil, err
	}
	if err := bw.Flush(); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	t := b.done()
	if t.count == 0 && st.Records > 0 {
		return nil, fmt.Errorf("intel: the new version has no records; the last one is kept")
	}
	if st.Records >= shrinkGuard && t.count*10 < st.Records {
		return nil, fmt.Errorf("intel: the new version has %d records, the last one %d; the last one is kept", t.count, st.Records)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if sha != "" && sha != sum {
		return nil, errors.New("intel: the records do not match their hash")
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := os.Chmod(f.Name(), 0o600); err != nil {
		return nil, err
	}
	if err := os.Rename(f.Name(), s.recordsPath(src.ID)); err != nil {
		return nil, err
	}
	unchanged := st.SHA256 == sum
	st.Records, st.SHA256 = t.count, sum
	if unchanged {
		return nil, nil
	}
	st.Updated = s.now()
	return t, nil
}
