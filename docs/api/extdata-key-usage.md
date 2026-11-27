---
type: API Endpoint
title: "/api/v1/extdata/{key}/usage"
description: "GET The objects of the model that use a data object: intel aliases' selectors, rule locations, regions, DNS filtering and IPS categories, and for a source whatever uses its category; derived, never stored."
resource: "testudo:api/api/v1/extdata/{key}/usage"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T07:11:35Z }
---

# /api/v1/extdata/{key}/usage

## GET

The objects of the model that use a data object: intel aliases' selectors, rule locations, regions, DNS filtering and IPS categories, and for a source whatever uses its category; derived, never stored

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `key` | path | true |  |

| Status | Meaning |
| --- | --- |
| 200 | Used by |
| 400 |  |
| 404 |  |
