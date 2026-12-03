---
type: API Endpoint
title: "/api/v1/zone-matrix"
description: "GET For every pair of zones, and from every zone to the firewall, how much new traffic passes (all, some, none) and which rules decide it; the policy lookup's answer for any connection between them."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/zone-matrix"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/zone-matrix

## GET

For every pair of zones, and from every zone to the firewall, how much new traffic passes (all, some, none) and which rules decide it; the policy lookup's answer for any connection between them

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `site` | query | false |  |
| `node` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Zone matrix |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
