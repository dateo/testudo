---
type: API Endpoint
title: "/api/v1/dhcp-scopes/{id}"
description: "DELETE Delete a DHCP scope; GET Read a DHCP scope; PUT Replace a DHCP scope."
resource: "testudo:api/api/v1/dhcp-scopes/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/dhcp-scopes/{id}

## DELETE

Delete a DHCP scope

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

Read a DHCP scope

| Status | Meaning |
| --- | --- |
| 200 | DHCP scope |
| 404 |  |

## PUT

Replace a DHCP scope

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | DHCP scope |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
