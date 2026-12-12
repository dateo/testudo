package web

import (
	"context"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/websocket"

	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/guacproto"
	"github.com/dateo/testudo/internal/guacsession"
	"github.com/dateo/testudo/internal/guacstage"
	"github.com/dateo/testudo/internal/sshca"
)

// realSessions plans one session as the engine does, to the guacd and
// sshd of the test image, for a grant that ends at ends.
type realSessions struct {
	fakeSessions
	cfg  guacproto.Config
	ends time.Time
}

func (r *realSessions) OpenRemoteSession(_ context.Context, user, grant string, close func(string)) (*engine.RemoteSession, error) {
	return &engine.RemoteSession{Session: &guacsession.Session{ID: "s1", Grant: grant, User: user}, Guacd: r.guacd,
		Ends: r.ends, Config: r.cfg, Target: "127.0.0.1:22", Recorded: grant + "-s1"}, nil
}
func (r *realSessions) GrantInForce(context.Context, string) bool { return time.Now().Before(r.ends) }

// TestGuacdSession opens a console session through the real guacd of
// Testudo's package to a real sshd that trusts the SSH CA: guacd logs in
// with the key and certificate made for the session, records it, and the
// tunnel cuts it when the grant ends. Runs in the test container, next to
// guacd and sshd: sh scripts/guacd/session-test.sh (scripts/ci-local.sh).
func TestGuacdSession(t *testing.T) {
	logFile := os.Getenv("TESTUDO_GUACD_LOG")
	if logFile == "" {
		t.Skip("runs in the guacd test container: sh scripts/guacd/session-test.sh")
	}
	ca, err := sshca.OpenDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// sshd reads its trusted CAs at each login.
	if err := os.WriteFile("/etc/ssh/testudo-ca.pub", []byte(ca.PublicKey()+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	logs := func() string { b, _ := os.ReadFile(logFile); return string(b) }
	addr := "127.0.0.1:4822"
	waitLong(t, 20*time.Second, func() bool { return strings.Contains(logs(), "Listening on host") && strings.Contains(logs(), "Server listening") }, logs)

	grant := "grant-e2e000000001"
	ends := time.Now().Add(20 * time.Second)
	key, cert, err := engine.SessionCredentials(ca, "alice", grant, "jump", "ops", ends)
	if err != nil {
		t.Fatal(err)
	}
	f := &realSessions{fakeSessions: fakeSessions{guacd: addr}, ends: ends, cfg: guacproto.Config{Protocol: "ssh", Params: map[string]string{
		"hostname": "127.0.0.1", "port": "22", "username": "ops", "private-key": key, "public-key": cert,
		"recording-path": guacstage.Recordings, "recording-name": grant + "-s1",
	}}}
	s, ts := tunnelServer(t, &f.fakeSessions)
	s.testSessions = f
	old := tunnelPoll
	tunnelPoll = 500 * time.Millisecond
	defer func() { tunnelPoll = old }()

	ws, err := dialTunnel(t, s, ts, "alice", grant, ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	// The browser's side: answer guacd's syncs, keep what ends the session.
	var mu sync.Mutex
	var end string
	var endedAt time.Time
	done := make(chan struct{})
	go func() {
		defer close(done)
		var rest []byte
		for {
			_ = ws.SetReadDeadline(time.Now().Add(time.Minute))
			var m string
			if err := websocket.Message.Receive(ws, &m); err != nil {
				return
			}
			ins, r, err := guacproto.Parse(append(rest, m...))
			if err != nil {
				t.Errorf("from the tunnel: %v", err)
				return
			}
			rest = r
			for _, in := range ins {
				switch in.Opcode {
				case "sync":
					_ = websocket.Message.Send(ws, string(guacproto.Encode("sync", in.Args[0])))
				case "error":
					mu.Lock()
					end, endedAt = strings.Join(in.Args, " "), time.Now()
					mu.Unlock()
				}
			}
		}
	}()

	// guacd logged in with the session's certificate, and records.
	waitLong(t, 15*time.Second, func() bool { return strings.Contains(logs(), "SSH connection successful.") }, logs)
	l := logs()
	if !strings.Contains(l, "Accepted publickey for ops") || !strings.Contains(l, "ID "+grant+" alice jump gateway") {
		t.Fatalf("sshd did not take the certificate:\n%s", l)
	}
	if !strings.Contains(l, "Recording of session will be saved to") || !strings.Contains(l, grant+"-s1") {
		t.Fatalf("not recorded:\n%s", l)
	}

	// The grant ends: the tunnel cuts the session, guacd ends the SSH
	// connection.
	select {
	case <-done:
	case <-time.After(time.Until(ends) + 15*time.Second):
		t.Fatal("the session outlived the grant")
	}
	mu.Lock()
	defer mu.Unlock()
	if !strings.Contains(end, "the grant ended") || endedAt.Before(ends) || endedAt.After(ends.Add(5*time.Second)) {
		t.Fatalf("ended %q at %s, the grant at %s", end, endedAt.Format(time.RFC3339Nano), ends.Format(time.RFC3339Nano))
	}
	waitLong(t, 10*time.Second, func() bool { return strings.Contains(logs(), "SSH connection ended.") }, logs)
	if c, err := net.DialTimeout("tcp", addr, time.Second); err != nil {
		t.Fatalf("guacd went down: %v", err)
	} else {
		c.Close()
	}
	if f.log() != "open; close the grant ended" {
		t.Fatalf("access log: %s", f.log())
	}
}

func waitLong(t *testing.T, d time.Duration, ok func() bool, state func() string) {
	t.Helper()
	for deadline := time.Now().Add(d); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("waited %s:\n%s", d, state())
}
