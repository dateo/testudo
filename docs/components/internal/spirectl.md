---
type: Component
title: "internal/spirectl"
description: "Package spirectl keeps a SPIRE server's registration entries in step with the model (docs/decisions/0053-spiffe-registration-from-the-model.md): it derives the entries the model asks for, compares them with what the server holds, and creates, updates and deletes until they agree."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T11:03:16Z"
resource: "testudo:go/internal/spirectl"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/spirectl/"
generated: { by: process:docgen, at: 2026-12-19T11:03:16Z }
---

# internal/spirectl

## Responsibility

Package spirectl keeps a SPIRE server's registration entries in step with the model (docs/decisions/0053-spiffe-registration-from-the-model.md): it derives the entries the model asks for, compares them with what the server holds, and creates, updates and deletes until they agree.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/spirectl` |
| Files | 2 |

## Uses

- [internal/spiffeids](spiffeids.md)

## Used by

- [internal/spirestage](spirestage.md)

## Technologies

- [go-spiffe](../../technologies/go/go-spiffe.md)
- [spire-api-sdk](../../technologies/go/spire-api-sdk.md)

# Citations

- `package`: [internal/spirectl/](https://github.com/dateo/testudo/blob/main/internal/spirectl/)

[^package]: The package in the repository
