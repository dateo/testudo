---
type: API Endpoint
title: "/api/v1/dhcpv6-clients/{id}"
description: "DELETE Delete a DHCPv6 client; GET Read a DHCPv6 client; PUT Replace a DHCPv6 client."
resource: "testudo:api/api/v1/dhcpv6-clients/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/dhcpv6-clients/{id}

## DELETE

Delete a DHCPv6 client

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

Read a DHCPv6 client

| Status | Meaning |
| --- | --- |
| 200 | DHCPv6 client |
| 404 |  |

## PUT

Replace a DHCPv6 client

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | DHCPv6 client |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
