---
type: API Endpoint
title: "/api/v1/zone-matrix"
description: "GET For every pair of zones, and from every zone to the firewall, how much new traffic passes (all, some, none) and which rules decide it; the policy lookup's answer for any connection between them."
resource: "testudo:api/api/v1/zone-matrix"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
