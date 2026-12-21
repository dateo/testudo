package cluster

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/hashicorp/raft"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/secrets"
)

// drain waits for a heartbeat in flight (which may still save the term)
// and turns later ones away, so the store can be closed after it.
func TestHeartbeatTransportDrain(t *testing.T) {
	tr := &heartbeatTransport{}
	inside, release := make(chan struct{}), make(chan struct{})
	ran := 0
	h := tr.counted(func(raft.RPC) { ran++; close(inside); <-release })
	go h(raft.RPC{RespChan: make(chan raft.RPCResponse, 1)})
	<-inside

	drained := make(chan struct{})
	go func() { tr.drain(); close(drained) }()
	select {
	case <-drained:
		t.Fatal("drain returned while a heartbeat was in flight")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	select {
	case <-drained:
	case <-time.After(2 * time.Second):
		t.Fatal("drain did not return after the heartbeat ended")
	}

	resp := make(chan raft.RPCResponse, 1)
	h(raft.RPC{RespChan: resp})
	if r := <-resp; ran != 1 || !errors.Is(r.Error, raft.ErrTransportShutdown) {
		t.Fatalf("after drain: ran %d times, answered %v", ran, r.Error)
	}
}

// A member's own secret is written ahead of its entry, unless the entry
// (or a later one) is applied already; a removal likewise.
func TestOwnSecretAheadOfItsEntry(t *testing.T) {
	key, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	sec := secrets.Store{Dir: t.TempDir()}
	f := &fsm{secrets: sec, key: func() []byte { return key }, state: newState()}
	f.applied = 10
	sealed, err := seal(key, "session-x", []byte("new"))
	if err != nil {
		t.Fatal(err)
	}
	// Applied already (or later): the store is the state machine's.
	if err := f.own(10, SecretOp{Name: "session-x", Sealed: sealed}); err != nil || sec.Has("session-x") {
		t.Fatalf("written although applied: %v", err)
	}
	// Ahead of its entry: written now.
	if err := f.own(12, SecretOp{Name: "session-x", Sealed: sealed}); err != nil {
		t.Fatal(err)
	}
	if v, _ := sec.Get("session-x"); string(v) != "new" {
		t.Fatalf("got %q", v)
	}
	if err := f.own(13, SecretOp{Name: "session-x", Remove: true}); err != nil || sec.Has("session-x") {
		t.Fatalf("not removed: %v", err)
	}
	if err := f.own(14, SecretOp{Name: "never-there", Remove: true}); err != nil {
		t.Fatalf("removing a missing secret: %v", err)
	}
	// No index (a leader that did not answer one): nothing.
	if err := f.own(0, SecretOp{Name: "session-y", Sealed: sealed}); err != nil || sec.Has("session-y") {
		t.Fatal("written without an index")
	}
}

// A snapshot from before the move of the sign-ins (a backup put back)
// does not take the move back; one from after brings it.
func TestRestoreKeepsTheMove(t *testing.T) {
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	key, _ := NewKey()
	f := &fsm{store: store, secrets: secrets.Store{Dir: t.TempDir()}, key: func() []byte { return key }, state: newState()}
	restore := func(moved bool) {
		st := newState()
		st.SignIns = moved
		data, _ := json.Marshal(snapshot{Model: store.Snapshot(), Cluster: st})
		if err := f.Restore(io.NopCloser(bytes.NewReader(data))); err != nil {
			t.Fatal(err)
		}
	}
	restore(true)
	if !f.State().SignIns {
		t.Fatal("a snapshot after the move did not bring it")
	}
	restore(false)
	if !f.State().SignIns {
		t.Error("a snapshot from before the move took it back")
	}
}
