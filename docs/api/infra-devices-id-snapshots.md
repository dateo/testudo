---
type: API Endpoint
title: "/api/v1/infra-devices/{id}/snapshots"
description: "GET When the device's configuration snapshots were taken (on every change and daily, kept 90 days), oldest first."
resource: "testudo:api/api/v1/infra-devices/{id}/snapshots"
sources:
  - id: openapi
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T05:46:56Z }
---

# /api/v1/infra-devices/{id}/snapshots

## GET

When the device's configuration snapshots were taken (on every change and daily, kept 90 days), oldest first

| Status | Meaning |
| --- | --- |
| 200 | Data |
| 400 |  |
| 404 |  |
