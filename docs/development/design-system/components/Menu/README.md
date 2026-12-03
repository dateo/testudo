---
type: Design Rule
title: "Menu"
description: "The overflow menu of a row, a SideSheet or a split button: a short list of actions on one thing."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Menu

The overflow menu of a row, a SideSheet or a split button: a short list of actions on one thing.

- **Anatomy**: `pop` surface, one item per action, its label and, on the right in `caption`, its key or a hint; destructive items last, in `danger`. An item that cannot run now stays visible, disabled, and says why.
- **Opens from**: the row kebab (`ellipsis`), right-click on a row, the SideSheet's More button, the chevron of a split button.
- **Behaviour**: ↑/↓ move, Enter runs, Esc closes and returns focus to the opener; it never holds a form. Built as `popup()` in the console's `table.js`.
