package confapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/noahzmr/testudo/internal/assistant"
	"github.com/noahzmr/testudo/internal/authz"
	"github.com/noahzmr/testudo/internal/storage"
)

// AssistantResource is the permission resource of asking the assistant.
const AssistantResource = "settings.assistant"

// AssistantAPI is the assistant as the API needs it (ADR 0034).
type AssistantAPI interface {
	Status() any
	Ask(ctx context.Context, p assistant.Principal, conv string, q assistant.Question, emit func(assistant.Event)) (storage.AssistantTurn, error)
	Conversations(ctx context.Context, owner string) ([]storage.AssistantConversation, error)
	Conversation(ctx context.Context, id, owner string) (storage.AssistantConversation, []storage.AssistantTurn, error)
	DeleteConversation(ctx context.Context, id, owner string) error
}

func (i Identity) canAssistant() bool {
	return authz.Decide(i.Permissions, authz.Request{Action: "view", Resource: AssistantResource}, nil).Allow
}

// owner is who a conversation belongs to: the person signed in. An API
// token has no conversations.
func owner(i Identity) string { return "user:" + i.Name }

func (s *Server) assistantGate(w http.ResponseWriter, r *http.Request) (Identity, bool) {
	id := who(r)
	switch {
	case id.Token:
		fail(w, http.StatusForbidden, "forbidden", "the assistant answers people, not API tokens")
	case !id.canAssistant():
		fail(w, http.StatusForbidden, "forbidden", "needs "+AssistantResource+":view")
	case s.Assistant == nil:
		fail(w, http.StatusNotFound, "not_found", "the assistant is not part of this server")
	default:
		return id, true
	}
	return id, false
}

// assistantStatus is GET /api/v1/assistant: whether it can be asked here,
// and why not.
func (s *Server) assistantStatus(w http.ResponseWriter, r *http.Request) {
	if s.Assistant == nil {
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false, "off": "The assistant is not part of this server.", "may": false})
		return
	}
	id := who(r)
	st, _ := json.Marshal(s.Assistant.Status())
	var out map[string]any
	_ = json.Unmarshal(st, &out)
	out["may"] = !id.Token && id.canAssistant()
	writeJSON(w, http.StatusOK, out)
}

// assistantConversations is GET /api/v1/assistant-conversations: the
// caller's own.
func (s *Server) assistantConversations(w http.ResponseWriter, r *http.Request) {
	id, ok := s.assistantGate(w, r)
	if !ok {
		return
	}
	list, err := s.Assistant.Conversations(r.Context(), owner(id))
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	if list == nil {
		list = []storage.AssistantConversation{}
	}
	writeJSON(w, http.StatusOK, list)
}

// assistantConversation is GET /api/v1/assistant-conversations/{id}.
func (s *Server) assistantConversation(w http.ResponseWriter, r *http.Request) {
	id, ok := s.assistantGate(w, r)
	if !ok {
		return
	}
	c, turns, err := s.Assistant.Conversation(r.Context(), r.PathValue("id"), owner(id))
	if errors.Is(err, storage.ErrNotFound) {
		fail(w, http.StatusNotFound, "not_found", "no such conversation of yours")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	if turns == nil {
		turns = []storage.AssistantTurn{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversation": c, "turns": turns})
}

// assistantDelete is DELETE /api/v1/assistant-conversations/{id}.
func (s *Server) assistantDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := s.assistantGate(w, r)
	if !ok {
		return
	}
	err := s.Assistant.DeleteConversation(r.Context(), r.PathValue("id"), owner(id))
	if errors.Is(err, storage.ErrNotFound) {
		fail(w, http.StatusNotFound, "not_found", "no such conversation of yours")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// assistantExport is GET /api/v1/assistant-conversations/{id}/export: the
// conversation as Markdown, for its owner.
func (s *Server) assistantExport(w http.ResponseWriter, r *http.Request) {
	id, ok := s.assistantGate(w, r)
	if !ok {
		return
	}
	c, turns, err := s.Assistant.Conversation(r.Context(), r.PathValue("id"), owner(id))
	if err != nil {
		fail(w, http.StatusNotFound, "not_found", "no such conversation of yours")
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", c.Title)
	for _, t := range turns {
		fmt.Fprintf(&b, "## %s\n\n_%s · %s_\n\n%s\n\n", t.Question, t.TS.Format("2006-01-02 15:04"), t.Model, t.Answer)
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="conversation.md"`)
	_, _ = w.Write([]byte(b.String()))
}

// assistantAsk is POST /api/v1/assistant/turns: a question, answered as a
// stream of server-sent events (step, a2ui, done, error).
func (s *Server) assistantAsk(w http.ResponseWriter, r *http.Request) {
	id, ok := s.assistantGate(w, r)
	if !ok {
		return
	}
	var body struct {
		Conversation string `json:"conversation"`
		assistant.Question
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, "invalid", "a JSON question {conversation, text, page, selection}")
		return
	}
	fl, canFlush := w.(http.Flusher)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	started := false
	send := func(ev assistant.Event) {
		if !started {
			w.WriteHeader(http.StatusOK)
			started = true
		}
		b, _ := json.Marshal(ev)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, b)
		if canFlush {
			fl.Flush()
		}
	}
	p := assistant.Principal{UserID: owner(id), Name: id.Name, Perms: id.Permissions}
	tr, err := s.Assistant.Ask(r.Context(), p, body.Conversation, body.Question, send)
	if err != nil {
		if !started {
			status := http.StatusBadGateway
			switch {
			case errors.Is(err, assistant.ErrOff):
				status = http.StatusServiceUnavailable
			case errors.Is(err, assistant.ErrForbidden):
				status = http.StatusForbidden
			case errors.Is(err, assistant.ErrLimit):
				status = http.StatusTooManyRequests
			case errors.Is(err, storage.ErrNotFound):
				status = http.StatusNotFound
			}
			w.Header().Set("Content-Type", "application/json")
			fail(w, status, "assistant", err.Error())
		}
		return
	}
	send(assistant.Event{Type: "turn", Turn: tr.Seq, Conversation: tr.Conv})
}
