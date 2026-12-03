---
type: API Endpoint
title: "/api/v1/changesets/{id}"
description: "DELETE Discard a change set; GET A change set with the diff it would produce now."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/changesets/{id}"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/changesets/{id}

## DELETE

Discard a change set

| Status | Meaning |
| --- | --- |
| 204 | Discarded |
| 404 |  |

## GET

A change set with the diff it would produce now

| Status | Meaning |
| --- | --- |
| 200 | Change set |
| 404 |  |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
