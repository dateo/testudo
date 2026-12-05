---
type: Feature
title: "Changes"
description: "Changes: the model's history, pending change sets, and confirm or roll back."
status: draft
tags: [console, system]
resource: "testudo:console/live/changes"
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

# Changes

Changes: the model's history, pending change sets, and confirm or roll back.[^page]

# Why

Every change is recorded with who made it, and any can be reverted.

# How to use it

1. Open Changes; review a change set before applying it.
2. Revert a past change; it applies with the usual confirmation.

# Where

| | |
| --- | --- |
| Navigation | System › Changes (`#/changesets`) |
| Tabs | Change sets, Change history, Audit log |
| Permissions | a signed-in session; what it shows follows the user's permissions |

# Citations

- `nav`: [The console's navigation](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `page`: [The page](https://github.com/dateo/testudo/blob/main/internal/web/assets/config.js)

[^page]: The page
