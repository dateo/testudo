---
type: Component
title: "internal/flowattr"
description: "Package flowattr places flows in the appliance's own terms: which site, zone and VRF they were seen in, which tunnel and peer (and so which person) they belong to, what address translation did to them, and what the load balancer did with them."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/flowattr"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/flowattr/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/flowattr

## Responsibility

Package flowattr places flows in the appliance's own terms: which site, zone and VRF they were seen in, which tunnel and peer (and so which person) they belong to, what address translation did to them, and what the load balancer did with them.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/flowattr` |
| Files | 4 |

## Uses

- [internal/bindings](bindings.md)
- [internal/confstore](confstore.md)
- [internal/flows](flows.md)
- [internal/intel](intel.md)
- [internal/lbrender](lbrender.md)
- [internal/mesh](mesh.md)
- [internal/model](model.md)
- [internal/netops](netops.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/flowattr/](https://github.com/dateo/testudo/blob/main/internal/flowattr/)

[^package]: The package in the repository
