---
type: Design Rule
title: "LinkBadge"
description: "A port's speed and duplex in one badge: \"1 Gbit/s · full\", \"10 Gbit/s\", \"2.5 Gbit/s\", \"No link\"."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T13:25:16Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# LinkBadge

A port's speed and duplex in one badge: "1 Gbit/s · full", "10 Gbit/s", "2.5 Gbit/s", "No link".

- Neutral or `success` for a healthy link; **`warning` for half duplex or a speed below what the port can do** (the check says why).
- Full duplex is not repeated on 10 Gbit/s and faster (they have no half).
