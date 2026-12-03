---
type: API Endpoint
title: "/api/v1/intel/lookup"
description: "GET What the node's intelligence records say about an address or a DNS name (country and AS and services and threats); answered from the local store."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/intel/lookup"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/intel/lookup

## GET

What the node's intelligence records say about an address or a DNS name (country and AS and services and threats); answered from the local store

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `q` | query | true |  |

| Status | Meaning |
| --- | --- |
| 200 | What is known |
| 400 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
