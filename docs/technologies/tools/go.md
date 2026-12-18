---
type: Technology
title: "Go"
description: "The language and toolchain of Testudo: one static binary, no cgo except the opt-in PAM build."
tech: tool:go
status: draft
tags: [build]
sources:
  - id: gomod
    resource: "https://github.com/dateo/testudo/blob/main/go.mod"
    title: "The module"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Go

Go is a compiled language with a standard library strong in networking and a toolchain that builds static binaries.

## Why Testudo uses it

One binary per architecture, no runtime to install, and goroutines that make collectors and renderers simple.

## How Testudo uses it

The version in `go.mod` is the minimum toolchain; `make vet` and `make test-unit` run the usual `go build`, `go vet` and `go test`.[^gomod] See [development](../../development/index.md).

## Debugging

- `go env` shows the toolchain; `GOTOOLCHAIN=auto` fetches the version `go.mod` asks for.

## Upstream

- [Go](https://go.dev/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `Go` | 1.26.12 | BSD-3-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `gomod`: [The module](https://github.com/dateo/testudo/blob/main/go.mod)

[^gomod]: The module
