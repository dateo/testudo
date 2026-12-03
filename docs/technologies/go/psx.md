---
type: Technology
title: "libcap psx"
description: "Privilege dropping on every thread at once, for the privileged helper."
tech: go:kernel.org/pub/linux/libs/security/libcap/psx
status: draft
tags: [privsep, capabilities]
sources:
  - id: drop
    resource: "https://github.com/dateo/testudo/blob/main/internal/privsep/drop_linux.go"
    title: "Dropping privileges"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# libcap psx

psx (from libcap) runs a system call on every thread of a Go process. Linux credentials and capabilities are per thread, and a Go program has many.

## Why Testudo uses it

Dropping capabilities on one thread only would leave the others privileged.

## How Testudo uses it

The helper sets `no_new_privs`, drops the bounding set and sets its capabilities through psx, so every thread ends up the same.[^drop] See [the security model](../../architecture/security-model.md).

## Debugging

- `grep Cap /proc/<pid>/status` (and per thread under `/proc/<pid>/task/`) shows the capabilities that remain.

## Upstream

- [libcap](https://sites.google.com/site/fullycapable/)
- [psx](https://pkg.go.dev/kernel.org/pub/linux/libs/security/libcap/psx)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `kernel.org/pub/linux/libs/security/libcap/psx` | v1.2.78 | BSD-2-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `drop`: [Dropping privileges](https://github.com/dateo/testudo/blob/main/internal/privsep/drop_linux.go)

[^drop]: Dropping privileges
