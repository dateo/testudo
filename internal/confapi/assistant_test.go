package confapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/noahzmr/testudo/internal/assistant"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/storage"
)

// fakeAssistant holds proposals in memory.
type fakeAssistant struct {
	props map[string]*storage.AssistantProposal
}

func (f *fakeAssistant) Status() any { return map[string]any{"enabled": true} }
func (f *fakeAssistant) Ask(context.Context, assistant.Principal, string, assistant.Question, func(assistant.Event)) (storage.AssistantTurn, error) {
	return storage.AssistantTurn{}, nil
}
func (f *fakeAssistant) Conversations(context.Context, string) ([]storage.AssistantConversation, error) {
	return nil, nil
}
func (f *fakeAssistant) Conversation(context.Context, string, string) (storage.AssistantConversation, []storage.AssistantTurn, error) {
	return storage.AssistantConversation{}, nil, storage.ErrNotFound
}
func (f *fakeAssistant) DeleteConversation(context.Context, string, string) error { return nil }
func (f *fakeAssistant) Health(context.Context, bool) (assistant.Health, error) {
	return assistant.Health{}, nil
}
func (f *fakeAssistant) Proposal(_ context.Context, id, owner string) (storage.AssistantProposal, error) {
	p, ok := f.props[id]
	if !ok || p.Owner != owner {
		return storage.AssistantProposal{}, storage.ErrNotFound
	}
	return *p, nil
}
func (f *fakeAssistant) DecideProposal(_ context.Context, _, id, owner, hash, status, cs string) error {
	p, ok := f.props[id]
	if !ok || p.Owner != owner || p.Hash != hash || p.Status != "proposed" {
		return storage.ErrDecided
	}
	p.Status, p.ChangeSet = status, cs
	return nil
}

// A proposal goes into its owner's change set, with the hash they were
// shown, once, after the same authorisation as any write; nothing applies.
func TestAcceptingAProposal(t *testing.T) {
	r := newRig(t)
	rule := &model.FilterRule{Meta: model.Meta{ID: confstore.NewID(), Name: "allow-erp", Scope: model.ScopeGlobal}, Enabled: true, Action: "accept", Protocol: "tcp", Sequence: 10}
	obj, _ := json.Marshal(rule)
	ops, _ := json.Marshal([]confstore.Op{{Type: confstore.OpCreate, Kind: model.KindFilterRule, ID: rule.ID, Object: obj}})
	fa := &fakeAssistant{props: map[string]*storage.AssistantProposal{
		"proposal:aaaaaaaa": {ID: "proposal:aaaaaaaa", Owner: "user:bob", Title: "Filter rule allow-erp", Ops: string(ops), Hash: "h", Status: "proposed"},
		"proposal:bbbbbbbb": {ID: "proposal:bbbbbbbb", Owner: "user:viewer", Title: "Filter rule allow-erp", Ops: string(ops), Hash: "h", Status: "proposed"},
	}}
	r.api.Assistant = fa
	path := "/api/v1/assistant-proposals/proposal:aaaaaaaa"

	if res := r.do("alice", "POST", path+"/accept", map[string]string{"hash": "h"}); res.status != http.StatusNotFound {
		t.Fatalf("alice accepted bob's proposal: %d %s", res.status, res.body)
	}
	if res := r.do("bob", "POST", path+"/accept", map[string]string{"hash": "other"}); res.status != http.StatusConflict {
		t.Fatalf("a proposal was accepted with another hash: %d %s", res.status, res.body)
	}
	if res := r.do("viewer", "POST", "/api/v1/assistant-proposals/proposal:bbbbbbbb/accept", map[string]string{"hash": "h"}); res.status != http.StatusForbidden {
		t.Fatalf("viewer, who may not write rules, accepted one: %d %s", res.status, res.body)
	}
	res := r.do("bob", "POST", path+"/accept", map[string]string{"hash": "h"})
	if res.status != http.StatusOK {
		t.Fatalf("accept: %d %s", res.status, res.body)
	}
	cs, ok := r.store.Current().ChangeSet(res.json(t)["changeset"].(string))
	if !ok || cs.Owner != "bob" || len(cs.Ops) != 1 {
		t.Fatalf("change set %+v", cs)
	}
	if _, applied := r.store.Current().Get(model.KindFilterRule, rule.ID); applied {
		t.Fatal("accepting applied the rule")
	}
	if res := r.do("bob", "POST", path+"/accept", map[string]string{"hash": "h"}); res.status != http.StatusConflict {
		t.Fatalf("accepted twice: %d", res.status)
	}
	if res := r.do("bob", "GET", path, nil); res.status != http.StatusOK || res.json(t)["status"] != "accepted" {
		t.Fatalf("get: %d %s", res.status, res.body)
	}
}
