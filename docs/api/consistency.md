---
type: API Endpoint
title: "/api/v1/consistency"
description: "GET Where the model disagrees with itself or with the network (records to nothing, copies of hosts, leases elsewhere, hosts unseen, shared addresses, NAC MACs, interfaces by name), as findings with fixes."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/consistency"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/consistency

## GET

Where the model disagrees with itself or with the network (records to nothing, copies of hosts, leases elsewhere, hosts unseen, shared addresses, NAC MACs, interfaces by name), as findings with fixes

| Status | Meaning |
| --- | --- |
| 200 | Findings |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
