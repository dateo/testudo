// Package llm talks to language models over the OpenAI-compatible chat
// completions API (docs/decisions/0034-ai-assistant.md, AI1): vLLM,
// Ollama, llama.cpp, LiteLLM and most providers speak it. One client,
// streamed, with tool calls; a scripted fake and recorded responses stand
// in for a model in tests and in the evaluation run by make ci.
package llm

import (
	"context"
	"encoding/json"
)

// Message is one message of a conversation with the model.
type Message struct {
	Role       string     `json:"role"` // system, user, assistant or tool
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ToolCall is the model asking for a tool.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"` // function
	Function FunctionCall `json:"function"`
}

// FunctionCall names the tool and carries its arguments as JSON text.
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool is a tool offered to the model.
type Tool struct {
	Type     string      `json:"type"` // function
	Function FunctionDef `json:"function"`
}

// FunctionDef describes a tool: its name, what it is for and its
// arguments as a JSON schema.
type FunctionDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// Request is one completion.
type Request struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Tools    []Tool    `json:"tools,omitempty"`
	// ToolChoice: "auto", "required", or a named function.
	ToolChoice  any     `json:"tool_choice,omitempty"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
	Temperature float64 `json:"temperature"`
}

// Usage is what a completion cost in tokens.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

// Response is the model's message and what it cost.
type Response struct {
	Message      Message `json:"message"`
	Usage        Usage   `json:"usage"`
	FinishReason string  `json:"finish_reason"`
}

// Client completes a request. onText, when set, gets the answer's text
// as it streams in.
type Client interface {
	Complete(ctx context.Context, r Request, onText func(string)) (Response, error)
}
