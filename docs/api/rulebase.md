---
type: API Endpoint
title: "/api/v1/rulebase"
description: "GET Every rule that decides traffic on this node, in the order the kernel evaluates it: the firewall defaults, the filter rules and what other objects add, each with its owner, its place around the filter rules and, when the kernel holds exactly this table, its counter."
tags: [api, rest]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:api/api/v1/rulebase"
sources:
  - id: openapi
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# /api/v1/rulebase

## GET

Every rule that decides traffic on this node, in the order the kernel evaluates it: the firewall defaults, the filter rules and what other objects add, each with its owner, its place around the filter rules and, when the kernel holds exactly this table, its counter

| Status | Meaning |
| --- | --- |
| 200 | Rule base |

# Citations

- `openapi`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
