package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.1", "1.0.0", 1},
		{"1.0.10", "1.0.9", 1},
		{"1.0.0~rc1", "1.0.0", -1},
		{"1.0.0+1187+g1361836f", "1.0.0", 1},
		{"1.0.0.1187.g1361836f", "1.0.0.1188.g0000000", -1},
		{"1.1", "1.0.99", 1},
	} {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
		if got := Compare(c.b, c.a); got != -c.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", c.b, c.a, got, -c.want)
		}
	}
}

func TestSignVerify(t *testing.T) {
	sec, pub, id, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	k, err := ParsePublicKey(pub)
	if err != nil || k.ID != id {
		t.Fatal(k, err)
	}
	sig, err := Sign(sec, []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Verify([]Key{k}, []byte("hello"), sig); err != nil || got != id {
		t.Fatal(got, err)
	}
	if _, err := Verify([]Key{k}, []byte("hellO"), sig); !errors.Is(err, ErrSignature) {
		t.Fatal("a changed message passed:", err)
	}
	_, pub2, _, _ := GenerateKey()
	k2, _ := ParsePublicKey(pub2)
	if _, err := Verify([]Key{k2}, []byte("hello"), sig); !errors.Is(err, ErrSignature) {
		t.Fatal("an untrusted key passed:", err)
	}
}

// release writes a signed channel with one release to dir.
func release(t *testing.T, dir string, sec []byte, version string, files map[string]string) {
	t.Helper()
	rdir := filepath.Join(dir, "stable", version)
	if err := os.MkdirAll(rdir, 0o755); err != nil {
		t.Fatal(err)
	}
	rel, _ := json.Marshal(Release{Version: version, Image: "root.raw.zst", UKI: "boot.efi", Package: "testudo.deb"})
	files["release.json"] = string(rel)
	var sums strings.Builder
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(rdir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256([]byte(body))
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(h[:]), name)
	}
	sig, _ := Sign(sec, []byte(sums.String()))
	os.WriteFile(filepath.Join(rdir, "SHA256SUMS"), []byte(sums.String()), 0o644)
	os.WriteFile(filepath.Join(rdir, "SHA256SUMS.sig"), sig, 0o644)
	ix, _ := json.Marshal(Index{Channel: "stable", Releases: []IndexRelease{{Version: "1.0.0", Path: "stable/1.0.0"}, {Version: version, Path: "stable/" + version}}})
	isig, _ := Sign(sec, ix)
	os.WriteFile(filepath.Join(dir, "stable", "index.json"), ix, 0o644)
	os.WriteFile(filepath.Join(dir, "stable", "index.json.sig"), isig, 0o644)
}

func TestStageChecksEverything(t *testing.T) {
	sec, pub, _, _ := GenerateKey()
	k, _ := ParsePublicKey(pub)
	keys := []Key{k}
	src := t.TempDir()
	release(t, src, sec, "1.1.0", map[string]string{"root.raw.zst": "ROOT", "boot.efi": "UKI", "testudo.deb": "DEB"})
	ctx := context.Background()

	ts := httptest.NewTLSServer(http.FileServer(http.Dir(src)))
	defer ts.Close()
	for _, base := range []string{"file://" + src, ts.URL} {
		s, err := ParseSource(base)
		if err != nil {
			t.Fatal(err)
		}
		if base == ts.URL {
			s.Client = ts.Client()
		}
		ix, err := s.Index(ctx, keys, "stable")
		if err != nil {
			t.Fatal(base, err)
		}
		r, ok := ix.Newest("1.0.0", "")
		if !ok || r.Version != "1.1.0" {
			t.Fatal(r, ok)
		}
		if _, ok := ix.Newest("1.1.0", ""); ok {
			t.Fatal("nothing is newer than 1.1.0")
		}
		st, err := s.Stage(ctx, keys, r, t.TempDir(), "image")
		if err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(filepath.Join(st.Dir, "root.raw.zst")); string(b) != "ROOT" {
			t.Fatal(string(b))
		}
		if _, err := os.Stat(filepath.Join(st.Dir, "testudo.deb")); err == nil {
			t.Fatal("an image stage fetched the package")
		}
	}

	// A file changed after signing is refused and not kept.
	os.WriteFile(filepath.Join(src, "stable", "1.1.0", "boot.efi"), []byte("EVIL"), 0o644)
	s, _ := ParseSource("file://" + src)
	out := t.TempDir()
	if _, err := s.Stage(ctx, keys, IndexRelease{Version: "1.1.0", Path: "stable/1.1.0"}, out, "image"); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatal("a changed file passed:", err)
	}
	if _, err := os.Stat(filepath.Join(out, "1.1.0", "boot.efi")); err == nil {
		t.Fatal("a changed file was kept")
	}
	// A path out of the source is refused.
	if _, err := s.Stage(ctx, keys, IndexRelease{Version: "1.1.0", Path: "../x"}, out, "image"); err == nil {
		t.Fatal("a path out of the source passed")
	}
	// An index signed by another key is refused.
	sec2, _, _, _ := GenerateKey()
	release(t, src, sec2, "1.2.0", map[string]string{"root.raw.zst": "R"})
	if _, err := s.Index(ctx, keys, "stable"); !errors.Is(err, ErrSignature) {
		t.Fatal("an index by an untrusted key passed:", err)
	}
}

func TestParseSource(t *testing.T) {
	for _, bad := range []string{"http://example.org/", "file://relative", "ftp://x/", "https:///x"} {
		if _, err := ParseSource(bad); err == nil {
			t.Errorf("%s passed", bad)
		}
	}
}
