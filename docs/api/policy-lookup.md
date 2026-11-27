---
type: API Endpoint
title: "/api/v1/policy-lookup"
description: "GET Which filter rule a new connection meets first, from the model, with the rules before it that may match and a destination NAT it meets."
resource: "testudo:api/api/v1/policy-lookup"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/policy-lookup

## GET

Which filter rule a new connection meets first, from the model, with the rules before it that may match and a destination NAT it meets

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `src` | query | true |  |
| `dst` | query | true |  |
| `port` | query | false |  |
| `proto` | query | false |  |
| `direction` | query | false |  |
| `src_zone` | query | false |  |
| `dst_zone` | query | false |  |

| Status | Meaning |
| --- | --- |
| 200 | The answer |
| 400 |  |
