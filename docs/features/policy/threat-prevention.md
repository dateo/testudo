---
type: Feature
title: "Threat prevention"
description: "The IPS (Suricata) with its rule sources and policies, application rules, and early drop (XDP) of listed sources."
status: draft
tags: [console, policy]
resource: "testudo:console/live/ips"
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

# Threat prevention

The IPS (Suricata) with its rule sources and policies, application rules, and early drop (XDP) of listed sources.[^page]

# Why

Known attacks and hostile sources should be stopped before they reach a server, and recognised applications should be rule material.

# How to use it

1. Open Threat prevention; choose which zones are inspected and the rule sources.
2. Add early-drop filters for threat lists on the uplinks.
3. Or use the wizard Threat protection.

# Where

| | |
| --- | --- |
| Navigation | Policy › Threat prevention (`#/live/ov-threat`) |
| Tabs | Overview, IPS policy, Signature sources, Applications, Early drop |
| Kinds of the model | [ips_policy](../../model/ips_policy.md), [ips_rule_source](../../model/ips_rule_source.md), [app_rule](../../model/app_rule.md), [xdp_filter](../../model/xdp_filter.md) |
| Permissions | [`firewall.app_rule`](../../permissions/firewall.app_rule.md), [`firewall.ips_policy`](../../permissions/firewall.ips_policy.md), [`firewall.ips_rule_source`](../../permissions/firewall.ips_rule_source.md), [`firewall.xdp_filter`](../../permissions/firewall.xdp_filter.md) |
| Wizards | [Threat protection](../wizards/threat-protection.md) |

# Limits and details

Inspection costs throughput; the Overview shows alerts and what was dropped early. Early drops are counted per list too, and each list's page under [External data](../objects/dynamic-lists.md) shows them.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
