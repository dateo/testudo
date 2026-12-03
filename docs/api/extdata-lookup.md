---
type: API Endpoint
title: "/api/v1/extdata/lookup"
description: "GET What the external data says of an address, a network, a domain or an AS (AS3320): the matched range and its size, country and AS with the source and update time of each, the network kind and why, services, every threat list checked (listed or not), an AS's totals, and the attribution of every source shown; answered from the node's stores only."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/extdata/lookup"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/extdata/lookup

## GET

What the external data says of an address, a network, a domain or an AS (AS3320): the matched range and its size, country and AS with the source and update time of each, the network kind and why, services, every threat list checked (listed or not), an AS's totals, and the attribution of every source shown; answered from the node's stores only

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `q` | query | true |  |

| Status | Meaning |
| --- | --- |
| 200 | The answer |
| 400 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
