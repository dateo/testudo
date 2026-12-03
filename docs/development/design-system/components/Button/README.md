---
type: Design Rule
title: "Button"
description: "Buttons start actions; their label is a verb plus an object, in sentence case."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Button

Buttons start actions; their label is a verb plus an object, in sentence case.

- One `btn-primary` per view region (page header, side sheet footer, dialog). Everything else is the default button or `btn-ghost`.
- Label = verb + object: "Create rule", "Add source", "Export". Never "OK", "Submit", "Apply changes now", never a sentence.
- Icons from Lucide at 16px, left of the label. Icon-only buttons (`btn-icon`) need `aria-label` and a tooltip.
- **Split button** (`btn-split`) for "New ▾": the main part creates a blank object, the menu offers the guided wizards for that kind ("Port forward", "Publish a server").
- **Busy**: keep the width, swap the icon for `loader-circle` spinning, disable, and say what happens ("Saving…", "Scanning…"). Restore focus afterwards.
- **No permission**: keep the button visible with `aria-disabled="true"` and a tooltip naming the missing permission; do not hide it.
- Destructive actions: `btn-danger-outline` in menus and toolbars; `btn-danger` only inside the confirmation dialog, with the count or name in the label ("Delete 3 rules").
- Sizes: `control-h` (32px) by default; `btn-sm` (`control-h-sm`) in table toolbars and rows.
