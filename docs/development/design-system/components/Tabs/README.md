---
type: Design Rule
title: "Tabs and SegmentedControl"
description: "Tabs switch between pages of one entry (Firewall rules · Zones · Policy sets)."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Tabs and SegmentedControl

**Tabs** switch between pages of one entry (Firewall rules · Zones · Policy sets). A row under the page title on a hairline (`border`); the active tab in `fg`, weight 600, with a 2 px `brand` underline; the others `fg-muted`. Each tab has its own address, so Back and a reload keep it. Built as the console's `cfg-bar`.

**SegmentedControl** switches views of the same data (By zone pair · In order · Zone matrix; 15 min · 1 h · 24 h · 7 days). Joined buttons in one `border-strong` frame, `control-h` tall; the chosen one on `brand-soft` in `brand`, `aria-pressed="true"`. Built as `.rule-views` and `.range-pick`.

Tabs change what you look at; a SegmentedControl changes how you look at it.
