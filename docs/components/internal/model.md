---
type: Component
title: "internal/model"
description: "Package model is the single source of truth for everything the appliance can be configured to do."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-19T11:03:16Z"
resource: "testudo:go/internal/model"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/"
generated: { by: process:docgen, at: 2026-12-19T11:03:16Z }
---

# internal/model

## Responsibility

Package model is the single source of truth for everything the appliance can be configured to do.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/model` |
| Files | 35 |

## Used by

- [cmd/testudo](../cmd/testudo.md)
- [internal/aliasfeed](aliasfeed.md)
- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/authz](authz.md)
- [internal/cluster](cluster.md)
- [internal/confapi](confapi.md)
- [internal/confapply](confapply.md)
- [internal/confimport](confimport.md)
- [internal/confstore](confstore.md)
- [internal/ddns](ddns.md)
- [internal/diagnose](diagnose.md)
- [internal/dirauth](dirauth.md)
- [internal/docgen](docgen.md)
- [internal/engine](engine.md)
- [internal/extdata](extdata.md)
- [internal/flowattr](flowattr.md)
- [internal/frrender](frrender.md)
- [internal/frrstage](frrstage.md)
- [internal/fwrender](fwrender.md)
- [internal/fwstage](fwstage.md)
- [internal/guacstage](guacstage.md)
- [internal/gwmon](gwmon.md)
- [internal/harender](harender.md)
- [internal/hastage](hastage.md)
- [internal/identity](identity.md)
- [internal/ifstage](ifstage.md)
- [internal/ipsecstage](ipsecstage.md)
- [internal/ipsstage](ipsstage.md)
- [internal/lanid](lanid.md)
- [internal/lbhealth](lbhealth.md)
- [internal/lbrender](lbrender.md)
- [internal/lbstage](lbstage.md)
- [internal/localauth](localauth.md)
- [internal/mdm](mdm.md)
- [internal/mesh](mesh.md)
- [internal/model/gen/annotate](model/gen/annotate.md)
- [internal/model/schema](model/schema.md)
- [internal/nac](nac.md)
- [internal/pam](pam.md)
- [internal/perm](perm.md)
- [internal/policylookup](policylookup.md)
- [internal/posture](posture.md)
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

- [validator](../../technologies/go/validator.md)

# Citations

- `package`: [internal/model/](https://github.com/dateo/testudo/blob/main/internal/model/)

[^package]: The package in the repository
