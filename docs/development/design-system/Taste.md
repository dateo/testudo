---
type: Design Rule
title: "Taste: what reads as made, not generated"
description: "Testudo is judged by security people who distrust anything that looks generated."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Taste: what reads as made, not generated

Testudo is judged by security people who distrust anything that looks generated. These rules keep the console, the docs and the websites from reading as template or model output. They follow the anti-slop rules of the Taste Skill (github.com/leonxlnx/taste-skill, MIT), adapted to an operator console.

## Copy

- **Facts, not adjectives.** Every claim names the thing it stands for: not "powerful filtering" but "Blocks 1.2 M connections per second on 4 cores"; not "seamless setup" but "Three steps: interface, zone, first rule". A number appears only with its source.
- **Never use**: elevate, unlock, unleash, empower, harness, seamless, effortless, robust, powerful, cutting-edge, next-generation, world-class, best-in-class, state-of-the-art, game-changer, revolutionary, transformative, holistic, leverage, synergy, reimagine, delve, realm, landscape, ecosystem, journey, "in today's fast-paced world", "unlock the power of", "X made simple", "at your fingertips", "in just a few clicks", "it's not just X, it's Y", "whether you're A or B".
- **No invented specifics.** No made-up customer names, batch numbers, percentages or quotes as decoration. An empty fact stays empty and the section shrinks.
- **One voice, Testudo's**: plain, technical, exact, calm. No jokes, puns, wry asides or "honest / simply / actually" to signal sincerity.
- **Shapes to avoid**: the trailing "-ing" rider (", ensuring a smooth start"), the answered question ("The result? …"), the colon reveal, "serves as / stands as / plays a key role" instead of "is", headings in two fragments ("Fast rules. Clear logs."), three-item strips of invented figures.
- **Punctuation**: no em dashes in interface copy, no exclamation marks, no emoji, no arrow after every link.
- **A limit is stated**: docs and the website say plainly what Testudo does not do yet. Admitting it earns trust.

## Visual

- **Real, not drawn**: real product UI (the console itself, as HTML) instead of mock dashboards; Lucide for interface icons; real brand icons for integrations (the vendor's own mark); no illustrations of shields, padlocks, globes with lines or glowing networks.
- **Equal edges**: left and right content edges match on every page and every breakpoint; nothing hangs into the margin.
- **No decoration tells**: no blue-purple gradients, glass, glow, noise, emoji cards, left-border accent cards, floating blobs, oversized rounded corners, or a different card style per section.
- **One system**: tokens only; one button style per role; one card style; one icon set.
- **Captions**: no caption or description text under screenshots or visuals; the heading above says what it is.

## Motion

Every motion has a purpose that fits in one line; content is complete without it and under reduced motion.

- **Hover and press layer** on everything clickable: buttons step on hover (`duration-in` 150ms) and press on click (`duration-press` 90ms); linked cards and KPI tiles lift 2px; links draw their underline; rows change ground. Out transitions `duration-out` 120ms. Easing `ease-ui`.
- **Panels**: menus and popovers `duration-panel` 200ms; the SideSheet and tab indicators `duration-slide` 240ms; closing 120ms.
- **Never**: scroll-triggered fade-ins, staggered card reveals, parallax text, scroll-jacking, carousels, tilt, timed rotating tabs, marquees, animated backgrounds in the console.
- Data refresh only marks the changed value briefly; charts do not re-animate on every update.
- `prefers-reduced-motion`: all transitions off except opacity under 120ms.
