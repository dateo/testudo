---
type: Component
title: "internal/lbrender"
description: "Package lbrender turns the configuration model's load-balancing objects into the configuration of the managed proxy (Traefik): the static part with one entry point per listener, the dynamic part with routers, services and middlewares, and the certificate files."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/lbrender"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/lbrender

## Responsibility

Package lbrender turns the configuration model's load-balancing objects into the configuration of the managed proxy (Traefik): the static part with one entry point per listener, the dynamic part with routers, services and middlewares, and the certificate files.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/lbrender` |
| Files | 3 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/flowattr](flowattr.md)
- [internal/lbstage](lbstage.md)
- [internal/web](web.md)

## Technologies

- [yaml](../../technologies/go/yaml.md)

# Citations

- `package`: [internal/lbrender/](https://github.com/dateo/testudo/blob/main/internal/lbrender/)

[^package]: The package in the repository
