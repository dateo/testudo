---
type: API Endpoint
title: "/api/v1/cluster-nodes/{id}"
description: "DELETE Delete a Cluster node; GET Read a Cluster node; PUT Replace a Cluster node."
resource: "testudo:api/api/v1/cluster-nodes/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/cluster-nodes/{id}

## DELETE

Delete a Cluster node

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

Read a Cluster node

| Status | Meaning |
| --- | --- |
| 200 | Cluster node |
| 404 |  |

## PUT

Replace a Cluster node

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `` |  | false |  |
| `` |  | false |  |

| Status | Meaning |
| --- | --- |
| 200 | Cluster node |
| 404 |  |
| 409 |  |
| 422 |  |
| 428 |  |
