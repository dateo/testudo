---
type: Component
title: "internal/a2ui"
description: "Package a2ui is the agent side of A2UI v1.0 (https://a2ui.org, the schemas in spec/) for Testudo's assistant (docs/decisions/0034-ai-assistant.md, AI4 and AI5): the messages that build a surface in the browser, the dateo catalog of components the assistant may compose, and the validation every message passes before it is sent."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/a2ui"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/a2ui/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/a2ui

## Responsibility

Package a2ui is the agent side of A2UI v1.0 (https://a2ui.org, the schemas in spec/) for Testudo's assistant (docs/decisions/0034-ai-assistant.md, AI4 and AI5): the messages that build a surface in the browser, the dateo catalog of components the assistant may compose, and the validation every message passes before it is sent.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/a2ui` |
| Files | 3 |

## Used by

- [internal/a2ui/gen](a2ui/gen.md)
- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/engine](engine.md)

# Citations

- `package`: [internal/a2ui/](https://github.com/dateo/testudo/blob/main/internal/a2ui/)

[^package]: The package in the repository
