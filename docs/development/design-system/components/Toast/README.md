---
type: Design Rule
title: "Toast"
description: "A short note that something worked: \"Host web-01 deleted."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Toast

A short note that something worked: "Host web-01 deleted. Undo".

- **API**: `Feedback.ok(text, { undo, action })` in the console's `feedback.js`; one toast system for the whole console.
- **Behaviour**: bottom-left, `fg` ground with `bg-surface` text, 5 s, held while hovered or focused, read out politely to screen readers; Undo or one action at most.
- **Never for errors**: an error stays until it is read (`Feedback.error`, a banner or the field's message).
