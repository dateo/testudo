---
type: API Endpoint
title: "/api/v1/diagnose"
description: "POST Follow one connection through this node: the kernel's route, zones, destination NAT, the deciding rule, source NAT, IPS inspection, intelligence on both ends, logged packets and tracked connections; changes nothing."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/diagnose"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/diagnose

## POST

Follow one connection through this node: the kernel's route, zones, destination NAT, the deciding rule, source NAT, IPS inspection, intelligence on both ends, logged packets and tracked connections; changes nothing

| Status | Meaning |
| --- | --- |
| 200 | Report |
| 400 |  |
| 403 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
