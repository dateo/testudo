---
type: Feature
title: "Assistant"
description: "The assistant answers questions about Testudo from its documentation and names its sources; it never changes anything."
status: draft
tags: [console, system, ai]
resource: "testudo:console/assistant"
sources:
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0034-ai-assistant.md"
    title: "ADR 0034: the AI assistant"
  - id: service
    resource: "https://github.com/dateo/testudo/blob/main/internal/assistant/service.go"
    title: "The assistant service"
  - id: panel
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/assistant.js"
    title: "The panel"
  - id: reads
    resource: "https://github.com/dateo/testudo/blob/main/internal/assistant/reads.go"
    title: "The read tools"
timestamp: "2026-11-27T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T18:00:00Z }
---

# Assistant

The assistant answers questions about Testudo from its documentation and
names its sources. It never changes anything.[^adr]

# Why

An answer with the concept it comes from is quicker than searching the
documentation, and it can be checked: every citation leads to a concept
the assistant read for this answer.[^service]

# How to use it

1. An administrator creates a model endpoint (System › Settings › Assistant
   models): an OpenAI-compatible API on your network (vLLM, Ollama,
   llama.cpp, LiteLLM) or at a provider. A provider that may train on what
   it is sent is refused.
2. In the node settings, under Assistant, they name the endpoint and switch
   the assistant on. Local models only keeps every question on your
   network.
3. Open the panel with the Assistant button in the top bar or Ctrl+J, and
   ask. The panel shows what it checked, the answer, its sources with
   whether each was verified and whether it is older than its code, and
   what the documentation does not say.[^panel]

# Where

| | |
| --- | --- |
| Navigation | the top bar's Assistant button, Ctrl+J |
| Kinds of the model | [ai_endpoint](../../model/ai_endpoint.md), [node_settings](../../model/node_settings.md) |
| Permissions | asking: [`settings.assistant`](../../permissions/settings.assistant.md) (view); models: [`settings.ai_endpoint`](../../permissions/settings.ai_endpoint.md) |
| API | `GET /api/v1/assistant`, `POST /api/v1/assistant/turns`, `/api/v1/assistant-conversations` |

# Limits and details

- **What it answers now:** questions about Testudo, from its documentation.
  Finding pages, troubleshooting with read-only checks and drafting firewall
  and network access changes for review follow (ADR 0034, slices 2 to 5).
- **Dynamic DNS:** a question about a name that does not follow the line's
  address ("my name points at the old address") is answered from the read
  tool `dynamic_dns_state` (permission `services.dynamic_dns:view`): each
  entry's published and current address, its last update, the provider's
  answer, back-off or a stop, as evidence that opens the entry; the
  provider's secret is never part of it ([Dynamic DNS](../network/dynamic-dns.md)).
- **What a model sees:** your question, the page you are on (remove the
  chip to leave it out) and the documentation it reads. A cloud model never
  sees personal data or secrets, and the endpoint's key goes only in the
  request's header.
- **Limits:** 60 questions an hour and 400,000 tokens a day for each person
  by default; a cloud model is asked only when a monthly cloud budget is
  set. Off switches a site's members off at once, and running answers end.
- **Conversations** stay on the member they were held on, for their owner
  only, 30 days by default; the owner can export or delete them. The audit
  log records every turn and every check, and the words of questions and
  answers only when a site keeps them.
- **Quality** is measured by `make eval` against a live model, with
  thresholds per model size (`tests/assistant`).

# Citations

- `adr`: [ADR 0034: the AI assistant](https://github.com/dateo/testudo/blob/main/docs/decisions/0034-ai-assistant.md)
- `service`: [The assistant service](https://github.com/dateo/testudo/blob/main/internal/assistant/service.go)
- `panel`: [The panel](https://github.com/dateo/testudo/blob/main/internal/web/assets/assistant.js)
- `reads`: [The read tools](https://github.com/dateo/testudo/blob/main/internal/assistant/reads.go)

[^adr]: ADR 0034: the AI assistant
[^service]: The assistant service
[^panel]: The panel
