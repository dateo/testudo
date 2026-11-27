package web

import (
	"context"

	"github.com/noahzmr/testudo/internal/assistant"
	"github.com/noahzmr/testudo/internal/engine"
	"github.com/noahzmr/testudo/internal/storage"
)

// assistantAPI is the engine's assistant as the API needs it.
type assistantAPI struct{ e *engine.Engine }

func (a assistantAPI) Status() any { return a.e.AssistantStatus() }

func (a assistantAPI) Ask(ctx context.Context, p assistant.Principal, conv string, q assistant.Question, emit func(assistant.Event)) (storage.AssistantTurn, error) {
	return a.e.AssistantAsk(ctx, p, conv, q, emit)
}

func (a assistantAPI) Conversations(ctx context.Context, owner string) ([]storage.AssistantConversation, error) {
	return a.e.AssistantConversations(ctx, owner)
}

func (a assistantAPI) Conversation(ctx context.Context, id, owner string) (storage.AssistantConversation, []storage.AssistantTurn, error) {
	return a.e.AssistantConversation(ctx, id, owner)
}

func (a assistantAPI) DeleteConversation(ctx context.Context, id, owner string) error {
	return a.e.DeleteAssistantConversation(ctx, id, owner)
}

func (a assistantAPI) Health(ctx context.Context, probe bool) (assistant.Health, error) {
	return a.e.AssistantHealth(ctx, probe)
}

func (a assistantAPI) Proposal(ctx context.Context, id, owner string) (storage.AssistantProposal, error) {
	return a.e.AssistantProposal(ctx, id, owner)
}

func (a assistantAPI) DecideProposal(ctx context.Context, actor, id, owner, hash, status, changeset string) error {
	return a.e.DecideAssistantProposal(ctx, actor, id, owner, hash, status, changeset)
}
