package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// A streamed answer: text in pieces, a tool call whose arguments arrive
// in two chunks, and the usage at the end.
func TestStreamedAnswerWithAToolCall(t *testing.T) {
	var got struct {
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
		Tools  []Tool `json:"tools"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer k" {
			http.Error(w, "wrong", 400)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Header().Set("Content-Type", "text/event-stream")
		for _, c := range []string{
			`{"choices":[{"delta":{"content":"Let me "}}]}`,
			`{"choices":[{"delta":{"content":"look."}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"docs_search","arguments":"{\"query\":"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"nat\"}"}}]},"finish_reason":"tool_calls"}]}`,
			`{"choices":[],"usage":{"prompt_tokens":12,"completion_tokens":7}}`,
		} {
			fmt.Fprintf(w, "data: %s\n\n", c)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	var streamed strings.Builder
	c := &OpenAI{BaseURL: srv.URL + "/v1/", Key: "k"}
	resp, err := c.Complete(context.Background(), Request{Model: "m", Messages: []Message{{Role: "user", Content: "hi"}},
		Tools: []Tool{{Type: "function", Function: FunctionDef{Name: "docs_search", Parameters: json.RawMessage(`{"type":"object"}`)}}}},
		func(s string) { streamed.WriteString(s) })
	if err != nil {
		t.Fatal(err)
	}
	if got.Model != "m" || !got.Stream || len(got.Tools) != 1 {
		t.Fatalf("request %+v", got)
	}
	if resp.Message.Content != "Let me look." || streamed.String() != "Let me look." {
		t.Fatalf("text %q streamed %q", resp.Message.Content, streamed.String())
	}
	if len(resp.Message.ToolCalls) != 1 || resp.Message.ToolCalls[0].Function.Name != "docs_search" || resp.Message.ToolCalls[0].Function.Arguments != `{"query":"nat"}` {
		t.Fatalf("calls %+v", resp.Message.ToolCalls)
	}
	if resp.Usage.PromptTokens != 12 || resp.Usage.CompletionTokens != 7 || resp.FinishReason != "tool_calls" {
		t.Fatalf("usage %+v finish %q", resp.Usage, resp.FinishReason)
	}
}

// A server that ignores stream answers with one JSON document.
func TestUnstreamedAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"Done."},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":1}}`)
	}))
	defer srv.Close()
	resp, err := (&OpenAI{BaseURL: srv.URL}).Complete(context.Background(), Request{Model: "m"}, nil)
	if err != nil || resp.Message.Content != "Done." || resp.Usage.PromptTokens != 3 {
		t.Fatalf("%+v %v", resp, err)
	}
}

// An error status says what the model said; a refused host is never asked.
func TestErrorsAndTheHostCheck(t *testing.T) {
	asked := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = true
		http.Error(w, "model not loaded", 503)
	}))
	defer srv.Close()
	_, err := (&OpenAI{BaseURL: srv.URL}).Complete(context.Background(), Request{}, nil)
	if err == nil || !strings.Contains(err.Error(), "503") || !strings.Contains(err.Error(), "model not loaded") {
		t.Fatalf("err %v", err)
	}
	asked = false
	no := errors.New("public address refused")
	_, err = (&OpenAI{BaseURL: srv.URL, Check: func(string) error { return no }}).Complete(context.Background(), Request{}, nil)
	if !errors.Is(err, no) || asked {
		t.Fatalf("err %v asked %v", err, asked)
	}
}

// Recorded exchanges play back in order and notice when the turn changed.
func TestRecordAndReplay(t *testing.T) {
	model := Func(func(r Request) (Response, error) {
		return Response{Message: Message{Content: "answer to " + r.Messages[len(r.Messages)-1].Content}}, nil
	})
	rec := &Recorder{Model: model}
	req := Request{Messages: []Message{{Role: "user", Content: "q1"}}, Tools: []Tool{{Function: FunctionDef{Name: "docs_search"}}}}
	if _, err := rec.Complete(context.Background(), req, nil); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "c.json")
	if err := WriteCassette(path, rec.Log); err != nil {
		t.Fatal(err)
	}
	rp, err := LoadReplay(path)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := rp.Complete(context.Background(), req, nil); err != nil || resp.Message.Content != "answer to q1" {
		t.Fatalf("%+v %v", resp, err)
	}
	if _, err := rp.Complete(context.Background(), req, nil); err == nil {
		t.Fatal("played past the end")
	}
	rp2, _ := LoadReplay(path)
	if _, err := rp2.Complete(context.Background(), Request{Messages: req.Messages}, nil); err == nil || !strings.Contains(err.Error(), "out of date") {
		t.Fatalf("a changed tool set passed: %v", err)
	}
}
