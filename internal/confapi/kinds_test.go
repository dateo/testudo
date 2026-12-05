package confapi

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

// Every kind of the model through the configuration API: an object made,
// read, listed, looked at from every side (effective value, references,
// what it uses, what uses it), changed with If-Match, refused to a
// read-only user, and deleted. The objects come from
// testdata/kinds/<kind>.json; a kind without one fails the test, so a new
// kind brings its fixture.
//
// A fixture is
//
//	{
//	  "object": { … the JSON a client would POST … },
//	  "setup":  [ {"as": "node2", "kind": "cluster_node", "object": {…}} ],
//	  "update": { "field": "value" },     // optional; default: description
//	  "skip":   "why the API does not make this kind"
//	}
//
// In "object" and "setup", the string @<kind> stands for the ID of an
// object of that kind, made first from its own fixture (once per test),
// and @<alias> for a setup object. A token may sit inside a string, as in
// "node:@cluster_node". @@ is a literal @ (ops@@example.com).

type kindFixture struct {
	Object json.RawMessage `json:"object"`
	Setup  []struct {
		As     string          `json:"as"`
		Kind   string          `json:"kind"`
		Object json.RawMessage `json:"object"`
	} `json:"setup"`
	Update map[string]any `json:"update"`
	Skip   string         `json:"skip"`
}

const kindsDir = "testdata/kinds"

func loadKindFixture(kind model.Kind) (*kindFixture, error) {
	b, err := os.ReadFile(filepath.Join(kindsDir, string(kind)+".json"))
	if err != nil {
		return nil, err
	}
	var f kindFixture
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s.json: %w", kind, err)
	}
	if f.Skip == "" && len(f.Object) == 0 {
		return nil, fmt.Errorf("%s.json: neither object nor skip", kind)
	}
	return &f, nil
}

var tokenRe = regexp.MustCompile(`@@|@([a-z][a-z0-9_]*)`)

// kindMaker makes the objects a fixture needs, each once.
type kindMaker struct {
	r       *rig
	ids     map[string]string // kind or alias -> ID
	making  map[string]bool
	plurals map[string]string
}

func newKindMaker(r *rig) *kindMaker {
	m := &kindMaker{r: r, ids: map[string]string{}, making: map[string]bool{}, plurals: map[string]string{}}
	for _, k := range model.Kinds() {
		m.plurals[string(k.Kind)] = k.Plural
	}
	return m
}

// resolve replaces the tokens of raw, making what they name.
func (m *kindMaker) resolve(raw json.RawMessage, aliases map[string]setupObj) (json.RawMessage, error) {
	var err error
	out := tokenRe.ReplaceAllStringFunc(string(raw), func(tok string) string {
		if tok == "@@" {
			return "@" // a literal @, as in an email address
		}
		name := tok[1:]
		id, e := m.id(name, aliases)
		if e != nil && err == nil {
			err = e
		}
		return id
	})
	return json.RawMessage(out), err
}

type setupObj struct {
	kind   string
	object json.RawMessage
}

// id is the ID of the kind's (or alias's) object, made on first use.
func (m *kindMaker) id(name string, aliases map[string]setupObj) (string, error) {
	if id, ok := m.ids[name]; ok {
		return id, nil
	}
	if m.making[name] {
		return "", fmt.Errorf("fixtures refer to each other in a circle through %s", name)
	}
	m.making[name] = true
	defer delete(m.making, name)
	kind, raw := name, json.RawMessage(nil)
	if a, ok := aliases[name]; ok {
		kind, raw = a.kind, a.object
	} else {
		if _, known := m.plurals[name]; !known {
			return "", fmt.Errorf("@%s is neither a kind nor a setup alias", name)
		}
		f, err := loadKindFixture(model.Kind(name))
		if err != nil {
			return "", err
		}
		if f.Skip != "" {
			return "", fmt.Errorf("@%s: that kind's fixture is skipped (%s)", name, f.Skip)
		}
		sub := map[string]setupObj{}
		for _, s := range f.Setup {
			sub[s.As] = setupObj{s.Kind, s.Object}
		}
		for k, v := range aliases {
			if _, ok := sub[k]; !ok {
				sub[k] = v
			}
		}
		aliases = sub
		raw = f.Object
	}
	body, err := m.resolve(raw, aliases)
	if err != nil {
		return "", err
	}
	res := m.r.do("admin", "POST", "/api/v1/"+m.plurals[kind], string(body))
	if res.status != 201 {
		return "", fmt.Errorf("making %s for the fixture: %d %s", name, res.status, res.body)
	}
	m.r.settle()
	id, _ := res.json(m.r.t)["id"].(string)
	m.ids[name] = id
	return id, nil
}

func TestEveryKindThroughTheAPI(t *testing.T) {
	kinds := model.Kinds()
	sort.Slice(kinds, func(i, j int) bool { return kinds[i].Kind < kinds[j].Kind })
	have := map[string]bool{}
	for _, k := range kinds {
		have[string(k.Kind)+".json"] = true
	}
	files, _ := filepath.Glob(filepath.Join(kindsDir, "*.json"))
	for _, f := range files {
		if !have[filepath.Base(f)] {
			t.Errorf("%s names no kind of the model", f)
		}
	}
	for _, k := range kinds {
		t.Run(string(k.Kind), func(t *testing.T) {
			f, err := loadKindFixture(k.Kind)
			if os.IsNotExist(err) {
				t.Fatalf("no fixture: add %s/%s.json (see kinds_test.go)", kindsDir, k.Kind)
			}
			if err != nil {
				t.Fatal(err)
			}
			if f.Skip != "" {
				t.Skip(f.Skip)
			}
			kindThroughAPI(t, k, f)
		})
	}
}

func kindThroughAPI(t *testing.T, k model.KindInfo, f *kindFixture) {
	r := newRig(t)
	// Credentials may carry a value (kept by the node's secret store, never
	// in the model), so kinds that need a set credential can be made.
	r.api.Credentials = &fakeKeeper{values: map[string]string{}}
	m := newKindMaker(r)
	aliases := map[string]setupObj{}
	for _, s := range f.Setup {
		aliases[s.As] = setupObj{s.Kind, s.Object}
	}
	body, err := m.resolve(f.Object, aliases)
	if err != nil {
		t.Fatal(err)
	}
	base := "/api/v1/" + k.Plural

	// A read-only user may not make one.
	if res := r.do("viewer", "POST", base, string(body)); res.status != 403 {
		t.Errorf("viewer POST: %d, want 403 (%s)", res.status, res.body)
	}

	res := r.do("admin", "POST", base, string(body))
	if res.status != 201 {
		t.Fatalf("POST: %d %s", res.status, res.body)
	}
	r.settle()
	obj := res.json(t)
	id, _ := obj["id"].(string)
	if id == "" {
		t.Fatalf("POST answered no id: %s", res.body)
	}
	one := base + "/" + id

	got := r.do("viewer", "GET", one, nil)
	if got.status != 200 || got.header.Get("ETag") == "" {
		t.Fatalf("GET: %d etag %q %s", got.status, got.header.Get("ETag"), got.body)
	}
	assertSecretsHidden(t, k, got.body)
	assertNoCredentialValue(t, "POST", res.body)
	assertNoCredentialValue(t, "GET", got.body)

	list := r.do("viewer", "GET", base, nil)
	if list.status != 200 || !strings.Contains(string(list.body), id) {
		t.Errorf("list: %d, the object is missing", list.status)
	}
	assertNoCredentialValue(t, "list", list.body)
	for _, side := range []string{"effective", "references", "uses", "used-by"} {
		res := r.do("viewer", "GET", one+"/"+side, nil)
		if res.status != 200 {
			t.Errorf("GET %s: %d %s", side, res.status, res.body)
		}
		assertNoCredentialValue(t, side, res.body)
	}

	// A change needs the version read, and a read-only user may not.
	cur := got.json(t)
	upd := f.Update
	if upd == nil {
		upd = map[string]any{"description": "changed by the kinds test"}
	}
	for key, v := range upd {
		cur[key] = v
	}
	etag := got.header.Get("ETag")
	if res := r.do("viewer", "PUT", one, cur, "If-Match: "+etag); res.status != 403 {
		t.Errorf("viewer PUT: %d, want 403", res.status)
	}
	if res := r.do("admin", "PUT", one, cur); res.status != 428 && res.status != 412 && res.status != 400 {
		t.Errorf("PUT without If-Match: %d, want it refused", res.status)
	}
	put := r.do("admin", "PUT", one, cur, "If-Match: "+etag)
	if put.status != 200 {
		t.Fatalf("PUT: %d %s", put.status, put.body)
	}
	r.settle()
	after := r.do("viewer", "GET", one, nil).json(t)
	for key, v := range upd {
		if fmt.Sprint(after[key]) != fmt.Sprint(v) {
			t.Errorf("after PUT %s = %v, want %v", key, after[key], v)
		}
	}
	if res := r.do("admin", "PUT", one, cur, "If-Match: "+etag); res.status != 412 && res.status != 409 {
		t.Errorf("PUT with a stale version: %d, want 412 or 409", res.status)
	}

	etag = r.do("viewer", "GET", one, nil).header.Get("ETag")
	if res := r.do("viewer", "DELETE", one, nil, "If-Match: "+etag); res.status != 403 {
		t.Errorf("viewer DELETE: %d, want 403", res.status)
	}
	if res := r.do("admin", "DELETE", one, nil, "If-Match: "+etag); res.status != 204 {
		t.Fatalf("DELETE: %d %s", res.status, res.body)
	}
	r.settle()
	if res := r.do("viewer", "GET", one, nil); res.status != 404 {
		t.Errorf("GET after DELETE: %d, want 404", res.status)
	}
}

// credentialValue is the value the fixtures give credentials; no answer
// of the API may carry it (it lives in the node's secret store only).
const credentialValue = "lab-secret-value"

func assertNoCredentialValue(t *testing.T, what string, body []byte) {
	t.Helper()
	if strings.Contains(string(body), credentialValue) {
		t.Errorf("%s answered a credential's value", what)
	}
}

// assertSecretsHidden: a field the model marks secret never comes back
// with a value.
func assertSecretsHidden(t *testing.T, k model.KindInfo, body []byte) {
	t.Helper()
	var obj map[string]any
	if json.Unmarshal(body, &obj) != nil {
		return
	}
	for _, sf := range secretFields(k) {
		if v, ok := obj[sf]; ok && v != "" && v != nil && v != model.SecretMask {
			t.Errorf("secret field %s came back as %v", sf, v)
		}
	}
}

// secretFields are the JSON names of the kind's fields tagged secret.
func secretFields(k model.KindInfo) []string {
	var out []string
	t := reflect.TypeOf(k.New()).Elem()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Tag.Get("secret") == "true" {
			out = append(out, strings.Split(f.Tag.Get("json"), ",")[0])
		}
	}
	return out
}
