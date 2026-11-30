package cluster

import (
	"sync"

	"github.com/hashicorp/raft"
)

// heartbeatTransport is the network transport with its heartbeats
// counted. Raft takes a heartbeat on a fast path: the transport's
// connection goroutine calls processHeartbeat directly, outside Raft's own
// loop, and the call may save the term to the stable store. raft.Shutdown
// waits for Raft's goroutines but not for such a call, nor does the
// transport's Close; closing the store under it makes Raft panic ("failed
// to save current term: database not open"). drain waits for the calls in
// flight and turns new ones away, so the store is closed only after.
type heartbeatTransport struct {
	*raft.NetworkTransport
	mu     sync.Mutex
	closed bool
	wg     sync.WaitGroup
}

func (t *heartbeatTransport) SetHeartbeatHandler(fn func(raft.RPC)) {
	if fn == nil {
		t.NetworkTransport.SetHeartbeatHandler(nil)
		return
	}
	t.NetworkTransport.SetHeartbeatHandler(t.counted(fn))
}

// counted is fn, counted while it runs and refused once drained.
func (t *heartbeatTransport) counted(fn func(raft.RPC)) func(raft.RPC) {
	return func(rpc raft.RPC) {
		t.mu.Lock()
		if t.closed {
			t.mu.Unlock()
			rpc.Respond(nil, raft.ErrTransportShutdown)
			return
		}
		t.wg.Add(1)
		t.mu.Unlock()
		defer t.wg.Done()
		fn(rpc)
	}
}

// drain turns new heartbeats away and waits for those in flight.
func (t *heartbeatTransport) drain() {
	t.mu.Lock()
	t.closed = true
	t.mu.Unlock()
	t.wg.Wait()
}
