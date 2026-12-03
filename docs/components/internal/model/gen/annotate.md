---
type: Component
title: "internal/model/gen/annotate"
description: "Command annotate fills in the annotation tags of the model (docs/decisions/0031-annotations-and-permissions.md, A3) that follow from what a field already says, and inserts each kind's descriptor."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/model/gen/annotate"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/gen/annotate/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/model/gen/annotate

## Responsibility

Command annotate fills in the annotation tags of the model (docs/decisions/0031-annotations-and-permissions.md, A3) that follow from what a field already says, and inserts each kind's descriptor.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/model/gen/annotate` |
| Files | 1 |

## Uses

- [internal/model](../../model.md)
- [internal/model/schema](../schema.md)

# Citations

- `package`: [internal/model/gen/annotate/](https://github.com/dateo/testudo/blob/main/internal/model/gen/annotate/)

[^package]: The package in the repository
