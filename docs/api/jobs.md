---
type: API Endpoint
title: "/api/v1/jobs"
description: "GET The node's long tasks the caller may see (their own, and those of areas they read), newest first; ?kind=, ?state=, ?mine=1, ?since=24h."
resource: "testudo:api/api/v1/jobs"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/jobs

## GET

The node's long tasks the caller may see (their own, and those of areas they read), newest first; ?kind=, ?state=, ?mine=1, ?since=24h

| Status | Meaning |
| --- | --- |
| 200 | Jobs |
