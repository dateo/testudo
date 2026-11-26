package model

import (
	"reflect"
	"testing"
)

type redactInner struct {
	Key   string `json:"key" sensitive:"secret" audit:"redact" ai:"none"`
	Owner string `json:"owner" sensitive:"personal" audit:"diff" ai:"read"`
	Note  string `json:"note" sensitive:"none" audit:"omit" ai:"none"`
	Plain string `json:"plain" sensitive:"none" audit:"diff" ai:"read"`
}

type redactOuter struct {
	Items []redactInner           `json:"items"`
	ByKey map[string]*redactInner `json:"by_key"`
	Opts  map[string]string       `json:"opts" sensitive:"secret" audit:"redact" ai:"none"`
	One   redactInner             `json:"one"`
	Deep  [][]redactInner         `json:"deep"`
	Ptr   *redactInner            `json:"ptr"`
}

// A secret is masked (dropped for an AI feature) wherever it sits: in a
// slice element, a map value, a pointer, two levels down; today's
// model.Mask saw only top-level and directly nested strings.
func TestRedactReachesEveryDepth(t *testing.T) {
	in := func() redactInner { return redactInner{Key: "s3cret", Owner: "alice", Note: "n", Plain: "p"} }
	o := &redactOuter{}
	x, y := in(), in()
	o.Items, o.ByKey, o.Opts, o.One, o.Deep, o.Ptr = []redactInner{in()}, map[string]*redactInner{"a": &x}, map[string]string{"pw": "v"}, in(), [][]redactInner{{in()}}, &y
	all := func(o *redactOuter) []redactInner {
		return []redactInner{o.Items[0], *o.ByKey["a"], o.One, o.Deep[0][0], *o.Ptr}
	}
	api := cloneOuter(o)
	redactValue(reflect.ValueOf(api).Elem(), ForAPI, false)
	for i, r := range all(api) {
		if r.Key != SecretMask || r.Owner != "" || r.Note != "n" || r.Plain != "p" {
			t.Errorf("API, place %d: %+v (secret masked, personal dropped without view.personal)", i, r)
		}
	}
	if api.Opts["pw"] != SecretMask {
		t.Errorf("a secret map's values: %v", api.Opts)
	}
	log := cloneOuter(o)
	redactValue(reflect.ValueOf(log).Elem(), ForLog, true)
	for i, r := range all(log) {
		if r.Key != SecretMask || r.Owner != "alice" || r.Note != "" {
			t.Errorf("log, place %d: %+v (omit dropped, personal kept with view.personal)", i, r)
		}
	}
	ai := cloneOuter(o)
	redactValue(reflect.ValueOf(ai).Elem(), ForAI, true)
	for i, r := range all(ai) {
		if r.Key != "" || r.Note != "" || r.Plain != "p" {
			t.Errorf("AI, place %d: %+v (secrets and ai:none left out)", i, r)
		}
	}
	if len(ai.Opts) != 0 {
		t.Errorf("AI: a secret map is given: %v", ai.Opts)
	}
	// The original is untouched.
	if o.Items[0].Key != "s3cret" || o.ByKey["a"].Key != "s3cret" {
		t.Error("redaction changed the original")
	}
}

func cloneOuter(o *redactOuter) *redactOuter {
	c := *o
	c.Items = append([]redactInner(nil), o.Items...)
	c.ByKey = map[string]*redactInner{}
	for k, v := range o.ByKey {
		x := *v
		c.ByKey[k] = &x
	}
	c.Opts = map[string]string{}
	for k, v := range o.Opts {
		c.Opts[k] = v
	}
	c.Deep = [][]redactInner{append([]redactInner(nil), o.Deep[0]...)}
	p := *o.Ptr
	c.Ptr = &p
	return &c
}
