---
type: API Endpoint
title: "/api/v1/scans/{id}"
description: "DELETE Stop a running scan; GET A scan and its hosts: new, changed or the same against the scan before of the same target (or the scan ?against= names), the hosts gone, and the model's host of each address."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/scans/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/scans/{id}

## DELETE

Stop a running scan

| Status | Meaning |
| --- | --- |
| 204 | Stopped |
| 404 |  |
| 409 | The scan is not running. |

## GET

A scan and its hosts: new, changed or the same against the scan before of the same target (or the scan ?against= names), the hosts gone, and the model's host of each address

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `against` | query | false | A finished scan to compare with instead of the scan before |

| Status | Meaning |
| --- | --- |
| 200 | Result |
| 404 |  |
| 422 | The scan named by against is this scan or has not finished. |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
