---
type: Feature
title: "Settings"
description: "Settings: node settings (thresholds, flow export, integrations) by scope, log export, the SNMP agent, assistant models, name resolution and time, default data and this node's own switch."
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
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Settings

Settings: what tunes Testudo rather than what it enforces. Thresholds, flow export and integrations are `node_settings` objects of the model; log export, the SNMP agent and the assistant's models are objects too.[^page]

# Why

Defaults that fit most networks, changed globally, per site or per node.

# How to use it

1. Open **System › Settings › Node settings**; open the object that applies or click **Create node settings**.
2. Pick its **Scope**: global, one site or one node. A node uses its own node settings if there are any, else its site's, else the global ones. An empty field takes the built-in default.
3. Apply; a change to node settings waits for the 60-second confirmation.
4. **Integrations** shows one card per integration with its state; **Integrations status** shows whether exports and connections deliver; **This node** holds the switch for kernel writes and **My account**.

Step by step: [Settings and integrations](../../user/settings-and-integrations.md).

# Where

| | |
| --- | --- |
| Navigation | System › Settings (`#/live/settings`) |
| Tabs | Node settings, Log export, SNMP, SNMP users, Assistant models, Integrations, Name resolution & time, Data & first run, Integrations status, This node |
| Kinds of the model | [node_settings](../../model/node_settings.md), [log_export](../../model/log_export.md), [snmp_agent](../../model/snmp_agent.md), [snmp_user](../../model/snmp_user.md), [ai_endpoint](../../model/ai_endpoint.md) |
| Permissions | [`logging.log_export`](../../permissions/logging.log_export.md), [`services.snmp_agent`](../../permissions/services.snmp_agent.md), [`services.snmp_user`](../../permissions/services.snmp_user.md), [`settings.ai_endpoint`](../../permissions/settings.ai_endpoint.md), [`settings.node_settings`](../../permissions/settings.node_settings.md) |

# Limits and details

Only the switch for kernel writes is the node's own.

The MaxMind fields of the node settings are read-only: an enabled MaxMind integration became `mmdb` intelligence sources on the first start of this build. The **Integrations** card for MaxMind links to External data (`#/data`).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
