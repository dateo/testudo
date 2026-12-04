---
type: Technology
title: "uuid"
description: "UUIDs: object IDs of the model and the stable IDs of devices."
tech: go:github.com/google/uuid
status: draft
tags: [model, ids]
sources:
  - id: confstore
    resource: "https://github.com/dateo/testudo/blob/main/internal/confstore/"
    title: "The model store"
  - id: discovery
    resource: "https://github.com/dateo/testudo/blob/main/internal/discovery/"
    title: "Discovery"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# uuid

google/uuid generates and parses RFC 9562 UUIDs.

## Why Testudo uses it

Every object of the model has a UUID that is also the comment of its kernel rule; a device's ID is a name-based UUID (version 5) of its MAC address, the same on every member.

## How Testudo uses it

The store assigns random UUIDs to new objects; discovery derives device IDs with UUIDv5.[^confstore][^discovery]

## Debugging

- A rule in `nft list table inet testudo` names its object's UUID; search for it in the console.

## Upstream

- [google/uuid](https://github.com/google/uuid)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/google/uuid` | v1.6.0 | BSD-3-Clause | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `confstore`: [The model store](https://github.com/dateo/testudo/blob/main/internal/confstore/)
- `discovery`: [Discovery](https://github.com/dateo/testudo/blob/main/internal/discovery/)

[^confstore]: The model store
[^discovery]: Discovery
