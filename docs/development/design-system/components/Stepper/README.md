---
type: Design Rule
title: "Stepper"
description: "The progress line of a Wizard: where you are, what is done, what comes."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Stepper

The progress line of a Wizard: where you are, what is done, what comes.

- **Anatomy**: one step per item ("1 Server · 2 Exposure · 3 Review"), the current one in `fg` weight 600 (`aria-current="step"`), done ones marked and clickable to go back, later ones `fg-subtle`. It sits under the SideSheet's title; the footer says "Step 2 of 4" between Back and Next.
- **Behaviour**: Back keeps what was entered; Next checks the step and says what is missing next to the field; the last step is always a Review of every object that will be made, then one action that makes them all in one change set.
