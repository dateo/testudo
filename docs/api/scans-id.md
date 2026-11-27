---
type: API Endpoint
title: "/api/v1/scans/{id}"
description: "DELETE Stop a running scan; GET A scan and its hosts: new, changed or the same against the scan before of the same target (or the scan ?against= names), the hosts gone, and the model's host of each address."
resource: "testudo:api/api/v1/scans/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
