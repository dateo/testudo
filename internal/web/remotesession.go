package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/websocket"

	"github.com/dateo/testudo/internal/engine"
	"github.com/dateo/testudo/internal/guacproto"
	"github.com/dateo/testudo/internal/guacstage"
)

// Console sessions through the managed remote gateway
// (docs/decisions/0046-managed-guacd.md). The browser's
// guacamole-common-js opens a WebSocket (subprotocol "guacamole") on
// /api/pam/sessions/{grant}/tunnel; this checks the session and the
// grant, makes guacd's handshake itself (the browser never names a host
// or a parameter), and copies instructions both ways until the grant
// ends, the person is idle too long, or either side closes.

// Guacamole status codes the tunnel ends with (guacamole-common-js's
// Guacamole.Status.Code).
const (
	guacServerError    = 0x0200
	guacUpstreamError  = 0x0202
	guacSessionTimeout = 0x0208
	guacSessionClosed  = 0x0209
	guacUpstreamGone   = 0x0207
	guacForbidden      = 0x0303
	guacTooMany        = 0x031D
)

// tunnelPoll is how often a session asks whether its grant is still in
// force (a grant revoked on another member ends it here too).
var tunnelPoll = 5 * time.Second

// remoteSessions is what the tunnel needs of the engine.
type remoteSessions interface {
	OpenRemoteSession(ctx context.Context, user, grant string, close func(reason string)) (*engine.RemoteSession, error)
	CloseRemoteSession(ctx context.Context, rs *engine.RemoteSession, reason string)
	RecordSessionOpen(ctx context.Context, rs *engine.RemoteSession)
	GrantInForce(ctx context.Context, grant string) bool
}

func (s *Server) remoteSessions() remoteSessions {
	if s.testSessions != nil {
		return s.testSessions
	}
	if s.Engine == nil {
		return nil
	}
	return s.Engine
}

func isWebSocket(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
}

// handleRemoteTunnel is the WebSocket of one console session.
func (s *Server) handleRemoteTunnel(w http.ResponseWriter, r *http.Request) {
	if !isWebSocket(r) {
		http.Error(w, "a WebSocket (subprotocol guacamole) is expected", http.StatusBadRequest)
		return
	}
	// A WebSocket is a GET, which protect lets through from anywhere: a
	// page of another origin must not open sessions with the cookie.
	if r.Header.Get("Origin") == "" || !sameOrigin(r) {
		http.Error(w, "cross-origin request rejected", http.StatusForbidden)
		return
	}
	sessions := s.remoteSessions()
	if sessions == nil {
		http.Error(w, "privileged access unavailable", http.StatusServiceUnavailable)
		return
	}
	user, grant := actorFrom(r), r.PathValue("grant")
	q := r.URL.Query()
	screen := guacproto.Config{Audio: q["audio"], Video: q["video"], Image: q["image"], Timezone: q.Get("timezone")}
	screen.Width, _ = strconv.Atoi(q.Get("width"))
	screen.Height, _ = strconv.Atoi(q.Get("height"))
	screen.DPI, _ = strconv.Atoi(q.Get("dpi"))
	screen.Width, screen.Height, screen.DPI = clamp(screen.Width, 0, 8192), clamp(screen.Height, 0, 8192), clamp(screen.DPI, 0, 400)
	srv := websocket.Server{
		Handshake: func(cfg *websocket.Config, _ *http.Request) error {
			for _, p := range cfg.Protocol {
				if p == "guacamole" {
					cfg.Protocol = []string{"guacamole"}
					return nil
				}
			}
			return errors.New("subprotocol guacamole expected")
		},
		Handler: func(ws *websocket.Conn) {
			ws.MaxPayloadBytes = 1 << 20
			runTunnel(r.Context(), sessions, &tunnel{ws: ws}, user, grant, screen)
		},
	}
	srv.ServeHTTP(w, r)
}

// tunnel is the browser's side; writes come from several goroutines.
type tunnel struct {
	ws *websocket.Conn
	mu sync.Mutex
}

func (t *tunnel) send(b []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	_ = t.ws.SetWriteDeadline(time.Now().Add(30 * time.Second))
	return websocket.Message.Send(t.ws, string(b))
}

// fail ends the tunnel with a Guacamole error the console shows.
func (t *tunnel) fail(msg string, code int) {
	_ = t.send(guacproto.Encode("error", msg, strconv.Itoa(code)))
}

// ending is why a session ended, the first reason wins.
type ending struct {
	once   sync.Once
	reason string
	code   int
	cancel context.CancelFunc
}

func (e *ending) end(reason string, code int) {
	e.once.Do(func() { e.reason, e.code = reason, code; e.cancel() })
}

func runTunnel(parent context.Context, sessions remoteSessions, t *tunnel, user, grant string, screen guacproto.Config) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	end := &ending{cancel: cancel}
	rs, err := sessions.OpenRemoteSession(ctx, user, grant, func(reason string) { end.end(reason, guacSessionClosed) })
	if err != nil {
		// The grant is missing, not the caller's, not in force, or over a
		// cap: refused; guacd is only asked once the grant allows it.
		code := guacForbidden
		if errors.Is(err, engine.ErrSessionRefused) && strings.Contains(err.Error(), "limit") {
			code = guacTooMany
		}
		t.fail(err.Error(), code)
		return
	}
	defer func() { sessions.CloseRemoteSession(context.Background(), rs, end.reason) }()

	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", rs.Guacd)
	if err != nil {
		end.end("guacd does not answer: "+err.Error(), guacUpstreamGone)
		t.fail("the remote gateway's guacd does not answer", guacUpstreamGone)
		return
	}
	defer conn.Close()
	cfg := rs.Config
	cfg.Width, cfg.Height, cfg.DPI, cfg.Audio, cfg.Video, cfg.Image, cfg.Timezone = screen.Width, screen.Height, screen.DPI, screen.Audio, screen.Video, screen.Image, screen.Timezone
	hctx, hcancel := context.WithTimeout(ctx, 15*time.Second)
	gr := guacproto.NewReader(conn)
	id, err := guacproto.Handshake(hctx, conn, gr, cfg)
	hcancel()
	if err != nil {
		end.end("handshake: "+err.Error(), guacUpstreamError)
		t.fail(err.Error(), guacUpstreamError)
		return
	}
	sessions.RecordSessionOpen(ctx, rs)
	// The tunnel's UUID, guacamole-common-js's sign that it is open.
	if err := t.send(guacproto.Encode("", id)); err != nil {
		end.end("the browser went away", guacSessionClosed)
		return
	}

	var lastInput sync.Mutex
	input := time.Now()
	touch := func() { lastInput.Lock(); input = time.Now(); lastInput.Unlock() }
	idleFor := func() time.Duration { lastInput.Lock(); defer lastInput.Unlock(); return time.Since(input) }

	// guacd -> browser: whole instructions, those already read together.
	go func() {
		buf := make([]byte, 0, guacproto.MaxInstruction)
		for {
			in, raw, err := gr.Read()
			if err != nil {
				end.end("the remote side closed the session", guacSessionClosed)
				return
			}
			buf = append(buf, raw...)
			if in.Opcode == "error" || in.Opcode == "disconnect" {
				_ = t.send(buf)
				end.end("guacd ended the session: "+strings.Join(in.Args, " "), guacSessionClosed)
				return
			}
			if gr.Buffered() > 0 && len(buf) < guacproto.MaxInstruction {
				continue
			}
			if err := t.send(buf); err != nil {
				end.end("the browser went away", guacSessionClosed)
				return
			}
			buf = buf[:0]
		}
	}()
	// browser -> guacd; the tunnel's own pings are answered here.
	go func() {
		var rest []byte
		for {
			var msg string
			if err := websocket.Message.Receive(t.ws, &msg); err != nil {
				end.end("closed in the browser", guacSessionClosed)
				return
			}
			ins, r, err := guacproto.Parse(append(rest, msg...))
			if err != nil || len(r) > guacproto.MaxInstruction {
				end.end("the browser sent what is not instructions", guacServerError)
				return
			}
			rest = r
			for _, in := range ins {
				switch in.Opcode {
				case "":
					if len(in.Args) > 0 && in.Args[0] == "ping" {
						_ = t.send(guacproto.Encode("", in.Args...))
					}
					continue
				case "key", "mouse", "touch", "clipboard", "argv", "blob", "end", "size":
					touch()
				case "disconnect":
					end.end("closed in the browser", guacSessionClosed)
					return
				}
				if _, err := conn.Write(guacproto.Encode(in.Opcode, in.Args...)); err != nil {
					end.end("guacd went away", guacUpstreamError)
					return
				}
			}
		}
	}()

	tick := time.NewTicker(tunnelPoll)
	defer tick.Stop()
	deadline := time.NewTimer(time.Until(rs.Ends))
	defer deadline.Stop()
	for {
		select {
		case <-ctx.Done():
		case <-deadline.C:
			end.end("the grant ended", guacSessionClosed)
		case <-tick.C:
			if !sessions.GrantInForce(ctx, grant) {
				end.end("the grant ended", guacSessionClosed)
			} else if rs.Idle > 0 && idleFor() > rs.Idle {
				end.end(fmt.Sprintf("idle for %s", rs.Idle), guacSessionTimeout)
			}
			continue
		}
		break
	}
	_, _ = conn.Write(guacproto.Encode("disconnect"))
	t.fail("session closed: "+end.reason, end.code)
}

func clamp(v, lo, hi int) int {
	return max(lo, min(v, hi))
}

// handleSessionPage is the page of a session and of a grant's recordings.
func (s *Server) handleSessionPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Robots-Tag", "noindex")
	s.sessionPage.write(w, r)
}

// recordingDir is where guacd's recordings are read from; a test sets it.
var recordingDir = guacstage.Recordings

// recording is one file of a grant's sessions.
type recording struct {
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
	Kind     string    `json:"kind"` // "recording" (graphical, played back) or "typescript"
}

// handleRemoteRecordings lists a grant's recordings, or sends one
// (?name=) to the console's player. Who may audit access may see them.
func (s *Server) handleRemoteRecordings(w http.ResponseWriter, r *http.Request) {
	grant := r.PathValue("grant")
	if !validGrantID(grant) {
		http.Error(w, "no such grant", http.StatusNotFound)
		return
	}
	entries, err := os.ReadDir(recordingDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		writeErr(w, err)
		return
	}
	if name := r.URL.Query().Get("name"); name != "" {
		if !strings.HasPrefix(name, grant+"-") || filepath.Base(name) != name {
			http.Error(w, "no such recording", http.StatusNotFound)
			return
		}
		f, err := os.Open(filepath.Join(recordingDir, name))
		if err != nil {
			http.Error(w, "no such recording", http.StatusNotFound)
			return
		}
		defer f.Close()
		if s.Engine != nil {
			s.Engine.Audit(actorFrom(r), "pam_recording_view", fmt.Sprintf(`{"grant":%q,"recording":%q}`, grant, name), nil)
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		_, _ = io.Copy(w, f)
		return
	}
	out := []recording{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), grant+"-") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		kind := "recording"
		switch {
		case strings.HasSuffix(e.Name(), ".timing"):
			continue
		case strings.HasSuffix(e.Name(), ".typescript"):
			kind = "typescript"
		}
		out = append(out, recording{Name: e.Name(), Size: info.Size(), Modified: info.ModTime().UTC(), Kind: kind})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Modified.Before(out[j].Modified) })
	writeJSONResp(w, out)
}

// validGrantID is a grant's ID (grant-<hex>, or a UUID): letters, digits
// and dashes only, so it can prefix file names.
func validGrantID(id string) bool {
	if len(id) < 8 || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}
