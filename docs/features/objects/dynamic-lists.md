---
type: Feature
title: "Dynamic lists"
description: "Dynamic lists: aliases, GeoIP regions and intelligence sources (threat lists, cloud ranges) that rules match against."
status: draft
tags: [console, objects]
resource: "testudo:console/live/intel"
sources:
  - id: nav
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/config.js"
    title: "The page"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Dynamic lists

Dynamic lists: aliases, GeoIP regions and intelligence sources (threat lists, cloud ranges) that rules match against.[^page]

# Why

Lists that change (a provider's ranges, a threat feed) should change rules without editing them.

# How to use it

1. Create an alias (hosts, networks, ports, URL tables) or a region.
2. Add an intelligence source; it is fetched, checked and replicated to every member.

# Where

| | |
| --- | --- |
| Navigation | Objects › Dynamic lists (`#/live/intel`) |
| Tabs | Overview |
| Kinds of the model | [alias](../../model/alias.md), [geo_region](../../model/geo_region.md), [intel_source](../../model/intel_source.md) |
| Permissions | [`firewall.alias`](../../permissions/firewall.alias.md), [`firewall.geo_region`](../../permissions/firewall.geo_region.md), [`firewall.intel_source`](../../permissions/firewall.intel_source.md) |

# Limits and details

See also threat intelligence import and export.

[^page]: The page
