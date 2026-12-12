package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// Index is a channel's list of releases (<source>/<channel>/index.json,
// signed in index.json.sig).
type Index struct {
	Channel  string         `json:"channel"`
	Releases []IndexRelease `json:"releases"`
}

// IndexRelease names a release and where it is, relative to the source.
type IndexRelease struct {
	Version string `json:"version"`
	Path    string `json:"path"`
}

// Release is a release's release.json, listed in its SHA256SUMS.
type Release struct {
	Version string    `json:"version"`
	Date    time.Time `json:"date"`
	Notes   string    `json:"notes,omitempty"`
	// Image is the root partition image and UKI of the appliance;
	// Package the .deb for boxes without slot B.
	Image   string `json:"image,omitempty"`
	UKI     string `json:"uki,omitempty"`
	Package string `json:"package,omitempty"`
}

// Limits on what a source may send.
const (
	maxSmall = 1 << 20  // index, SHA256SUMS, signatures, release.json
	maxFile  = 16 << 30 // a root image (compressed) or a package
)

// Source fetches files from a release source: https:// or, for a local
// source such as a stick, file://.
type Source struct {
	Base   *url.URL
	Client *http.Client
}

// ParseSource checks a source URL.
func ParseSource(raw string) (*Source, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("update source: %w", err)
	}
	switch u.Scheme {
	case "https":
		if u.Host == "" {
			return nil, errors.New("update source: https needs a host")
		}
	case "file":
		if u.Host != "" || !filepath.IsAbs(u.Path) {
			return nil, errors.New("update source: file:// needs an absolute path")
		}
	default:
		return nil, errors.New("update source: https:// or file://")
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	return &Source{Base: u, Client: &http.Client{Timeout: 0}}, nil
}

// open opens rel below the source. rel is checked: no "..", no absolute
// path.
func (s *Source) open(ctx context.Context, rel string) (io.ReadCloser, error) {
	clean := filepath.ToSlash(filepath.Clean(rel))
	if rel == "" || strings.HasPrefix(clean, "/") || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(rel, "\\") {
		return nil, fmt.Errorf("update source: bad path %q", rel)
	}
	ref := s.Base.ResolveReference(&url.URL{Path: clean})
	if s.Base.Scheme == "file" {
		return os.Open(ref.Path)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ref.String(), nil)
	if err != nil {
		return nil, err
	}
	res, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("update source: %s: %s", ref.Redacted(), res.Status)
	}
	return res.Body, nil
}

func (s *Source) small(ctx context.Context, rel string) ([]byte, error) {
	r, err := s.open(ctx, rel)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, maxSmall+1))
	if err == nil && len(b) > maxSmall {
		err = fmt.Errorf("update source: %s is too large", rel)
	}
	return b, err
}

// Index fetches and checks a channel's index.
func (s *Source) Index(ctx context.Context, keys []Key, channel string) (Index, error) {
	if !validChannel(channel) {
		return Index{}, fmt.Errorf("update: bad channel %q", channel)
	}
	body, err := s.small(ctx, channel+"/index.json")
	if err != nil {
		return Index{}, err
	}
	sig, err := s.small(ctx, channel+"/index.json.sig")
	if err != nil {
		return Index{}, err
	}
	if _, err := Verify(keys, body, sig); err != nil {
		return Index{}, fmt.Errorf("index of %s: %w", channel, err)
	}
	var ix Index
	if err := json.Unmarshal(body, &ix); err != nil {
		return Index{}, fmt.Errorf("index of %s: %w", channel, err)
	}
	if ix.Channel != channel {
		return Index{}, fmt.Errorf("index of %s says it is %q", channel, ix.Channel)
	}
	for _, r := range ix.Releases {
		if !ValidVersion(r.Version) {
			return Index{}, fmt.Errorf("index of %s: bad version %q", channel, r.Version)
		}
	}
	return ix, nil
}

// Newest is the newest release of the index above current, or the one
// named by pin; false when there is none.
func (ix Index) Newest(current, pin string) (IndexRelease, bool) {
	var best IndexRelease
	found := false
	for _, r := range ix.Releases {
		if pin != "" {
			if r.Version == pin {
				return r, Compare(r.Version, current) > 0
			}
			continue
		}
		if Compare(r.Version, current) > 0 && (!found || Compare(r.Version, best.Version) > 0) {
			best, found = r, true
		}
	}
	return best, found
}

// Staged is a release checked and copied into a local directory.
type Staged struct {
	Dir     string
	Release Release
	KeyID   string
}

// Described is a release's checked release.json.
type Described struct {
	Release Release
	KeyID   string
	sums    Sums
	raw     []byte
}

// Describe reads a release's release.json after checking its signed
// SHA256SUMS: what a check shows before anything large is fetched.
func (s *Source) Describe(ctx context.Context, keys []Key, r IndexRelease) (Release, string, error) {
	d, err := s.describe(ctx, keys, r)
	return d.Release, d.KeyID, err
}

func (s *Source) describe(ctx context.Context, keys []Key, r IndexRelease) (Described, error) {
	if !ValidVersion(r.Version) {
		return Described{}, fmt.Errorf("update: bad version %q", r.Version)
	}
	sumsB, err := s.small(ctx, r.Path+"/SHA256SUMS")
	if err != nil {
		return Described{}, err
	}
	sig, err := s.small(ctx, r.Path+"/SHA256SUMS.sig")
	if err != nil {
		return Described{}, err
	}
	keyID, err := Verify(keys, sumsB, sig)
	if err != nil {
		return Described{}, fmt.Errorf("release %s: %w", r.Version, err)
	}
	sums, err := ParseSums(sumsB)
	if err != nil {
		return Described{}, err
	}
	relB, err := s.small(ctx, r.Path+"/release.json")
	if err != nil {
		return Described{}, err
	}
	if err := checkSum(relB, sums["release.json"]); err != nil {
		return Described{}, fmt.Errorf("release %s: release.json: %w", r.Version, err)
	}
	var rel Release
	if err := json.Unmarshal(relB, &rel); err != nil {
		return Described{}, fmt.Errorf("release %s: %w", r.Version, err)
	}
	if rel.Version != r.Version {
		return Described{}, fmt.Errorf("release says it is %s, the index %s", rel.Version, r.Version)
	}
	return Described{Release: rel, KeyID: keyID, sums: sums, raw: relB}, nil
}

// Stage fetches a release into dir/<version>, checks its signed SHA256SUMS
// and every file against it, and keeps only files whose sums match.
// want says which files: "image" (root image and UKI) or "package".
func (s *Source) Stage(ctx context.Context, keys []Key, r IndexRelease, dir, want string) (Staged, error) {
	d, err := s.describe(ctx, keys, r)
	if err != nil {
		return Staged{}, err
	}
	rel, sums, relB, keyID := d.Release, d.sums, d.raw, d.KeyID
	var files []string
	switch want {
	case "image":
		files = []string{rel.Image, rel.UKI}
	case "package":
		files = []string{rel.Package}
	default:
		return Staged{}, fmt.Errorf("update: unknown kind %q", want)
	}
	out := filepath.Join(dir, r.Version)
	if err := os.MkdirAll(out, 0o700); err != nil {
		return Staged{}, err
	}
	for _, f := range files {
		if !plainName(f) || sums[f] == "" {
			return Staged{}, fmt.Errorf("release %s has no %s file in its SHA256SUMS", r.Version, want)
		}
		if err := s.fetchChecked(ctx, r.Path+"/"+f, filepath.Join(out, f), sums[f]); err != nil {
			return Staged{}, fmt.Errorf("release %s: %s: %w", r.Version, f, err)
		}
	}
	if err := os.WriteFile(filepath.Join(out, "release.json"), relB, 0o600); err != nil {
		return Staged{}, err
	}
	return Staged{Dir: out, Release: rel, KeyID: keyID}, nil
}

// fetchChecked copies a file and checks its SHA-256; a file already there
// with the right sum is kept (a stage that was cut off goes on).
func (s *Source) fetchChecked(ctx context.Context, rel, path, sum string) error {
	if f, err := os.Open(path); err == nil {
		h := sha256.New()
		_, cerr := io.Copy(h, f)
		f.Close()
		if cerr == nil && hex.EncodeToString(h.Sum(nil)) == sum {
			return nil
		}
	}
	r, err := s.open(ctx, rel)
	if err != nil {
		return err
	}
	defer r.Close()
	tmp := path + ".part"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, maxFile+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > maxFile {
		err = errors.New("too large")
	}
	if err == nil && hex.EncodeToString(h.Sum(nil)) != sum {
		err = errors.New("its SHA-256 does not match the signed SHA256SUMS")
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func checkSum(b []byte, sum string) error {
	if sum == "" {
		return errors.New("not in the signed SHA256SUMS")
	}
	h := sha256.Sum256(b)
	if hex.EncodeToString(h[:]) != sum {
		return errors.New("its SHA-256 does not match the signed SHA256SUMS")
	}
	return nil
}

func validChannel(c string) bool {
	if c == "" || len(c) > 32 {
		return false
	}
	for _, r := range c {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}

// ValidVersion is a release version: digits, letters, dots, plus, tilde
// and dashes, starting with a digit, as Debian's and the image's are.
func ValidVersion(v string) bool {
	if v == "" || len(v) > 64 || !unicode.IsDigit(rune(v[0])) {
		return false
	}
	for _, r := range v {
		if !(unicode.IsDigit(r) || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || strings.ContainsRune(".+~-", r)) {
			return false
		}
	}
	return true
}

// Compare orders versions as Debian does (dpkg's verrevcmp without the
// epoch): runs of non-digits by character, "~" before everything, then
// runs of digits by number. -1, 0 or 1.
func Compare(a, b string) int {
	for a != "" || b != "" {
		var na, nb string
		na, a = span(a, false)
		nb, b = span(b, false)
		if c := lexCompare(na, nb); c != 0 {
			return c
		}
		na, a = span(a, true)
		nb, b = span(b, true)
		if c := numCompare(na, nb); c != 0 {
			return c
		}
	}
	return 0
}

func span(s string, digits bool) (string, string) {
	i := 0
	for i < len(s) && (s[i] >= '0' && s[i] <= '9') == digits {
		i++
	}
	return s[:i], s[i:]
}

func order(c byte) int {
	switch {
	case c == '~':
		return -1
	case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
		return int(c)
	default:
		return int(c) + 256
	}
}

func lexCompare(a, b string) int {
	for i := 0; i < len(a) || i < len(b); i++ {
		var oa, ob int
		if i < len(a) {
			oa = order(a[i])
		}
		if i < len(b) {
			ob = order(b[i])
		}
		if oa != ob {
			if oa < ob {
				return -1
			}
			return 1
		}
	}
	return 0
}

func numCompare(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}
