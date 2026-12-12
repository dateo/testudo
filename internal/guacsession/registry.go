// Package guacsession keeps the console's open remote sessions on this node
// (docs/decisions/0046-managed-guacd.md): who has which grant's session
// open, the caps on them, and closing a grant's sessions when it ends.
package guacsession

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Limits are the caps a session is opened under.
type Limits struct {
	Total    int // sessions on this node
	PerUser  int // sessions of one user over all their grants
	PerGrant int // sessions of one grant
}

// ErrLimit is the error of a session over a cap.
var ErrLimit = errors.New("session limit")

// Session is one open session.
type Session struct {
	ID       string    `json:"id"`
	Grant    string    `json:"grant"`
	User     string    `json:"user"`
	Resource string    `json:"resource"`
	Started  time.Time `json:"started"`

	close func(reason string)
}

// Registry holds the open sessions. The zero value is ready.
type Registry struct {
	mu       sync.Mutex
	sessions map[string]*Session
}

// Open registers a session under the limits; close is how the registry
// ends it (a grant that ended, an administrator).
func (r *Registry) Open(grant, user, resource string, lim Limits, close func(reason string)) (*Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sessions == nil {
		r.sessions = map[string]*Session{}
	}
	var perUser, perGrant int
	for _, s := range r.sessions {
		if s.User == user {
			perUser++
		}
		if s.Grant == grant {
			perGrant++
		}
	}
	switch {
	case lim.Total > 0 && len(r.sessions) >= lim.Total:
		return nil, fmt.Errorf("%w: this node has %d sessions open, its most", ErrLimit, len(r.sessions))
	case lim.PerUser > 0 && perUser >= lim.PerUser:
		return nil, fmt.Errorf("%w: you have %d sessions open, your most", ErrLimit, perUser)
	case lim.PerGrant > 0 && perGrant >= lim.PerGrant:
		return nil, fmt.Errorf("%w: this grant's session is open already (close it first)", ErrLimit)
	}
	s := &Session{ID: uuid.NewString(), Grant: grant, User: user, Resource: resource, Started: time.Now().UTC(), close: close}
	r.sessions[s.ID] = s
	return s, nil
}

// Done removes a session that ended by itself.
func (r *Registry) Done(s *Session) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, s.ID)
}

// CloseGrant ends every session of a grant and says how many there were.
func (r *Registry) CloseGrant(grant, reason string) int {
	return r.closeWhere(func(s *Session) bool { return s.Grant == grant }, reason)
}

// Close ends one session; false when it is not open.
func (r *Registry) Close(id, reason string) bool {
	return r.closeWhere(func(s *Session) bool { return s.ID == id }, reason) > 0
}

func (r *Registry) closeWhere(match func(*Session) bool, reason string) int {
	r.mu.Lock()
	var gone []*Session
	for id, s := range r.sessions {
		if match(s) {
			gone = append(gone, s)
			delete(r.sessions, id)
		}
	}
	r.mu.Unlock()
	for _, s := range gone {
		if s.close != nil {
			s.close(reason)
		}
	}
	return len(gone)
}

// List is the open sessions, oldest first.
func (r *Registry) List() []Session {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Session, 0, len(r.sessions))
	for _, s := range r.sessions {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Started.Before(out[j].Started) })
	return out
}
