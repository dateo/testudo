---
type: Component
title: "internal/spiffeids"
description: "Package spiffeids builds and checks the SPIFFE IDs of ADR 0054: one trust domain per cluster, and IDs that carry only fixed words and model UUIDs."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T11:03:16Z"
resource: "testudo:go/internal/spiffeids"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/spiffeids/"
generated: { by: process:docgen, at: 2026-12-19T11:03:16Z }
---

# internal/spiffeids

## Responsibility

Package spiffeids builds and checks the SPIFFE IDs of ADR 0054: one trust domain per cluster, and IDs that carry only fixed words and model UUIDs.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/spiffeids` |
| Files | 1 |

## Used by

- [internal/confstore](confstore.md)
- [internal/spirectl](spirectl.md)
- [internal/spirestage](spirestage.md)

## Technologies

- [go-spiffe](../../technologies/go/go-spiffe.md)
- [uuid](../../technologies/go/uuid.md)

# Citations

- `package`: [internal/spiffeids/](https://github.com/dateo/testudo/blob/main/internal/spiffeids/)

[^package]: The package in the repository
