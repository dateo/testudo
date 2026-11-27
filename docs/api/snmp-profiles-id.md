---
type: API Endpoint
title: "/api/v1/snmp-profiles/{id}"
description: "DELETE Delete a SNMP profile; GET Read a SNMP profile; PUT Replace a SNMP profile."
resource: "testudo:api/api/v1/snmp-profiles/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/snmp-profiles/{id}

## DELETE

Delete a SNMP profile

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

Read a SNMP profile

| Status | Meaning |
| --- | --- |
| 200 | SNMP profile |
| 404 |  |

## PUT

Replace a SNMP profile

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | SNMP profile |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
