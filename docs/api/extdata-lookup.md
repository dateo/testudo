---
type: API Endpoint
title: "/api/v1/extdata/lookup"
description: "GET What the external data says of an address, a network, a domain or an AS (AS3320): the matched range and its size, country and AS with the source and update time of each, the network kind and why, services, every threat list checked (listed or not), an AS's totals, and the attribution of every source shown; answered from the node's stores only."
resource: "testudo:api/api/v1/extdata/lookup"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T07:04:29Z }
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
