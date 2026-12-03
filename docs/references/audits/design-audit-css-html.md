---
type: Reference
title: "Vercel Web Interface Guidelines review: CSS and HTML shell"
description: "Scope: internal/web/assets/{app.css, config.css, shell.css, table.css, index.html, login.html}."
status: deprecated
tags: [moved]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Vercel Web Interface Guidelines review: CSS and HTML shell

Scope: internal/web/assets/{app.css, config.css, shell.css, table.css, index.html, login.html}. Vendor files skipped.
Rules: Vercel guideline list, with docs/design/Interface-rules.md taking precedence where they differ.
Format: `path:line — rule — finding`. Paths are relative to the repo root (`A/` = `internal/web/assets/`).
Contrast ratios were computed from the token hex values (WCAG 2.x formula).

## 1 Accessibility

### Focus
- A/app.css:182 — focus visible — global ring is box-shadow plus `outline:none`; it disappears in forced-colors (Windows high-contrast) mode.
- A/app.css:285 — focus visible — `outline: 2px solid var(--focus-ring)`: the token is a box-shadow list, so the outline is invalid and dropped.
- A/app.css:296 — focus visible — same invalid `outline` colour `var(--focus-ring)` on `.nav-short`.
- A/shell.css:294 — focus visible — same invalid outline on `.chart-tool`; +3 more: shell.css:409, 432, 536.
- A/shell.css:67 — never outline:none without replacement — `.palette input:focus{box-shadow:none}` overrides line 35, so the palette input shows no focus at all.
- A/table.css:67 — focus visible — `.dt-link` focus removes the ring and leaves only an underline, the same as hover.
- A/app.css:675 — focus 2px/2px offset — inputs get a 1px inset ring (`:focus`), not the 2px offset ring the project specifies.
- A/app.css:1265 — focus-within — `.combo-input` has `outline:none`; group ring at 1248 is 3px of 7%-alpha tint, nearly invisible.
- A/table.css:131 — focus visible — sheet grip's focus is a 2px brand line inside an 8px strip, with `outline:none`.
- A/shell.css:131 — focus-within / clipping — `.rule-views{overflow:hidden}` clips child buttons' box-shadow ring; no `:focus-within` on the group.
- A/shell.css:273 — focus-within / clipping — `.range-pick{overflow:hidden}` clips the segmented buttons' ring; no group `:focus-within`.
- A/app.css:265 — focus visible — `.sidebar-nav` overflow clips the full-width `.tab` focus ring at its left and right edges.
- A/app.css:397 — sticky must not cover focus — sticky 52px top bar; no `scroll-padding-top` on html, so focused elements land under it.
- A/app.css:1174 — focus visible — Sankey nodes and links are clickable (`cursor:pointer`) but have no focus style.

### Semantics and ARIA
- A/index.html:82 — decorative icons aria-hidden — `.nav-ico` svg has no `aria-hidden="true"`/`focusable="false"`; +32 more, grep `class="nav-ico"><use`.
- A/index.html:180 — semantic HTML before ARIA — `role="tabpanel"` with no owning `role="tab"`; +50 more, grep `role="tabpanel"`.
- A/index.html:269 — no clickable span — `<span role="button" tabindex="0">` filter pill; use a real `<button>`.
- A/index.html:391 — tables/headers — empty `<th></th>` action column has no accessible name; +6 more: 476, 497, 552, 700, 709, 718.
- A/index.html:574 — tabs ARIA — `role="tab"` buttons lack `aria-selected`/`aria-controls`, and panels at 580–599 lack `role="tabpanel"`.
- A/index.html:163 — icon buttons need tooltip — pin button has aria-label but no tooltip (`title`); same at 167, 168, 169.
- A/index.html:295 — semantic HTML — `aria-label` on a generic `<div>` with no role is ignored by AT.
- A/login.html:99 — headings hierarchical — login page has no `<h1>`; the banner is only an `role="img"` svg.
- A/app.css:990 — async/tooltip content — grade-bar explanation lives in `::after { content: attr(data-tip) }`; AT may not expose it reliably.
- A/config.css:25 — button/link not clickable row — `.cfg-table tbody tr` is click-to-open (pointer cursor); the row needs a focusable link.

### Contrast (WCAG 1.4.3 / 1.4.11)
- A/app.css:61 — contrast — `--fg-faint` #707a76 on #121615 is 4.11:1, used for 11–12px text (fails AA).
- A/app.css:277 — contrast — nav group labels are 12px `--fg-faint` on sidebar: 4.25:1 dark, 4.08:1 light.
- A/app.css:940 — contrast — `.kpi-sub` is 11px `--fg-faint` (4.11:1); +6 more uses: app.css:358, 673, 765; config.css:35; shell.css:74, 76.
- A/table.css:111 — contrast — `.dt-hint` is `--fg-faint` on `--bg-elevated` (3.68:1, dark theme).
- A/app.css:807 — contrast — `.severity-CRITICAL` puts #fff on dark `--accent-red` #ee6c5e: 3.03:1.
- A/app.css:298 — contrast — `.nav-badge` is 11px #fff on dark `--accent-red`: 3.03:1.
- A/app.css:663 — non-text contrast — input border `--border` against the input fill is 1.51:1 dark, 1.60:1 light (needs 3:1).
- A/app.css:702 — non-text contrast — `.btn` border `--border-strong` is 2.32:1 dark, 2.69:1 light (needs 3:1).
- A/shell.css:47 — contrast — light theme pending countdown (yellow on tint-yellow) is 4.47:1 at 15px.

## 2 Pointer and touch

- A/app.css:660 — touch-action: manipulation — not set on any control; grep finds no `touch-action: manipulation` anywhere.
- A/app.css:172 — tap highlight — `-webkit-tap-highlight-color` is never set intentionally.
- A/app.css:1324 — coarse targets 44px — coarse-pointer block covers only 6 selectors; misses `.ctx-btn`, `.dt-*`, `.cfg button`, tabs.
- A/app.css:1328 — coarse targets 44px — coarse-pointer checkboxes are 20px, and no 8px spacing between targets is enforced.
- A/table.css:30 — target-min 24px — `.dt-chip` remove button is 18×18.
- A/app.css:1258 — target-min 24px — `.combo-pill` remove button is 18×18.
- A/shell.css:352 — target-min 24px — `.help-btn` is 18×18.
- A/shell.css:405 — target-min 24px — `.fb-act` is about 20px tall; `.fb-close` (407) is about 18px; toast actions are hard to hit.
- A/table.css:80 — target-min 24px — `.dt-copy` is 20px tall; +5 more under 24px: shell.css:247, 291, 363, 429; config.css:83.
- A/table.css:115 — target-min 24px — `.dt-colrow` buttons are 22px tall.
- A/table.css:63 — label + control one hit area — bare 14px row checkbox without a wrapping label; the hit area is 14px.
- A/app.css:635 — target-min 24px — all checkboxes and radios are 14×14 unless they sit inside `label.check`.
- A/table.css:130 — target-min 24px — sheet resize grip is 8px wide.
- A/shell.css:10 — control-h-sm 28px — compact density sets `--ctl-h: 26px`, so every control drops below 28px.
- A/shell.css:13 — control-h-sm 28px — compact `.tab` is 26px; +9 more at 24–26px: shell.css:50, 266, 274, 348; table.css:42, 148, 161; app.css:293, 726.
- A/table.css:83 — no hover-only actions — `.dt-copy` appears only on hover or focus; touch users cannot reach it.
- A/app.css:1012 — no hover-only content — grade-bar tooltip is hover/focus only, so it is unreachable by touch.
- A/shell.css:148 — during drag disable selection — `.rule-row.dragging` does not set `user-select:none`; drag needs a keyboard alternative.
- A/app.css:1296 — overscroll-behavior: contain — `.wg-modal-inner` scrolls without containment.
- A/table.css:101 — overscroll-behavior: contain — `.dt-menu` lacks it; +6 more: app.css:1132 (drawer), 1271; shell.css:68, 187, 449; config.css:62.

## 3 Performance

- A/login.html:7 — preload critical fonts — only Plex Sans 400 is preloaded; above-fold banner (Mono 600) and subtitle (Condensed 500) swap late.
- A/index.html:7 — preload critical fonts — the nav uses Condensed 500 (app.css:318), which is not preloaded; 31 entries reflow.
- A/index.html:16 — render-blocking CSS — `uPlot.min.css` loads eagerly although uPlot JS is lazy-loaded.
- A/app.css:1292 — compositor-friendly — `backdrop-filter: blur(3px)` over the full viewport is expensive to paint over large tables.

## 4 Style consistency

- A/app.css:1293 — consistency — `animation: fade-in` names keyframes that are defined nowhere; it is dead code.
- A/config.css:27 — consistency — `.dim` redefined as `--fg-dim`, which overrides app.css:588 (`--fg-faint`) on every page.
- A/app.css:182 — one focus style — 7 different focus treatments (ring, outline, inset bar, underline, 1px inset, tint, brand inset).
- A/config.css:44 — one button family — `.cfg button`, `.dt-tool`, `.pending-bar button` and the wizard buttons re-implement `.btn` at differing heights.
- A/shell.css:132 — one segmented control — `.rule-views` (`.active`, fg fill) vs `.range-pick` (277, `aria-pressed`, brand fill).
- A/config.css:12 — one tab style — `.cfg-bar button` (15px) and `.obj-tabs button` (shell.css:91, 14px) differ.
- A/table.css:155 — motion tokens — sheet uses `.14s ease-out`, not `--t-med`/`--ease`; +5 more: app.css:287, 977, 1010; shell.css:402, 470.
- A/index.html:743 — consistency — `#topo-fit` button has no `.btn` class, so it renders as an unstyled native button.
- A/index.html:563 — consistency — inline `style=` attributes; +3 more: 566, 650 (`display:none` instead of `hidden`), 799.
- A/index.html:148 — empty value is "—" — placeholder `-` used; +8 more: 149, 173, 184, 186, 472, 483, 484, 504, 777; elsewhere "—".

## 5 Layout and responsive

- A/app.css:401 — flex children min-width:0 — `.topbar-title` has no `min-width:0` or ellipsis; long titles plus a 240px search crowd 1080–1200px.
- A/shell.css:84 — long content — `.pill` is `nowrap` with `max-width:100%` but no overflow or ellipsis; long names overflow.
- A/app.css:568 — long content — all legacy table cells are `nowrap`; messages and details never wrap or clamp to two lines.
- A/table.css:58 — descriptions clamp 2 lines — no `line-clamp` anywhere; descriptions get one-line ellipsis or none.
- A/config.css:33 — responsive — `.cfg-field` keeps a 200px label column at phone width; no single-column fallback.
- A/shell.css:76 — no horizontal overflow — palette footer `white-space: pre` cannot wrap on narrow screens.
- A/shell.css:396 — safe-area insets — fixed toasts, sheet (table.css:123) and drawer (app.css:1133) ignore `env(safe-area-inset-*)`.
- A/login.html:17 — viewport units — `min-height: 100vh` jumps with mobile browser bars; use `100dvh` (also app.css:212, 226).

## 6 Type and colour

- A/app.css:189 — text-wrap balance — `h1, h2, h3` have no `text-wrap: balance`; grep finds no `text-wrap` at all.
- A/app.css:529 — text-wrap pretty — help text (`.card p.muted`, shell.css:357 `.help-text`) lacks `text-wrap: pretty`.
- A/shell.css:319 — tabular numerals — `.gauge-numbers` lacks tabular-nums; +3 more: app.css:298 (badge counts), 357 (sidebar uptime), 1107.
- A/index.html:187 — sentence case — "awaiting probes…" starts lowercase; +4 more: 530 and 693 "loading…", 259 "capture OFF", 172 "live".
- A/index.html:374 — sentence case — form labels lowercase ("iface", "name", "max size MiB"); +18 more: 375–383, 436, 441, 442, 537–540, 774, 788, 789.
- A/index.html:274 — sentence case — inline labels "by", "weight", "top" (280, 286) and option texts at 276–292 are lowercase.
- A/index.html:742 — sentence case — option "all sites" and the sidebar's "session"/"uptime" (148, 149) are lowercase.
- A/index.html:781 — curly quotes — `Requires "allow kernel writes on this node".` uses straight quotes; use “…”.
- A/index.html:313 — curly quotes — straight apostrophes ("device's", "browser's"); +4 more: 314, 531, 582, 694.
- A/index.html:165 — non-breaking space — `<kbd>Ctrl K</kbd>` should be `Ctrl&nbsp;K`.
- A/index.html:224 — non-breaking space — "last 120 s" should be `120&nbsp;s`; also 544 "max 4 h".
- A/index.html:76 — translate="no" — brand "Testudo" is not protected from translation; same for code at 562, 563, 694 and session id 148.
- A/index.html:10 — theme-color per theme — `theme-color` follows only the system preference; a manual `data-theme` toggle never updates it.

## 7 Motion

- A/app.css:977 — animate transform/opacity only — `.grade-bar-fill` transitions `width`, which is a layout property; use `scaleX`.
- A/shell.css:470 — animate transform/opacity only — `.act-bar span` transitions `width`.
- A/app.css:454 — animate transform/opacity only — background/border-color transition; +4 more: app.css:1176, 1216, 1245, 1260.
- A/shell.css:46 — autoplay over 5s needs pause — pending-bar LED blinks infinitely for the 60s window with no pause.
- A/login.html:46 — SVG transforms on `<g>` — the boot animation translates individual `<text>` nodes; wrap them in a `<g>` with `transform-box: fill-box`.

(Positive: app.css:1158 disables all animation and transition under `prefers-reduced-motion`; login.html:53 and table.css:154 also respect it.)

## 8 Forms and feedback

- A/index.html:261 — placeholder example + … — "interfaces, comma-separated; empty finds them" is an instruction, not an example; it has no ellipsis.
- A/index.html:318 — placeholder ends with … — +16 more: login.html:117; index.html:374–383, 539, 540, 678, 679, 681, 682, 789.
- A/index.html:789 — no instructions in placeholder — "at least 10 characters" disappears on typing; use help text.
- A/index.html:261 — meaningful name — inputs have `id` but no `name`; +25 more, grep `<input`/`<select` without `name=`.
- A/index.html:374 — autocomplete="off" on non-auth fields — missing; +14 more: 261, 375–383, 441, 442, 537–540, 681.
- A/index.html:374 — spellcheck="false" — missing on interface, host, BPF and target fields: 261, 318, 379, 380, 383, 441.
- A/index.html:381 — inputmode numeric — port, size and duration fields lack `inputmode="numeric"` or `type=number`: 376, 377, 382, 442.
- A/index.html:788 — password fields — change-password fields are not in a `<form>` and have no username field, so managers misfire.
- A/index.html:445 — aria-live for async results — `#probe-out` results are not announced; also `#history-status` (472).
- A/login.html:120 — errors inline, focus first error — the single error line under the button has no `aria-describedby` and does not move focus.
- A/login.html:119 — busy state on submit — a plain form post with no busy or disabled state, so double-submit is possible.
- A/login.html:111 — username input — add `autocapitalize="none"` so mobile keyboards do not capitalise usernames.

## 9 Navigation and state

- A/index.html:82 — links for navigation — sidebar entries are `<button data-tab>`, so Ctrl+click and middle-click don't work; +28 more (82–142).
- A/index.html:264 — destructive needs confirm/undo — "Clear the flows" posts immediately (app.js:122); there is no confirmation.
- A/index.html:782 — destructive needs confirm/undo — "Reset learned baselines" posts immediately (app.js:308).
- A/index.html:172 — live telemetry — a "live" label with no last-update time; the stale state is shown by colour only (app.css:436).
- A/shell.css:102 — live telemetry — at 720px and below, `.topbar-meta` is hidden, so the live/stale indicator disappears on phones.

## 10 Charts and data

- A/index.html:295 — chart text alternative — the Sankey has no text summary and no "View as table"; its aria-label is ignored.
- A/index.html:296 — chart data accessible — Sankey tooltip is `aria-hidden` and hover-only; the values are unreachable by keyboard or AT.
- A/index.html:747 — chart keyboard and table — the topology is `role="img"` with click-only interaction; there is no keyboard path and no table view.
- A/index.html:404 — numeric columns right-aligned — Bytes/Packets/Flows headers lack `.num`; +12 more: 301, 391, 414, 423, 476, 519, 621, 635, 700, 709, 718, 727.
- A/shell.css:327 — chart tooltip — `.chart-tip` is pointer-only (`pointer-events:none`, fixed); touch and keyboard users need another route.
