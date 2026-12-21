---
type: Component
title: "internal/spiffeauth"
description: "Package spiffeauth is the proof of concept's mTLS listener (ADR 0051 §9, PR 5): Testudo presents its engine's X.509-SVID, which it takes from the SPIRE agent's Workload API, and lets in the one workload identity spiffe_settings.poc_allow names."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T11:14:54Z"
resource: "testudo:go/internal/spiffeauth"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/spiffeauth/"
generated: { by: process:docgen, at: 2026-12-19T11:14:54Z }
---

# internal/spiffeauth

## Responsibility

Package spiffeauth is the proof of concept's mTLS listener (ADR 0051 §9, PR 5): Testudo presents its engine's X.509-SVID, which it takes from the SPIRE agent's Workload API, and lets in the one workload identity spiffe_settings.poc_allow names.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/spiffeauth` |
| Files | 1 |

## Used by

- [internal/engine](engine.md)

## Technologies

- [go-spiffe](../../technologies/go/go-spiffe.md)

# Citations

- `package`: [internal/spiffeauth/](https://github.com/dateo/testudo/blob/main/internal/spiffeauth/)

[^package]: The package in the repository
