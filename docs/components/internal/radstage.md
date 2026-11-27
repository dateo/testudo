---
type: Component
title: "internal/radstage"
description: "Package radstage applies network access (docs/decisions/0026-nac.md): it renders FreeRADIUS's configuration from the model through internal/radrender, checks it with \"radiusd -XC\" of Testudo's own build, swaps it in atomically and restarts the daemon."
resource: "testudo:go/internal/radstage"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/radstage/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/radstage

## Responsibility

Package radstage applies network access (docs/decisions/0026-nac.md): it renders FreeRADIUS's configuration from the model through internal/radrender, checks it with "radiusd -XC" of Testudo's own build, swaps it in atomically and restarts the daemon.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/radstage` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/nac](nac.md)
- [internal/netops](netops.md)
- [internal/radbuild](radbuild.md)
- [internal/radrender](radrender.md)
- [internal/radrender/v3](radrender/v3.md)

## Used by

- [internal/engine](engine.md)

[^package]: The package in the repository
