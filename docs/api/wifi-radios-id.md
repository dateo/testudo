---
type: API Endpoint
title: "/api/v1/wifi-radios/{id}"
description: "DELETE Delete a Wi-Fi radio; GET Read a Wi-Fi radio; PUT Replace a Wi-Fi radio."
tags: [api, rest]
status: stable
timestamp: "2026-12-04T14:44:46Z"
resource: "testudo:api/api/v1/wifi-radios/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-04T14:44:46Z }
---

# /api/v1/wifi-radios/{id}

## DELETE

Delete a Wi-Fi radio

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

Read a Wi-Fi radio

| Status | Meaning |
| --- | --- |
| 200 | Wi-Fi radio |
| 404 |  |

## PUT

Replace a Wi-Fi radio

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Wi-Fi radio |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
