package confapi

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// CredentialKeeper keeps the values of credentials (ADR 0007) and tries
// them; it never gives a value back.
type CredentialKeeper interface {
	// ReplaceCredential writes a value and returns how to put the old one
	// back.
	ReplaceCredential(id string, value []byte) (undo func(), err error)
	// TestCredential tries a credential the way one object that uses it
	// does.
	TestCredential(ctx context.Context, credID string, user model.Entity) error
}

// CredentialTest is the result of trying a credential for one user.
type CredentialTest struct {
	Kind  model.Kind `json:"kind"`
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	OK    bool       `json:"ok"`
	Error string     `json:"error,omitempty"`
	At    time.Time  `json:"at"`
}

var credTests = struct {
	sync.Mutex
	last map[string][]CredentialTest
}{last: map[string][]CredentialTest{}}

// putCredentialValue answers PUT /api/v1/credentials/{id}/value: the
// value is written to the node's secret store and the credential records
// that it is set, when and by whom, as one change. The value is never sent
// back.
func (s *Server) putCredentialValue(w http.ResponseWriter, r *http.Request) {
	if s.Credentials == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node keeps no credentials")
		return
	}
	id := r.PathValue("id")
	o, ok := s.Store.Current().Get(model.KindCredential, id)
	if !ok {
		fail(w, http.StatusNotFound, "not_found", "the credential does not exist")
		return
	}
	var in struct {
		Value string `json:"value"`
	}
	body, err := readBody(w, r, 64<<10)
	if err == nil {
		err = json.Unmarshal(body, &in)
	}
	if err != nil || in.Value == "" {
		fail(w, http.StatusUnprocessableEntity, "invalid", "a value is needed")
		return
	}
	c := o.(*model.Credential)
	if !c.NeedsValue() {
		fail(w, http.StatusUnprocessableEntity, "invalid", "a credential of type mtls has no value; it names a certificate")
		return
	}
	c.ValueSet, c.SetAt, c.SetBy = true, time.Now().UTC(), who(r).Name
	obj, _ := json.Marshal(c)
	op := confstore.Op{Type: confstore.OpUpdate, Kind: model.KindCredential, ID: id, Object: obj, IfMatch: c.Version}
	if err := authorize(who(r), s.Store.Current(), []confstore.Op{op}); s.deny(w, err) {
		return
	}
	undo, err := s.Credentials.ReplaceCredential(id, []byte(in.Value))
	if err != nil {
		fail(w, http.StatusInternalServerError, "secret_store", "the value could not be stored")
		return
	}
	pend, err := s.Engine.Apply(r.Context(), who(r).Name, "the value of credential "+c.Name+" replaced", []confstore.Op{op})
	if err != nil {
		undo()
		s.writeErr(w, err)
		return
	}
	setPending(w, pend)
	e, _ := s.Store.Current().Get(model.KindCredential, id)
	s.writeObject(w, http.StatusOK, e)
}

// testCredential answers POST /api/v1/credentials/{id}/test: the
// credential is tried for every object that uses it.
func (s *Server) testCredential(w http.ResponseWriter, r *http.Request) {
	if s.Credentials == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "this node keeps no credentials")
		return
	}
	// A test reaches out with the secret: it takes the right to change
	// credentials.
	if info, _ := model.Lookup(string(model.KindCredential)); !who(r).Can(Area(info), "write") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+Area(info)+":write")
		return
	}
	id := r.PathValue("id")
	st := s.Store.Current()
	if _, ok := st.Get(model.KindCredential, id); !ok {
		fail(w, http.StatusNotFound, "not_found", "the credential does not exist")
		return
	}
	var out []CredentialTest
	for _, u := range st.UsedBy(model.KindCredential, id) {
		e, ok := st.Get(u.Kind, u.ID)
		if !ok {
			continue
		}
		t := CredentialTest{Kind: u.Kind, ID: u.ID, Name: u.Name, At: time.Now().UTC()}
		if err := s.Credentials.TestCredential(r.Context(), id, e); err != nil {
			t.Error = err.Error()
		} else {
			t.OK = true
		}
		out = append(out, t)
	}
	credTests.Lock()
	credTests.last[id] = out
	credTests.Unlock()
	if out == nil {
		out = []CredentialTest{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": out})
}

// credentialStatus answers GET /api/v1/credentials/status: the last test
// of each credential.
func (s *Server) credentialStatus(w http.ResponseWriter, r *http.Request) {
	credTests.Lock()
	defer credTests.Unlock()
	writeJSON(w, http.StatusOK, credTests.last)
}
