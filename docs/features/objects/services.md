---
type: Feature
title: "Services & groups"
description: "Services and service groups: protocols and ports, optionally bound to the hosts that run them."
status: draft
tags: [console, objects]
resource: "testudo:console/live/svccat"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Services & groups

Services and service groups: protocols and ports, optionally bound to the hosts that run them.[^page]

# Why

Rules name "HTTPS" rather than 443/tcp, and a service bound to hosts is one application on those servers.

# How to use it

1. Create a service with its ports, or pick one of the catalogue.
2. Bind it to hosts to describe what runs where.

# Where

| | |
| --- | --- |
| Navigation | Objects › Services & groups (`#/live/ov-services`) |
| Tabs | Overview, Services, Service groups, Built-in services |
| Kinds of the model | [service](../../model/service.md), [service_group](../../model/service_group.md) |
| Permissions | [`objects.service`](../../permissions/objects.service.md), [`objects.service_group`](../../permissions/objects.service_group.md) |

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
