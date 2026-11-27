package storage

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// Conversations belong to their owner: others cannot read or delete them;
// turns number themselves, name the conversation, and count toward the
// owner's usage and the site's cloud spend; old ones are pruned.
func TestAssistantConversations(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	now := time.Now()
	c := AssistantConversation{ID: "c1", Owner: "alice", Site: "hq", Created: now, Updated: now}
	if err := s.CreateAssistantConversation(ctx, c); err != nil {
		t.Fatal(err)
	}
	for i, q := range []string{"What happens if I don't confirm a change?", "And on a cluster?"} {
		seq, err := s.AddAssistantTurn(ctx, AssistantTurn{Conv: "c1", Owner: "alice", Site: "hq", TS: now.Add(time.Duration(i) * time.Second), Question: q, Answer: "a",
			Location: "cloud", PromptTokens: 100, CompletionTokens: 20, Cost: 0.5, Status: "ok"})
		if err != nil || seq != i+1 {
			t.Fatalf("turn %d: seq %d %v", i, seq, err)
		}
	}
	if _, err := s.AddAssistantTurn(ctx, AssistantTurn{Conv: "c1", Owner: "mallory", Question: "x"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("someone else added a turn: %v", err)
	}
	conv, turns, err := s.AssistantConversation(ctx, "c1", "alice")
	if err != nil || len(turns) != 2 || conv.Title != "What happens if I don't confirm a change?" {
		t.Fatalf("%+v %d %v", conv, len(turns), err)
	}
	if _, _, err := s.AssistantConversation(ctx, "c1", "mallory"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("someone else read it: %v", err)
	}
	if n, tok, _ := s.AssistantUsage(ctx, "alice", now.Add(-time.Hour)); n != 2 || tok != 240 {
		t.Fatalf("usage %d %d", n, tok)
	}
	if v, _ := s.AssistantCloudSpend(ctx, "hq", now.Add(-time.Hour)); v != 1 {
		t.Fatalf("spend %v", v)
	}
	if err := s.DeleteAssistantConversation(ctx, "c1", "mallory"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("someone else deleted it: %v", err)
	}
	if err := s.PruneAssistant(ctx, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.AssistantConversations(ctx, "alice", 10); len(list) != 0 {
		t.Fatalf("not pruned: %+v", list)
	}
	if n, _, _ := s.AssistantUsage(ctx, "alice", now.Add(-time.Hour)); n != 0 {
		t.Fatalf("turns left: %d", n)
	}
}

// A proposal is its owner's, and is decided once, with its hash.
func TestAssistantProposals(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	now := time.Now()
	if err := s.AddAssistantProposal(ctx, AssistantProposal{ID: "p1", Conv: "c1", Owner: "alice", TS: now, Title: "Allow finance to the ERP", Ops: `[]`, Hash: "h1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AssistantProposalOf(ctx, "p1", "bob"); err != ErrNotFound {
		t.Fatalf("bob read alice's proposal: %v", err)
	}
	if err := s.DecideAssistantProposal(ctx, "p1", "alice", "other", "accepted", "cs1", now); err != ErrDecided {
		t.Fatalf("a wrong hash was accepted: %v", err)
	}
	if err := s.DecideAssistantProposal(ctx, "p1", "alice", "h1", "accepted", "cs1", now); err != nil {
		t.Fatal(err)
	}
	if err := s.DecideAssistantProposal(ctx, "p1", "alice", "h1", "accepted", "cs2", now); err != ErrDecided {
		t.Fatalf("accepted twice: %v", err)
	}
	p, err := s.AssistantProposalOf(ctx, "p1", "alice")
	if err != nil || p.Status != "accepted" || p.ChangeSet != "cs1" {
		t.Fatalf("%+v %v", p, err)
	}
}
