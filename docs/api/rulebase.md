---
type: API Endpoint
title: "/api/v1/rulebase"
description: "GET Every rule that decides traffic on this node, in the order the kernel evaluates it: the firewall defaults, the filter rules and what other objects add, each with its owner, its place around the filter rules and, when the kernel holds exactly this table, its counter."
resource: "testudo:api/api/v1/rulebase"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/rulebase

## GET

Every rule that decides traffic on this node, in the order the kernel evaluates it: the firewall defaults, the filter rules and what other objects add, each with its owner, its place around the filter rules and, when the kernel holds exactly this table, its counter

| Status | Meaning |
| --- | --- |
| 200 | Rule base |
