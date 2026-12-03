---
type: Component
title: "internal/assistant/llm"
description: "Package llm talks to language models over the OpenAI-compatible chat completions API (docs/decisions/0034-ai-assistant.md, AI1): vLLM, Ollama, llama.cpp, LiteLLM and most providers speak it."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/assistant/llm"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/assistant/llm/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/assistant/llm

## Responsibility

Package llm talks to language models over the OpenAI-compatible chat completions API (docs/decisions/0034-ai-assistant.md, AI1): vLLM, Ollama, llama.cpp, LiteLLM and most providers speak it.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/assistant/llm` |
| Files | 3 |

## Used by

- [internal/assistant/eval](eval.md)
- [internal/assistant](../assistant.md)

# Citations

- `package`: [internal/assistant/llm/](https://github.com/dateo/testudo/blob/main/internal/assistant/llm/)

[^package]: The package in the repository
