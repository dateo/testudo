---
type: API Endpoint
title: "/api/v1/intel/lookup"
description: "GET What the node's intelligence records say about an address or a DNS name (country and AS and services and threats); answered from the local store."
resource: "testudo:api/api/v1/intel/lookup"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/intel/lookup

## GET

What the node's intelligence records say about an address or a DNS name (country and AS and services and threats); answered from the local store

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `q` | query | true |  |

| Status | Meaning |
| --- | --- |
| 200 | What is known |
| 400 |  |
