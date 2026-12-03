---
type: API Endpoint
title: "/api/v1/nac/engine"
description: "GET FreeRADIUS on this node: whether it is the build shipped with Testudo (and why not), its version, whether it runs, the HA role it follows, the fail mode, and the findings of the network access plan."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/nac/engine"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/nac/engine

## GET

FreeRADIUS on this node: whether it is the build shipped with Testudo (and why not), its version, whether it runs, the HA role it follows, the fail mode, and the findings of the network access plan

| Status | Meaning |
| --- | --- |
| 200 | Engine |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
