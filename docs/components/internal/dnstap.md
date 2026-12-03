---
type: Component
title: "internal/dnstap"
description: "Package dnstap reads what the resolver answered whom (§6.1 of docs/development/testing/journeys.md, ADR I6): Unbound writes dnstap to a Unix socket, this reads its client responses, and a flow to an address is joined with the name its client asked for just before (\"the client resolved graph.microsoft.com\"), not only the address."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/dnstap"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/dnstap/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/dnstap

## Responsibility

Package dnstap reads what the resolver answered whom (§6.1 of docs/development/testing/journeys.md, ADR I6): Unbound writes dnstap to a Unix socket, this reads its client responses, and a flow to an address is joined with the name its client asked for just before ("the client resolved graph.microsoft.com"), not only the address.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/dnstap` |
| Files | 1 |

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/extdata](extdata.md)

## Technologies

- [golang-x](../../technologies/go/golang-x.md)

# Citations

- `package`: [internal/dnstap/](https://github.com/dateo/testudo/blob/main/internal/dnstap/)

[^package]: The package in the repository
