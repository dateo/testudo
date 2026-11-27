---
type: API Endpoint
title: "/api/v1/firewall-policies/{id}"
description: "DELETE Delete a Firewall policy; GET Read a Firewall policy; PUT Replace a Firewall policy."
resource: "testudo:api/api/v1/firewall-policies/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/firewall-policies/{id}

## DELETE

Delete a Firewall policy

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

Read a Firewall policy

| Status | Meaning |
| --- | --- |
| 200 | Firewall policy |
| 404 |  |

## PUT

Replace a Firewall policy

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Firewall policy |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
