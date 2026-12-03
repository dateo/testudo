---
type: Design Rule
title: "CommandPalette"
description: "Ctrl K (Cmd K) from anywhere: one field that finds pages, objects, addresses and actions."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# CommandPalette

`Ctrl K` (`Cmd K`) from anywhere: one field that finds pages, objects, addresses and actions.

- **Anatomy**: a centred `pop` with the field on top, results grouped (Pages, then one group per object kind, then Actions), each row with its kind icon, name, identifying value and where it leads; a footer with the keys.
- **Behaviour**: pages filter as you type; objects come from `GET /api/v1/search` after a short pause, with "Searching…" meanwhile, never "Nothing matches" before the answer. An address finds the objects that contain it. ↑/↓ move, Enter opens, Esc closes. Built in the console's `shell.js`.
