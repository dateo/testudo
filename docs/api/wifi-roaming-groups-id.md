---
type: API Endpoint
title: "/api/v1/wifi-roaming-groups/{id}"
description: "DELETE Delete a Wi-Fi roaming group; GET Read a Wi-Fi roaming group; PUT Replace a Wi-Fi roaming group."
tags: [api, rest]
status: stable
timestamp: "2026-12-05T20:25:02Z"
resource: "testudo:api/api/v1/wifi-roaming-groups/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T20:25:02Z }
---

# /api/v1/wifi-roaming-groups/{id}

## DELETE

Delete a Wi-Fi roaming group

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

Read a Wi-Fi roaming group

| Status | Meaning |
| --- | --- |
| 200 | Wi-Fi roaming group |
| 404 |  |

## PUT

Replace a Wi-Fi roaming group

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Wi-Fi roaming group |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
