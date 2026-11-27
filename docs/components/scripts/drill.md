---
type: Component
title: "scripts/drill"
description: "Command drill rehearses what a cluster's operators hope never to do, on containers that stand in for machines: each node is a privileged container on a network of its own, with the real daemon, talked to over its console API as an operator's tools would."
resource: "testudo:go/scripts/drill"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/scripts/drill/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# scripts/drill

## Responsibility

Command drill rehearses what a cluster's operators hope never to do, on containers that stand in for machines: each node is a privileged container on a network of its own, with the real daemon, talked to over its console API as an operator's tools would.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/scripts/drill` |
| Files | 1 |

[^package]: The package in the repository
