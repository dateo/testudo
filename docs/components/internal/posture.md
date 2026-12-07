---
type: Component
title: "internal/posture"
description: "Package posture keeps the device posture reports of paired Testudo clients (docs/decisions/0043-access-workflows-and-device-posture.md, decision 2): one entry per device in the node's replicated secret store, written by the API when a signed report comes in and read by the engine, which fills the packet filter's posture sets from them."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-07T13:39:43Z"
resource: "testudo:go/internal/posture"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/posture/"
generated: { by: process:docgen, at: 2026-12-07T13:39:43Z }
---

# internal/posture

## Responsibility

Package posture keeps the device posture reports of paired Testudo clients (docs/decisions/0043-access-workflows-and-device-posture.md, decision 2): one entry per device in the node's replicated secret store, written by the API when a signed report comes in and read by the engine, which fills the packet filter's posture sets from them.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/posture` |
| Files | 1 |

## Uses

- [internal/model](model.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

# Citations

- `package`: [internal/posture/](https://github.com/dateo/testudo/blob/main/internal/posture/)

[^package]: The package in the repository
