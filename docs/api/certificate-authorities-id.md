---
type: API Endpoint
title: "/api/v1/certificate-authorities/{id}"
description: "DELETE Delete a Certificate authority; GET Read a Certificate authority; PUT Replace a Certificate authority."
resource: "testudo:api/api/v1/certificate-authorities/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/certificate-authorities/{id}

## DELETE

Delete a Certificate authority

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

Read a Certificate authority

| Status | Meaning |
| --- | --- |
| 200 | Certificate authority |
| 404 |  |

## PUT

Replace a Certificate authority

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Certificate authority |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
