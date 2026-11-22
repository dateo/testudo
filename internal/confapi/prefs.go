package confapi

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"sync"
)

// A user's console preferences: the columns of a table, its saved filters,
// the dashboard's layout, the time zone. They are not part of the model (a
// column choice is not a change to the firewall and has no place in its
// history); PrefStore keeps them where a user's sessions are kept, so they
// follow the user to any browser and any member.

// PrefStore keeps every user's preferences as one map of keys to JSON.
type PrefStore interface {
	LoadPrefs(user string) map[string]json.RawMessage
	SavePrefs(user string, all map[string]json.RawMessage) error
}

const (
	prefMaxValue = 16 << 10
	prefMaxTotal = 64 << 10
	prefMaxKeys  = 200
)

var prefKeyRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._:-]{0,63}$`)

func (s *Server) prefRoutes(m *recordingMux) {
	var mu sync.Mutex // one user's tabs writing at once keep both keys
	store := func(w http.ResponseWriter) bool {
		if s.Prefs == nil {
			fail(w, http.StatusServiceUnavailable, "Unavailable", "Preferences cannot be stored on this node.")
			return false
		}
		return true
	}
	key := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		k := r.PathValue("key")
		if !prefKeyRe.MatchString(k) {
			fail(w, http.StatusBadRequest, "Invalid", "A preference key is 1 to 64 lower-case letters, digits and . _ : -")
			return "", false
		}
		return k, true
	}
	m.HandleFunc("GET /api/v1/preferences", func(w http.ResponseWriter, r *http.Request) {
		if store(w) {
			all := s.Prefs.LoadPrefs(who(r).Name)
			if all == nil {
				all = map[string]json.RawMessage{}
			}
			writeJSON(w, http.StatusOK, all)
		}
	})
	m.HandleFunc("GET /api/v1/preferences/{key}", func(w http.ResponseWriter, r *http.Request) {
		k, ok := key(w, r)
		if !ok || !store(w) {
			return
		}
		v, ok := s.Prefs.LoadPrefs(who(r).Name)[k]
		if !ok {
			fail(w, http.StatusNotFound, "NotFound", "No such preference.")
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
	m.HandleFunc("PUT /api/v1/preferences/{key}", func(w http.ResponseWriter, r *http.Request) {
		k, ok := key(w, r)
		if !ok || !store(w) {
			return
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, prefMaxValue+1))
		if err != nil || len(b) > prefMaxValue {
			fail(w, http.StatusRequestEntityTooLarge, "TooLarge", "A preference may hold at most 16 KiB.")
			return
		}
		if !json.Valid(b) {
			fail(w, http.StatusBadRequest, "Invalid", "A preference is a JSON value.")
			return
		}
		mu.Lock()
		defer mu.Unlock()
		user := who(r).Name
		all := s.Prefs.LoadPrefs(user)
		if all == nil {
			all = map[string]json.RawMessage{}
		}
		all[k] = json.RawMessage(b)
		if len(all) > prefMaxKeys {
			fail(w, http.StatusInsufficientStorage, "Full", "Too many preferences; reset some tables to their defaults.")
			return
		}
		if total, _ := json.Marshal(all); len(total) > prefMaxTotal {
			fail(w, http.StatusInsufficientStorage, "Full", "Your preferences are full (64 KiB); reset some tables to their defaults.")
			return
		}
		if err := s.Prefs.SavePrefs(user, all); err != nil {
			fail(w, http.StatusServiceUnavailable, "Unavailable", "The preference could not be stored: "+err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("DELETE /api/v1/preferences/{key}", func(w http.ResponseWriter, r *http.Request) {
		k, ok := key(w, r)
		if !ok || !store(w) {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		user := who(r).Name
		all := s.Prefs.LoadPrefs(user)
		if _, ok := all[k]; !ok {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		delete(all, k)
		if err := s.Prefs.SavePrefs(user, all); err != nil {
			fail(w, http.StatusServiceUnavailable, "Unavailable", "The preference could not be removed: "+err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
