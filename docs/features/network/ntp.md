---
type: Feature
title: "NTP"
description: "NTP: the time service (chrony) on the interfaces."
status: draft
tags: [console, network]
resource: "testudo:console/live/ntp"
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

# NTP

NTP: the time service (chrony) on the interfaces.[^page]

# Why

Clients and the firewall itself keep the same time, which logs and certificates depend on.

# How to use it

1. Enable the NTP service on the interfaces and name its sources.

# Where

| | |
| --- | --- |
| Navigation | Network › NTP (`#/ntp-overview`) |
| Tabs | Overview, Service |
| Kinds of the model | [ntp_service](../../model/ntp_service.md) |
| Permissions | [`services.ntp_service`](../../permissions/services.ntp_service.md) |

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
