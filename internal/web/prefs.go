package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Users' console preferences (confapi.PrefStore) live in the secret store
// next to the sessions, which a cluster replicates: they follow a user to
// any browser and any member, and they stay out of the model's history.

const prefsEntry = "prefs-"

// prefStore keeps preferences in the server's shared store.
type prefStore struct{ s *shared }

// prefsName is a user's entry: a hash, since user names may hold
// characters an entry name may not.
func prefsName(user string) string {
	h := sha256.Sum256([]byte(user))
	return prefsEntry + hex.EncodeToString(h[:16])
}

func (p prefStore) LoadPrefs(user string) map[string]json.RawMessage {
	all := map[string]json.RawMessage{}
	p.s.get(prefsName(user), &all)
	return all
}

func (p prefStore) SavePrefs(user string, all map[string]json.RawMessage) error {
	return p.s.put(prefsName(user), all)
}
