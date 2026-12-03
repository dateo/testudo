---
type: Reference
title: "Terminal"
description: "Terminal artwork for the Testudo TUI and CLI, built on a pixel grid and drawn with Unicode half blocks."
status: stable
tags: [development, design-system, reference]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

Terminal artwork for the Testudo TUI and CLI, built on a pixel grid and drawn with Unicode half blocks. `testudo-banner.txt`: start screen, 82 columns; colour columns 0-37 in `#5C95F2` on dark terminals (`#1F5FD1` on light), the endorsement line dim. `testudo-banner-compact.txt`: four lines for `--version` and terminals under 82 columns. `testudo-banner-ascii.txt`: 7-bit fallback for `TERM=dumb`, serial consoles and logs. Never print a banner in `--json` output or into pipes; honour `NO_COLOR`.
