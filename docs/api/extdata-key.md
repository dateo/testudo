---
type: API Endpoint
title: "/api/v1/extdata/{key}"
description: "GET One data object by its key: source:\u003cid\u003e, list:\u003cid\u003e, ips:\u003cid\u003e, region:\u003cid\u003e, country:DE, as:3320 or category:c2."
resource: "testudo:api/api/v1/extdata/{key}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T06:47:56Z }
---

# /api/v1/extdata/{key}

## GET

One data object by its key: source:<id>, list:<id>, ips:<id>, region:<id>, country:DE, as:3320 or category:c2

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | The entry |
| 400 |  |
| 404 |  |
