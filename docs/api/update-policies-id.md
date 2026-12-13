---
type: API Endpoint
title: "/api/v1/update-policies/{id}"
description: "DELETE Delete a Update policy; GET Read a Update policy; PUT Replace a Update policy."
tags: [api, rest]
status: stable
timestamp: "2026-12-12T17:36:45Z"
resource: "testudo:api/api/v1/update-policies/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-12T17:36:45Z }
---

# /api/v1/update-policies/{id}

## DELETE

Delete a Update policy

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

Read a Update policy

| Status | Meaning |
| --- | --- |
| 200 | Update policy |
| 404 |  |

## PUT

Replace a Update policy

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Update policy |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
