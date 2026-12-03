---
type: API Endpoint
title: "/api/v1/cluster/transfer"
description: "POST Hand leadership to another voter."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/cluster/transfer"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/cluster/transfer

## POST

Hand leadership to another voter

| Status | Meaning |
| --- | --- |
| 200 | Cluster status |
| 409 | Refused; the message says why. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
