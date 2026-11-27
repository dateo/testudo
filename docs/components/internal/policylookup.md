---
type: Component
title: "internal/policylookup"
description: "Package policylookup answers which filter rule a new connection meets: the model's rules in their order, with what each one needs."
resource: "testudo:go/internal/policylookup"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/policylookup/"
generated: { by: process:docgen, at: 2026-11-27T13:58:14Z }
---

# internal/policylookup

## Responsibility

Package policylookup answers which filter rule a new connection meets: the model's rules in their order, with what each one needs.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/policylookup` |
| Files | 2 |

## Uses

- [internal/confstore](confstore.md)
- [internal/lanid](lanid.md)
- [internal/model](model.md)
- [internal/services](services.md)

## Used by

- [internal/assistant](assistant.md)
- [internal/confapi](confapi.md)
- [internal/diagnose](diagnose.md)
- [internal/engine](engine.md)

[^package]: The package in the repository
