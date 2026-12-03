---
type: Design Rule
title: "Interface rules"
description: "The implementation rules every screen of the console, the login page and the websites follows."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Interface rules

The implementation rules every screen of the console, the login page and the websites follows. They adopt Vercel's Web Interface Guidelines (vercel-labs/agent-skills, `web-design-guidelines`) and add what a firewall console needs. Reviews run that skill on every changed file and fix each `file:line` finding, or record why the rule does not apply.

## Accessibility
- Semantic elements first: `<button>` for actions, `<a href>` for navigation, `<label>` for every control, `<table>` for tabular data. No click handlers on `<div>` or `<span>`.
- Icon-only buttons have `aria-label` and a tooltip; decorative icons `aria-hidden="true"`; images `alt` (empty when decorative).
- Headings in order, one `h1` per page; a skip link to the main content; `scroll-margin-top` on anchors below the sticky top bar.
- Async results (toasts, validation, live tables finishing a load) announce through a polite live region.
- Sortable tables set `aria-sort`; charts have a text summary and "View as table".

## Focus
- Every interactive element shows a visible focus ring (`focus`, 2px, 2px offset) on `:focus-visible`; never `outline: none` without a replacement.
- Compound controls (ObjectPicker, segmented control, row with actions) mark the group with `:focus-within`.
- The sticky top bar, the change-set control and the SideSheet never cover the focused element.

## Forms
- Every input has a meaningful `name` and the right `autocomplete`: `username`, `current-password`, `one-time-code` on the login page; `autocomplete="off"` on non-auth fields so password managers stay quiet in rule forms.
- Correct `type` and `inputmode`: `inputmode="numeric"` for ports and codes; `spellcheck="false"` on usernames, hostnames, FQDNs, addresses, MACs, codes and keys.
- Never block paste.
- Labels are clickable; checkbox or radio and its label share one hit area.
- The submit button stays enabled until the request starts, then shows its busy state.
- Errors appear inline next to the field; on submit, focus moves to the first error.
- Placeholders show an example and end with an ellipsis: `10.20.0.0/24…`, `Search rules, objects, addresses…`.
- Unsaved edits warn before navigation (SideSheet discard confirmation, `beforeunload` for full pages).

## Animation
- Honour `prefers-reduced-motion`; animate only `transform` and `opacity`; list properties explicitly, never `transition: all`.
- Animations are interruptible and never block input; a rapid second action cancels the first transition and sets the final state directly.
- Exit is faster than enter (`duration-out` < `duration-in`); the SideSheet slides in from the right edge it belongs to.
- No auto-playing motion over five seconds without pause; live tables and the topology have Pause.

## Typography
- The ellipsis character `…`, not three dots; loading labels end with it: "Saving…", "Applying…".
- Curly quotes in interface text: “Allow Internet to web-01”; straight quotes only inside code and `data` values.
- Non-breaking spaces between number and unit and in shortcuts: `1.2&nbsp;Gbit/s`, `Ctrl&nbsp;K`, `443/TCP` stays together.
- Tabular figures for every number in tables, KPIs and charts.
- `text-wrap: balance` on headings, `text-wrap: pretty` on help text.
- **Sentence case** for headings, buttons, tabs and columns. This deliberately differs from the Title Case recommendation of the Vercel guidelines: Windows and firewall admins read sentence case in Microsoft and most firewall consoles (Jakob's law).

## Content handling
- Every text container handles short, average and very long values: names truncate with an ellipsis and show the full value on hover; addresses and IDs never wrap mid-token; descriptions clamp to two lines in tables.
- Flex and grid children that hold text set `min-width: 0` so truncation works.
- Empty strings and empty lists render an EmptyState or "—", never a broken layout.

## Performance
- Lists over 50 rows are virtualised; tables over 10,000 rows page or filter on the server.
- No layout reads during render; batch DOM reads and writes; measure with ResizeObserver, not on scroll.
- Fonts are vendored, preloaded and `font-display: swap`; no third-party asset hosts.

## Navigation and state
- The URL holds what the admin sees: page, tab, filters, sort, selection, open object and its mode, time range. Back and forward restore it; every state can be shared as a link.
- Navigation uses real links so Ctrl+click and middle-click open new tabs.
- Destructive actions have a confirmation or an Undo window, never immediate deletion.

## Touch, pointer and layout
- Desktop pointers: controls at least `control-h-sm` (28px), every target at least `target-min` (24px, WCAG 2.2). Coarse pointers (tablets in the server room): every target at least `target-touch` (44px) with 8px between targets.
- `overscroll-behavior: contain` on the SideSheet, menus and popovers; `touch-action: manipulation` on controls.
- No horizontal page scroll at 1024px and above; wide tables scroll inside their card.
- Layout with flex and grid, never JavaScript measurement.

## Theming
- `color-scheme: light` or `dark` set on `<html>` to match the theme, so scrollbars and native controls follow.
- `<meta name="theme-color">` matches `bg-page` per theme.
- Native `<select>` and `<input>` get explicit background and text colours (Windows in dark mode otherwise shows white menus).

## Locale
- Dates, times and numbers through `Intl.DateTimeFormat` and `Intl.NumberFormat` with the admin's locale and the configured time zone; logs always show the zone.
- Identifiers, addresses, hostnames, product names and code get `translate="no"` so browser translation does not mangle them.

## Anti-patterns (fail the review)
Disabled zoom (`user-scalable=no`, `maximum-scale=1`); blocked paste; `transition: all`; `outline: none` without replacement; clickable `div`/`span`; navigation in `onclick` instead of a link; images without width and height; unvirtualised long lists; inputs without labels; icon buttons without `aria-label`; hard-coded date or number formats; unjustified autofocus; gesture-only actions; telemetry labelled "Live" without its update time and a stale state.
