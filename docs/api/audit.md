---
type: API Endpoint
title: "/api/v1/audit"
description: "GET The newest audit rows: logins, configuration changes, applies, rollbacks and privileged operations. Query: limit, op (prefix)."
resource: "testudo:api/api/v1/audit"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/audit

## GET

The newest audit rows: logins, configuration changes, applies, rollbacks and privileged operations. Query: limit, op (prefix)

| Status | Meaning |
| --- | --- |
| 200 | Rows |
