---
type: Component
title: "internal/assistant"
description: "Package assistant is Testudo's assistant (docs/decisions/0034-ai-assistant.md): it answers from the documentation and, in later slices, finds pages, troubleshoots with read-only tools and drafts changes for a person to review."
resource: "testudo:go/internal/assistant"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/assistant/"
generated: { by: process:docgen, at: 2026-11-28T10:48:27Z }
---

# internal/assistant

## Responsibility

Package assistant is Testudo's assistant (docs/decisions/0034-ai-assistant.md): it answers from the documentation and, in later slices, finds pages, troubleshoots with read-only tools and drafts changes for a person to review.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/assistant` |
| Files | 10 |

## Uses

- [internal/a2ui](a2ui.md)
- [internal/anomaly](anomaly.md)
- [internal/assistant/llm](assistant/llm.md)
- [internal/authz](authz.md)
- [internal/confstore](confstore.md)
- [internal/ddns](ddns.md)
- [internal/diagnose](diagnose.md)
- [internal/model](model.md)
- [internal/nac](nac.md)
- [internal/okf](okf.md)
- [internal/policylookup](policylookup.md)
- [internal/storage](storage.md)

## Used by

- [internal/assistant/eval](assistant/eval.md)
- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

[^package]: The package in the repository
