---
type: Component
title: "internal/cluster"
description: "Package cluster replicates the control plane between nodes with Raft: the configuration model, change sets, the state of a rollout, secrets (sealed), and who the members are."
resource: "testudo:go/internal/cluster"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/cluster/"
generated: { by: process:docgen, at: 2026-11-30T18:32:50Z }
---

# internal/cluster

## Responsibility

Package cluster replicates the control plane between nodes with Raft: the configuration model, change sets, the state of a rollout, secrets (sealed), and who the members are.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/cluster` |
| Files | 7 |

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

## Technologies

- [raft](../../technologies/go/raft.md)

[^package]: The package in the repository
