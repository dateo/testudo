---
type: API Endpoint
title: "/api/v1/intel-sources/{id}"
description: "DELETE Delete a Intelligence source; GET Read a Intelligence source; PUT Replace a Intelligence source."
resource: "testudo:api/api/v1/intel-sources/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/intel-sources/{id}

## DELETE

Delete a Intelligence source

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

Read a Intelligence source

| Status | Meaning |
| --- | --- |
| 200 | Intelligence source |
| 404 |  |

## PUT

Replace a Intelligence source

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Intelligence source |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
