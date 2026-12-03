---
type: API Endpoint
title: "/api/v1/dhcpv6-clients/{id}"
description: "DELETE Delete a DHCPv6 client; GET Read a DHCPv6 client; PUT Replace a DHCPv6 client."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/dhcpv6-clients/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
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

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
