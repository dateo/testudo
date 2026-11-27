---
type: API Endpoint
title: "/api/v1/rollout-policies/{id}"
description: "DELETE Delete a Rollout policy; GET Read a Rollout policy; PUT Replace a Rollout policy."
resource: "testudo:api/api/v1/rollout-policies/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/rollout-policies/{id}

## DELETE

Delete a Rollout policy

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

Read a Rollout policy

| Status | Meaning |
| --- | --- |
| 200 | Rollout policy |
| 404 |  |

## PUT

Replace a Rollout policy

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Rollout policy |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
