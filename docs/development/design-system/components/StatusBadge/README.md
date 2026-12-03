---
type: Design Rule
title: "StatusBadge"
description: "Badges, verdicts and dots show state; every state has a colour, an icon or text, and the same word everywhere."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# StatusBadge

Badges, verdicts and dots show state; every state has a colour, an icon or text, and the same word everywhere.

- **Object state** (`badge`): Applied, Pending, Applying, Failed, Disabled, plus the origin markers Default and Generated. These are the only words; the glossary forbids "in effect", "loaded", "in sync".
- **Verdicts** (`verdict-*`): Allow, Block, Reject, Allow + inspect. Same words, colours (`verdict-allow`, `verdict-block`, `verdict-reject`, `verdict-inspect`) and icons in the rule table, logs, charts and the Diagnose tool. Never "accept/drop/DROP".
- **Link and health** (`dot` + text): Up, Degraded, Down, Not connected; add the fact that matters (speed, since when).
- Colour is never alone: every badge has an icon or a word; Block vs Reject differ by icon and by lightness, not hue only.
- A badge is not a button. If it leads somewhere, the row or the object pill does.
