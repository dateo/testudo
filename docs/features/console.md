---
type: Feature
title: "The web console"
description: "The web console: a client of the model and the live views that runs offline, its principles, look, object pattern, tables, activity centre and Overview."
status: stable
tags: [features, feature]
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# The web console

The console is a client of `/api/v1` (the model, changes, status) and
`/api/live` (pushed live views). Everything it changes goes through the
model's change path: a draft, its difference, a commit, a confirmation
within 60 seconds or the rollback. It runs offline, without a build step,
under a strict Content-Security-Policy. Libraries and structure:
[ADR 0005](../decisions/0005-console-libraries.md).

**The design is specified in [docs/design/](../development/design-system/README.md)**, the
Testudo Console Design System: tokens, components, vocabulary, the laws
of UX, the Taste rules and the Review gate every change passes. Where this
page and the guide disagree, the guide wins. How the console follows it,
and what is still open: [docs/design/adr-rollout.md](../decisions/0020-design-system-rollout.md)
and [docs/design/audit.md](../references/audits/design-audit.md). The component gallery is at
`/console/_gallery` for administrators.

## Principles

* **Visibility first.** The network quality grade, live flows, the Sankey
  and the topology stay at the front; every object shows what it does now
  (hits, state, last use) next to how it is configured.
* **One pattern for every object.** A list and a detail with the same
  tabs (Overview, Configuration, References, Live, History), the same
  actions, the same pills.
* **The system carries the complexity** (Tesler): defaults, suggestions of
  existing objects, wizards that make several objects as one change.
* **Visible state** (Nielsen): the pending change and its countdown, drift,
  health, who is signed in and what they may do, are always in sight.
* **Nothing hidden by permission**: what a user may not do is shown
  disabled with the reason.
* **Accessible**: keyboard everywhere, visible focus, colour never alone
  (severity has an icon and a word), WCAG 2.2 AA contrast in light and dark.

## Look

The console is the TUI's sibling and looks like it. The rules, all in
`internal/web/assets/app.css` (tokens for both themes at the top):

* **Sections are framed like the TUI's panels**: a rule with a corner
  tick, the title set on the rule, the section's tools at its right end.
  No boxed cards, no shadows on the page; only what floats (menus,
  dialogs, toasts) is raised.
* **Colour means state.** Controls, selection, focus and the brand are
  ink. Green, amber and red are ok, warning and failure; blue draws data.
  A healthy screen is nearly monochrome: what is coloured needs a look.
* **States are square LEDs** before a word (port lights), not tinted
  pills. Critical is the one state that fills.
* **Figures are readouts**: label, figure in the condensed face, one line
  of context, a vertical rule between them. A zero or "none" is drawn
  quiet.
* **Type**: IBM Plex Sans Condensed for titles, navigation, column heads
  and figures; IBM Plex Sans for prose and forms; IBM Plex Mono only for
  what a machine reads (addresses, ports, keys, IDs). Sentence case,
  no tracked capitals, no middle-dot strings.
* **One control height** (30 px, 26 px compact); radii by what a thing
  is: 3 px controls, 6 px floating surfaces, none for sections.

## The context bar

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ ☰  Firewall › Rules      [scope: all sites ▾]  [ Search  Ctrl K ]            │
│                     ● 2 changes pending · confirm in 0:47 [Diff] [Confirm] [Roll back] │
│                                               ● healthy   alice · admin  ◐ ⇅ │
└──────────────────────────────────────────────────────────────────────────────┘
```

Search finds objects by name, address or port across every kind, pages,
and the addresses of live flows. ◐ switches light and dark, ⇅ comfortable
and compact; both are kept per browser.

## The object pattern

```text
List                                              Detail (drawer or page)
┌ Aliases ───────────── [filter… ] [Columns ▾] [+ New] ┐  ┌ alias  office-nets ─────────────┐
│ ☐ Name         Type     Entries      Used by  State   │  │ Overview Configuration References│
│ ☐ office-nets  network  10.1.0.0/16  4 rules  active  │  │ Live History                     │
│ ☐ dmz-hosts    host     3            1 rule   pending │  │  Used by: ▸ rule allow-web       │
│ …  (virtualised, 10,000+ rows)                        │  │           ▸ nat publish-web      │
│ [Disable] [Delete] [Export CSV/JSON]  (with selection)│  │  Uses:    –                      │
└───────────────────────────────────────────────────────┘  │  [Edit] [Clone] [Delete…]        │
                                                           └──────────────────────────────────┘
```

* Delete shows what refers to the object first; a referenced object
  cannot go until the references do.
* Objects appear everywhere as pills: type, name, a card with key facts
  on hover, the detail on click.

## Tables

Every list is one table (`table.js`, [ADR 0006](../decisions/0006-console-tables-and-rendering.md)):
object lists, live views, history, logs, leases, peers.

* **Toolbar**: filter with chips, quick filters with counts, the count,
  the live state and Pause, Columns, Export, the primary action at the
  end. With rows selected, a bulk bar takes its place (several deletions
  are one change, through a change set).
* **Filter terms**: free text, `field:value`, `-field:value` to exclude,
  `a,b` for any of, `"two words"`; addresses match by containment
  (`src:10.1.0.0/16`), ports by range (`port:1000-2000`), numbers and
  durations by comparison (`hits:>1000`, `age:<5m`), `used:0` finds
  unused objects. A click on a value offers filter to this, exclude
  this, copy.
* **The address** holds the terms, the sort (`sort=-hits,name`, shift-
  click for a second key) and the open row; the user's preferences hold
  columns and their order (`/api/v1/preferences`, server-side).
* **Rows are links**; ↑↓ move, Enter opens, Space selects, `/` filters.
  An object opens beside its list, which keeps its scroll; back closes
  it.
* **Live tables** update rows in place by key; while the pointer is in
  them, a row is selected or text is selected, rows hold still (values
  still change) and new rows wait behind a button; Pause stops all.
  Long lists keep only the rows in view in the page.
* **Cells**: units and tabular figures, addresses in mono with Copy,
  long values cut in the middle with the whole on hover, times as "4 min
  ago" with the absolute time and zone on hover.

## Activity centre

The header's activity button holds the node's long tasks (`activity.js`,
[ADR 0012](../decisions/0012-discovery-jobs.md)): a ring while one runs, a dot
when one ended that the user has not looked at. The tray lists running
jobs with their step, progress, time and Stop, then the day's finished
ones with their result and a link to it. A job the user started that
ends while they are elsewhere in the console says so in a toast (with
Review), or in an error notice when it failed.

## The Overview

Every overview is the one OverviewPage template
(docs/design/components/OverviewPage, ADRs O1 to O7 in
docs/design/dashboards/adr-overviews.md): a header with the scope and the
time range (1 h, 24 h, 7 days or Custom, kept in the address), one
attention line (only what is not fine, or one green line), exactly four
KPI tiles, and at most two rows of panels (the Overview has three). Each
overview is a definition in `internal/overview/defs/` and is answered by
one request, `GET /api/v1/overviews/<area>`.

- **Overview** (Home): Needs you, Sites, the last 24 hours with the
  committed changes marked, what is different since your last visit
  (new, gone and changed devices, services, tunnels, certificates, lists,
  countries and networks), and the areas' state. When nothing needs
  attention it shows its quiet rows: what was resolved, what is coming up
  (certificates and temporary rules that end within 7 days), what is
  different.
- **Compare sites** (shown with two sites or more), and an **Overview**
  tab in each of the 24 areas that have one (System › Settings calls its
  own **Integrations status**).
- **Anomalies** (Logs & monitoring › Logs › Anomalies): a deviation from the weekday-hour
  band of the last four weeks, grouped, with its likely cause (a change
  in the 15 minutes before), Roll back when that change is the latest,
  and Acknowledge, Expected, Not caused by this, Useful or Noise, each
  audited and undoable.

### Wall mode

`/console/wall` (or `?wall=1` on the Overview) shows one overview at a
time, dark and read-only, in the guide's wall type (18 px at the least),
turning through the overviews chosen for the screen, with the time it
was last updated and a warning when that is more than two minutes ago.
A screen shows a pairing code; an administrator enters it under **System ›
Users & authentication › Wall displays**, **Pair a display** (name, site, overviews,
seconds per overview). The screen then holds a cookie that reads only
its overviews (`GET /api/v1/overviews/<area>`) and nothing else; deleting
or disabling the display signs it out. A session that may change things
is not shown a wall: it is asked to pair a display. A user whose role only
reads may open the wall with their own session.

### Morning summary

**System › Settings › Node settings**, group **Morning summary**: at "Send at" (local time, the node
settings' time zone) the cluster's leader sends what the Overview says
for the last 24 hours: its green line when all is quiet, else what needs
attention, then the four figures and the first entries of its lists. By
mail (server, user, a credential for the password, sender, recipients)
and by webhook (a JSON POST whose `text` Slack and Mattermost show; a
credential presents a token as its type says). A summary missed by more
than 30 minutes is not sent late. **System › Settings › Integrations**
shows its state and **Send now**; `GET /api/v1/summary` shows it as it would go out.

## More about the console

- [Where each object lives](console-navigation.md): the navigation by task.
- [The rule table and the wizards](console-rules-and-wizards.md).
- [Empty states](../development/design-system/empty-states.md): the component and its catalogue.
- [What is built, laws, words and tests](../development/console-status.md).
