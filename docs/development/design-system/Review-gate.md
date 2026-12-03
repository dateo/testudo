---
type: Design Rule
title: "Review gate"
description: "A screen, component or page is done when every line below holds."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Review gate

A screen, component or page is done when every line below holds. Reviews quote the line that fails.

**Order of review** (most critical first, after UI/UX Pro Max): 1 accessibility, 2 pointer and touch, 3 performance, 4 style consistency, 5 layout and responsive, 6 type and colour, 7 motion, 8 forms and feedback, 9 navigation and state, 10 charts and data. A finding in a higher group blocks; lower groups can ship with a recorded follow-up.

**Automated**
- Vercel `web-design-guidelines` run on every changed file; every `file:line` finding fixed or recorded as not applicable with a reason (see Interface rules).
- Vocabulary and Taste lint clean; token lint (no raw values) clean; Playwright keyboard walk and screenshots in light and dark.

**System**
- Components follow Component architecture: no third boolean option, regions as compound parts, state only through stores.
- Only tokens: no raw colours, radii, shadows, font sizes or durations outside `tokens.css`.
- Built from the guide's components (AppShell, DataTable, SideSheet, ObjectPicker, OverviewGrid, KpiTile, ChartPanel, StatusBadge, ObjectPill, FormField, Button, EmptyState, Feedback). Anything new is added here first.
- Every reference field uses the ObjectPicker; every reference is shown as an ObjectPill.

**Laws of UX** (see UX laws)
- One primary action per region (Von Restorff); at most seven choices per menu group (Miller); progressive disclosure for rare fields (Hick).
- Response under 400 ms for navigation, filtering, opening and saving drafts (Doherty); no spinner before 300 ms; stale data stays visible.
- Familiar interactions work: right-click, double-click, Delete, Ctrl+C, Ctrl+K, Esc (Jakob).
- Inputs accept every common notation; output is canonical (Postel).
- Every task ends with a clear result and a link to it (Peak-End).

**Content**
- Vocabulary clean: no kernel terms outside Diagnostics.
- Taste clean: no banned words, no invented specifics, no em dashes, exclamation marks or emoji.
- Every empty state, error and loading state from the catalogue, with a next action.

**Visual**
- Targets: 24px minimum with a fine pointer, 44px with a coarse pointer.
- Typography details: `…`, curly quotes, non-breaking spaces before units, tabular figures, balanced headings.
- Overview rows filled to 12 columns, equal heights, four KPI tiles.
- Equal left and right edges; nothing overflows at 1440, 1100, 900 and 390 wide.
- Light and dark both checked; text 4.5:1, controls and icons 3:1; colour never the only signal.

**Motion**
- Hover and press on every clickable element; nothing moves on scroll; reduced motion respected.

**Brand**
- Logos only from the Logos and dateo groups, with clear space and minimum sizes kept; "by dateo" only where the Logo rules allow.

**Proof**
- Screenshots of the changed screens in light and dark attached to the change; Playwright keyboard walk passes.
