---
type: API Endpoint
title: "/api/v1/dhcp-relays/{id}"
description: "DELETE Delete a DHCP relay; GET Read a DHCP relay; PUT Replace a DHCP relay."
resource: "testudo:api/api/v1/dhcp-relays/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/dhcp-relays/{id}

## DELETE

Delete a DHCP relay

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

Read a DHCP relay

| Status | Meaning |
| --- | --- |
| 200 | DHCP relay |
| 404 |  |

## PUT

Replace a DHCP relay

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | DHCP relay |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
