---
type: Component
title: "internal/model/gen/annotate"
description: "Command annotate fills in the annotation tags of the model (docs/decisions/0031-annotations-and-permissions.md, A3) that follow from what a field already says, and inserts each kind's descriptor."
resource: "testudo:go/internal/model/gen/annotate"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/gen/annotate/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/model/gen/annotate

## Responsibility

Command annotate fills in the annotation tags of the model (docs/decisions/0031-annotations-and-permissions.md, A3) that follow from what a field already says, and inserts each kind's descriptor.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/model/gen/annotate` |
| Files | 1 |

## Uses

- [internal/model](../../model.md)
- [internal/model/schema](../schema.md)

[^package]: The package in the repository
