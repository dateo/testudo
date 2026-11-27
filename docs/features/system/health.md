---
type: Feature
title: "Health"
description: "Health: every subsystem's state, with why it failed and what to do."
status: draft
tags: [console, system]
resource: "testudo:console/live/health"
sources:
  - id: nav
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/index.html"
    title: "The console's navigation"
  - id: page
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/web/assets/app.js"
    title: "The page"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Health

Health: every subsystem's state, with why it failed and what to do.[^page]

# Why

A failing daemon or check should be visible with its cause.

# How to use it

1. Open Health; a failed subsystem names its error and a hint.

# Where

| | |
| --- | --- |
| Navigation | System › Health (`#/live/health`) |
| Tabs | Overview, Subsystems |
| Permissions | a signed-in session; what it shows follows the user's permissions |

# Limits and details

The model consistency checks count here too.

[^page]: The page
