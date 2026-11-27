---
type: API Endpoint
title: "/api/v1/lb-services/{id}"
description: "DELETE Delete a Load balancer service; GET Read a Load balancer service; PUT Replace a Load balancer service."
resource: "testudo:api/api/v1/lb-services/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/lb-services/{id}

## DELETE

Delete a Load balancer service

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

Read a Load balancer service

| Status | Meaning |
| --- | --- |
| 200 | Load balancer service |
| 404 |  |

## PUT

Replace a Load balancer service

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Load balancer service |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
