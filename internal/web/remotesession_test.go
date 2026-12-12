package web

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/websocket"

	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/guacproto"
	"github.com/dateo/testudo/internal/guacsession"
)

// fakeSessions plans sessions to a fake guacd for alice's grant g1.
type fakeSessions struct {
	guacd   string
	idle    time.Duration
	mu      sync.Mutex
	inForce bool
	closeFn func(string)
	events  []string
}

func (f *fakeSessions) OpenRemoteSession(_ context.Context, user, grant string, close func(string)) (*engine.RemoteSession, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if user != "alice" || grant != "grant-0123456789ab" {
		f.events = append(f.events, "refused "+user)
		return nil, errors.New("grant is not yours")
	}
	f.closeFn = close
	return &engine.RemoteSession{Session: &guacsession.Session{ID: "s1", Grant: grant, User: user}, Guacd: f.guacd, Idle: f.idle,
		Ends: time.Now().Add(time.Hour), Config: guacproto.Config{Protocol: "ssh", Params: map[string]string{"hostname": "10.0.0.5"}}}, nil
}
func (f *fakeSessions) CloseRemoteSession(_ context.Context, rs *engine.RemoteSession, reason string) {
	f.mu.Lock()
	f.events = append(f.events, "close "+reason)
	f.mu.Unlock()
}
func (f *fakeSessions) RecordSessionOpen(context.Context, *engine.RemoteSession) {
	f.mu.Lock()
	f.events = append(f.events, "open")
	f.mu.Unlock()
}
func (f *fakeSessions) GrantInForce(context.Context, string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.inForce
}
func (f *fakeSessions) log() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.events, "; ")
}

// fakeGuacd answers one handshake and echoes what the browser sends as
// "echo" instructions; got has the connect's hostname and what reached it.
func fakeGuacd(t *testing.T) (string, chan string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	got := make(chan string, 16)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := guacproto.NewReader(c)
		for {
			in, _, err := r.Read()
			if err != nil {
				return
			}
			switch in.Opcode {
			case "select":
				c.Write(guacproto.Encode("args", "VERSION_1_5_0", "hostname", "password"))
			case "connect":
				got <- "connect " + in.Args[1]
				c.Write(guacproto.Encode("ready", "$conn-1"))
			case "size", "audio", "video", "image", "timezone":
			default:
				got <- in.Opcode + " " + strings.Join(in.Args, ",")
				if in.Opcode == "key" {
					c.Write(guacproto.Encode("echo", in.Args...))
				}
			}
		}
	}()
	return l.Addr().String(), got
}

func tunnelServer(t *testing.T, f *fakeSessions) (*Server, *httptest.Server) {
	t.Helper()
	s, _ := mobileServer(t)
	s.testSessions = f
	ts := httptest.NewServer(s.withTransport(s.mux))
	t.Cleanup(ts.Close)
	return s, ts
}

// dialTunnel opens the tunnel as alice's browser would.
func dialTunnel(t *testing.T, s *Server, ts *httptest.Server, user, grant, origin string) (*websocket.Conn, error) {
	t.Helper()
	cookie := sessionOf(t, s, user, "GET", "/", nil).Header.Get("Cookie")
	cfg, err := websocket.NewConfig(strings.Replace(ts.URL, "http", "ws", 1)+"/api/pam/sessions/"+grant+"/tunnel?width=800&height=600", origin)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Protocol = []string{"guacamole"}
	cfg.Header = http.Header{"Cookie": {cookie}}
	return websocket.DialConfig(cfg)
}

func recv(t *testing.T, ws *websocket.Conn) string {
	t.Helper()
	_ = ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	var m string
	if err := websocket.Message.Receive(ws, &m); err != nil {
		t.Fatalf("receive: %v", err)
	}
	return m
}

func TestTunnelRelaysAndEnds(t *testing.T) {
	addr, got := fakeGuacd(t)
	f := &fakeSessions{guacd: addr, inForce: true}
	s, ts := tunnelServer(t, f)
	old := tunnelPoll
	tunnelPoll = 50 * time.Millisecond
	defer func() { tunnelPoll = old }()

	ws, err := dialTunnel(t, s, ts, "alice", "grant-0123456789ab", ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if ws.Config().Protocol[0] != "guacamole" {
		t.Fatalf("subprotocol %v", ws.Config().Protocol)
	}
	if m := recv(t, ws); m != "0.,7.$conn-1;" {
		t.Fatalf("first: %q", m)
	}
	if c := <-got; c != "connect 10.0.0.5" {
		t.Fatalf("guacd: %q", c)
	}
	// The tunnel's ping is answered by the tunnel, not guacd; a key
	// reaches guacd, its echo comes back.
	websocket.Message.Send(ws, "0.,4.ping,3.123;3.key,5.65307,1.1;")
	if m := recv(t, ws); m != "0.,4.ping,3.123;" {
		t.Fatalf("ping: %q", m)
	}
	if c := <-got; c != "key 65307,1" {
		t.Fatalf("guacd: %q", c)
	}
	if m := recv(t, ws); m != "4.echo,5.65307,1.1;" {
		t.Fatalf("echo: %q", m)
	}
	// The grant ends (revoked on another member): the session is cut.
	f.mu.Lock()
	f.inForce = false
	f.mu.Unlock()
	m := recv(t, ws)
	if !strings.HasPrefix(m, "5.error,") || !strings.Contains(m, "the grant ended") || !strings.HasSuffix(m, ",3.521;") {
		t.Fatalf("end: %q", m)
	}
	var rest string
	if err := websocket.Message.Receive(ws, &rest); err != io.EOF && err == nil {
		t.Fatalf("still open: %q", rest)
	}
	if c := <-got; c != "disconnect " {
		t.Fatalf("guacd: %q", c)
	}
	waitFor(t, func() bool { return f.log() == "open; close the grant ended" }, f.log)
}

func TestTunnelClosesWhenTheRegistrySaysSo(t *testing.T) {
	addr, _ := fakeGuacd(t)
	f := &fakeSessions{guacd: addr, inForce: true}
	s, ts := tunnelServer(t, f)
	ws, err := dialTunnel(t, s, ts, "alice", "grant-0123456789ab", ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	recv(t, ws)
	f.mu.Lock()
	closeFn := f.closeFn
	f.mu.Unlock()
	closeFn("revoked by admin")
	if m := recv(t, ws); !strings.Contains(m, "revoked by admin") {
		t.Fatalf("end: %q", m)
	}
}

func TestTunnelIdleTimeout(t *testing.T) {
	addr, _ := fakeGuacd(t)
	f := &fakeSessions{guacd: addr, inForce: true, idle: 100 * time.Millisecond}
	s, ts := tunnelServer(t, f)
	old := tunnelPoll
	tunnelPoll = 30 * time.Millisecond
	defer func() { tunnelPoll = old }()
	ws, err := dialTunnel(t, s, ts, "alice", "grant-0123456789ab", ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	recv(t, ws)
	if m := recv(t, ws); !strings.Contains(m, "idle for") || !strings.HasSuffix(m, ",3.520;") {
		t.Fatalf("end: %q", m)
	}
}

func TestTunnelRefusals(t *testing.T) {
	addr, _ := fakeGuacd(t)
	f := &fakeSessions{guacd: addr, inForce: true}
	s, ts := tunnelServer(t, f)
	// Another origin: refused before the upgrade.
	if _, err := dialTunnel(t, s, ts, "alice", "grant-0123456789ab", "https://evil.example"); err == nil {
		t.Fatal("a page of another origin opened a session")
	}
	// No session: 401.
	resp, err := http.Get(ts.URL + "/api/pam/sessions/grant-0123456789ab/tunnel")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("without a session: %d", resp.StatusCode)
	}
	// Someone else's grant: refused inside the tunnel, with the reason.
	addUser(t, s, "bob", "access:read")
	ws, err := dialTunnel(t, s, ts, "bob", "grant-0123456789ab", ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	if m := recv(t, ws); !strings.Contains(m, "not yours") || !strings.HasSuffix(m, ",3.771;") {
		t.Fatalf("bob: %q", m)
	}
	if !strings.Contains(f.log(), "refused bob") {
		t.Fatalf("log: %s", f.log())
	}
}

func waitFor(t *testing.T, ok func() bool, state func() string) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if ok() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("waited: %s", state())
}
