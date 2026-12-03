---
type: Design Rule
title: "ZoneMatrix"
description: "Firewall rules › Zone matrix: for each pair of zones, whether new connections pass."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# ZoneMatrix

Firewall rules › Zone matrix: for each pair of zones, whether new connections pass.

- **Anatomy**: a table with source zones as rows and destination zones (and "This firewall") as columns. Each cell says `all`, `some` or `none` in words, with the number of rules and hits; colour only repeats the word (`verdict-allow`, `warning`, `verdict-block` grounds).
- **Behaviour**: hovering or focusing a cell shows the deciding rule and the rules that apply on conditions; clicking it opens the rule table filtered to that pair. The verdicts come from the server (`GET /api/v1/zone-matrix`), never from page code.
