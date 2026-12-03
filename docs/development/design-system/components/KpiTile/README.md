---
type: Design Rule
title: "KpiTile"
description: "One number that answers one question, with its unit, its comparison and a click into the detail."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# KpiTile

One number that answers one question, with its unit, its comparison and a click into the detail.

- Anatomy: label with icon (`label`), value (`kpi` style, tabular numerals), unit in `caption` next to the value, foot with a baseline or limit.
- Always show the **baseline** ("vs. same time yesterday") or the **limit** ("18% of 131,072") so the number can be judged. A delta is coloured by meaning, not by direction: more blocks is `danger`, more throughput is `success`.
- The whole tile is a link to the filtered page (`a.kpi`).
- No data yet: show "—" and say when data arrives. Zero is a value and is shown as 0.
- On an Overview the KPI row is always exactly four tiles (`s3` each). Never three, never five.
