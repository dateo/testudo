---
type: Component
title: "internal/assistant"
description: "Package assistant is Testudo's assistant (docs/decisions/0034-ai-assistant.md): it answers from the documentation and, in later slices, finds pages, troubleshoots with read-only tools and drafts changes for a person to review."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/assistant"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/assistant/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/assistant

## Responsibility

Package assistant is Testudo's assistant (docs/decisions/0034-ai-assistant.md): it answers from the documentation and, in later slices, finds pages, troubleshoots with read-only tools and drafts changes for a person to review.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/assistant` |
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

# Citations

- `package`: [internal/assistant/](https://github.com/dateo/testudo/blob/main/internal/assistant/)

[^package]: The package in the repository
