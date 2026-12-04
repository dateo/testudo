---
type: Feature
title: "Settings"
description: "Settings: thresholds, retention, integrations and this node's own settings."
status: draft
tags: [console, system]
resource: "testudo:console/live/settings"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Settings

Settings: thresholds, retention, integrations and this node's own settings.[^page]

# Why

Defaults that fit most networks, changed globally, per site or per node.

# How to use it

1. Edit the settings; the narrowest scope applies.

# Where

| | |
| --- | --- |
| Navigation | System › Settings (`#/live/settings`) |
| Tabs | Integrations status, This node |
| Kinds of the model | [node_settings](../../model/node_settings.md), [log_export](../../model/log_export.md), [snmp_agent](../../model/snmp_agent.md), [snmp_user](../../model/snmp_user.md) |
| Permissions | [`logging.log_export`](../../permissions/logging.log_export.md), [`services.snmp_agent`](../../permissions/services.snmp_agent.md), [`services.snmp_user`](../../permissions/services.snmp_user.md), [`settings.node_settings`](../../permissions/settings.node_settings.md) |

# Limits and details

Only the switch for kernel writes is the node's own.

The MaxMind fields of the node settings are read-only: an enabled MaxMind integration became `mmdb` intelligence sources on the first start of this build. The Integrations card for MaxMind links to External data (`#/data`).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
