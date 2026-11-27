---
type: API Endpoint
title: "/api/v1/dns-resolvers/{id}"
description: "DELETE Delete a DNS resolver; GET Read a DNS resolver; PUT Replace a DNS resolver."
resource: "testudo:api/api/v1/dns-resolvers/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/dns-resolvers/{id}

## DELETE

Delete a DNS resolver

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

Read a DNS resolver

| Status | Meaning |
| --- | --- |
| 200 | DNS resolver |
| 404 |  |

## PUT

Replace a DNS resolver

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | DNS resolver |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
