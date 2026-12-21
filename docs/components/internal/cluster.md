---
type: Component
title: "internal/cluster"
description: "Package cluster replicates the control plane between nodes with Raft: the configuration model, change sets, the state of a rollout, secrets (sealed), and who the members are."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T09:37:50Z"
resource: "testudo:go/internal/cluster"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/cluster/"
generated: { by: process:docgen, at: 2026-12-19T09:37:50Z }
---

# internal/cluster

## Responsibility

Package cluster replicates the control plane between nodes with Raft: the configuration model, change sets, the state of a rollout, secrets (sealed), and who the members are.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/cluster` |
| Files | 8 |

## Uses

- [internal/confapply](confapply.md)
- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/pki](pki.md)
- [internal/secrets](secrets.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

## Technologies

- [raft](../../technologies/go/raft.md)

# Citations

- `package`: [internal/cluster/](https://github.com/dateo/testudo/blob/main/internal/cluster/)

[^package]: The package in the repository
