---
type: API Endpoint
title: "/api/v1/dhcp/leases"
description: "GET The addresses this node's DHCP servers handed out, newest expiry first."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/dhcp/leases"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/dhcp/leases

## GET

The addresses this node's DHCP servers handed out, newest expiry first

| Status | Meaning |
| --- | --- |
| 200 | Leases |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
