// Package pushrelay is the push relay of ADR 0042: a small service, run by
// dateo, that holds the app's APNs key so that nodes need none. A node
// gives the relay an opaque device handle and "something new", or the
// state and end time of a Live Activity, and nothing more.
//
// The relay keeps no device tokens. A handle is the APNs token sealed with
// the relay's own key (AES-256-GCM): only the relay can open it, and the
// node keeps nothing but the handle. The relay keeps the nodes it knows,
// by a hash of their secret.
package pushrelay

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
)

// Kinds of handle: a device's notices, or one Live Activity.
const (
	KindNotice   = "notice"
	KindActivity = "activity"
)

// Target is what a handle stands for.
type Target struct {
	Token       string // the APNs token, hex
	Environment string // sandbox | production
	Kind        string // notice | activity
}

// Sealer makes and opens handles.
type Sealer struct{ aead cipher.AEAD }

// NewSealer takes the relay's 32-byte handle key.
func NewSealer(key []byte) (*Sealer, error) {
	if len(key) != 32 {
		return nil, errors.New("pushrelay: the handle key must be 32 bytes")
	}
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	return &Sealer{aead: g}, nil
}

// aad binds a handle to its purpose.
var aad = []byte("testudo-push-handle-v1")

// Seal makes the handle of t.
func (s *Sealer) Seal(t Target) string {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		panic(err) // crypto/rand does not fail
	}
	plain := []byte(t.Kind + "|" + t.Environment + "|" + t.Token)
	return base64.RawURLEncoding.EncodeToString(s.aead.Seal(nonce, nonce, plain, aad))
}

// ErrBadHandle: not a handle of this relay.
var ErrBadHandle = errors.New("pushrelay: not a handle of this relay")

// Open is what handle h stands for.
func (s *Sealer) Open(h string) (Target, error) {
	raw, err := base64.RawURLEncoding.DecodeString(h)
	n := s.aead.NonceSize()
	if err != nil || len(raw) < n+s.aead.Overhead() {
		return Target{}, ErrBadHandle
	}
	plain, err := s.aead.Open(nil, raw[:n], raw[n:], aad)
	if err != nil {
		return Target{}, ErrBadHandle
	}
	parts := strings.SplitN(string(plain), "|", 3)
	if len(parts) != 3 {
		return Target{}, ErrBadHandle
	}
	return Target{Kind: parts[0], Environment: parts[1], Token: parts[2]}, nil
}
