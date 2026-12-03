---
type: Design Rule
title: "Feedback"
description: "How the console answers every action: choose the channel by scope and lifetime."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Feedback

How the console answers every action: choose the channel by scope and lifetime.

- **Inline** (field, row, cell): validation messages, row state badges (Pending → Applying → Applied / Failed with reason), per-row spinners.
- **Banner** (`banner-info`, `banner-warning`, `banner-danger`): conditions that last: changes waiting for confirmation, a failing feed, read-only role, a degraded subsystem. Bold first sentence says what; the second says the consequence; actions on the right. A banner goes away when the condition does, not on a timer.
- **Toast** (`toast`, dark on light, bottom left): only transient success or info, with **Undo** when the action can be reversed. Errors are never toasts.
- **Activity centre** (header): every background job (scan, import, feed update, apply, capture, backup) with progress, remaining time, Cancel and a link to the result; completed jobs stay in its history.
- **Dialogs**: only for destructive or connectivity-affecting actions; they name the object and the impact, the confirm button repeats the action ("Delete 3 rules"); typing the name confirms deletions of objects in use. Never the browser's `confirm()`.
- **Loading**: nothing for responses under 300ms; skeletons in the final layout for first loads; keep old data visible while refreshing, with "Updated 10:42".
- Wording: what happened, what it means, what to do. No "failed", no "Error: …", no "Oops".
