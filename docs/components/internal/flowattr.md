---
type: Component
title: "internal/flowattr"
description: "Package flowattr places flows in the appliance's own terms: which site, zone and VRF they were seen in, which tunnel and peer (and so which person) they belong to, what address translation did to them, and what the load balancer did with them."
resource: "testudo:go/internal/flowattr"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/flowattr/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/flowattr

## Responsibility

Package flowattr places flows in the appliance's own terms: which site, zone and VRF they were seen in, which tunnel and peer (and so which person) they belong to, what address translation did to them, and what the load balancer did with them.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/flowattr` |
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

[^package]: The package in the repository
