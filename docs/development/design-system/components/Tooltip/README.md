---
type: Design Rule
title: "Tooltip and HoverCard"
description: "Tooltip: a few words on what an icon-only control does, from its aria-label; never the only place information lives."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Tooltip and HoverCard

**Tooltip**: a few words on what an icon-only control does, from its `aria-label`; never the only place information lives.

**HoverCard**: the details of an ObjectPill or a chart point on hover and on focus: `pop` surface, `caption` type, the name first, then the values. On charts it shows the time under the cursor and every shown line's value, and the change near it (console `chart.js`, `.chart-tip`). It opens after a short delay, follows the keyboard focus as well as the pointer, and never covers what it describes.
