---
type: Component
title: "internal/assistant/eval"
description: "Package eval runs the assistant's evaluation scenarios (docs/decisions/0034-ai-assistant.md, AI7): make ci against recorded answers or a scripted model, make eval against a live model with the thresholds of its size class."
resource: "testudo:go/internal/assistant/eval"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/assistant/eval/"
generated: { by: process:docgen, at: 2026-11-28T10:48:27Z }
---

# internal/assistant/eval

## Responsibility

Package eval runs the assistant's evaluation scenarios (docs/decisions/0034-ai-assistant.md, AI7): make ci against recorded answers or a scripted model, make eval against a live model with the thresholds of its size class.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/assistant/eval` |
| Files | 2 |

## Uses

- [internal/a2ui](../a2ui.md)
- [internal/anomaly](../anomaly.md)
- [internal/assistant](../assistant.md)
- [internal/assistant/llm](llm.md)
- [internal/authz](../authz.md)
- [internal/confstore](../confstore.md)
- [internal/ddns](../ddns.md)
- [internal/diagnose](../diagnose.md)
- [internal/model](../model.md)
- [internal/storage](../storage.md)

## Technologies

- [yaml](../../../technologies/go/yaml.md)

[^package]: The package in the repository
