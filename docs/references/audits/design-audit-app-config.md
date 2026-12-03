---
type: Reference
title: "Vercel Web Interface Guidelines review: app.js + config.js"
description: "Scope: internal/web/assets/app.js (2361 lines), internal/web/assets/config.js (2726 lines), read in full."
status: deprecated
tags: [moved]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Vercel Web Interface Guidelines review: app.js + config.js

Scope: internal/web/assets/app.js (2361 lines), internal/web/assets/config.js (2726 lines), read in full.
Rules: Vercel guidelines + docs/design/Interface-rules.md (project wins: sentence case, `…`, curly quotes, Intl, translate="no", URL state, no confirm(), real links).
Paths are relative to internal/web/assets/. Topics map to sections like this: typography, copy, units and colour go under 6; locale, Intl, translate="no" and data presentation under 10.
Checked and passing: no native `confirm()` anywhere (all go through Feedback.confirm/ask); no `transition: all`/`outline: none` in these files; CSP allows the inline `style=` attributes used (static.go:277).

## 1 Accessibility

config.js:1076 — icon-only button — `×` remove-row button has no aria-label (and no tooltip)
config.js:1075 — form controls need labels — object-list row inputs use `w.input` only; `<th>` is not a label
config.js:1081 — semantic table — empty `<th>` for the remove column has no text or visually-hidden name
config.js:1159 — labels / semantic HTML — `<label>` wraps select plus "+ new" buttons (1111); a label must hold only one labelable control
config.js:1086 — semantic HTML — `<fieldset>` nested inside `<label class=cfg-field>`; invalid content, broken name
config.js:1128 — semantic HTML — checkbox `<label>`s nested inside the outer field `<label>` (label in label)
config.js:1108 — button name — "+ new" announced the same for every ref field; kind only in `title`
config.js:1158 — error association — `mark()` sets text and class but no aria-invalid / aria-describedby
config.js:1160 — required state — required shown as " *" only; no `required`/aria-required on control
config.js:1162 — help association — `<small>` help text not linked via aria-describedby
config.js:1365 — form control label — "Effective value" `<select>` has no label or aria-label
config.js:2000 — form control label — private-key `<textarea>` has no label or aria-label
config.js:2259 — form control label — "Name of a new change set" input is placeholder-only
config.js:2260 — form control label — "Note for the history" input is placeholder-only
config.js:2349 — form control label — join-token `<textarea>` has no label or aria-label
config.js:2534 — form control label — leases filter `type=search` is placeholder-only
config.js:205 — tabs ARIA — `role=tablist` children are plain buttons, no role=tab, no arrow keys
config.js:237 — tabs ARIA — aria-selected removed instead of "false"; set on non-tab buttons
config.js:1389 — tabs ARIA — object tabs lack aria-controls, roving tabindex and arrow-key handling
config.js:1386 — tabs ARIA — Overview/References/History panel container has no role=tabpanel
config.js:1776 — semantic SVG — `role=img` on reference graph hides its `<a>` node links from AT
config.js:1786 — real links — graph's own node links to `#` (dead link in tab order)
config.js:1379 — real links — `pill()` falls back to `href="#"` for unknown kinds
config.js:2154 — focus / aria-live — countdown re-creates "Roll back now" every second; keyboard focus is lost
config.js:2149 — aria-live — `#cfg-pending` (index.html:765) has no role=status; countdown is not announced
config.js:1253 — async announce — save errors land in `#cfg-status` without live region or focus move
app.js:1253 — keyboard handlers — Sankey links/nodes respond to mouse only; not focusable, no keys
app.js:1240 — keyboard / AT — Sankey tooltip shown only on mouseover; content unreachable without a mouse
app.js:2337 — semantic HTML — Sankey filter pill is `span role=button` (index.html:269); use `<button>`
app.js:537 — semantic HTML — grade bar is focusable `<div tabindex=0>` without role; tip only in data-tip
app.js:2003 — disabled + title — reason for disabled "End" lives in `title`; unreachable by keyboard/SR
app.js:1729 — table headers — empty column header `label: ''` for actions (also 2027, 2142)
config.js:1508 — table headers — empty `''` header (also 1799, 2388, 2577); 7 total: `grep -nE "label: ''|, ''\]\.map"`
app.js:562 — decorative icons — `⚠` glyph not aria-hidden; read as "warning sign"
app.js:642 — decorative icons — `&#9888;` glyphs inline in text (also 645, 648, 651, 654)
app.js:675 — decorative icons — ↓/↑ arrows read into the KPI label ("down arrow Download")
app.js:853 — decorative icons — `&darr;`/`&uarr;` in spark values not aria-hidden (also 854, 1959)
app.js:1632 — decorative icons — `●` in live/polled pill not aria-hidden (also 1635, 1104 `⚠`)
app.js:298 — aria-live — probe result written to `#probe-out` `<pre>` without a live region
app.js:2181 — aria-live — snapshot inspect body and error text not announced
app.js:1352 — aria-live — duplicate-IP conflict banner appears silently on push
app.js:1656 — aria-live — `pam-summary` "unavailable" error not announced
config.js:2097 — heading order — inline-create `h4` sits under the sheet/page `h2` (skips h3)

## 2 Pointer and touch

app.js:1256 — gesture-only — Sankey click-to-filter has no tap/keyboard equivalent besides typing a filter
app.js:850 — hover-only info — peak rates live in `title` of a non-focusable div
app.js:908 — hover-only info — threshold explanation in `title` of trend span (also 940, 994, 1699, 2003)
app.js:16 — hover-only info — 16 `title=` tooltips in app.js, 26 in config.js: `grep -nE "\.title = |title: [\`']"`
config.js:1090 — pointer usability — native `<select multiple>` needs Ctrl/Cmd+click; plain click drops selection
config.js:1076 — target size — single-glyph `×` button; no min 24px/44px target guaranteed
config.js:1511 — target size — `↗` home-page link is a one-glyph target beside the name
config.js:1327 — hover-only info — Apply's commit-confirm explanation only in `title` (also 1328, 1687, 2271)

## 3 Performance

app.js:717 — DOM writes per push — KPI rows rebuilt with innerHTML every push, no setHTML diff (also 763, 789, 819)
app.js:1418 — DOM writes per push — WiFi cards innerHTML each push (also 656, 1505, 1640, 1944, 1952, 1972)
app.js:1281 — re-render cost — Sankey is laid out by d3 and replaced in full on every push while visible
app.js:964 — style reads in render — `cssVar()` calls getComputedStyle per interface (852) and per Sankey link/node (1226)
app.js:1218 — layout read in render — `host.clientWidth` read during render; use ResizeObserver
app.js:1233 — layout read — tooltip offsetWidth/offsetHeight read on every mousemove
app.js:2252 — forced reflow — `void dot.offsetWidth` on every push to restart the pulse
app.js:1020 — over-fetch — every "Save as host" fetches all hosts and all host groups
config.js:700 — large lists — up to 2000 rows sent to the client; table.js has no virtualisation
config.js:2538 — large lists — leases render up to 1000 `<tr>` per keystroke, unvirtualised
config.js:1757 — keystroke cost — references filter calls the API on every keystroke, no debounce
config.js:1098 — over-fetch — every ref field re-GETs the whole target kind (loadNames, 435) on each form open
config.js:1625 — serial requests — one awaited `/scans` GET per address in a loop (up to 8)
config.js:2241 — N+1 requests — one GET per change set to draw the change-set view
config.js:39 — request timeout — config `api()` has no timeout; a hung write keeps `writing>0`, held events never flush
app.js:2317 — request timeout — reconnect probe `fetch('/api/me')` has no timeout

## 4 Style consistency

config.js:1088 — ref widget note — reference fields render a native `<select>` (single) or `<select multiple>` (list), 1090
config.js:1100 — ref widget note — multi-kind refs become `<optgroup>`s; options are all names, sorted, self excluded (1096-1099)
config.js:1102 — ref widget note — single ref gets a `-` empty option; no search, no ObjectPicker, no chips
config.js:1107 — ref widget note — one "+ new"/"+ kind" button per kind opens inlineCreate (2077) under the field
config.js:1112 — ref widget note — value read from `selectedOptions`; filter_rule zones patched later by zonesFirst (1207)
app.js:70 — duplicate helpers — two `api()` with different contracts: app throws + 15 s timeout, config.js:39 returns {ok}
app.js:61 — duplicate helpers — `showToast` vs config.js:84 `toast`, both wrapping Feedback
app.js:394 — duplicate helpers — QR rendered twice: app.js renderQR vs config.js:1894 (no role/aria-label there)
config.js:1869 — duplicate helpers — `loadScript` loads unversioned `/static/vendor/qrcode.js`; app.js:376 uses versioned lazy-script
app.js:346 — duplicate helpers — `fmtBytes` (KiB) vs `TQ.bytes` (app.js:1727, 1892) vs decimal `fmt` config.js:2421
app.js:1411 — duplicate code — renderWiFi and renderWiFiDetail (1498) are near-identical card builders
app.js:356 — empty marker — `'-'` for no value (21 in app.js); rule says "—": `grep -nE "'-'"`
config.js:373 — empty marker — `'–'` en dash (also 379, 380, 383, app.js:1242) beside `'—'` at 1606, 2499, 2506, 2513
config.js:1102 — empty marker — `'-'` option text in selects (also 1131, 2383, 2610)
config.js:986 — table consistency — hand-built `cfg-table` without sort/filter/aria-sort (also 1507, 1545, 1798, 2281, 2387, 2426, 2509, 2518, 2546, 2576, 2607)
config.js:2312 — loading state — no Feedback.later in historyView, clusterView 2331, siteFlowsView 2413, leasesView 2526, auditView 2592, integrationsView 354, changeSetsView 2223
config.js:1804 — confirm consistency — Revert in historyPanel is immediate; historyView 2321 confirms first
config.js:535 — confirm consistency — Discard in review sheet is immediate; changeSetsView 2249 uses type-to-confirm
app.js:115 — toast copy — 17 lowercase fragment toasts ("capture started") vs full sentences at 275, 284, 1014: `grep -nE "showToast\('[a-z]"`
config.js:2444 — copy — credentialsCard error says "The rollout did not take the change" (copy-paste)
config.js:2445 — copy — success toast "Done" names nothing
config.js:2155 — markup consistency — buttons without `type="button"` (also 2247, 2263, 2270-2272)

## 5 Layout and responsive

config.js:1776 — overflow — reference graph SVG has fixed pixel width, no viewBox; scrolls at narrow widths
app.js:1218 — JS measurement — Sankey width taken once from clientWidth; stale after resize until next push
config.js:1080 — overflow — object-list inner table inside a form field, no scroll wrapper at narrow widths
config.js:1788 — truncation — graph node text `.slice(0, 30)` cuts without `…` or full value
app.js:1279 — truncation — Sankey labels cut to 34 + `…`; full value only in mouse tooltip
config.js:443 — long/short content — unknown ref shows bare `id.slice(0, 8)` (also 1380, 1739)
app.js:860 — truncation — idle interfaces list shows the rest only in a `title`

## 6 Type and colour

app.js:1353 — sentence case — "DUPLICATE" all caps (also 1740 "BROKEN", 1812 "DEFAULT-DENY", 2050 "capture ON/OFF", 2063 "ERROR:")
app.js:836 — sentence case + ellipsis — "…awaiting first sample": leading ellipsis, lowercase; "Waiting for the first sample…"
app.js:857 — sentence case — lowercase status lines (also 1415, 1431, 1502, 1525, 1805, 1809, 2054)
app.js:291 — loading copy — "running…" lowercase; also 300 "error: " + raw message
config.js:1118 — sentence case — option text "global", "site: ", "node: " lowercase (also 1369 "base value")
config.js:797 — curly quotes — `Create rule "${name}"` button uses straight quotes
config.js:1846 — curly quotes — `${u.kind} "${u.name}"` (also 2376 reason, 2666 change toast)
app.js:1817 — curly apostrophe — "model's" (also config.js:120, 775, 802, 1048, 1515, 1600, 1610, 2357, 2378, 2380, 2463)
config.js:966 — placeholder — no trailing `…` (also 1135, 1138, 1142, 1531, 1756, 2198, 2259, 2260, 2534, 2618, 2644)
app.js:351 — nbsp — number and unit joined by a normal space (16 in app.js, 6 in config.js), e.g. 757, 766, 935, 2000
app.js:358 — units — "12µs"/"3.4ms" without space vs " ms" at 757/766/937
app.js:365 — units — "Gbps"/"Mbps" vs "Mbit/s" at 1449/1540; rule spells "Gbit/s"
app.js:1457 — units — "45%" vs " %" at 768/935 and config.js:989, 2585
app.js:2083 — units — durations "5s", "3m 2s" vs " s" at 2000 and "60 s" config.js:2143
config.js:2154 — units — countdown "Confirming in 5s" without space
app.js:432 — colour tokens — hard-coded `#2a313c` in sparkline baseline; ignores theme
app.js:440 — colour tokens — hard-coded `#d29922` threshold line; rest of file uses cssVar()
app.js:1463 — copy — "pkts" abbreviation (also 1551, config.js:780)

## 7 Motion

app.js:2249 — interruptible/perf — pulse class removed and re-added with forced reflow every push; app.css:1158 has reduced-motion, check `.pulse` there
config.js:2152 — motion/noise — countdown repaints bar and button each second; render once and update only the number
app.js:1281 — motion — Sankey swaps the whole SVG each push; hover state and tooltip jump under the pointer

## 8 Forms and feedback

config.js:1148 — data bug — datetime-local gets UTC ISO `.slice(0,16)` read as local; saves shift by the TZ offset
config.js:1154 — autocomplete — secret field `type=password` with autocomplete "off"; use "new-password" (also 2644)
config.js:1154 — name attribute — no widget input gets a `name` (1124-1154); also 2259, 2260, 2618
config.js:1154 — spellcheck — address/hostname/MAC/key fields keep spellcheck; schema rules known at 900-908
config.js:1154 — inputmode — port and code fields lack `inputmode="numeric"`; 0 occurrences in both files
config.js:1191 — focus first error — `mark()` marks fields but never focuses the first invalid one
config.js:1261 — focus first error — error box only scrollIntoView; focus stays on the button
config.js:1314 — inline errors — JSON parse error is generic, doesn't name or mark the field
config.js:1311 — busy state — Apply (form submit) has no busy state; double submit possible
config.js:530 — busy state — review-sheet Apply has no busy state (also 800, 1036, 1961, 2010, 2021, 2098, 2263, 2272, 2358, 2638, 2648)
app.js:99 — busy state — delegated actions (capture-start 111, pam-request 127, me-passwd 194, td-start 248, settings-save 304) never show busy
app.js:275 — inline errors — missing scan target reported as a toast, not next to `#nmap-target`
config.js:1038 — inline errors — missing key reported via toast (also 1556, 1962, 2013, 2023, 2231, 2649)
config.js:1344 — unsaved changes — full-page editView tracks no dirty state; no beforeunload in any asset
config.js:1365 — unsaved changes — choosing an effective-value scope re-renders the form, dropping edits silently
config.js:1503 — form behaviour — data-mode `<select>` applies a model change on `change`, with no Save or confirm
config.js:2155 — feedback truth — "Rolled back" toast shown without checking the rollback response
config.js:2162 — error copy — "Could not confirm: <status>" omits that the change will roll back and what to do
config.js:2666 — toast flood — one toast per changed object; raw kind ids and straight quotes
config.js:2312 — error state — historyView ignores `!r.ok` and shows an empty History
config.js:48 — error handling — a failed `fetch` rejects out of config `api()`; most callers leave views on skeleton
config.js:2678 — connection state — `/api/v1/events` EventSource has no onerror or "disconnected" indication
app.js:2351 — error handling — logout fetch has no catch/busy; a network error leaves the user stuck
app.js:2233 — error state — a renderer exception only logs to console; the pane silently stops updating
app.js:300 — error copy — "error: " + message, no next step (also 1656 "unavailable: ")
config.js:1807 — error copy — "Could not revert" without cause or next step

## 9 Navigation and state

app.js:41 — real links — sidebar entries are `<button>`s (index.html:82-117); no Ctrl/middle-click
config.js:2708 — real links — sidebar click handler navigates by setting location.hash
config.js:208 — real links — section tab bar buttons navigate in onclick (`location.hash = …`)
config.js:820 — real links — "Open full page" menu item navigates in `run` (also 1440, 1688, 2191, 2491)
app.js:1321 — real links — "Connect with …" uses `window.open` in a menu action instead of `<a href>`
app.js:122 — destructive no confirm — "capture-clear" empties the flow table immediately
config.js:535 — destructive no confirm — Discard deletes the change set immediately; response unchecked
config.js:1961 — destructive no confirm — "Replace the value" kills the old credential at once
config.js:2459 — destructive no confirm — "Replace second factor" invalidates the enrolled authenticator immediately
config.js:2395 — destructive no confirm — "Take vote" demotes a voter (quorum change) on one click
config.js:2403 — destructive no confirm — "Hand over leadership" fires on one click
config.js:1804 — destructive no confirm — historyPanel Revert writes a change immediately

URL-state summary:
- In the hash: section/view (`#/live/<pane>`, `#/<plural>`, config.js:243-248, 302-350); full-page object (`#/<plural>/<id>`, `/new`); open object in the sheet `?open=<id>` (config.js:842-846, pushState); history session (`#/live/history?open=`, app.js:2093).
- Filters/sort/open row in URL via table.js `url` (table.js:384-590): kind lists (config.js:811), service catalog (399), flows (app.js:1063), firewall log (1587), kernel routes (1607), access log (1750), connections (1988), alerts (2036).
- Not in URL (live tables without `url`): subsystems 585, host audit 602, talkers 874/884/889, probe targets 924, DNS 950, devices 1313, neighbours 1364, identities 1562, running rules 1836, chains 1854, kernel rules 1882, NAT 1900, grants 1716, captures 2017, session anomalies/snapshots 2125/2136.
- Not in URL (other state): Sankey metric/top-N/view (app.js:1160-1162, 2346); object detail tab (config.js:1385-1403); references direction/depth/graph/filter (1721); leases filter (2534); effective-value scope (1365); intel lookup term (966); snapshot inspect (app.js:2168); audit/history/site flows have no filter or paging at all (2594, 2314, 2428).

## 10 Charts and data

config.js:358 — Intl dates — `toLocaleString()` with no configured zone or zone shown (20 in config.js, also app.js:1665, 1668): `grep -nE "toLocale(Date|Time)?String\("`
config.js:2610 — logs show zone — audit "Time" has no zone, against the rule (also 2319 history, 1802 object history)
config.js:731 — Intl consistency — forces `hourCycle: 'h23'` here and 1928 only; others use the browser default
app.js:2180 — raw timestamps — snapshot title shows raw `r.ts` (also app.js:2062 last_send, config.js:1921/1923 expires)
app.js:2157 — format consistency — TQ.absolute/TQ.ago used here and config.js:1482, 1635, but toLocale* elsewhere
app.js:351 — Intl numbers — `toFixed` with hand-written units (26 in app.js, 4 in config.js) instead of Intl.NumberFormat
app.js:870 — Intl numbers — bare `toLocaleString()` ignores the admin's locale setting (9 in app.js, 22 in config.js)
app.js:1435 — translate="no" — SSID/BSSID/MAC/iface names lack it; 0 occurrences in either file
config.js:466 — translate="no" — addresses, device names, IDs and rule names in tables and pills lack it
app.js:427 — chart text alternative — sparklines are aria-hidden; trend only in hover `title` (908)
config.js:513 — chart text alternative — block-char spark (`▁▂▃`) is read out glyph by glyph; no label
app.js:1228 — chart summary — Sankey has aria-label only; no "View as table" link to the flows table
app.js:2251 — Live label — "live" indicator has a stale state (2269) but no last-update time (also 1632)
config.js:2428 — silent truncation — site flows `.slice(0, 200)` never says "200 of N"
config.js:2538 — silent truncation — leases `.slice(0, 1000)` without a count or paging
config.js:1625 — silent truncation — host discovery shows the first 8 addresses / 5 scans (1634) unannounced
config.js:2594 — data volume — audit fixed at `limit=300`, history at 50 (2314); no paging or filter
config.js:666 — pluralisation — "1 peers" (also 1417 "1 objects", 2425 "flows")
