---
type: Architecture Decision
title: "ADR: where UI state lives, and what live data may touch (prompt 14, part B, step 2)"
description: "The third row is only safe if the DOM is never replaced under a mounted view by data."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-26T14:44:49Z"
generated: { by: docs-agent/1, at: 2026-11-26T14:44:49Z }
---

# ADR: where UI state lives, and what live data may touch (prompt 14, part B, step 2)

Status: **approved 2026-11-26** with the recommended answers to QU1–QU3;
built (see As built). Context: [defect 1 in docs/testing/defects.md](../references/audits/webui-defects.md)
and its reproduction `scripts/ui-livestate.mjs` (8 of 56 checks fail
today). The sub-tabs of a section already live in the URL and survive
every push; what resets is (1) the overview pages, which rebuild every
panel on a push, every 30 s and when shown, and (2) every list view, which
`route()` rebuilds on a model change from elsewhere.

## U1. Three homes for state, one rule each

| Home | What goes there | Survives |
| --- | --- | --- |
| **URL** | everything a person chose that a link or a reload should bring back: view, sub-tab, filter text, sort, open object, the sheet's tab, an overview's range and scope, the selected tab of a tabs panel (`?tab.<panel>=gone`) | reload, link, push, model change |
| **Preferences** (server, per user; `Prefs`) | choices that belong to the person, not the link: column order and visibility, last tab of each sidebar entry, density | everything |
| **The mounted DOM and the view instance** | focus, scroll, caret and selection, typed text not yet committed, a panel shown as its table, legend series switched off, hover | push and model change; not a reload |

The third row is only safe if the DOM is **never replaced under a mounted
view by data**. That is the contract in U2.

## U2. The live-update contract

1. **Data handlers write stores, nothing else.** The `/api/live`
   handler, the `/api/v1/events` handler and every timer update a store
   (`components/stores.js`): the live store, a per-kind object store, the
   apply store. They never call `route()`, `paint()`, `show()`, `load()`
   or a renderer.
2. **Views subscribe and update in place.** Each view has `mount(el,
   state)` (builds the DOM once, from the URL) and `update(data)` (patches
   it). `update` sets rows by key (`table.set`, already keyed), sets text
   and attributes, and calls `panel.update(series)` on charts; it never
   empties a container that holds a focusable element.
3. **Only navigation rebuilds.** `route()` runs on `hashchange` and on
   explicit navigation only. A change of the URL's view or scope mounts
   again; a change of filter, sort, tab or open object is handled by the
   mounted view.
4. **Charts keep their tools.** `Charts.panel` returns an object with
   `update(series)`; the Table toggle, hidden series and the tabs panel's
   selection are fields of that object, not of the DOM it rebuilds. The
   overview builds its panel grid once per range and scope and updates the
   panels by ID after that.
5. **Model changes patch.** A change event invalidates the kind's store;
   an open list re-queries with its current filter and sets the rows (the
   filter box, focus and scroll stay). An open sheet whose object changed
   keeps what is shown and says "Changed by <actor> at <time>" with
   **Show changes**; a form in edit keeps what is typed and, on save,
   gets the existing revision conflict with **Review** (the stale marker
   of today, made explicit). A deleted open object shows "Deleted by
   <actor>" instead of closing.
6. **Pause.** A Pause control in the top bar stops the stores from
   handing updates to views (the stores keep receiving); the bar says
   "Paused, 37 updates waiting" and **Resume** applies the latest state
   once. It extends round 2's hold-rows freeze from one table to the
   page (QU3). Pause never stops alerts or the pending-change bar.

## U3. Enforcement

* **Behaviour:** `scripts/ui-livestate.mjs` becomes the layer 7 spec
  (`tests/e2e/live/`, ADR testing T1) and runs on every pull request: on
  every page and wizard it selects an inner tab, filters, sorts, scrolls,
  focuses, types and opens a sheet, then pushes live data and a model
  change through the test hooks, and asserts all of it is unchanged. It is
  the first test that must pass after the fix.
* **Static:** a lint test in `internal/web` (beside `sections_test.go`)
  parses the assets and fails when `route(` is called outside the router
  and navigation, when a store subscriber or an `update` function calls
  `replaceChildren`, assigns `innerHTML` on an element that contains
  inputs, or calls `mount`/`paint`/`show`/`load`. Exceptions need a
  comment naming the reason, which the test lists.
* **Flaky by design is a failure:** the spec waits for the store's
  revision, not for time.

## Order of work (after approval)

Charts `update` and tools state → overview pages on `mount`/`update` →
list views patch on model change (remove `route()` from `onChange` and the
rollback handler) → sheet and form banners → Pause → the lint test →
the cards still drawn by `innerHTML` each push (route watcher, WiFi, NAT
gauge, Sankey) → the spec on every page.

## Questions for approval

* **QU1 Tool state of a panel.** Recommended: the selected tab of a tabs
  panel goes into the URL (a link to "Gone" is useful); the Table toggle
  and hidden legend series live in the panel instance (kept across updates
  and model changes, not across reload). Alternative: all of it in the
  URL (longer addresses, every toggle a history entry).
* **QU2 A model change under an open list.** Recommended: patch the rows
  in place and highlight changed rows for 2 s. Alternative: leave the list
  as it is and show "3 changes, Refresh" (no surprise movement, one more
  click).
* **QU3 Pause.** Recommended: one Pause in the top bar for the page.
  Alternative: Pause per panel and per table only.

## As built

* **Overviews** (`overview-page.js`): the panel grid is built once per
  set of panels, scope and range; a new answer draws again only the panels
  whose data changed, into the same panels. The tabs panel updates in
  place and keeps its tab in the address (`?tab.<panel>=<tab>`, by
  `replaceState`); the attention line is drawn again only when it changed.
  Hidden legend lines live on the chart panel (`p.hidden`).
* **Lists** (`config.js`): a model change sets the open list's rows in
  place (`S.list.refresh`) and marks changed rows for two seconds
  (`set(rows, total, { flash: true })`). The rule table and the views that
  are not lists (history, change sets, service overviews) show "Changed by
  <actor> at <time>. Show the latest" instead and draw again only when
  asked; the rule table's in-place refresh is still open.
* **Sheet**: `Sheet.notice` shows "Changed by", with Show changes, or
  "Deleted by"; a form in edit keeps its text and says that saving shows
  the differences.
* **Pause**: one button in the top bar (`Testudo.setPaused`); subscribers
  that pass `{ always: true }` (the sidebar's alert badges, the jobs'
  activity) and the pending-change bar are never paused.
* **Static check** (`internal/web/livecontract_test.go`): every `route()`
  call carries a `// nav:` reason (11 today, all navigation or the
  operator's own action); live subscribers and the change handlers may not
  call `route()`, `replaceChildren`, set `innerHTML`, `mount` or fill the
  main area. Calling a view's own `load`/`paint` stays allowed, since those
  now update in place. Exceptions: none.
* **Cards** drawn from markup (route watcher, WiFi, session-table gauge)
  are set only when their markup changed; the Sankey is drawn again only
  when its traffic or size changed.
* `scripts/ui-livestate.mjs`: 66 of 66 checks pass (8 of 56 failed before).
  `ui-smoke.mjs` ("every page has a name of its own": Sessions, Settings,
  Roles) and `ui-sheet.mjs` ("j opens the next row") fail the same way on
  main; they are not from this change.
