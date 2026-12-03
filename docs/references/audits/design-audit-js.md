---
type: Reference
title: "Vercel Web Interface Guidelines review: console JS (excluding app.js, config.js, vendor/)"
description: "Scope: internal/web/assets/{activity,chart,charts,convert,dashboard,diagnose,empty,feedback,infra,logs,nav,overview,rules,scans,sheet,shell,table,topology,wizards}.js."
status: deprecated
tags: [moved]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Vercel Web Interface Guidelines review: console JS (excluding app.js, config.js, vendor/)

Scope: internal/web/assets/{activity,chart,charts,convert,dashboard,diagnose,empty,feedback,infra,logs,nav,overview,rules,scans,sheet,shell,table,topology,wizards}.js.
Rules: Vercel guidelines plus docs/design/Interface-rules.md (the project's version wins). Where a pattern repeats, the first few hits are listed with a count and the grep that finds the rest (run the grep from internal/web/assets/).
CSS was checked only where a JS-built control depends on it (target sizes, reduced motion, theme-color).

## 1 Accessibility

- internal/web/assets/shell.js:96 — listbox/combobox — palette input lacks role=combobox and aria-activedescendant; options lack ids, so screen readers never hear the selection
- internal/web/assets/shell.js:115 — async updates aria-live — palette result count and "Nothing found" are never announced
- internal/web/assets/shell.js:99 — modal focus — aria-modal palette has no focus trap; Tab leaves the dialog
- internal/web/assets/shell.js:90 — focus return — closePalette never gives focus back to the opener
- internal/web/assets/wizards.js:57 — modal focus — wizard div is aria-modal with no focus trap or focus return (line 53)
- internal/web/assets/activity.js:155 — focus stability — panel is rebuilt every second (line 114), so a focused Stop button is destroyed
- internal/web/assets/table.js:317 — menu keyboard — popup ignores Tab: focus escapes and the menu stays open
- internal/web/assets/table.js:547 — ARIA roles — column menu puts checkboxes and buttons inside role=menu; use menuitemcheckbox or a dialog
- internal/web/assets/table.js:749 — keyboard reach — copy button has tabindex=-1, so no keyboard user can reach it
- internal/web/assets/table.js:807 — clickable non-button — click on a td opens the cell menu; no keyboard path to "Filter to this"
- internal/web/assets/table.js:443 — decorative icons aria-hidden — " ▾" glyph is part of the facet button's accessible name
- internal/web/assets/table.js:614 — decorative icons aria-hidden — sort arrow " ↓1" read aloud; aria-sort already says it
- internal/web/assets/table.js:444 — aria-live noise — row count is polite live; on live tables it re-announces every push (line 667)
- internal/web/assets/rules.js:14 — aria-live noise — mode line role=status is rebuilt on every snapshot (line 27)
- internal/web/assets/rules.js:451 — aria-live noise — draft preview live region re-announces on every keystroke (line 491)
- internal/web/assets/table.js:759 — button names — every row's kebab is named "Actions"; include the row's name
- internal/web/assets/table.js:756 — control names — every row checkbox is named "Select row"; include the row's name
- internal/web/assets/rules.js:252 — button names — "+ after" and "Similar" (254) repeat on each row; the rule name is only in title
- internal/web/assets/rules.js:238 — decorative icons aria-hidden — "≡" grip glyph is read aloud next to the checkbox
- internal/web/assets/rules.js:230 — decorative icons aria-hidden — "⚠" glyph inside the flag text; also 231, 459, 461, topology.js:136 (5 total; `grep -n "⚠" *.js`)
- internal/web/assets/dashboard.js:127 — colour alone — attention severity is shown only by the LED colour class; add the severity word
- internal/web/assets/chart.js:371 — colour alone — grid tile state is a colour class plus title; no visible or spoken state
- internal/web/assets/dashboard.js:199 — focus order — CSS order rearranges tiles visually; DOM and focus order stay as they were
- internal/web/assets/diagnose.js:28 — semantic HTML — aria-label on li replaces the step's text, items and link for screen readers
- internal/web/assets/diagnose.js:38 — link purpose — every step's link says only "Show"; also topology.js:143 "Open"
- internal/web/assets/shell.js:174 — async updates aria-live — pending-bar message ("Confirmed.", errors) is not a live region
- internal/web/assets/topology.js:126 — async updates aria-live — node info panel changes silently
- internal/web/assets/dashboard.js:121 — async updates aria-live — new attention items, including CRITICAL ones, are never announced
- internal/web/assets/sheet.js:59 — focus placement — the discard question focuses the destructive "Discard" button first
- internal/web/assets/sheet.js:28 — ARIA separator — focusable resize grip lacks aria-valuenow, aria-valuemin and aria-valuemax
- internal/web/assets/feedback.js:113 — unique ids — every dialog reuses id fb-dialog-title (also 159); two dialogs would collide
- internal/web/assets/nav.js:66 — grouping — the "Pinned" and "Recent" labels are bare divs; the lists below them are not grouped or labelled
- internal/web/assets/rules.js:332 — table headers — first column th is empty; give it an offscreen "Select" label (also wizards.js:102)

## 2 Pointer and touch

- internal/web/assets/rules.js:235 — gesture-only — rows can be reordered only by HTML5 drag: no keyboard path, and no touch support
- internal/web/assets/topology.js:124 — gesture-only — nodes and links open only on canvas tap; no keyboard or list alternative
- internal/web/assets/infra.js:199 — gesture-only — map nodes open only on tap; hosts on ports appear in no table
- internal/web/assets/chart.js:254 — hover-only info — change-marker tooltip shows only on pointer hover; also charts.js:184
- internal/web/assets/rules.js:356 — hover-only info — matrix cell explains its rules only in title; text at 368 says "Hover a cell"
- internal/web/assets/rules.js:84 — hover-only info — a service's ports appear only in title; also 230, 231 (flag reasons)
- internal/web/assets/table.js:463 — hover-only info — the reason a chip is invalid appears only in title
- internal/web/assets/table.js:465 — target size — chip remove "×" is 18×18 px (table.css:30); the minimum is 24 px
- internal/web/assets/table.js:543 — target size — column move ↑/↓ buttons are 22 px tall (table.css:115)
- internal/web/assets/dashboard.js:210 — target size — tile ←/→/Hide buttons are 22 px tall (shell.css:247)
- internal/web/assets/rules.js:221 — target size — .rule-add buttons ("Add rule here", "+ after", "Similar") are 22 px tall (shell.css:363)
- internal/web/assets/table.js:329 — pointer events — the outside-close listens for mousedown; use pointerdown for touch and pen
- internal/web/assets/wizards.js:174 — input modality — the help text says "hold Ctrl to pick several"; a multi-select is poor on touch

## 3 Performance

- internal/web/assets/table.js:665 — virtualise lists over 50 — windowing starts at 200 rows (WINDOW_FROM); the project rule says 50
- internal/web/assets/table.js:684 — layout reads in render — scrollTop and clientHeight are read inside repaintRows (also 685, 709, 835)
- internal/web/assets/table.js:884 — scroll measurement — every scroll event queues its own rAF repaint; coalesce them, or use IntersectionObserver
- internal/web/assets/table.js:890 — JS measurement — fit() reads getBoundingClientRect on resize and on every live set() (916)
- internal/web/assets/table.js:637 — hot path O(n²) — st.order.includes runs inside loops over rows on every live push (also 640)
- internal/web/assets/sheet.js:20 — scroll measurement — getBoundingClientRect runs on every window scroll (102); use ResizeObserver or CSS
- internal/web/assets/chart.js:258 — layout read in hot path — getBoundingClientRect runs on every cursor move; also charts.js:189
- internal/web/assets/chart.js:242 — style read in render — getComputedStyle runs in every uPlot draw hook; also charts.js:171
- internal/web/assets/charts.js:237 — needless refetch — a window resize refetches every series and the history; only the size changed
- internal/web/assets/charts.js:235 — needless refetch — a theme switch refetches all the data just to recolour
- internal/web/assets/scans.js:189 — refetch every push — compares a numeric rev with the string dataset.rev, so it is always unequal
- internal/web/assets/infra.js:419 — refetch every push — the same number-against-string rev check fetches /api/v1/jobs on every snapshot
- internal/web/assets/shell.js:58 — over-fetch — the palette fetches every object list (one request per form) and stringifies every object
- internal/web/assets/rules.js:187 — per-keystroke cost — the filter runs on every key: list.find per row (O(n²)) plus a replaceState
- internal/web/assets/rules.js:40 — over-fetch — 11 requests per ruleTable(); a view switch (377) or matrix click (361) repeats them all
- internal/web/assets/dashboard.js:244 — observer churn — a subtree MutationObserver rearranges the tiles after every app.js push
- internal/web/assets/topology.js:96 — polling — polls /api/snapshot every 5 s instead of using the live stream it duplicates
- internal/web/assets/chart.js:112 — large list — "Table" renders up to 2,000 rows without windowing
- internal/web/assets/feedback.js:80 — forced reflow — `void n.offsetWidth` to restart the animation; minor

## 4 Style consistency

- internal/web/assets/charts.js:16 — duplicate component — the dashboard charts re-implement chart.js: ranges (16), picker (44), loadLib (214), draw (125), markers (91)
- internal/web/assets/activity.js:9 — duplicate helper — local mk(tag, cls, text) is redefined in 10 files and clashes with global mk(tag, attrs) at table.js:277 (`grep -n "const mk = " *.js`)
- internal/web/assets/chart.js:69 — duplicate helper — json/get fetch wrappers redefined at charts.js:79, dashboard.js:15, overview.js:177, scans.js:13, infra.js:17, topology.js:11
- internal/web/assets/topology.js:15 — duplicate helper — cytoscape loader is copied at infra.js:18; the uPlot loader at chart.js:146 and charts.js:214
- internal/web/assets/overview.js:118 — duplicate formatter — age() re-implements TQ.ago; also topology.js:25 rate() and activity.js:24 elapsed()
- internal/web/assets/overview.js:26 — duplicate logic — the container-interface regex is copied at overview.js:154 and charts.js:22
- internal/web/assets/rules.js:148 — feedback channel — legacy toast(…,'err') puts errors in a toast; the project says errors use Feedback.error
- (rules.js has 15, infra.js 2 and convert.js 1 of these: `grep -n "toast(.*'err')" *.js`)
- internal/web/assets/rules.js:466 — consistency/bug — crypto.randomUUID throws on plain HTTP (wizards.js:128 says so); use uuid()
- internal/web/assets/topology.js:25 — units — "Gb/s", "Mb/s" and "kb/s" here, "Gbit/s" in table.js:220, and "Mb/s" in infra.js:373
- internal/web/assets/feedback.js:112 — one dialog pattern — native dialog here, but div[role=dialog] at wizards.js:57, shell.js:99 and activity.js:139
- internal/web/assets/wizards.js:21 — global listeners — wizard, sheet (sheet.js:82), palette (shell.js:142) and activity (activity.js:152) each have their own document Escape handler
- internal/web/assets/scans.js:134 — sentence case — the option "the scan before" starts lowercase
- internal/web/assets/empty.js:95 — spelling — "color" here, but British "neighbour" and "colour" elsewhere
- internal/web/assets/rules.js:218 — magic number — colspan 11 is hard-coded in four places (218, 306, 326, 446); derive it from the columns
- internal/web/assets/chart.js:225 — tokens — canvas font size "11px" is hard-coded; also charts.js:150, topology.js:78/85, infra.js:186-197

## 5 Layout and responsive

- internal/web/assets/sheet.js:18 — no JS layout — the sheet top and width are computed in JS on scroll and resize; use CSS or ResizeObserver
- internal/web/assets/table.js:888 — no JS layout — the list height is set from measurement; use flex or grid, or ResizeObserver
- internal/web/assets/chart.js:227 — responsive — chart width is read once from clientWidth; it never follows resize (no ResizeObserver)
- internal/web/assets/charts.js:152 — responsive — fixed-width redraw by reloading on resize instead of uPlot setSize with ResizeObserver
- internal/web/assets/chart.js:261 — overflow — tooltip clamp assumes a 340 px tip; goes negative under 340 px (also charts.js:192)
- internal/web/assets/table.js:327 — popover placement — menu is placed once; it does not follow scroll or resize
- internal/web/assets/table.js:796 — layout shift — the toolbar disappears while rows are selected; the table jumps up
- internal/web/assets/infra.js:238 — image dimensions — legend img has no width or height (CLS)
- internal/web/assets/infra.js:396 — long content — up to 300 ARP pairs dumped into one paragraph; cut at 300 without saying so
- internal/web/assets/scans.js:170 — long content — "gone" hosts are an unbounded comma-separated paragraph
- internal/web/assets/rules.js:517 — sticky cover — scrollIntoView start can land under the sticky top bar; needs scroll-margin-top (also 450, 578)

## 6 Type and colour

- internal/web/assets/table.js:746 — translate="no" — address, port and mono cells lack translate="no"; there is no translate="no" anywhere in these files
- (others: diagnose.js:24/35, convert.js:67, infra.js:354-358/389/396, scans.js:116, shell.js:221 actor, dashboard.js:50; `grep -n "mono" *.js`)
- internal/web/assets/table.js:217 — Intl numbers — scaled() uses toFixed and a plain space; use Intl.NumberFormat with nbsp
- internal/web/assets/table.js:236 — Intl dates — ago() builds "5 min ago" by hand; use Intl.RelativeTimeFormat
- internal/web/assets/table.js:242 — locale — absolute() hard-codes the en-GB locale instead of the admin's locale
- internal/web/assets/chart.js:312 — Intl numbers — gauge percent is hand-built with toFixed and " %"; use the Intl percent style
- (16 hard-coded number formats: charts.js:32/34/36, overview.js:68/97/100/169, logs.js:57, topology.js:25-26, dashboard.js:86/181, activity.js:26/80; `grep -nE "toFixed|' %'|' /s'|' ms'" *.js`)
- internal/web/assets/chart.js:20 — nbsp — "15 min", "1 h" and "24 h" use plain spaces between number and unit; also charts.js:17
- internal/web/assets/rules.js:368 — curly quotes — UI text uses straight quotes around "some"; use “some”
- internal/web/assets/wizards.js:251 — curly apostrophe — "Let's Encrypt" uses a straight apostrophe; also 199, 252, 253, 293, 342, 343, empty.js:53/73/124
- internal/web/assets/feedback.js:236 — ellipsis — skeleton aria-label "Loading" should be "Loading…"
- internal/web/assets/shell.js:38 — theme-color — the manual theme switch leaves the media-based meta theme-color (index.html:10) out of step
- internal/web/assets/chart.js:220 — theme switch — Overview charts read colours once and never redraw on a theme change; charts.js:235 does
- internal/web/assets/infra.js:182 — theme switch — map colours and icon data URLs are fixed at first draw; nothing observes data-theme
- internal/web/assets/infra.js:192 — legible size — canvas labels at 9 px (194 also 9 px, 197 at 8 px); topology.js:85 uses 10 px
- internal/web/assets/topology.js:88 — colour alone — a link turns red on errors with no other mark on the canvas

## 7 Motion

- internal/web/assets/topology.js:172 — Pause — live updates every 5 s with no Pause; the project rule names the topology explicitly
- internal/web/assets/overview.js:260 — Pause — Overview live panels repaint every 2 s with no Pause control
- internal/web/assets/dashboard.js:335 — Pause — attention strip and "Most active" lists repaint on every push with no Pause
- internal/web/assets/table.js:773 — pass — cell-change flash respects reduced motion (table.css:89)
- internal/web/assets/feedback.js:80 — pass — the "again" shake and indeterminate bar stop under reduced motion (shell.css:475)

## 8 Forms and feedback

- internal/web/assets/table.js:438 — input name — only scans.js:28 sets a name; others: feedback.js:129/170, scans.js:38, convert.js:54/55/84, infra.js:291, rules.js:135/186/559-561, wizards.js:143, shell.js:96
- internal/web/assets/wizards.js:143 — autocomplete/spellcheck — wizard inputs (hostnames, addresses, names) lack autocomplete=off and spellcheck=false
- (also convert.js:54/55/84, infra.js:291, rules.js:135/186/559/560/561, scans.js:38)
- internal/web/assets/wizards.js:252 — input type — the e-mail field is plain text; use type=email with inputmode and autocomplete=email
- internal/web/assets/table.js:438 — placeholder — "Filter: text or field:value" should end with "…" and show an example
- (34 placeholders lack "…": first are infra.js:291, convert.js:55, convert.js:84, rules.js:135, rules.js:186; `grep -no "placeholder[:=] *'[^']*'" *.js | grep -v "…'"`)
- internal/web/assets/rules.js:559 — placeholder — "source address", "destination address" and "port" are labels, not examples; also wizards.js:166 "the same", 196 "none"
- internal/web/assets/wizards.js:112 — inline errors — a step error appears in one line under the body; focus does not move to the field
- internal/web/assets/rules.js:138 — inline errors — tag validation goes to a toast, not inline next to the tag input
- internal/web/assets/scans.js:87 — inline errors — "Select two scans" goes to an error notice; disable Compare unless 2 are selected
- internal/web/assets/wizards.js:56 — unsaved changes — Escape anywhere silently drops the whole wizard and its change set
- internal/web/assets/convert.js:48 — unsaved changes — Sheet.open has no dirty(), so Escape discards edited names without asking
- internal/web/assets/infra.js:323 — unsaved changes — classification sheets have no dirty() (also 339)
- internal/web/assets/rules.js:567 — busy state — policy lookup has no busy state or disabled button while the request runs
- internal/web/assets/dashboard.js:51 — busy/error — attention "Confirm" sends a fetch with no busy state, error handling or notice
- internal/web/assets/infra.js:282 — error vs empty — a failed changes read shows "Nothing changed" instead of an error
- internal/web/assets/overview.js:107 — error state — no catch: the hits and "Never matched" panels stay blank on failure
- internal/web/assets/overview.js:243 — error vs empty — a failed log-stats read renders as "Nothing to show yet"
- internal/web/assets/topology.js:33 — error vs empty — failed model reads become an empty graph with no notice
- internal/web/assets/scans.js:58 — next step — Retry-After is read and then dropped (`${when ? '' : ''}`); the error says no next step
- internal/web/assets/rules.js:545 — next step — "Could not move the rule" with no fix; also 548, 551, 574, scans.js:122, activity.js:44, topology.js:116
- internal/web/assets/feedback.js:110 — specific labels — confirm() and ask() (156) default the button to "Continue"
- internal/web/assets/convert.js:98 — specific labels — "Apply" should say what it does, for example "Make hosts"
- internal/web/assets/rules.js:500 — specific labels — "Settings" opens the firewall defaults; call it "Firewall defaults"

## 9 Navigation and state

- internal/web/assets/logs.js:91 — URL state (BUG) — `history` here is the local function at line 31, so replaceState throws; the ?cat= never updates
- internal/web/assets/topology.js:169 — deep link — the graph is drawn only on a sidebar click, so opening #/topology directly or via Back leaves it empty
- internal/web/assets/shell.js:196 — real links — the "Changes" button navigates with location.hash; use `<a href="#/changesets">`
- internal/web/assets/dashboard.js:152 — real links — KPI tiles are buttons that set location.hash (160); no Ctrl+click or middle-click
- internal/web/assets/nav.js:62 — real links — pinned and recent shortcuts are buttons that click the sidebar button
- internal/web/assets/topology.js:156 — real links — the "Flows" button clicks the sidebar tab, and the view is not filtered to the interface
- internal/web/assets/shell.js:113 — real links — palette results are li elements with onclick (105-110); they cannot open in a new tab
- internal/web/assets/rules.js:357 — real links — zone-matrix cells are buttons that rewrite the URL; use links to ?pair=
- internal/web/assets/activity.js:43 — real links — the toast's "Review" action sets location.hash; render it as a link
- internal/web/assets/logs.js:86 — real links — category tabs are buttons; they write the URL by hand
- internal/web/assets/rules.js:376 — history — a view switch uses replaceState, so Back does not restore the previous view (also pair, 360)
- internal/web/assets/scans.js:108 — history — opening a scan uses replaceState while rules.js:400 uses pushState; Back behaves inconsistently
- internal/web/assets/infra.js:339 — URL state — closing the device sheet leaves ?open= in the address (there is no onClose)
- internal/web/assets/topology.js:29 — URL state — site selection and the selected node are not in the address
- internal/web/assets/infra.js:75 — URL state — "Hosts on their ports" toggle not in the URL; logs.js:36 category select neither
- internal/web/assets/shell.js:197 — destructive action — "Roll back" applies at once, with no confirmation or Undo
- internal/web/assets/activity.js:84 — destructive action — "Stop" cancels a running job at once; also scans.js:118
- internal/web/assets/infra.js:307 — destructive action — "Derive it again" deletes the classification at once, with no Undo
- internal/web/assets/dashboard.js:310 — destructive action — "Reset to default" wipes the layout and tile preferences with no Undo; also infra.js:83 Arrange

## 10 Charts and data

- internal/web/assets/charts.js:61 — "View as table" — the four dashboard charts have no Table, CSV or text summary
- internal/web/assets/chart.js:91 — "View as table" — the button is labelled "Table"; the rule names it "View as table"
- internal/web/assets/chart.js:191 — text summary — timeseries panels have no text summary (latest, min, max); the note is usually empty
- internal/web/assets/chart.js:266 — accessible name — the uPlot canvas host has no role=img or aria-label; also charts.js:68
- internal/web/assets/chart.js:199 — table values — table times are raw ISO strings and values unformatted (112); use fmt and Intl
- internal/web/assets/chart.js:108 — table semantics — the "Table" view has no caption, and its header "time" is lowercase
- internal/web/assets/chart.js:307 — meter — the gauge has no aria-valuetext; raw aria-valuenow carries no unit
- internal/web/assets/topology.js:122 — text alternative — the graph has no summary, table view or accessible name
- internal/web/assets/infra.js:100 — text alternative — role=img has the static name "Infrastructure map"; no summary of devices and links
- internal/web/assets/infra.js:386 — table headers — the neighbours table has no thead or th; its columns are unnamed
- internal/web/assets/infra.js:395 — data as table — the ARP table is rendered as one text paragraph
- internal/web/assets/overview.js:45 — live telemetry — "flows now" panels show no update time or stale state
- internal/web/assets/dashboard.js:283 — live telemetry — "Most active" lists show no update time or stale state
- internal/web/assets/topology.js:104 — live telemetry — link rates have no update time and do not show when stale
- internal/web/assets/rules.js:251 — data alternative — the "Lately" sparkline is aria-hidden, so screen readers get an empty column
- internal/web/assets/chart.js:380 — pass — grid and bars give a text summary in the note

## Structure notes

- Components (no data access): sheet.js `Sheet` {open(o)→{head,body,foot,root,close,ask}, close, closeNow, isOpen, root}; feedback.js `Feedback` {ok, error, confirm, ask, banner, unbanner, skeleton, later, updating, busy, announce}; empty.js `Empty` {node, filtered, denied, failed, has, catalogue, purpose}.
- table.js: `TQ` (parse/format/filter/facets/readState/writeState/bytes/bits/ago/absolute…), globals mk, copyText, popup, download, and `dataTable(o)`→{el, set, loading, error, refresh, repaint, open, focusFilter, next, link, text, setText, shows, fit}. Rows are pushed in through set() or the o.remote callback.
- table.js `Prefs` {load, get, set} fetches directly: table.js:259 (GET) and 268 (PUT/DELETE /api/v1/preferences); used by sheet, chart, charts, nav and dashboard.
- chart.js `Charts` {range, picker, panel, timeseries, bars, gauge, tile, grid, top, logLines, empty} fetches itself: chart.js:69 json(), 73 /history, 176 /api/series, 324 logs/histogram, 343 logs/top.
- shell.js (theme, palette, pending bar): fetches at 60, 65, 180 and 208; polls /api/v1/apply every 5 s (228). dashboard.js:332 polls the same endpoint every 10 s.
- Page modules with direct fetch: dashboard.js:15/27/51/332; charts.js:79/91; overview.js:107/177/191/243; scans.js:13/53/121; infra.js:17/90/116/126/269/336/423; topology.js:12/33/96; logs.js:61; diagnose.js:49; activity.js:31/87/156.
- Through config.js api(): rules.js (28 calls, 11 at once at 40-42), convert.js (11, 18-143), wizards.js (12), infra.js:292/300/301/308.
- Live stream consumers: `testudo:snapshot` listeners at activity.js:159, dashboard.js:335, nav.js:114, overview.js:260, rules.js:27, scans.js:187, infra.js:417; global `window.liveSnap` at overview.js:131/254 and rules.js:26.
- Endpoints read by more than one module: /api/v1/runtime (dashboard.js:332, overview.js:107/191, rules.js:41), /api/v1/apply (shell.js:208, dashboard.js:332), /api/v1/history (chart.js:73, charts.js:91), /api/v1/hosts (convert.js:31/40).
- Pane lifecycle is ad hoc: the `testudo:pane` event (overview, scans, infra, diagnose) versus sidebar-click hooks (charts.js:233, dashboard.js:342, topology.js:169). A store should own both pane lifecycle and polling.
