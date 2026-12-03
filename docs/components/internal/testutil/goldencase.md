---
type: Component
title: "internal/testutil/goldencase"
description: "Package goldencase runs a renderer over cases laid out as files (docs/decisions/0027-test-architecture.md, T1 layer 2):"
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/testutil/goldencase"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/testutil/goldencase/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/testutil/goldencase

## Responsibility

Package goldencase runs a renderer over cases laid out as files (docs/decisions/0027-test-architecture.md, T1 layer 2):[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/testutil/goldencase` |
| Files | 1 |

## Uses

- [internal/confstore](../confstore.md)
- [internal/model](../model.md)
- [internal/testutil/golden](golden.md)

## Technologies

- [yaml](../../../technologies/go/yaml.md)

# Citations

- `package`: [internal/testutil/goldencase/](https://github.com/dateo/testudo/blob/main/internal/testutil/goldencase/)

[^package]: The package in the repository
