---
type: API Endpoint
title: "/api/v1/wifi-networks/{id}"
description: "DELETE Delete a Wi-Fi network; GET Read a Wi-Fi network; PUT Replace a Wi-Fi network."
tags: [api, rest]
status: stable
timestamp: "2026-12-04T14:44:46Z"
resource: "testudo:api/api/v1/wifi-networks/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-04T14:44:46Z }
---

# /api/v1/wifi-networks/{id}

## DELETE

Delete a Wi-Fi network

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

Read a Wi-Fi network

| Status | Meaning |
| --- | --- |
| 200 | Wi-Fi network |
| 404 |  |

## PUT

Replace a Wi-Fi network

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Wi-Fi network |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
