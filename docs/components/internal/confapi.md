---
type: Component
title: "internal/confapi"
description: "Package confapi is the HTTP API over the configuration model: the paths described by the generated OpenAPI document plus change sets, plan, apply, history and a live event stream."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-07T13:20:54Z"
resource: "testudo:go/internal/confapi"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapi/"
generated: { by: process:docgen, at: 2026-12-07T13:20:54Z }
---

# internal/confapi

## Responsibility

Package confapi is the HTTP API over the configuration model: the paths described by the generated OpenAPI document plus change sets, plan, apply, history and a live event stream.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/confapi` |
| Files | 37 |

## Uses

- [internal/aliasfeed](aliasfeed.md)
- [internal/assistant](assistant.md)
- [internal/authz](authz.md)
- [internal/cluster](cluster.md)
- [internal/confapply](confapply.md)
- [internal/confstore](confstore.md)
- [internal/ddns](ddns.md)
- [internal/diagnose](diagnose.md)
- [internal/discovery](discovery.md)
- [internal/dnstap](dnstap.md)
- [internal/extdata](extdata.md)
- [internal/fwrender](fwrender.md)
- [internal/identity](identity.md)
- [internal/intel](intel.md)
- [internal/ips](ips.md)
- [internal/jobs](jobs.md)
- [internal/lanid](lanid.md)
- [internal/lbrender](lbrender.md)
- [internal/localauth](localauth.md)
- [internal/logstore](logstore.md)
- [internal/model](model.md)
- [internal/model/schema](model/schema.md)
- [internal/perm](perm.md)
- [internal/policylookup](policylookup.md)
- [internal/query](query.md)
- [internal/services](services.md)
- [internal/storage](storage.md)
- [internal/wgrender](wgrender.md)
- [internal/wifiprofile](wifiprofile.md)

## Used by

- [internal/web](web.md)

## External imports

- `github.com/dateo/testudo/internal/posture`

# Citations

- `package`: [internal/confapi/](https://github.com/dateo/testudo/blob/main/internal/confapi/)

[^package]: The package in the repository
