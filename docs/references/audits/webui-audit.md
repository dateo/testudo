---
type: Reference
title: "Web console audit"
description: "Audit of the console as of commit 43a7c8e (the look of webui.md applied), before the table, live-view and dashboard work."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T13:17:55Z"
generated: { by: docs-agent/1, at: 2026-11-22T13:17:55Z }
---

# Web console audit

Audit of the console as of commit `43a7c8e` (the look of
[webui.md](../../features/console.md#look) applied), before the table, live-view and
dashboard work. It is the baseline the next round is measured against.

## Method

* `scripts/ui-smoke.mjs`: 11 of 11 checks pass in light and dark, no
  script errors.
* `scripts/ui-shots.mjs` took every page and the states a page list does
  not reach (object list, detail, new object, change sets, a wizard, the
  search) in light and dark: 72 pictures in `docs/images/audit/`
  (`<page>-<theme>.png`; the directory is not committed, run the script
  to make them).
* The code of `internal/web/assets` was read for each finding below; the
  counts are from that code.
* Severity: **S1** risks a wrong change or blocks a task, **S2** slows or
  confuses daily work, **S3** polish.
* Heuristics are Nielsen's ten, by number: H1 visibility of system
  status, H2 match with the real world, H3 user control and freedom, H4
  consistency, H5 error prevention, H6 recognition over recall, H7
  flexibility and efficiency, H8 aesthetic and minimal design, H9 help
  with errors, H10 help and documentation.

## Findings of the brief, checked

| # | Finding | Holds? | Evidence |
| --- | --- | --- | --- |
| F1 | Two UI generations | Yes | `app.js` writes `innerHTML` 58 times (11 more through `setHTML`) into the 30 fixed `data-pane` sections; `config.js`, `rules.js`, `wizards.js` build with `el()`. `dashboard.js` opens pages by clicking hidden tabs and sets `location.hash` in a `setTimeout`. |
| F2 | Object lists are bare tables | Yes | `listView` (`config.js:278`): rows are `<tr onclick>` (line 370), no sort, filter, column choice, selection or bulk action; every kind shows Scope and Version; empty state "No objects yet." |
| F3 | Live tables rebuilt on every push | Yes | Flows, devices, talkers, interfaces, neighbours, alerts replace their `tbody` per push; scroll, hover, selection and focus are lost. |
| F4 | Copy reads like generated prose | Yes | 21 pages open with a dim paragraph; 26 messages are a bare "failed"; the intel lookup prints `JSON.stringify` into a `<pre>` (`config.js:394`), the probe output too (`app.js:288`). |
| F5 | Dashboard without hierarchy | Yes | 20 tiles of equal weight in five groups, no time range, no baseline, no "what first"; layout in `localStorage` per browser. |
| F6 | Sameness | Partly | The look pass gave sections one frame; it is now one consistent frame for everything, so nothing leads. |

## More findings from this audit

| # | Finding | Sev. | Heuristic | Evidence |
| --- | --- | --- | --- | --- |
| A1 | The main pages are not in the URL. Switching pages clears the hash (`config.js:149`), so back leaves the console, reload lands on the dashboard, a link cannot name a page. | S1 | H3 | any page |
| A2 | Three ways to say what is live: the pending bar, the per-page "Apply immediately / into a change set" select, and the "Applied. Confirming in 2s" banner. The select and its sentence repeat on all 21 model pages. | S1 | H1, H4 | `firewall-*.png`, `nat-*.png` |
| A3 | A new rule's form does not show where the rule lands. Order is an empty number field; every rule in the sample shows order 0. | S1 | H5 | `object-new-*.png`, `firewall-*.png` |
| A4 | The rule form asks for Direction (in, forward, out) before the zones; operators think zone to zone. | S2 | H2 | `object-new-*.png` |
| A5 | Times in four formats: `11:33:36` (alerts), `2026-11-22T11:33:26+01:00` (history, audit), `11:16:08 AM` (banner), "4s" (uptime); no zone shown, nothing absolute on hover. | S2 | H4 | `alerts-*.png`, `history-*.png`, `health-*.png` |
| A6 | Truncation without a way to the full value: session IDs end in `…` (`shortID`), interface addresses run off the right edge. | S2 | H6 | `history-*.png`, `ifaces-*.png` |
| A7 | Native `confirm()` in 10 places; the new-object `<dialog>` opens over a form, so a form can stack on a form. | S2 | H3 | `config.js:857` |
| A8 | Search loads every list of every kind into the browser on first use (`shell.js:63`); fine at 100 objects, not at 10,000. | S2 | H7 | `search-*.png` |
| A9 | Health lists 18 subsystems, 16 of them "ok", in the same weight as the two that are not. | S2 | H8 | `health-*.png` |
| A10 | Topology draws zones and the node with labels several times the page's type size and no links; Fit zooms to fill. | S2 | H8 | `topology-*.png` |
| A11 | The neighbour table fills with multicast `NOARP` entries ahead of real hosts. | S3 | H8 | `devices-*.png` |
| A12 | Multi-selects are native `<select multiple>` (rule sources, nested aliases); an alias's own form offers the alias as its own nested alias. | S2 | H5 | `object-detail-*.png` |
| A13 | A new rule is not enabled by default; its checkbox starts empty. | S2 | H5 | `object-new-*.png` |
| A14 | Kind names mix cases and words: "New Filter rule", "Filter rule" (search), "Rules" (tab), "filter-rules" (search hint). | S3 | H4 | `object-new-*.png`, `search-*.png` |
| A15 | Row actions as a column of "Open" or "Scan" buttons instead of the row being the link. | S3 | H8 | `history-*.png`, `devices-*.png` |
| A16 | Flows show 0 packets and 0 bytes for most rows and name the ends A and B, not by zone or role. | S2 | H2 | `flows-*.png` |

## Per page

Problems by page, with the classic mistake (M1 to M14, below) where one
applies. Pictures: `docs/images/audit/<page>-<theme>.png`.

| Page | Problems | Mistakes | Sev. |
| --- | --- | --- | --- |
| Dashboard | 20 equal tiles, a cumulative "Session" byte count, no time range, no baseline, no change markers; problems sit among healthy figures | M11 | S1 |
| Topology | oversized labels, no links drawn on a single node, explanation as a sentence in the toolbar | M5 | S2 |
| Flows | rebuilt per push; A/B ends; zeros; no pause; no "filter to this"; no link to the rule that let it through | M10, M7 | S1 |
| Devices | three tables with paragraphs; "scan first" as a cell value; multicast noise; per-row Scan buttons | M10 | S2 |
| Talkers | rebuilt per push; no time range | M10, M11 | S2 |
| Alerts | time without date or zone; no state (new, seen, cleared); no link to what raised it; substring filter only | M10, M12 | S1 |
| History | ISO strings with offset; truncated IDs; "Open" buttons; raw JSON for a snapshot | M7, M12 | S2 |
| Health | 16 "ok" rows drown 2 problems; the audit log uses another time format | M11, M12 | S2 |
| Probes, TCPDump | forms with paragraphs; probe output dumped as JSON | | S2 |
| Firewall | apply-mode select and sentence; the rule table is the best page but shares nothing with the other lists; order 0 everywhere; Running state repeats the rules as loaded | M2, M4 | S1 |
| NAT | "No objects yet." with no next step; no link from a NAT rule to the filter rule it needs | M3 | S2 |
| Objects | bare list; Scope and Version columns; no "unused" filter | M3, M6 | S2 |
| IPS & early drop | bare lists | M6 | S2 |
| Intelligence | the lookup prints JSON; a sentence of syntax examples as the intro | | S2 |
| Service catalogue | static table without filter | M6 | S3 |
| Interfaces | addresses overflow the row; paragraph explaining badges | M7 | S2 |
| Routing, DHCP & DNS, WiFi | bare lists plus live tables rebuilt per push | M6, M10 | S2 |
| VPN & fabric | seven zero tiles in large type when no tunnel exists | M11 | S2 |
| Load balancer, Certificates | bare lists; certificate expiry not sorted first | M6 | S2 |
| Users & sign-in, Access, Guests | bare lists; access log rebuilt per push | M6, M10 | S2 |
| Integrations | the best-structured page; state words without "since" | | S3 |
| Cluster & HA | a single node shows one sentence about flags; the rollout and fencing pages are bare lists | | S3 |
| Changes | change sets, history and audit as separate tabs with different tables; the change-set form is one input across the page | M2 | S2 |
| Settings | node switch and account forms mixed with explanatory text | | S3 |
| Object detail | Overview, Configuration, References, History are right; the detail replaces the list (no primary-detail); native multi-selects | M1, M7 | S2 |
| Wizard | step numbers and the summary are right; it is a modal over the page it changes | M1 | S3 |
| Search | right shape; loads everything on first use | | S2 |

## The fourteen classic mistakes

Where the console stands today, and what the next round changes. "Today"
is one of: avoided, partly, present.

| # | Mistake | Today | Where | Plan (see [webui-concept.md](../history/webui-concept.md)) |
| --- | --- | --- | --- | --- |
| M1 | Editing in modals that hide the table; stacked modals | partly | forms replace the list; `+ new` dialog over a form; wizard modal | primary–detail side panel; "create referenced object" inline in the panel, never a second modal |
| M2 | Saved, committed and in effect unclear | partly | pending bar, apply-mode select, banner (A2) | one change bar with three named states (draft, live unconfirmed, confirmed) and one place to choose a change set |
| M3 | No "where used" | partly | References tab and safe delete exist; lists have no "used by" column or "unused" filter | `used:0` filter token and a Used by column on every object list |
| M4 | Rule order without help | partly | shadow flags exist; the form does not show where a rule lands (A3) | the new rule is drafted as a row in the rule table at its position, with what it shadows and what shadows it |
| M5 | Device-centric views | partly | rule table by zone pair; form asks direction first (A4); flows by A/B | zones first in the rule form; flows and logs show source and destination zone |
| M6 | Pagination, lost filters, back resets | present | no URL state for pages (A1), no filters on lists | table state in the URL; per-user saved column and filter state |
| M7 | Truncated values without the full value | present | A6 | middle truncation, full value on hover and focus, copy button |
| M8 | Deep menus, names that change | partly | two levels only; names differ (A14) | glossary, enforced by a test over the UI strings |
| M9 | Errors far from the cause or generic | present | 26 bare "failed" | errors at the field or row, with cause and next step; a test that fails on a bare "failed" |
| M10 | Live views that cannot be paused or linked | present | F3 | keyed updates, pause, freeze on hover or selection, actions from a row |
| M11 | Vanity charts and red/green everywhere | partly | the look pass made healthy quiet; the dashboard still shows totals since boot | attention strip, rates over a time range with a baseline |
| M12 | Mixed time zones and relative times | present | A5 | one time format, absolute time and zone on hover, one zone setting |
| M13 | Destructive changes without preview or who is affected | partly | commit-confirm and rollback exist; deleting shows users; no preview of a change set's effect on live flows | change preview: affected rules, flows seen in the last hour, sessions that would end |
| M14 | Reloads and spinners where data is known | partly | the config pages refetch on every visit; live pages rebuild | cache per kind with background refresh; skeletons only on first load |

## After the second round

Where each mistake stands once the table, the live views, the dashboard
and the copy pass were built (see [webui.md](../../features/console.md)).

| # | Now | How |
| --- | --- | --- |
| M1 | avoided | an object, and a rule, opens beside its list, which stays; a referenced object is made in a section under its field, no dialog stacks |
| M2 | avoided | one change bar; forms say Apply or Add to change set; the per-page select is gone |
| M3 | avoided | every object list has Used by and `used:0`; delete names what still uses the object |
| M4 | avoided | a new rule is drafted at its place in the rule table; its form says where it lands, what shadows it and what it shadows |
| M5 | avoided | rule table by zone pair; the rule form asks From and To first and derives the direction |
| M6 | avoided | every view has an address; filters, sort and the open row are in it; columns and layouts are kept per user on the server; no pagination |
| M7 | avoided | long values are cut in the middle with the whole on hover; addresses, keys and IDs have Copy |
| M8 | avoided | two levels of navigation; the glossary, enforced by a test |
| M9 | avoided | errors name what was being done, the server's reason and what to do; a test fails on a bare "failed" |
| M10 | avoided | live tables hold still while worked in, pause, filter from a value; a logged packet links to its rule |
| M11 | avoided | the attention strip leads; totals since start are gone; charts show rates with a baseline |
| M12 | avoided | one absolute format with zone on hover of every relative time; alert times carry date and zone; one 24-hour clock on charts |
| M13 | avoided | commit and confirm, rollback, bulk delete as one change; the open connections a change would stop are named before it is made |
| M14 | partly | lists keep their rows while refreshing and show skeletons only on first load; the config pages still fetch on every visit |
