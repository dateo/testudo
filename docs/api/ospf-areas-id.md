---
type: API Endpoint
title: "/api/v1/ospf-areas/{id}"
description: "DELETE Delete a OSPF area; GET Read a OSPF area; PUT Replace a OSPF area."
resource: "testudo:api/api/v1/ospf-areas/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/ospf-areas/{id}

## DELETE

Delete a OSPF area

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

Read a OSPF area

| Status | Meaning |
| --- | --- |
| 200 | OSPF area |
| 404 |  |

## PUT

Replace a OSPF area

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | OSPF area |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
