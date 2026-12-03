---
type: Design Rule
title: "Dialog"
description: "A modal question that blocks until it is answered."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Dialog

A modal question that blocks until it is answered. Built as `Feedback.confirm` and `Feedback.ask` (console `feedback.js`).

- **When**: only for a decision that cannot be taken back or that needs words typed (delete, discard, end an override). Everything else is a SideSheet, a banner or Undo.
- **Anatomy**: title as the question ("Delete 3 rules?"), one or two sentences on what happens, an optional impact list, then the buttons: the safe one first, the action last and named by what it does ("Delete 3 rules", never "OK"). Destructive actions use `btn-danger`.
- **Type to confirm**: for irreversible bulk actions the action stays disabled until the object's name is typed.
- **Behaviour**: native `<dialog>` with the `scrim` behind it; focus moves to the safe button, Esc and the backdrop cancel, focus returns to what opened it. Never `window.confirm`, `alert` or `prompt`.
