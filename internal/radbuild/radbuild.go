// Package radbuild checks that the FreeRADIUS on this node is the build
// shipped with Testudo (docs/design/nac/adr-nac.md R1): the manifest of
// that build is embedded here (scripts/freeradius/build.sh writes it), and
// the installed files must have exactly its hashes. Network access does
// not start on any other binary.
package radbuild

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// One manifest per target the build supports (manifest-<target>.json).
//
//go:embed manifest-*.json
var manifests embed.FS

// Prefix is where the package installs the build.
const Prefix = "/usr/lib/testudo/freeradius"

// Manifest is a build's version and the SHA-256 of every file.
type Manifest struct {
	Name     string            `json:"name"`
	Version  string            `json:"version"`
	Revision int               `json:"revision"`
	Prefix   string            `json:"prefix"`
	Target   string            `json:"target"`
	Files    map[string]string `json:"files"`
}

// Expected is the build this Testudo was released with for a target;
// false for a target it was not built for.
func Expected(target string) (Manifest, bool) {
	raw, err := manifests.ReadFile("manifest-" + target + ".json")
	if err != nil {
		return Manifest{}, false
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		panic(err) // embedded at build time; a test parses every one
	}
	return m, true
}

// ErrNotInstalled: the package is not installed on this node.
var ErrNotInstalled = errors.New("FreeRADIUS for Testudo (package testudo-freeradius) is not installed")

// Verify checks the installed build under prefix against the expected
// manifest. The error says what differs, in words for Health.
func Verify(prefix string) error {
	if _, err := os.Stat(filepath.Join(prefix, "sbin", "radiusd")); err != nil {
		return ErrNotInstalled
	}
	raw, err := os.ReadFile(filepath.Join(prefix, "manifest.json"))
	if err != nil {
		return fmt.Errorf("FreeRADIUS is not the build shipped with Testudo: it has no manifest")
	}
	var have Manifest
	if err := json.Unmarshal(raw, &have); err != nil {
		return fmt.Errorf("FreeRADIUS is not the build shipped with Testudo: its manifest is unreadable")
	}
	want, ok := Expected(have.Target)
	if !ok {
		return fmt.Errorf("FreeRADIUS is built for %q, which this Testudo does not ship a build for", have.Target)
	}
	if have.Version != want.Version || have.Revision != want.Revision {
		return fmt.Errorf("FreeRADIUS %s-testudo%d is installed; this Testudo needs %s-testudo%d",
			have.Version, have.Revision, want.Version, want.Revision)
	}
	paths := make([]string, 0, len(want.Files))
	for p := range want.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		sum, err := fileSum(filepath.Join(prefix, p))
		if err != nil {
			return fmt.Errorf("FreeRADIUS is not the build shipped with Testudo: %s is missing", p)
		}
		if sum != want.Files[p] {
			return fmt.Errorf("FreeRADIUS is not the build shipped with Testudo: %s differs", p)
		}
	}
	return nil
}

func fileSum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
