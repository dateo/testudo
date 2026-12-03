---
type: Design Rule
title: "Iconography"
description: "The rules for icons: Lucide only, one meaning per icon, always with a word unless space forbids it, colour only for state."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T13:25:16Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# Iconography

The rules for icons: Lucide only, one meaning per icon, always with a word unless space forbids it, colour only for state.

**Set.** Lucide (ISC), vendored as an SVG sprite, stroke width 2, `currentColor`, round caps and joins. No second icon set, no emoji, no filled variants, no hand-drawn icons. Integrations use the vendor's own mark (from its brand page), in its own colours, never redrawn.

**One meaning per icon** — the catalogue on this card is the contract. A new meaning gets a new icon added here first; an icon is never reused for something else (`shield` is only firewall rules; the Testudo mark is the logo, never an icon).

**Sizes** on the 4px grid: 14px inside pills and badges, 16px in buttons, tables, menus and inputs, 18px in the sidebar, 20px in the picker's option list and catalogue, 24px in empty states and success states. Never scale an icon to fill space.

**With words** (Paradox of the Active User, Jakob): an icon accompanies a label, it does not replace it. Icon-only buttons only in dense toolbars and row ends, always with `aria-label` and a tooltip naming the action. The icon sits left of the label with a `space-1`–`space-2` gap, vertically centred on the text.

**Colour.** Object and action icons use `fg-muted` (or the text colour of their control). Colour comes only from state: `success`, `warning`, `danger`, `brand` for selected or focused, and only together with a word or shape. Charts and topology may tint icons with the object's chart colour inside their legend.

**Device kinds** (network devices): `network` switch, `router` router, `shield` firewall, `wifi` access point, `phone` IP phone, `printer` printer, `cctv` camera, `server` server, `circle-help` unknown; `zap` marks PoE delivering power and `cable` a link. The kind comes from LLDP capabilities, SNMP and the vendor; an operator's device class wins.

**Meaning beats metaphor**: prefer the literal (`server` for a host) over clever metaphors; padlocks only for VPN and locked states, never as a "security" decoration.

**Accessibility**: decorative icons `aria-hidden="true"`; icons that carry meaning alone have a text alternative; contrast 3:1 against their ground.
