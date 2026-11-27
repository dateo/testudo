package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// Func is a model written in Go: the scripted fake of the tests and of
// the evaluation in make ci.
type Func func(r Request) (Response, error)

// Complete calls the function and streams its text at once.
func (f Func) Complete(ctx context.Context, r Request, onText func(string)) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	resp, err := f(r)
	if err == nil && onText != nil && resp.Message.Content != "" {
		onText(resp.Message.Content)
	}
	resp.Message.Role = "assistant"
	return resp, err
}

// Exchange is one recorded request and the model's answer.
type Exchange struct {
	Tools    []string `json:"tools"`     // the names offered
	LastRole string   `json:"last_role"` // the role of the request's last message
	Response Response `json:"response"`
}

// Recorder passes requests to a model and keeps every exchange, for a
// cassette that Replay plays back (make eval-record).
type Recorder struct {
	Model Client
	mu    sync.Mutex
	Log   []Exchange
}

// Complete asks the model and records the exchange.
func (rc *Recorder) Complete(ctx context.Context, r Request, onText func(string)) (Response, error) {
	resp, err := rc.Model.Complete(ctx, r, onText)
	if err != nil {
		return resp, err
	}
	rc.mu.Lock()
	rc.Log = append(rc.Log, Exchange{Tools: toolNames(r), LastRole: lastRole(r), Response: resp})
	rc.mu.Unlock()
	return resp, nil
}

// Replay plays back recorded exchanges in order. A request that does not
// match its recording (other tools offered, another turn shape) is an
// error: the recording is out of date.
type Replay struct {
	mu   sync.Mutex
	Log  []Exchange
	next int
}

// LoadReplay reads a cassette written by WriteCassette.
func LoadReplay(path string) (*Replay, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var log []Exchange
	if err := json.Unmarshal(b, &log); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &Replay{Log: log}, nil
}

// WriteCassette writes recorded exchanges.
func WriteCassette(path string, log []Exchange) error {
	b, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// Complete returns the next recorded answer.
func (rp *Replay) Complete(ctx context.Context, r Request, onText func(string)) (Response, error) {
	rp.mu.Lock()
	defer rp.mu.Unlock()
	if rp.next >= len(rp.Log) {
		return Response{}, fmt.Errorf("the recording has no answer %d", rp.next+1)
	}
	x := rp.Log[rp.next]
	rp.next++
	if got := toolNames(r); fmt.Sprint(got) != fmt.Sprint(x.Tools) || lastRole(r) != x.LastRole {
		return Response{}, fmt.Errorf("the recording is out of date at answer %d: offered %v after a %s message, recorded %v after a %s message",
			rp.next, got, lastRole(r), x.Tools, x.LastRole)
	}
	if onText != nil && x.Response.Message.Content != "" {
		onText(x.Response.Message.Content)
	}
	return x.Response, nil
}

func toolNames(r Request) []string {
	out := make([]string, 0, len(r.Tools))
	for _, t := range r.Tools {
		out = append(out, t.Function.Name)
	}
	return out
}

func lastRole(r Request) string {
	if len(r.Messages) == 0 {
		return ""
	}
	return r.Messages[len(r.Messages)-1].Role
}
