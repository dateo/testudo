---
type: Feature
title: "Compare sites"
description: "All sites side by side: their health grade, members, tunnels and what needs attention."
status: draft
tags: [console, overview]
resource: "testudo:console/live/sites"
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

# Compare sites

All sites side by side: their health grade, members, tunnels and what needs attention.[^page]

# Why

With several sites, a problem at one should stand out against the others.

# How to use it

1. Open Compare sites.
2. Open a site to see its members and its fabric paths.

# Where

| | |
| --- | --- |
| Navigation | **Compare sites**, under **Overview** at the top of the sidebar, shown with two sites or more (`#/live/sites`) |
| Permissions | a signed-in session; what it shows follows the user's permissions |

# Limits and details

A single node shows one site.

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/overview-page.js)

[^page]: The page
