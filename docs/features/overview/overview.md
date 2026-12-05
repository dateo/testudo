---
type: Feature
title: "Overview"
description: "The first page: what needs you now, the network's health grade, throughput, what was blocked and the sites, over a time range."
status: draft
tags: [console, overview]
resource: "testudo:console/live/dashboard"
sources:
  - id: nav
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/overview-page.js"
    title: "The page"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# Overview

The first page: what needs you now, the network's health grade, throughput, what was blocked and the sites, over a time range.[^page]

# Why

An administrator should see in one glance whether anything needs them, before opening any list.

# How to use it

1. Open Overview; pick 1 h, 24 h, 7 days or a custom range.
2. Follow "Needs you": each item links to where it is handled.
3. Changes in the range are counted at the top and open in Changes.

# Where

| | |
| --- | --- |
| Navigation | **Overview**, the first entry of the sidebar (`#/live/dashboard`) |
| Permissions | a signed-in session; what it shows follows the user's permissions |

# Limits and details

Every panel says what it shows or why it cannot (no data yet, no permission).

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/overview-page.js)

[^page]: The page
