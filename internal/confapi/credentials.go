package confapi

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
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
	// DeleteCredential removes a value.
	DeleteCredential(id string) error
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
	if err := s.authorize(who(r), s.Store.Current(), []confstore.Op{op}); s.deny(w, err) {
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
	defer s.answered(pend)
	e, _ := s.Store.Current().Get(model.KindCredential, id)
	s.writeObject(w, r, http.StatusOK, e)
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
// of each credential. The results name objects and carry what upstream
// systems answered: only for whoever may read credentials.
func (s *Server) credentialStatus(w http.ResponseWriter, r *http.Request) {
	if info, _ := model.Lookup(string(model.KindCredential)); !who(r).Can(Area(info), "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+Area(info)+":read")
		return
	}
	credTests.Lock()
	defer credTests.Unlock()
	writeJSON(w, http.StatusOK, credTests.last)
}

// credentialOnCreate keeps a new credential's status the server's own and
// stores the value that may come with it ("value", write-only), so that
// whatever needs the credential never exists without its value. It returns
// how to take the value back when the create is refused. A value that goes
// into a change set waits in the secret store for the set to be applied;
// discarding the set removes it.
func (s *Server) credentialOnCreate(r *http.Request, c *model.Credential, value string) (func(), error) {
	c.ValueSet, c.SetAt, c.SetBy = false, time.Time{}, ""
	if value == "" {
		return func() {}, nil
	}
	if !c.NeedsValue() {
		return nil, &model.ValidationError{Kind: c.Kind(), ID: c.ID, Fields: []model.FieldError{{Field: "value", Rule: "none",
			Message: "a credential of type mtls has no value; it names a certificate"}}}
	}
	if s.Credentials == nil {
		return nil, &model.ValidationError{Kind: c.Kind(), ID: c.ID, Fields: []model.FieldError{{Field: "value", Rule: "unavailable",
			Message: "this node keeps no credentials"}}}
	}
	// The same right that creates the credential; checked here because the
	// value is stored before the create is.
	obj, _ := json.Marshal(c)
	if err := s.authorize(who(r), s.Store.Current(), []confstore.Op{{Type: confstore.OpCreate, Kind: c.Kind(), ID: c.ID, Object: obj}}); err != nil {
		return nil, err
	}
	undo, err := s.Credentials.ReplaceCredential(c.ID, []byte(value))
	if err != nil {
		return nil, err
	}
	c.ValueSet, c.SetAt, c.SetBy = true, time.Now().UTC(), who(r).Name
	return undo, nil
}

// statusRecorder notes the status a handler answered with.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// stagedCredential is a credential as a change set creates it, or nil.
func (s *Server) stagedCredential(csID, id string) *model.Credential {
	if csID == "" {
		return nil
	}
	cs, ok := s.Store.Current().ChangeSet(csID)
	if !ok {
		return nil
	}
	for _, op := range cs.Ops {
		if op.Kind == model.KindCredential && op.ID == id && op.Type == confstore.OpCreate {
			if e, err := model.Decode(op.Kind, op.Object); err == nil {
				return e.(*model.Credential)
			}
		}
	}
	return nil
}

// forgetStagedValues removes the values of credentials a discarded change
// set would have created.
func (s *Server) forgetStagedValues(ops []confstore.Op) {
	if s.Credentials == nil {
		return
	}
	st := s.Store.Current()
	for _, op := range ops {
		if op.Kind == model.KindCredential && op.Type == confstore.OpCreate {
			if _, exists := st.Get(op.Kind, op.ID); !exists {
				_ = s.Credentials.DeleteCredential(op.ID)
			}
		}
	}
}

// splitValue takes the write-only "value" out of a credential's body.
func splitValue(body []byte) ([]byte, string) {
	var m map[string]json.RawMessage
	if json.Unmarshal(body, &m) != nil {
		return body, ""
	}
	raw, ok := m["value"]
	if !ok {
		return body, ""
	}
	delete(m, "value")
	var v string
	_ = json.Unmarshal(raw, &v)
	out, _ := json.Marshal(m)
	return out, v
}
