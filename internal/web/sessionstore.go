package web

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/oidcauth"
	"github.com/dateo/testudo/internal/signins"
)

// Sessions, and the tickets and grants of published services, are kept in
// the node's secret store, which a cluster replicates (sealed with the
// cluster's key) to every member. The store keeps what was proven at the
// login, never a password, and names each entry by a hash of its token,
// never by the token (internal/signins); each member works out from the
// model what the session may do.
//
// A sign-in the leader checked is a cluster session: good on every
// member, and a logout or an ended session is over everywhere. A sign-in
// only a member could check (its host's accounts, on the leader too, or
// any while it cannot reach the leader) is that member's session: it
// lives in the member's own namespace, other members never look there,
// and in the model it reaches that member's node only (ADR 0055). While
// a member still runs a build from before, sessions are kept as those
// builds keep them (former).

// kvStore is the part of the secret store the sessions use.
type kvStore interface {
	Get(name string) ([]byte, error)
	Put(name string, value []byte) error
	Delete(name string) error
	Has(name string) bool
	List() ([]string, error)
}

// Entry name prefixes in the secret store.
const (
	sessionEntry = signins.Session
	ticketEntry  = signins.Ticket
	grantEntry   = signins.Grant
)

// shared is a small key-value store on top of the secret store, or in
// memory when there is none.
type shared struct {
	sec kvStore
	// local takes a write the replicated store refused: a member cut off
	// from its cluster keeps working for whoever logs in on it. Reads look
	// there too, so what put kept there is found again. In a node the two
	// are one directory (secrets.Store.Local), so this costs nothing there;
	// it keeps put, get, has and del agreeing for any pair of stores.
	local kvStore

	mu  sync.Mutex
	mem map[string][]byte
}

func (s *shared) put(name string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if s.sec != nil {
		err := s.sec.Put(name, b)
		if err != nil && s.local != nil {
			err = s.local.Put(name, b)
		}
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.mem == nil {
		s.mem = map[string][]byte{}
	}
	s.mem[name] = b
	return nil
}

func (s *shared) get(name string, out any) bool {
	var b []byte
	if s.sec != nil {
		var err error
		if b, err = s.sec.Get(name); err != nil {
			if s.local == nil {
				return false
			}
			if b, err = s.local.Get(name); err != nil {
				return false
			}
		}
	} else {
		s.mu.Lock()
		b = s.mem[name]
		s.mu.Unlock()
		if b == nil {
			return false
		}
	}
	return json.Unmarshal(b, out) == nil
}

func (s *shared) has(name string) bool {
	if s.sec != nil {
		return s.sec.Has(name) || (s.local != nil && s.local.Has(name))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.mem[name]
	return ok
}

func (s *shared) del(name string) {
	if s.sec != nil {
		if s.sec.Has(name) && s.sec.Delete(name) == nil {
			return
		}
		if s.local != nil {
			_ = s.local.Delete(name)
		}
		return
	}
	s.mu.Lock()
	delete(s.mem, name)
	s.mu.Unlock()
}

func (s *shared) names(prefix string) []string {
	var all []string
	if s.sec != nil {
		all, _ = s.sec.List()
		if s.local != nil {
			more, _ := s.local.List()
			all = append(all, more...)
		}
	} else {
		s.mu.Lock()
		for n := range s.mem {
			all = append(all, n)
		}
		s.mu.Unlock()
	}
	var out []string
	seen := map[string]bool{}
	for _, n := range all {
		if strings.HasPrefix(n, prefix) && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// sessionDoc is a session as it is stored.
type sessionDoc struct {
	User    string          `json:"user"`
	Expires time.Time       `json:"expires"`
	Login   *identity.Login `json:"login,omitempty"`
	OIDC    *oidcDoc        `json:"oidc,omitempty"`
	SAML    *samlDoc        `json:"saml,omitempty"`
	// Enroll: the session may only set up its second factor.
	Enroll bool `json:"enroll,omitempty"`
	// Device: the paired phone of a device token (ADR 0042).
	Device string `json:"device,omitempty"`
}

type samlDoc struct {
	NameID       string `json:"name_id"`
	SessionIndex string `json:"session_index,omitempty"`
}

type oidcDoc struct {
	Tokens    oidcauth.Tokens `json:"tokens"`
	Subject   string          `json:"subject"`
	SessionID string          `json:"session_id,omitempty"`
}

func docOf(rec *sessionRecord) sessionDoc {
	d := sessionDoc{User: rec.user, Expires: rec.expiresAt, Login: rec.login, Enroll: rec.enroll, Device: rec.device}
	if o := rec.oidc; o != nil {
		d.OIDC = &oidcDoc{Tokens: o.tokens, Subject: o.subject, SessionID: o.sessionID}
	}
	if sm := rec.saml; sm != nil {
		d.SAML = &samlDoc{NameID: sm.nameID, SessionIndex: sm.sessionIndex}
	}
	return d
}

// signInSelf says where this node keeps the sign-ins it records: member
// is its name in its cluster ("" in none), leads whether it records
// cluster sessions (it leads, or it is in no cluster).
func (s *Server) signInSelf() (member string, leads bool) {
	switch {
	case s.clusterSelf != nil:
		member, leads = s.clusterSelf()
	case s.Engine == nil:
		return "", true
	default:
		member, leads = s.Engine.MemberName(), s.Engine.LeadsSignIns()
	}
	// The former builds record every session as the cluster's.
	return member, leads || s.former()
}

// recordsAs is the namespace of what this node records now: "" for the
// cluster's when it may record those, else its own.
func (s *Server) recordsAs() string {
	member, leads := s.signInSelf()
	if leads {
		return ""
	}
	return member
}

// newSession stores a session that begins now for token, in the namespace
// of what this node records. A sign-in with one of this node's own
// accounts (its host's, or break-glass) is always this member's, on the
// leader too.
func (s *Server) newSession(token string, rec *sessionRecord) error {
	rec.key, rec.member = s.keyOf(token), s.recordsAs()
	if member, _ := s.signInSelf(); member != "" && !s.former() && nodeAccount(rec) {
		rec.member = member
	}
	return s.storeSession(rec)
}

// nodeAccount reports whether a sign-in is with an account of the node
// it was made on: its host's, or its break-glass access.
func nodeAccount(rec *sessionRecord) bool {
	return rec.principal.BreakGlass || (rec.login != nil && rec.login.Source == identity.SourcePAM)
}

// errNotOurs: a member does not write the cluster's sessions.
var errNotOurs = errors.New("the leader keeps this session: change it there")

// storeSession writes a session again and keeps it in the cache.
func (s *Server) storeSession(rec *sessionRecord) error {
	if rec.member == "" && s.recordsAs() != "" {
		return errNotOurs
	}
	name := signins.Name(sessionEntry, rec.member, rec.key)
	s.mu.Lock()
	d := docOf(rec)
	s.sessions[name] = rec
	s.mu.Unlock()
	return s.shared.put(name, d)
}

// loadSession returns the session of a token, if this member may use it:
// a cluster session, or one of this member's own.
func (s *Server) loadSession(token string) *sessionRecord {
	if !validEntryID(token) {
		return nil
	}
	return s.sessionByKey(s.keyOf(token))
}

// sessionByKey returns the session with key that this member may use.
func (s *Server) sessionByKey(key string) *sessionRecord {
	if rec := s.sessionAt("", key); rec != nil {
		return rec
	}
	if member, _ := s.signInSelf(); member != "" {
		return s.sessionAt(member, key)
	}
	return nil
}

// sessionAt returns the session with key in member's namespace ("" the
// cluster's), from the cache or worked out again from the stored login. A
// session another member ended is gone here too. A session of another
// member (one the leader is asked about) has its rights limited to that
// member's node.
func (s *Server) sessionAt(member, key string) *sessionRecord {
	// A key, or the token itself as the former builds store it by.
	if !signins.ValidKey(key) && !(member == "" && s.former() && validEntryID(key)) {
		return nil
	}
	name := signins.Name(sessionEntry, member, key)
	if !s.shared.has(name) {
		s.mu.Lock()
		delete(s.sessions, name)
		s.mu.Unlock()
		return nil
	}
	s.mu.RLock()
	rec, ok := s.sessions[name]
	s.mu.RUnlock()
	if ok {
		return rec
	}
	var d sessionDoc
	if !s.shared.get(name, &d) || d.Login == nil || time.Now().After(d.Expires) {
		return nil
	}
	st := s.modelState()
	rec = &sessionRecord{key: key, member: member, user: d.User, login: d.Login, expiresAt: d.Expires, enroll: d.Enroll, device: d.Device}
	p, err := s.resolveSession(st, rec, *d.Login)
	if err != nil || !consoleAccess(p) {
		return nil
	}
	rec.principal, rec.role = p, p.LegacyRole()
	if st != nil {
		rec.index = st.Index()
	}
	if o := d.OIDC; o != nil {
		rec.oidc = &oidcSession{tokens: o.Tokens, subject: o.Subject, sessionID: o.SessionID}
	}
	if sm := d.SAML; sm != nil {
		rec.saml = &samlSession{nameID: sm.NameID, sessionIndex: sm.SessionIndex}
	}
	s.mu.Lock()
	s.sessions[name] = rec
	s.mu.Unlock()
	return rec
}

// resolveSession works out what a stored login may do: what the model
// gives it, limited to its member's node for another member's session.
func (s *Server) resolveSession(st *confstore.State, rec *sessionRecord, login identity.Login) (identity.Principal, error) {
	p, err := identity.Resolve(st, login)
	if err != nil {
		return p, err
	}
	if self, _ := s.signInSelf(); rec.member != "" && rec.member != self {
		p.Permissions = nodeScoped(p.Permissions, nodeIDOf(st, rec.member))
	}
	return p, nil
}

// nodeIDOf is the model's node of a cluster member (its name), or the
// name itself when the model has none: a scope then covers nothing.
func nodeIDOf(st *confstore.State, member string) string {
	if st != nil {
		for _, e := range st.List(model.KindClusterNode) {
			n := e.(*model.ClusterNode)
			if strings.EqualFold(n.Hostname, member) || strings.EqualFold(n.Name, member) {
				return n.ID
			}
		}
	}
	return member
}

// endSession ends a session everywhere, with the grants that hang on it.
func (s *Server) endSession(rec *sessionRecord) {
	name := signins.Name(sessionEntry, rec.member, rec.key)
	s.mu.Lock()
	delete(s.sessions, name)
	s.mu.Unlock()
	s.shared.del(name)
	s.dropAccess(rec.key)
}

// eachSession calls fn for every stored session this member may use.
func (s *Server) eachSession(fn func(rec *sessionRecord)) {
	self, _ := s.signInSelf()
	for _, name := range s.shared.names(sessionEntry) {
		tag, key, ok := signins.Parse(sessionEntry, name)
		if !ok && s.former() {
			tag, key, ok = "", strings.TrimPrefix(name, sessionEntry), true
		}
		if !ok || (tag != "" && tag != signins.Tag(self)) {
			continue
		}
		member := ""
		if tag != "" {
			member = self
		}
		if rec := s.sessionAt(member, key); rec != nil {
			fn(rec)
		}
	}
}

// gcShared removes expired sessions, tickets and grants, and, once every
// member keeps them as ADR 0055 has it, those named as before. In a
// cluster one member does it for all (leads reports whether this one
// should).
func (s *Server) gcShared(leads bool) {
	former := s.former()
	now := time.Now()
	s.mu.Lock()
	for name, rec := range s.sessions {
		if now.After(rec.expiresAt) {
			delete(s.sessions, name)
		}
	}
	s.mu.Unlock()
	if !leads {
		return
	}
	for _, prefix := range []string{sessionEntry, ticketEntry, grantEntry, mobilePairEntry} {
		for _, name := range s.shared.names(prefix) {
			if signins.Kind(name) != "" && !former {
				if _, _, ok := signins.Parse(prefix, name); !ok {
					s.shared.del(name)
					continue
				}
			}
			var d struct {
				Expires time.Time `json:"expires"`
			}
			if !s.shared.get(name, &d) || now.After(d.Expires) {
				s.shared.del(name)
			}
		}
	}
}
