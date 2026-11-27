---
type: Component
title: "internal/lbrender"
description: "Package lbrender turns the configuration model's load-balancing objects into the configuration of the managed proxy (Traefik): the static part with one entry point per listener, the dynamic part with routers, services and middlewares, and the certificate files."
resource: "testudo:go/internal/lbrender"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/lbrender/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/lbrender

## Responsibility

Package lbrender turns the configuration model's load-balancing objects into the configuration of the managed proxy (Traefik): the static part with one entry point per listener, the dynamic part with routers, services and middlewares, and the certificate files.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/lbrender` |
| Files | 2 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/flowattr](flowattr.md)
- [internal/lbstage](lbstage.md)

## Technologies

- [yaml](../../technologies/go/yaml.md)

[^package]: The package in the repository
