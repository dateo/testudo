---
type: API Endpoint
title: "/api/v1/ips-rule-sources/{id}"
description: "DELETE Delete a IPS rule source; GET Read a IPS rule source; PUT Replace a IPS rule source."
resource: "testudo:api/api/v1/ips-rule-sources/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/ips-rule-sources/{id}

## DELETE

Delete a IPS rule source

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

Read a IPS rule source

| Status | Meaning |
| --- | --- |
| 200 | IPS rule source |
| 404 |  |

## PUT

Replace a IPS rule source

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | IPS rule source |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
