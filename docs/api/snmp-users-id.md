---
type: API Endpoint
title: "/api/v1/snmp-users/{id}"
description: "DELETE Delete a SNMP user; GET Read a SNMP user; PUT Replace a SNMP user."
resource: "testudo:api/api/v1/snmp-users/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/snmp-users/{id}

## DELETE

Delete a SNMP user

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

Read a SNMP user

| Status | Meaning |
| --- | --- |
| 200 | SNMP user |
| 404 |  |

## PUT

Replace a SNMP user

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | SNMP user |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
