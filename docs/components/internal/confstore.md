---
type: Component
title: "internal/confstore"
description: "Package confstore is the versioned store behind the configuration model."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T11:09:19Z"
resource: "testudo:go/internal/confstore"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/confstore/"
generated: { by: process:docgen, at: 2026-12-19T11:09:19Z }
---

# internal/confstore

## Responsibility

Package confstore is the versioned store behind the configuration model.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/confstore` |
| Files | 26 |

## Uses

- [internal/model](model.md)
- [internal/services](services.md)
- [internal/spiffeids](spiffeids.md)

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/backup](backup.md)
- [internal/cluster](cluster.md)
- [internal/confapi](confapi.md)
- [internal/confapply](confapply.md)
- [internal/confimport](confimport.md)
- [internal/diagnose](diagnose.md)
- [internal/engine](engine.md)
- [internal/flowattr](flowattr.md)
- [internal/frrender](frrender.md)
- [internal/frrstage](frrstage.md)
- [internal/fwrender](fwrender.md)
- [internal/fwstage](fwstage.md)
- [internal/guacstage](guacstage.md)
- [internal/harender](harender.md)
- [internal/hastage](hastage.md)
- [internal/identity](identity.md)
- [internal/ifstage](ifstage.md)
- [internal/ipsecstage](ipsecstage.md)
- [internal/ipsstage](ipsstage.md)
- [internal/lanid](lanid.md)
- [internal/lbrender](lbrender.md)
- [internal/lbstage](lbstage.md)
- [internal/localauth](localauth.md)
- [internal/mesh](mesh.md)
- [internal/nac](nac.md)
- [internal/policylookup](policylookup.md)
- [internal/radstage](radstage.md)
- [internal/spirestage](spirestage.md)
- [internal/svcrender](svcrender.md)
- [internal/svcstage](svcstage.md)
- [internal/testutil/goldencase](testutil/goldencase.md)
- [internal/testutil/personas](testutil/personas.md)
- [internal/topograph](topograph.md)
- [internal/web](web.md)
- [internal/wgrender](wgrender.md)
- [internal/wgstage](wgstage.md)
- [internal/wifiprofile](wifiprofile.md)
- [internal/wifistage](wifistage.md)
- [internal/xdpstage](xdpstage.md)

## Technologies

- [go-spiffe](../../technologies/go/go-spiffe.md)
- [golang-x](../../technologies/go/golang-x.md)
- [uuid](../../technologies/go/uuid.md)

# Citations

- `package`: [internal/confstore/](https://github.com/dateo/testudo/blob/main/internal/confstore/)

[^package]: The package in the repository
