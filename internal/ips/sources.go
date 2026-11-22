package ips

import (
	"bufio"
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
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/intel"
)

// RuleSource is a published rule set: a .rules file or an archive of them
// (Emerging Threats Open, for example).
type RuleSource struct {
	ID, Name, URL, Token string
	// Auth says how Token is presented when the URL has no {token}.
	Auth    intel.Auth
	Refresh time.Duration
	License string
}

// SourceStatus is what is known about a rule source's rules on the node.
type SourceStatus struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	License      string    `json:"license,omitempty"`
	Rules        int       `json:"rules"`
	Updated      time.Time `json:"updated,omitzero"`
	Checked      time.Time `json:"checked,omitzero"`
	Next         time.Time `json:"next,omitzero"`
	Error        string    `json:"error,omitempty"`
	URL          string    `json:"url,omitempty"`
	ETag         string    `json:"etag,omitempty"`
	LastModified string    `json:"last_modified,omitempty"`
	SHA256       string    `json:"sha256,omitempty"`
	Config       string    `json:"config"`
	Failures     int       `json:"failures,omitempty"`
}

const (
	defaultRuleRefresh = 24 * time.Hour
	minRuleRefresh     = time.Hour
)

// ErrFromSource tells the store to ask the source itself.
var ErrFromSource = errors.New("ips: ask the source")

// RuleStore keeps every rule source's rules under Dir.
type RuleStore struct {
	Dir    string
	Client *http.Client
	Now    func() time.Time
	// Fetch, when set, is asked before the source: a cluster member copies
	// the leader's rules (the file RulesFile names there) instead of
	// downloading them itself. It returns the rules and their hash, a nil
	// reader when the member's are current (st.SHA256), or ErrFromSource
	// to send the store to the source.
	Fetch func(ctx context.Context, src RuleSource, st SourceStatus) (rules io.ReadCloser, sha string, err error)

	mu     sync.Mutex
	status map[string]SourceStatus
}

// NewRuleStore opens the store.
func NewRuleStore(dir string) *RuleStore {
	s := &RuleStore{Dir: dir, status: map[string]SourceStatus{}, Client: &http.Client{Timeout: 10 * time.Minute}}
	_ = os.MkdirAll(dir, 0o700)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if raw, err := os.ReadFile(filepath.Join(dir, e.Name(), "status.json")); err == nil {
			var st SourceStatus
			if json.Unmarshal(raw, &st) == nil && st.ID == e.Name() {
				s.status[st.ID] = st
			}
		}
	}
	return s
}

func (s *RuleStore) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// RulesPath is where a source's rules are kept.
func (s *RuleStore) RulesPath(id string) string { return filepath.Join(s.Dir, id, "source.rules") }

// RulesFile is where a source's rules are kept, with their hash: what a
// cluster's leader hands its members.
func (s *RuleStore) RulesFile(id string) (path, sha string, ok bool) {
	s.mu.Lock()
	st, known := s.status[id]
	s.mu.Unlock()
	if !known || st.SHA256 == "" {
		return "", "", false
	}
	if _, err := os.Stat(s.RulesPath(id)); err != nil {
		return "", "", false
	}
	return s.RulesPath(id), st.SHA256, true
}

// Statuses reports every source, by name.
func (s *RuleStore) Statuses() []SourceStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]SourceStatus, 0, len(s.status))
	for _, st := range s.status {
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (src RuleSource) config() string {
	h := sha256.Sum256([]byte(src.URL + "\x00" + src.Token + "\x00" + src.Auth.Kind + src.Auth.Header + src.Auth.Param + src.Auth.User))
	return hex.EncodeToString(h[:8])
}

// Sync asks the sources that are due and forgets the ones that are gone;
// it reports whether any rules changed.
func (s *RuleStore) Sync(ctx context.Context, sources []RuleSource) bool {
	changed := false
	live := map[string]bool{}
	for _, src := range sources {
		live[src.ID] = true
		if s.syncOne(ctx, src) {
			changed = true
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.status {
		if !live[id] {
			delete(s.status, id)
			_ = os.RemoveAll(filepath.Join(s.Dir, id))
			changed = true
		}
	}
	return changed
}

func (s *RuleStore) syncOne(ctx context.Context, src RuleSource) bool {
	s.mu.Lock()
	st, known := s.status[src.ID]
	s.mu.Unlock()
	now := s.now()
	cfg := src.config()
	st.ID, st.Name, st.License = src.ID, src.Name, src.License
	if known && st.Config == cfg && now.Before(st.Next) {
		s.mu.Lock()
		s.status[src.ID] = st
		s.mu.Unlock()
		return false
	}
	if st.Config != cfg {
		st.ETag, st.LastModified, st.Failures = "", "", 0
	}
	refresh := defaultRuleRefresh
	if src.Refresh > 0 {
		refresh = src.Refresh
	}
	refresh = max(refresh, minRuleRefresh)
	changed, err := s.update(ctx, src, &st)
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
	s.status[src.ID] = st
	s.mu.Unlock()
	if raw, err := json.MarshalIndent(st, "", " "); err == nil {
		_ = os.MkdirAll(filepath.Join(s.Dir, src.ID), 0o700)
		_ = os.WriteFile(filepath.Join(s.Dir, src.ID, "status.json"), raw, 0o600)
	}
	return changed
}

func (s *RuleStore) update(ctx context.Context, src RuleSource, st *SourceStatus) (bool, error) {
	if s.Fetch != nil {
		rc, sha, err := s.Fetch(ctx, src, *st)
		if !errors.Is(err, ErrFromSource) {
			if err != nil || rc == nil {
				return false, err
			}
			defer rc.Close()
			return s.copyRules(src, st, rc, sha)
		}
	}
	d := intel.Download{URL: src.URL, Token: src.Token, Auth: src.Auth, Dir: s.Dir, Client: s.Client, Now: s.now(), Agent: "testudo-ips"}
	if st.SHA256 != "" {
		d.ETag, d.LastModified = st.ETag, st.LastModified
	}
	got, err := intel.Fetch(ctx, d)
	if err != nil {
		return false, err
	}
	defer got.Close()
	if got.NotModified {
		return false, nil
	}
	dir := filepath.Join(s.Dir, src.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, err
	}
	f, err := os.CreateTemp(dir, "rules-*")
	if err != nil {
		return false, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	w := bufio.NewWriter(io.MultiWriter(f, h))
	n := 0
	// A plain .rules file, or every .rules file of an archive.
	err = got.Walk("", func(name string, body io.Reader) error {
		if filepath.Ext(name) != ".rules" && !isDownload(name) {
			return nil
		}
		return ParseRules(body, func(r Rule) error {
			n++
			line := r.Line
			if !r.Enabled {
				line = "# " + line
			}
			_, err := w.WriteString(line + "\n")
			return err
		})
	})
	if err != nil {
		return false, err
	}
	if err := w.Flush(); err != nil {
		return false, err
	}
	if n == 0 {
		return false, fmt.Errorf("ips: %s holds no rules", got.URL)
	}
	if st.Rules >= 1000 && n*10 < st.Rules {
		return false, fmt.Errorf("ips: the new version has %d rules, the last one %d; the last one is kept", n, st.Rules)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	st.ETag, st.LastModified, st.URL = got.ETag, got.LastModified, got.URL
	if sum == st.SHA256 {
		return false, nil
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	if err := os.Rename(f.Name(), s.RulesPath(src.ID)); err != nil {
		return false, err
	}
	st.Rules, st.SHA256, st.Updated = n, sum, s.now()
	return true, nil
}

// copyRules keeps the rules another member normalised already, after
// checking they are what it said.
func (s *RuleStore) copyRules(src RuleSource, st *SourceStatus, body io.Reader, sha string) (bool, error) {
	dir := filepath.Join(s.Dir, src.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, err
	}
	f, err := os.CreateTemp(dir, "rules-*")
	if err != nil {
		return false, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	tee := io.TeeReader(body, io.MultiWriter(f, h))
	n := 0
	if err := ParseRules(tee, func(Rule) error { n++; return nil }); err != nil {
		return false, err
	}
	if _, err := io.Copy(io.Discard, tee); err != nil {
		return false, err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if sum != sha {
		return false, fmt.Errorf("ips: the copy of %s is not what the leader holds", src.Name)
	}
	if n == 0 {
		return false, fmt.Errorf("ips: the leader's copy of %s holds no rules", src.Name)
	}
	st.ETag, st.LastModified, st.URL = "", "", src.URL
	if sum == st.SHA256 {
		return false, nil
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	if err := os.Rename(f.Name(), s.RulesPath(src.ID)); err != nil {
		return false, err
	}
	st.Rules, st.SHA256, st.Updated = n, sum, s.now()
	return true, nil
}

// isDownload tells the name of a plain or gzipped download, which has no
// .rules suffix of its own.
func isDownload(name string) bool {
	base := filepath.Base(name)
	return len(base) > len("download-") && base[:len("download-")] == "download-"
}
