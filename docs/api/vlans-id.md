---
type: API Endpoint
title: "/api/v1/vlans/{id}"
description: "DELETE Delete a VLAN; GET Read a VLAN; PUT Replace a VLAN."
resource: "testudo:api/api/v1/vlans/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/vlans/{id}

## DELETE

Delete a VLAN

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

Read a VLAN

| Status | Meaning |
| --- | --- |
| 200 | VLAN |
| 404 |  |

## PUT

Replace a VLAN

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | VLAN |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
