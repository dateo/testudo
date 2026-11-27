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
	"github.com/noahzmr/testudo/internal/confstore"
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
	Health(ctx context.Context, probe bool) (assistant.Health, error)
	Proposal(ctx context.Context, id, owner string) (storage.AssistantProposal, error)
	DecideProposal(ctx context.Context, actor, id, owner, hash, status, changeset string) error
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

// assistantProposal is GET /api/v1/assistant-proposals/{id}: one of the
// person's proposals with its ops, for "Edit first" (slice 4).
func (s *Server) assistantProposal(w http.ResponseWriter, r *http.Request) {
	id, ok := s.assistantGate(w, r)
	if !ok {
		return
	}
	p, err := s.Assistant.Proposal(r.Context(), r.PathValue("id"), owner(id))
	if err != nil {
		fail(w, http.StatusNotFound, "not_found", "no such proposal")
		return
	}
	var ops []confstore.Op
	_ = json.Unmarshal([]byte(p.Ops), &ops)
	writeJSON(w, http.StatusOK, map[string]any{"id": p.ID, "title": p.Title, "hash": p.Hash, "status": p.Status, "changeset": p.ChangeSet, "ops": ops})
}

// assistantDecide is POST /api/v1/assistant-proposals/{id}/{accept|dismiss}
// with {hash, changeset}. Accepting puts the proposal's ops into the
// person's change set (a new one unless changeset names theirs), after
// the same authorisation as any write; it applies nothing. The hash must
// be the one the person was shown, and a proposal is decided once.
func (s *Server) assistantDecide(w http.ResponseWriter, r *http.Request) {
	id, ok := s.assistantGate(w, r)
	if !ok {
		return
	}
	action := r.PathValue("action")
	if action != "accept" && action != "dismiss" {
		fail(w, http.StatusNotFound, "not_found", "accept or dismiss")
		return
	}
	var in struct {
		Hash      string `json:"hash"`
		ChangeSet string `json:"changeset"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil || in.Hash == "" {
		fail(w, http.StatusBadRequest, "invalid", "a JSON body {hash, changeset}")
		return
	}
	p, err := s.Assistant.Proposal(r.Context(), r.PathValue("id"), owner(id))
	if err != nil {
		fail(w, http.StatusNotFound, "not_found", "no such proposal")
		return
	}
	if p.Hash != in.Hash || p.Status != "proposed" {
		fail(w, http.StatusConflict, "conflict", "the proposal was decided already, or it is not the one shown")
		return
	}
	if action == "dismiss" {
		if err := s.Assistant.DecideProposal(r.Context(), id.Name, p.ID, owner(id), in.Hash, "dismissed", ""); err != nil {
			fail(w, http.StatusConflict, "conflict", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "dismissed"})
		return
	}
	var ops []confstore.Op
	if err := json.Unmarshal([]byte(p.Ops), &ops); err != nil || len(ops) == 0 {
		fail(w, http.StatusConflict, "conflict", "the proposal holds no change")
		return
	}
	if err := s.authorize(id, s.Store.Current(), ops); s.deny(w, err) {
		return
	}
	csID, created := in.ChangeSet, false
	if csID == "" {
		cs, err := s.Store.PutChangeSet(r.Context(), id.Name, confstore.ChangeSet{Name: cut80("Assistant: " + p.Title), Owner: id.Name, Ops: ops}, 0)
		if err != nil {
			s.writeErr(w, err)
			return
		}
		csID, created = cs.ID, true
	} else {
		for _, op := range ops {
			if _, err := s.addToChangeSet(r.Context(), id, csID, op); s.deny(w, err) {
				return
			}
		}
	}
	if err := s.Assistant.DecideProposal(r.Context(), id.Name, p.ID, owner(id), in.Hash, "accepted", csID); err != nil {
		if created {
			_ = s.Store.DeleteChangeSet(r.Context(), id.Name, csID)
		}
		fail(w, http.StatusConflict, "conflict", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "accepted", "changeset": csID})
}

func cut80(s string) string {
	if len(s) <= 80 {
		return s
	}
	return strings.ToValidUTF8(s[:79], "") + "…"
}

// assistantHealth is GET /api/v1/assistant/health (POST …/probe also asks
// the model a test question): the assistant's chain on this node, for
// whoever may read the model endpoints (System › Health › Assistant).
func (s *Server) assistantHealth(w http.ResponseWriter, r *http.Request) {
	id := who(r)
	if !authz.Decide(id.Permissions, authz.Request{Resource: "settings.ai_endpoint", Action: "view", Anywhere: true}, nil).Allow {
		fail(w, http.StatusForbidden, "forbidden", "needs settings.ai_endpoint:view")
		return
	}
	if s.Assistant == nil {
		fail(w, http.StatusNotFound, "not_found", "the assistant is not part of this server")
		return
	}
	h, err := s.Assistant.Health(r.Context(), r.Method == http.MethodPost)
	if err != nil {
		fail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, h)
}
