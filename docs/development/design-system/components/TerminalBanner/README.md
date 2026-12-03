---
type: Design Rule
title: "TerminalBanner"
description: "The Testudo mark for the TUI and CLI, drawn on a pixel grid with Unicode half blocks so the plate gaps survive in a terminal."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# TerminalBanner

The Testudo mark for the TUI and CLI, drawn on a pixel grid with Unicode half blocks so the plate gaps survive in a terminal.

- **Start banner** (`assets/Terminal/testudo-banner.txt`, 82 columns): TUI start screen and `testudo` without arguments. Colour columns 0–37 (the symbol) in `#5C95F2` on dark terminals, `#1F5FD1` on light ones; the wordmark in the default foreground; "by dateo" dim.
- **Compact** (`testudo-banner-compact.txt`, 4 lines): `--version`, `--help` header and terminals narrower than 82 columns.
- **7-bit** (`testudo-banner-ascii.txt`): `TERM=dumb`, serial consoles, logs and anything that cannot show block characters.
- Choose by capability: no Unicode → 7-bit; under 82 columns → compact; otherwise the start banner. Colour only with a colour-capable terminal and without `NO_COLOR`.
- Never print a banner in machine-readable output (`--json`, `--quiet`) or when stdout is not a terminal.
- The Go constants live in the kit's `terminal/banner.go`; regenerate them from the kit, do not edit the art by hand.
- Under the banner, one status line in the console's vocabulary: node, HA role, rules applied, pending changes.
