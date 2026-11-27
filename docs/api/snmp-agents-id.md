---
type: API Endpoint
title: "/api/v1/snmp-agents/{id}"
description: "DELETE Delete a SNMP agent; GET Read a SNMP agent; PUT Replace a SNMP agent."
resource: "testudo:api/api/v1/snmp-agents/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/snmp-agents/{id}

## DELETE

Delete a SNMP agent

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

Read a SNMP agent

| Status | Meaning |
| --- | --- |
| 200 | SNMP agent |
| 404 |  |

## PUT

Replace a SNMP agent

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | SNMP agent |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
