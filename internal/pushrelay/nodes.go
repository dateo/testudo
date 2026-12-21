package pushrelay

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// nodes are the nodes registered with the relay: their ID and a hash of
// their secret, kept in one file.
type nodes struct {
	path string

	mu   sync.Mutex
	hash map[string]string // node ID -> sha256(secret), hex
}

func loadNodes(path string) (*nodes, error) {
	n := &nodes{path: path, hash: map[string]string{}}
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return n, nil
	case err != nil:
		return nil, err
	}
	if err := json.Unmarshal(raw, &n.hash); err != nil {
		return nil, err
	}
	return n, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func hashSecret(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}

// add registers a new node and returns its ID and secret.
func (n *nodes) add() (id, secret string, err error) {
	id, secret = "n"+randomHex(8), randomHex(32)
	n.mu.Lock()
	defer n.mu.Unlock()
	n.hash[id] = hashSecret(secret)
	if err := n.save(); err != nil {
		delete(n.hash, id)
		return "", "", err
	}
	return id, secret, nil
}

// check reads "Bearer <id>.<secret>" and answers the node's ID.
func (n *nodes) check(authorization string) (string, bool) {
	cred, ok := strings.CutPrefix(authorization, "Bearer ")
	if !ok {
		return "", false
	}
	id, secret, ok := strings.Cut(cred, ".")
	if !ok {
		return "", false
	}
	n.mu.Lock()
	want, known := n.hash[id]
	n.mu.Unlock()
	if !known || subtle.ConstantTimeCompare([]byte(want), []byte(hashSecret(secret))) != 1 {
		return "", false
	}
	return id, true
}

func (n *nodes) save() error {
	raw, _ := json.Marshal(n.hash)
	tmp := n.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Clean(n.path))
}
