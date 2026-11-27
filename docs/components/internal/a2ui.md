---
type: Component
title: "internal/a2ui"
description: "Package a2ui is the agent side of A2UI v1.0 (https://a2ui.org, the schemas in spec/) for Testudo's assistant (docs/decisions/0034-ai-assistant.md, AI4 and AI5): the messages that build a surface in the browser, the dateo catalog of components the assistant may compose, and the validation every message passes before it is sent."
resource: "testudo:go/internal/a2ui"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/a2ui/"
generated: { by: process:docgen, at: 2026-11-27T12:39:16Z }
---

# internal/a2ui

## Responsibility

Package a2ui is the agent side of A2UI v1.0 (https://a2ui.org, the schemas in spec/) for Testudo's assistant (docs/decisions/0034-ai-assistant.md, AI4 and AI5): the messages that build a surface in the browser, the dateo catalog of components the assistant may compose, and the validation every message passes before it is sent.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/a2ui` |
| Files | 3 |

## Used by

- [internal/a2ui/gen](a2ui/gen.md)
- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/engine](engine.md)

[^package]: The package in the repository
