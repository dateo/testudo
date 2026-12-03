---
type: Design Rule
title: "DataTable"
description: "The one table for every list in the console: objects, rules, sessions, logs, leases, scan results."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# DataTable

The one table for every list in the console: objects, rules, sessions, logs, leases, scan results.

- **Toolbar** in fixed order: search (free text and `field:value`), filter chips, "Add filter", spacer, Columns, Export, primary "New …" split button. When rows are selected the bulk bar appears under it: "Edit together", "Set purpose", "Disable", "Delete".
- **Rows are links** (`a.name`), keyboard navigable (↑ ↓, Enter opens the side sheet, Space selects), with a row menu at the end and the same menu on right-click. Double-click opens, Delete key asks to delete, Ctrl+C copies selected rows as text. Windows admins expect all of these.
- **Cells**: references are `ObjectPill`s (max three, then "+N"); numbers right-aligned with tabular numerals and units; IPs, ports, MACs in `data` mono with copy on click; relative times with the absolute time on hover; verdicts with `verdict-*`.
- **Firewall rules** add: sections per zone pair (collapsible), sequence number, the Default rules as `default` rows marked with a badge, disabled rows dimmed (`off`), hits and last hit for every rule, "never" highlighted for review.
- Header: `bg-subtle`, sticky; row height `row-h` (40px) or `row-h-compact` (32px) via the density switch.
- Footer: count ("148 rules · 5 shown by filter"), last update, Pause for live tables. Live rows update in place, never re-render the body.
- Filters, sort, columns and the open row live in the URL and the user's preferences.
