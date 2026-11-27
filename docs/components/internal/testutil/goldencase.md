---
type: Component
title: "internal/testutil/goldencase"
description: "Package goldencase runs a renderer over cases laid out as files (docs/decisions/0027-test-architecture.md, T1 layer 2):"
resource: "testudo:go/internal/testutil/goldencase"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/testutil/goldencase/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/testutil/goldencase

## Responsibility

Package goldencase runs a renderer over cases laid out as files (docs/decisions/0027-test-architecture.md, T1 layer 2):[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/testutil/goldencase` |
| Files | 1 |

## Uses

- [internal/confstore](../confstore.md)
- [internal/model](../model.md)
- [internal/testutil/golden](golden.md)

## Technologies

- [yaml](../../../technologies/go/yaml.md)

[^package]: The package in the repository
