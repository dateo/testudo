---
type: API Endpoint
title: "/api/v1/changesets"
description: "GET List change sets; POST Create an empty change set."
resource: "testudo:api/api/v1/changesets"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/changesets

## GET

List change sets

| Status | Meaning |
| --- | --- |
| 200 | Change sets |

## POST

Create an empty change set

| Status | Meaning |
| --- | --- |
| 201 | Change set |
