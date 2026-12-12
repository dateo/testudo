// Package update checks and stages signed releases of the appliance
// (docs/decisions/0047-appliance-updates.md): a channel's signed index
// names releases, a release's signed SHA256SUMS names its files, and
// nothing is installed that does not match both. Ed25519 in pure Go: no
// gpg on the box, and the private key never touches one.
package update

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// KeyDir holds the public keys a node trusts, one <id>.pub each; the
// package installs them.
const KeyDir = "/usr/share/testudo/update-keys"

const (
	pubHeader = "testudo-update-key-v1"
	secHeader = "testudo-update-secret-key-v1"
	sigHeader = "testudo-update-signature-v1"
)

// Key is a public key that signs releases.
type Key struct {
	ID  string
	Pub ed25519.PublicKey
}

// KeyID is the first eight bytes of the key's SHA-256, in hex.
func KeyID(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return hex.EncodeToString(h[:8])
}

// GenerateKey makes a signing key: the secret file's and the public
// file's contents.
func GenerateKey() (secret, public []byte, id string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, "", err
	}
	id = KeyID(pub)
	secret = []byte(fmt.Sprintf("%s %s %s\n", secHeader, id, base64.StdEncoding.EncodeToString(priv.Seed())))
	public = []byte(fmt.Sprintf("%s %s %s\n", pubHeader, id, base64.StdEncoding.EncodeToString(pub)))
	return secret, public, id, nil
}

func parseLine(b []byte, header string) (id string, raw []byte, err error) {
	f := strings.Fields(strings.TrimSpace(string(b)))
	if len(f) != 3 || f[0] != header {
		return "", nil, fmt.Errorf("not a %s", header)
	}
	raw, err = base64.StdEncoding.DecodeString(f[2])
	return f[1], raw, err
}

// ParsePublicKey reads a public key file.
func ParsePublicKey(b []byte) (Key, error) {
	id, raw, err := parseLine(b, pubHeader)
	if err != nil {
		return Key{}, err
	}
	if len(raw) != ed25519.PublicKeySize {
		return Key{}, errors.New("update key: wrong size")
	}
	if KeyID(raw) != id {
		return Key{}, errors.New("update key: the ID does not match the key")
	}
	return Key{ID: id, Pub: ed25519.PublicKey(raw)}, nil
}

// LoadKeys reads every <id>.pub in dir.
func LoadKeys(dir string) ([]Key, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.pub"))
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var keys []Key
	for _, n := range names {
		b, err := os.ReadFile(n)
		if err != nil {
			return nil, err
		}
		k, err := ParsePublicKey(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

// Sign signs msg with a secret key file's contents; the result is the
// .sig file.
func Sign(secret, msg []byte) ([]byte, error) {
	id, seed, err := parseLine(secret, secHeader)
	if err != nil {
		return nil, err
	}
	if len(seed) != ed25519.SeedSize {
		return nil, errors.New("update key: wrong size")
	}
	priv := ed25519.NewKeyFromSeed(seed)
	if KeyID(priv.Public().(ed25519.PublicKey)) != id {
		return nil, errors.New("update key: the ID does not match the key")
	}
	sig := ed25519.Sign(priv, msg)
	return []byte(fmt.Sprintf("%s %s %s\n", sigHeader, id, base64.StdEncoding.EncodeToString(sig))), nil
}

// ErrSignature is a signature that is missing, malformed, by an unknown
// key or wrong.
var ErrSignature = errors.New("update: bad signature")

// Verify checks a .sig file over msg against the trusted keys and returns
// the ID of the key that signed it.
func Verify(keys []Key, msg, sig []byte) (string, error) {
	id, raw, err := parseLine(sig, sigHeader)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrSignature, err)
	}
	for _, k := range keys {
		if k.ID == id {
			if !ed25519.Verify(k.Pub, msg, raw) {
				return "", fmt.Errorf("%w: does not match key %s", ErrSignature, id)
			}
			return id, nil
		}
	}
	return "", fmt.Errorf("%w: key %s is not trusted here", ErrSignature, id)
}

// Sums is a parsed SHA256SUMS: file name to its hex SHA-256.
type Sums map[string]string

// ParseSums reads "<hex>  <name>" lines; names are plain file names.
func ParseSums(b []byte) (Sums, error) {
	s := Sums{}
	for _, line := range bytes.Split(b, []byte("\n")) {
		l := strings.TrimSpace(string(line))
		if l == "" {
			continue
		}
		sum, name, ok := strings.Cut(l, "  ")
		name = strings.TrimPrefix(name, "*")
		if !ok || len(sum) != 64 || !plainName(name) {
			return nil, fmt.Errorf("SHA256SUMS: bad line %q", l)
		}
		if _, err := hex.DecodeString(sum); err != nil {
			return nil, fmt.Errorf("SHA256SUMS: bad line %q", l)
		}
		s[name] = strings.ToLower(sum)
	}
	return s, nil
}

// plainName is a file name without a directory, as a release's files are.
func plainName(n string) bool {
	return n != "" && n != "." && n != ".." && !strings.ContainsAny(n, "/\\\x00") && !strings.HasPrefix(n, ".")
}
