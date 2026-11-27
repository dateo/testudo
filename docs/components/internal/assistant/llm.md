---
type: Component
title: "internal/assistant/llm"
description: "Package llm talks to language models over the OpenAI-compatible chat completions API (docs/decisions/0034-ai-assistant.md, AI1): vLLM, Ollama, llama.cpp, LiteLLM and most providers speak it."
resource: "testudo:go/internal/assistant/llm"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/assistant/llm/"
generated: { by: process:docgen, at: 2026-11-27T12:39:16Z }
---

# internal/assistant/llm

## Responsibility

Package llm talks to language models over the OpenAI-compatible chat completions API (docs/decisions/0034-ai-assistant.md, AI1): vLLM, Ollama, llama.cpp, LiteLLM and most providers speak it.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/assistant/llm` |
| Files | 3 |

## Used by

- [internal/assistant/eval](eval.md)
- [internal/assistant](../assistant.md)

[^package]: The package in the repository
