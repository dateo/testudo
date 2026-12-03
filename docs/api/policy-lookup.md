---
type: API Endpoint
title: "/api/v1/policy-lookup"
description: "GET Which filter rule a new connection meets first, from the model, with the rules before it that may match and a destination NAT it meets."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/policy-lookup"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/policy-lookup

## GET

Which filter rule a new connection meets first, from the model, with the rules before it that may match and a destination NAT it meets

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `src` | query | true |  |
| `dst` | query | true |  |
| `port` | query | false |  |
| `proto` | query | false |  |
| `direction` | query | false |  |
| `src_zone` | query | false |  |
| `dst_zone` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | The answer |
| 400 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
