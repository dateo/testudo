---
type: API Endpoint
title: "/api/v1/events"
description: "GET Server-sent events: 'change' per committed record, 'apply' per apply outcome."
resource: "testudo:api/api/v1/events"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/events

## GET

Server-sent events: 'change' per committed record, 'apply' per apply outcome

| Status | Meaning |
| --- | --- |
| 200 | Event stream |
