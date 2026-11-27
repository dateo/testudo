---
type: API Endpoint
title: "/api/v1/changesets/{id}"
description: "DELETE Discard a change set; GET A change set with the diff it would produce now."
resource: "testudo:api/api/v1/changesets/{id}"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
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
