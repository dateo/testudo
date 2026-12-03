---
type: Architecture Decision
title: "ADR 0006: One table and one way to render in the web console"
description: "The console renders two ways (audit, F1): the live views write HTML strings into fixed elements (app.js, 58 innerHTML writes), the model pages build nodes with el() (config.js, rules.js, wizards.js)."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-22T11:56:08Z"
generated: { by: docs-agent/1, at: 2026-11-22T11:56:08Z }
---

# ADR 0006: One table and one way to render in the web console

Status: accepted (option A), 2026-11-22.

## Context

The console renders two ways ([audit](../references/audits/webui-audit.md), F1): the live
views write HTML strings into fixed elements (`app.js`, 58 `innerHTML`
writes), the model pages build nodes with `el()` (`config.js`,
`rules.js`, `wizards.js`). Lists are bare tables, and live tables are
replaced on every push, so scroll, selection and focus are lost (F2, F3).

The next round needs one table for every list: sorting, `field:value`
filters, columns per user, state in the URL, rows as links, primary–
detail, keyed in-place updates at 50 per second, freezing while the
operator works in it, windowing for 10,000 rows. It must keep ADR 0005's
constraints: no runtime build, no CDN, offline, `script-src 'self'`
without `eval`, logic behind the API so the TUI and CLI can follow.

Whatever is chosen, the parts that make the table trustworthy are ours to
write: keyed updates of visible rows, the freeze, the URL state, the
per-user preferences, the toolbar. No library below does them for a
vanilla page.

## Options

**A. Stay vanilla; one rendering helper; our table module plus
TanStack table-core 8.**
`el()` stays the only way to make nodes; a `keyed(parent, items, key,
make, update)` helper updates lists in place. `table.js` holds the
toolbar, filter tokens, URL state, windowing (fixed row heights, about 60
lines) and keyed rows. `@tanstack/table-core` 8.21.3 (MIT, one minified
UMD file, 58 KB, 15 KB gzipped, no dependencies) supplies the row models:
multi-column sort, filters, facets with counts, selection, column
visibility, order and width. The live views move from `innerHTML` to the
table one page at a time.

**B. Preact 11 with htm, vendored, no build.**
`htm/preact/standalone` is one ES module (about 5 KB gzipped) with
components, hooks and keyed reconciliation; htm parses tagged templates
at run time without `eval`, so the CSP holds. Keyed diffing comes free.
Every page would be rewritten as components so that one approach
remains: the 2,600 lines of `app.js` and also the 1,700 lines of
`config.js`, `rules.js` and `wizards.js` that already work with `el()`.

**C. React (or Preact) with a build at development time, output
committed.**
JSX, the component ecosystem (TanStack's React adapters, a virtualiser).
A Node toolchain becomes part of the repository; the embedded output must
be reproducible and checked in CI; a change to the console needs the
toolchain.

| | A | B | C |
| --- | --- | --- | --- |
| New library code, gzipped | 15 KB (table-core) | about 5 KB (Preact and htm) | about 45 KB (React and React DOM) |
| Rewrite of working pages | none; live views move to the table | all pages | all pages |
| Toolchain | none | none | Node, bundler, lockfile, CI check |
| CSP and offline | unchanged | unchanged (htm without `eval`) | unchanged once built |
| Keyed updates | our helper (about 80 lines) | built in | built in |
| Risk | our diffing has bugs we must test | two paradigms during a long migration | build drift, supply chain, contributors need the toolchain |
| Effect on TUI and CLI | none: logic stays in `/api/v1` | none | none |
| Effort, table and live views | about 3 weeks | about 5 weeks | about 6 weeks |

The effort figures are for one person and include the tests the brief
asks for; they are estimates to compare the options, not a plan.

## Decision

Option A. The hard parts are the same in every option and the console
already has one good way to build nodes; a framework would add a second
paradigm for months to gain a diff of about 80 lines. table-core 8 is in
maintenance while 9 is current, but 8 is stable, has no dependencies and
ships as one file; if 9 gains a single-file build, the swap is inside
`table.js`.

Not decided here: no framework is introduced. If the console later needs
components beyond tables (a rule editor with drag and drop across
groups, a form designer), option B is the one to reopen, because it keeps
the no-build constraint.

## Consequences

* `vendor/table-core.js` with its licence, pinned by version and an
  integrity check in `vendor/README.md`.
* `table.js` and `keyed()` get unit tests (sort, filter tokens, URL state,
  keyed updates) run in Node, and Playwright tests for keyboard use and
  for scroll and selection surviving live updates.
* `app.js` shrinks page by page; a check fails when a new `innerHTML`
  write to a table body appears.
* Per-user preferences (columns, filters, dashboard layout) need an API:
  `GET/PUT /api/v1/preferences/{key}`, stored with the user and
  replicated like the user.
