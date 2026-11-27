package engine

import (
	"context"
	"testing"

	"github.com/noahzmr/testudo/internal/assistant"
	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// The assistant finds objects by name as the person who asks: exact names
// first, nothing they may not view, nothing of a kind hidden from AI.
func TestAssistantObjects(t *testing.T) {
	ctx := context.Background()
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	for i, n := range []string{"web-01-old", "web-01", "db-01"} {
		if _, err := s.Create(ctx, "t", &model.Host{Meta: model.Meta{Name: n}, Addresses: []string{"10.0.0." + string(rune('1'+i))}}); err != nil {
			t.Fatal(err)
		}
	}
	e := &Engine{}
	e.conf.store = s
	alice := assistant.Principal{Name: "alice", Perms: []string{"*:read"}}
	got := e.assistantObjects(alice, model.KindHost, "WEB-01", 5)
	if len(got) != 2 || got[0].Name != "web-01" || got[1].Name != "web-01-old" || got[0].ID == "" {
		t.Fatalf("%+v", got)
	}
	bob := assistant.Principal{Name: "bob", Perms: []string{"services:read"}}
	if got := e.assistantObjects(bob, model.KindHost, "web-01", 5); len(got) != 0 {
		t.Fatalf("bob may not view hosts, found %+v", got)
	}
	if got := e.assistantObjects(alice, model.KindHost, "", 5); len(got) != 0 {
		t.Fatalf("an empty name found %+v", got)
	}
}
