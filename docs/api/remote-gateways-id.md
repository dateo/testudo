---
type: API Endpoint
title: "/api/v1/remote-gateways/{id}"
description: "DELETE Delete a Remote gateway; GET Read a Remote gateway; PUT Replace a Remote gateway."
tags: [api, rest]
status: stable
timestamp: "2026-12-12T14:53:40Z"
resource: "testudo:api/api/v1/remote-gateways/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-12T14:53:40Z }
---

# /api/v1/remote-gateways/{id}

## DELETE

Delete a Remote gateway

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 204 | Deleted |
| 404 |  |
| 409 |  |
| 428 |  |

## GET

Read a Remote gateway

| Status | Meaning |
| --- | --- |
| 200 | Remote gateway |
| 404 |  |

## PUT

Replace a Remote gateway

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Remote gateway |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
