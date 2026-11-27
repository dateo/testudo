package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// OpenAI is a client of an OpenAI-compatible chat completions API.
type OpenAI struct {
	BaseURL string // such as http://lab-gpu:8000/v1
	Key     string // a bearer key; empty sends none
	HTTP    *http.Client
	// Check checks the host before the request is sent (local-only mode
	// refuses a public one); nil checks nothing.
	Check func(host string) error
}

// MaxResponse is the most a completion may return.
const MaxResponse = 4 << 20

// Complete sends the request, streamed, and gathers the answer.
func (c *OpenAI) Complete(ctx context.Context, r Request, onText func(string)) (Response, error) {
	body := struct {
		Request
		Stream        bool `json:"stream"`
		StreamOptions any  `json:"stream_options,omitempty"`
	}{r, true, map[string]bool{"include_usage": true}}
	b, err := json.Marshal(body)
	if err != nil {
		return Response{}, err
	}
	url := strings.TrimRight(c.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return Response{}, err
	}
	if c.Check != nil {
		if err := c.Check(req.URL.Hostname()); err != nil {
			return Response{}, err
		}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if c.Key != "" {
		req.Header.Set("Authorization", "Bearer "+c.Key)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 5 * time.Minute}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return Response{}, fmt.Errorf("the model did not answer: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return Response{}, fmt.Errorf("the model answered %s: %s", resp.Status, strings.TrimSpace(string(msg)))
	}
	body2 := io.LimitReader(resp.Body, MaxResponse)
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		return decodeWhole(body2, onText)
	}
	return decodeStream(body2, onText)
}

// decodeWhole reads an answer that was not streamed.
func decodeWhole(r io.Reader, onText func(string)) (Response, error) {
	var w struct {
		Choices []struct {
			Message      Message `json:"message"`
			FinishReason string  `json:"finish_reason"`
		} `json:"choices"`
		Usage Usage `json:"usage"`
	}
	if err := json.NewDecoder(r).Decode(&w); err != nil {
		return Response{}, fmt.Errorf("the model's answer does not read: %w", err)
	}
	if len(w.Choices) == 0 {
		return Response{}, fmt.Errorf("the model's answer is empty")
	}
	out := Response{Message: w.Choices[0].Message, Usage: w.Usage, FinishReason: w.Choices[0].FinishReason}
	out.Message.Role = "assistant"
	if onText != nil && out.Message.Content != "" {
		onText(out.Message.Content)
	}
	return out, nil
}

// decodeStream gathers server-sent chunks: text deltas, and tool calls
// whose names and arguments arrive in pieces by index.
func decodeStream(r io.Reader, onText func(string)) (Response, error) {
	type callPart struct {
		Index    int    `json:"index"`
		ID       string `json:"id"`
		Type     string `json:"type"`
		Function struct {
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
		} `json:"function"`
	}
	var text strings.Builder
	calls := map[int]*ToolCall{}
	out := Response{Message: Message{Role: "assistant"}}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), MaxResponse)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content   string     `json:"content"`
					ToolCalls []callPart `json:"tool_calls"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
			Usage *Usage `json:"usage"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return Response{}, fmt.Errorf("the model's stream does not read: %w", err)
		}
		if chunk.Usage != nil {
			out.Usage = *chunk.Usage
		}
		for _, ch := range chunk.Choices {
			if ch.Delta.Content != "" {
				text.WriteString(ch.Delta.Content)
				if onText != nil {
					onText(ch.Delta.Content)
				}
			}
			for _, p := range ch.Delta.ToolCalls {
				tc := calls[p.Index]
				if tc == nil {
					tc = &ToolCall{Type: "function"}
					calls[p.Index] = tc
				}
				if p.ID != "" {
					tc.ID = p.ID
				}
				if p.Function.Name != "" {
					tc.Function.Name += p.Function.Name
				}
				tc.Function.Arguments += p.Function.Arguments
			}
			if ch.FinishReason != "" {
				out.FinishReason = ch.FinishReason
			}
		}
	}
	if err := sc.Err(); err != nil {
		return Response{}, fmt.Errorf("the model's stream broke off: %w", err)
	}
	out.Message.Content = text.String()
	idx := make([]int, 0, len(calls))
	for i := range calls {
		idx = append(idx, i)
	}
	sort.Ints(idx)
	for _, i := range idx {
		tc := calls[i]
		if tc.ID == "" {
			tc.ID = fmt.Sprintf("call_%d", i)
		}
		out.Message.ToolCalls = append(out.Message.ToolCalls, *tc)
	}
	return out, nil
}
