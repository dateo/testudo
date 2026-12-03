---
type: Architecture Decision
title: "ADR: Rolling out the Testudo Console Design System"
description: "The console is ~14,000 lines of vanilla JS/CSS/HTML embedded in the Go binary (internal/web/assets/), loaded as classic defer scripts under a strict CSP (script-src 'self')."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# ADR: Rolling out the Testudo Console Design System

Status: **proposed** (Phase 0 of prompt 7; nothing below is built yet).
Supersedes the design parts of prompts 5 and 6. Spec: the files in this
folder (`docs/design/`), copied on 2026-11-23 from the guide artifact.
Findings that motivate each decision: [audit.md](../references/audits/design-audit.md).

## Context

The console is ~14,000 lines of vanilla JS/CSS/HTML embedded in the Go
binary (`internal/web/assets/`), loaded as classic `defer` scripts under a
strict CSP (`script-src 'self'`). It has its own dark-first palette
(72 custom properties in `app.css`), a condensed face, hand-drawn SVG icons,
a server-rendered login page with an animated ASCII banner, a table
component (`table.js` over TanStack table-core), a side sheet (`sheet.js`),
a feedback layer (`feedback.js`), an empty-state catalogue (`empty.js`) and
a chart layer (`chart.js`). Forms are generated from `ui.json` (struct tags,
ADR 0003). The guide replaces the look, the vocabulary and several
interaction patterns, and asks for a component layer with stores.

Constraints that do not move: single binary, no runtime build, no CDN,
offline, strict CSP, business logic in the API (TUI and CLI use it),
schema-driven forms, every vendored asset under `assets/vendor/` with its
licence in `docs/THIRD_PARTY.md`.

## Decisions

### D1. Tokens: one generated file, old variables mapped then deleted

* `internal/web/assets/tokens.css` is **generated** from
  `docs/design/tokens.json` by `go generate ./internal/web/...`
  (a small Go program, `internal/web/tokensgen`). It reproduces the guide's
  `tokens.css` byte for byte for everything the guide emits and adds three
  things the guide's file lacks (see G3/G4 in audit.md, each to be added to
  the guide first):
  1. the dark block a second time under
     `@media (prefers-color-scheme: dark) { :root:not([data-theme="light"]) { … } }`
     so "System" follows the browser (login page rule) while Light stays the
     default for the console;
  2. `color-scheme: light` / `dark` on the same selectors;
  3. one `--type-<style>` font shorthand per text style
     (`--type-label: 500 13px/18px var(--font-sans)`), so component CSS can
     write `font: var(--type-label)` instead of raw sizes.
  A test fails when `tokens.css` is stale (same pattern as `ui.json`).
* Font URLs are rewritten to `/static/fonts/…`.
* `tokens.css` is the first stylesheet on every page (console, login,
  portal, gallery). `<meta name="theme-color">` per theme from `bg-page`.
* **Mapping, old → new** (old names whose meaning changes are marked ⚠;
  they are renamed mechanically in one commit per stylesheet, then the old
  definitions are deleted):

| Old | New | Note |
| --- | --- | --- |
| `--bg` | `--bg-page` (page), `--bg-surface` (cards, sheet, table) | old value was used for both; split by selector |
| `--bg-card`, `--bg-row`, `--bg-input` | `--bg-surface` | |
| `--bg-elevated` | `--bg-surface` + `--shadow-md` (popovers), `--bg-subtle` (toolbars, table head, sheet foot) | |
| `--bg-row-alt` | none | no zebra rows in the guide |
| `--bg-sunken` | `--bg-sunken` | same name, new value |
| `--bg-hover` | `--bg-hover` | |
| `--bg-sidebar` | `--nav-bg` | |
| `--border`, `--border-soft` | `--border` | |
| `--border-strong` | `--border-strong` | |
| `--fg` | `--fg` | |
| `--fg-muted` ⚠ | `--fg` or `--fg-muted` | old value was nearly `fg`; decided per use |
| `--fg-dim` | `--fg-muted` | 99 uses |
| `--fg-faint` | `--fg-subtle` | captions, units, timestamps only |
| `--brand` ⚠, `--brand-hover`, `--brand-ink` | same names | old brand was monochrome white/ink; new brand is blue. Every primary button, link and focus ring changes colour |
| `--tint-brand`, `--line-brand` | `--brand-soft`, `--brand` | |
| `--accent`, `--accent-strong`, `--tint-green`, `--line-green` | `--success`, `--success-soft` | |
| `--accent-blue`, `--tint-blue`, `--line-blue` | `--brand`, `--brand-soft` (info) | |
| `--accent-yellow`, `--accent-orange`, tints, lines | `--warning`, `--warning-soft` | orange has no meaning of its own in the guide |
| `--accent-red`, `--err`, `--tint-red`, `--line-red` | `--danger`, `--danger-soft` | |
| `--accent-pink`, chart palettes in `charts.js`/`chart.js` | `--chart-1` … `--chart-8` | fixed order per zone/interface |
| verdict colours in rules/logs | `--verdict-allow/-block/-reject/-inspect` | |
| `--sp-1` … `--sp-8` | `--space-1` … `--space-8` | same values |
| `--r-sm` 3px, `--r-md` 3px, `--r-lg` 6px, `--r-pill` | `--radius-sm` 4, `--radius-md` 6, `--radius-lg` 10, `--radius-pill` | rounder everywhere |
| `--shadow-1`, `--shadow-2`, `--shadow-pop` | `--shadow-sm`, `--shadow-md`; sheet and dialogs `--shadow-lg` | |
| `--font-ui` | `--font-sans` | |
| `--font-cond` | `--font-sans` | condensed face and its two woff2 files deleted |
| `--font-mono` | only via `.data` / `--type-data` | |
| `--fs-2xs` 11, `--fs-xs` 12 | `caption` | |
| `--fs-sm` 12.5 | `data` (technical values) or `table` | |
| `--fs-md` 13 | `table` or `label` | |
| `--fs-base` 14 | `body` | |
| `--fs-lg` 16 | `section-title` | |
| `--fs-xl` 26 | `page-title` 22 or `kpi` 28 | |
| `--fs-2xl` 56 | none | login banner removed |
| `--ease`, `--t-fast` 100ms, `--t-med` 160ms | `--ease-ui`, `--duration-out`/`--duration-press`, `--duration-in`/`--duration-panel` | |
| `--sidebar-w` 220, `--topbar-h`, `--content-max` 1520 | `--sidebar-w` 248, `--topbar-h`, `--content-max` 1600 | |
| `--ctl-h` 30 | `--control-h` 32, `--control-h-sm` 28 | |
| `--focus-ring` (box-shadow) | `outline: 2px solid var(--focus); outline-offset: 2px` on `:focus-visible` | |
| `--line`, `--sheet-top` | none | used but never defined today (bugs) |

* **Cascade layers** carry the migration: `@layer tokens, legacy, components, pages;`
  the old stylesheets are imported into `legacy`, the ported `bundle.css`
  into `components`, per-page rules into `pages`. The 30 class names that
  exist in both the old CSS and the bundle (`btn`, `badge`, `sheet`, `tab`,
  `pill`, `card`, `dot`, `empty`, …) therefore resolve to the guide's rule
  deterministically from day one, and old rules are deleted as each
  component moves (Phase 5 deletes the `legacy` layer).
* **Token lint** (`internal/web/lint_test.go`, run by `go test` and CI):
  outside `tokens.css`, CSS and JS style strings may not contain colour
  literals (hex, `rgb()`, `hsl()`, named colours other than
  `transparent`/`currentColor`), `border-radius` / `box-shadow` / `font-size`
  / `font` / `transition` / `animation` durations without `var(…)`,
  `transition: all`, or `outline: none` without a `:focus-visible`
  replacement in the same rule set. Sizes in px for layout stay allowed.
  An allow-list names vendored files only.

### D2. Fonts, icons, assets

* **Fonts**: the guide's five woff2 files from `docs/design/fonts/`
  (Fontsource, `@fontsource-variable/ibm-plex-sans` Latin + Latin Extended +
  italic, `@fontsource/ibm-plex-mono` 400/500) replace the eight files in
  `assets/fonts/`; the two condensed files go. Preload the Latin Sans file.
  Weights in use: 400, 500, 600 only (lint).
* **Icons**: Lucide (ISC) as one SVG **sprite**,
  `assets/vendor/lucide/sprite.svg`, holding only the icons the
  Iconography catalogue names plus the UI icons the components use
  (`chevron-*`, `x`, `more-horizontal`, `search`, `loader-circle`, …).
  It is generated from a pinned `lucide-static` release (exact version in
  `vendor/README.md`, at least two weeks old, containing every catalogue
  name) by `tokensgen` and committed. Use:
  `<svg class="ico" aria-hidden="true"><use href="/static/vendor/lucide/sprite.svg#shield"/></svg>`
  — same origin, so the CSP holds. One `Icon(name, {size, label})` helper;
  a test fails on an icon name not in the catalogue or on any inline
  `<svg>` in `assets/` outside the sprite, the logo files and chart output.
* **Logos**: the Logos and dateo groups are copied to
  `assets/brand/` (favicon = `testudo-symbol-small.svg`; sidebar header =
  reversed symbol; login = `testudo-horizontal-by-dateo-reversed.svg` on the
  brand pane per LoginPage; About = stacked lockup + `dateo-horizontal`).
  `favicon.svg` is replaced. `docs/THIRD_PARTY.md` gains IBM Plex (OFL 1.1,
  new files) and Lucide (ISC).

### D3. Component modules

* `internal/web/assets/components/` holds one **ES module** per guide
  component (`button.js`, `status-badge.js`, `object-pill.js`,
  `object-picker.js`, `data-table.js`, `side-sheet.js`, `wizard.js`,
  `overview-grid.js`, `kpi-tile.js`, `chart-panel.js`, `topology-view.js`,
  `form-field.js`, `empty-state.js`, `feedback.js`, `loading.js`,
  `icon.js`, `logo.js`) plus `dom.js` (the `el()` helper and event
  delegation) and `index.js`. Modules are allowed by `script-src 'self'`,
  need no build, and execute in document order with the existing `defer`
  scripts.
* During the migration `index.js` also publishes `window.Testudo.ui` so the
  classic scripts (`config.js`, `app.js`, …) can use components page by
  page; Phase 5 converts the remaining pages to modules and removes the
  bridge.
* API shape follows `components/index.d.ts` and Component architecture:
  compound regions as properties (`SideSheet.Nav`, `.Header`, `.Tabs`,
  `.Body`, `.Footer`; `DataTable.Toolbar`, `.BulkBar`, `.Table`, `.Footer`;
  `Wizard.Steps`, `.Step`, `.Review`, `.Done`); explicit variants
  (`ViewSheet`, `EditSheet`, `WizardSheet`; `KpiTile` and `KpiTile.Link`;
  Button `variant` enum); at most two boolean options; children (nodes)
  into regions, no `render*` callbacks; an empty region is omitted.
  Every component renders loading, empty, error, disabled and read-only
  through `LoadingStates`, `EmptyState` and `Feedback` only.
* `table.js` (TanStack core, ADR 0006) becomes the engine inside
  `DataTable`; `sheet.js`, `feedback.js`, `empty.js` and `chart.js` are
  absorbed into their components (their behaviour, tests and the
  empty-state catalogue keys survive; their markup changes).
* `index.d.ts` in this folder stays the contract; `jstest` gains a check
  that every exported component appears there.

### D4. Stores

```js
// components/store.js
createStore({ load, actions, live, interval }) → {
  state,                     // the cached data, read-only for components
  actions,                   // named intents; they call the API, never the DOM
  meta: { loading, error, updatedAt, stale },
  subscribe(fn) → unsubscribe,
}
pausedStore(store) / fixtureStore(state, meta)   // Pause on live tables; gallery and tests
```

* One store per data area: `objects(kind)` (list + one object, over
  `/api/v1/<plural>` and the change stream), `rules` (filter rules, zones,
  policy, per-rule hits and enforcement), `references(kind,id)`,
  `live` (the existing snapshot stream, one subscription shared),
  `logs`, `sessions`, `jobs` (activity centre), `changeSet`
  (pending changes, countdown, impact), `enforcement`, `prefs`, `search`.
* `meta.stale` is set when a live store has not updated for twice its
  interval, or when the stream drops; components show
  "Paused · last 14:02" and keep the data (LoadingStates, ChartPanel).
* Components receive a store, never call `api()` or open the stream.
  The page owns the stores and shares selection between list and sheet
  (lifted state). Business rules stay server-side.
* A lint test fails on `api(` / `fetch(` / `EventSource` inside
  `assets/components/`.

### D5. ObjectPicker and the search endpoint

* `GET /api/v1/search?q=&field=<kind>.<field>&sources=host,host_group,…&limit=6`
  returns `{ groups: [{ source, total, items: [{ kind, id, name, value,
  context, icon }] }], literal?: { type, canonical, label } }`. It matches
  names, addresses (containment both ways: `10.20` finds hosts in
  `10.20.0.0/16` and the networks containing them), FQDNs, MACs (any
  notation), descriptions and group members; honours the caller's read
  permissions and scope; includes discovered devices (scan results not yet
  hosts) and local users/groups. Served from an in-memory index rebuilt on
  model change; budget 50 ms for 10,000 objects. The command palette uses
  the same endpoint.
* Literal parsing (Postel): CIDR, `addr mask`, ranges `a-b`, FQDN, MAC in
  `:`/`-`/`.` notation, ports `8000-8100` / `8000:8100`; the response
  returns the canonical form the field will store.
* **ui.json hints from struct tags** (ADR 0003 extended), new `ui` tag keys:
  `sources=` (defaults to the existing `ref=` kinds, plus `device` and
  `identity` where allowed), `literals=ip|cidr|range|fqdn|port`,
  `negate=yes`, `fact=<1..4>` (the field is one of the header facts, in that
  order). Kind-level hints that a field tag cannot carry — next actions —
  come from an optional method `UIHints() schema.KindHints` on the entity
  (`Actions: [{id, label, icon, href}]`, e.g. host: "Create rule",
  "Show logs", "Publish this server"), rendered into `ui.json` as
  `facts` and `actions` per form.
* Picker behaviour exactly as the ObjectPicker card: tabs per source,
  six best matches per group with the rest counted, "Use … as a network",
  inline "Create host from …" (creates the host in the same change set),
  discovered devices offer "Save as host", `!` negates, hover preview of
  group members, effective count in the help line, combobox/listbox ARIA.
  Every `widget=ref-picker` and `widget=multi-select` field and every
  `<select multiple>` in `config.js` and `wizards.js` (13 today) moves to
  it; single-value refs use it with one chip.

### D6. Merged rule fields (model change)

* New element type `model.Match` with JSON
  `{"ref":"<uuid>"} | {"literal":"10.20.0.0/24"}` plus optional
  `"negate": true`.
* `filter_rule`: `source` ← `source` (ObjRef) + `source_nets`;
  `destination` ← `destination` + `destination_nets`;
  `services` ← `port_aliases` + `ports` (literal port entries keep using the
  rule's `protocol`, displayed as `443/TCP`). The same merge for the rule
  part of `policy_set` and for the IPS/app rule kind that has
  `destination` + `destination_nets`.
* `model.SchemaVersion` 1 → 2 with a migration in `internal/confstore`
  (pure per-object rewrite; order: refs first, literals after; no
  semantic change). `released.json` is frozen as the test requires.
* **One release of backward compatibility**: the API accepts the old field
  names on write and converts them; reads return the new shape plus the old
  fields as deprecated mirrors (absent when a negated entry cannot be
  expressed). The TUI and CLI switch in the same release.
* **Cluster gate**: the leader writes the new shape only when every member
  reports schema version ≥ 2; until then it stores the old shape (and
  refuses negated entries with a field error). This keeps rolling upgrades
  safe. To be confirmed against the raft apply path in Phase 2.
* Renderers (`fwrender`, `policylookup`, `diagnose`, `lbrender` hints,
  `ipsstage`) read the merged list through one accessor. **Negation needs a
  rendering change** (`ip saddr != …` / set exclusion) — see G8 in audit.md;
  without approval the picker ships with negation disabled.
* Golden-file tests of the rendering must produce identical rulesets for
  every migrated fixture (proof that the merge changes nothing).

### D7. Per-kind facts and next actions in the SideSheet

* `ViewSheet` header facts come from `ui.json` `facts` (D5), e.g.
  host: addresses, zone, FQDN, last seen; filter rule: verdict, from › to,
  services, hits 24 h; interface: label · device, addresses, zone, link.
  Values the model does not hold (last seen, hits) come from the relevant
  store, named by the hint (`fact=2,source=hits`).
* Next actions: up to two buttons beside **Edit** from `actions`; the rest
  in the overflow menu (Clone, Disable, Delete last and red).
* The full per-kind table is produced in Phase 2 as
  `docs/design/kind-hints.md` and reviewed before Phase 3.

### D8. Login: identity, notice, two steps

* The page stays **server-rendered** and works without JavaScript; JS only
  enhances (six digit boxes, paste fill, auto-submit, Caps Lock warning,
  show/hide password).
* Step 1 `POST /login` (username, password). When the account has a second
  factor, the server answers with step 2 instead of a session: a
  single-use, 5-minute, HttpOnly, SameSite=Strict pre-auth cookie bound to
  the user and the client address. Step 2 `POST /login/code`
  (`one-time-code`, `inputmode=numeric`). The code field is never shown on
  step 1 (today it is, `login.html:76`).
* Errors from the server, specific and in Vocabulary/Taste wording:
  wrong credentials with attempts left before the pause (computed per
  username + address whether or not the user exists), locked until when
  and who can unlock, session expired ("Sign in again to continue; your
  unsaved changes are kept", via `?reason=expired&next=`), SSO failure with
  the provider's reason, no role on this system.
* Node identity on the brand pane is rendered into the template (no
  unauthenticated JSON endpoint needed): node name, site, HA role with
  health dot, version. `node_settings` gains `login_notice` (text, ≤ 4
  lines, narrowest scope wins) and `login_show_identity` (default on) for
  operators who do not want the version visible before sign-in.
* SSO buttons first when OIDC/SAML providers exist; "Sign in with a local
  account" disclosure when only SSO is allowed.
* Not in this rollout (backend not in the allowed list): recovery codes,
  WebAuthn/passkeys, self-service reset. The page leaves those slots out
  rather than showing dead links.

### D9. Preferences

* The API exists (`GET/PUT/DELETE /api/v1/preferences/{key}`, stored per
  user in the replicated secret store). This rollout documents the keys
  and validates them server-side (known key, ≤ 16 KiB):
  `table.<id>` (columns, order, widths, density), `sheet.width`,
  `nav.pins`, `nav.collapsed`, `dashboard.layout`, `theme`
  (`system|light|dark`). `localStorage` stays only as the first-paint cache
  for theme and density (Interface rules: per-viewer convenience).

### D10. URL state and routing

* Keep hash routing (no server change, no reload). One format for every
  page: `#/<page>?tab=<tab>&q=<filter>&sort=<col>:<asc|desc>&open=<kind>/<id>&mode=view|edit&step=<n>&range=1h`.
  A `route` store parses and writes it with `history.replaceState` for
  filter typing and `pushState` for navigation, so Back/Forward restore
  what the admin saw. Rows and pills are real `<a href="#/…">` links
  (Ctrl/middle-click open a new tab).
* Dead hash routes get entries in the existing `MOVED` table; Phase 5
  removes routes that only redirect after one release.
* The component gallery is a separate page `GET /console/_gallery`
  (admin-only, not linked, served from `assets/gallery.html`) rendering
  every component in every state from `fixtureStore`s.

### D11. Verification wiring

* `go test ./internal/web/` runs the token, icon, vocabulary and Taste
  lints over `assets/` (string literals and HTML text; Diagnostics files
  allow-listed for kernel terms).
* `scripts/ui-smoke.mjs` grows: keyboard walk, focus return, URL restore,
  reduced motion, 390 px, light/dark screenshots per changed page;
  `scripts/ui-shots.mjs` writes the per-page shots next to the guide
  previews for the PR.
* Doherty budget is measured in the browser (`performance.mark` around
  navigation, filter, sheet open, draft save) and reported by
  `ui-smoke.mjs`; the threshold check needs a defined reference appliance
  (G9 in audit.md).

## Order of work (after approval)

Phase 1 (tokens, fonts, icons, layers, lints) → Phase 2 (components, stores,
picker, search endpoint, merged fields + migration, gallery) → Phase 3
(AppShell, login, SideSheet, feedback, URL state) → Phase 4 pages in the
brief's order → Phase 5 clean-up. One PR per numbered step; each passes the
Review gate with the failing lines quoted.

## Consequences

* The look changes for everyone at once in Phase 1 (light by default, blue
  brand); pages still on legacy markup will look half-migrated until
  Phase 4 reaches them. Mitigation: Phase 1 maps every old variable, so
  nothing becomes unreadable.
* The schema bump (D6) is the first wire-format change since release
  freezing; it needs the cluster gate and a mixed-version test in
  `scripts/netns-tests.sh`.
* About 30 legacy class names are shadowed by the guide's rules in the
  `components` layer from Phase 1; screenshots will show where markup
  relied on the old ones.

## As built (2026-11-23, branch `webui-design-guide`)

Built:

* **D1 tokens**: `internal/web/designtokens` generates `assets/tokens.css`
  from the guide (`go generate ./internal/web`; a test fails when stale);
  System dark mode, `color-scheme`, `--type-*` and `--font-size-*` added.
  All 72 old variables mapped and deleted; legacy CSS wrapped in
  `@layer legacy`; light is the default, Light › Dark › System on the
  theme button; `theme-color` follows the theme.
* **Lints** (`internal/web/lint_test.go`, `lint_baseline.json`): raw
  colour, font size, radius, shadow, duration, `transition: all`, the
  condensed face, inline icons, emoji, kernel terms outside Diagnostics,
  Taste words and punctuation, native `confirm()`; plus every sprite icon
  in the catalogue. Legacy counts may only go down; new files are clean.
* **D2**: the guide's Fontsource files replace the eight old fonts (the
  condensed face is gone); Lucide 1.70.0 sprite (`vendor/lucide/`,
  `scripts/lucide-sprite.mjs`); logos in `assets/brand/`, favicon is the
  small symbol.
* **Components**: `components.css` (the guide's `bundle.css`, every raw
  value mapped, G2), `appshell.css`, `sheet.css`, `forms.css`,
  `datatable.css`, `feedback.css`, `icons.css`, `login.css`.
* **AppShell**: sidebar as real links in the guide's groups (Users &
  authentication under System; Integrations a tab of Settings), reversed
  lockup, 18 px Lucide icons, red counts, 56 px rail by choice
  (`nav.rail`) and by itself from 900 to 1099 px.
* **LoginPage** (D8): brand pane with lockup, node identity
  (`engine.LoginIdentity`) and sign-in notice (`node_settings`
  `login_notice`, `login_hide_identity`); two-step local sign-in
  (`loginstep.go`, `localauth.VerifyCode`); specific messages; the
  console returns to the page it was on after the session ended; tests
  in `loginstep_test.go`.
* **SideSheet**: navigation bar (kind, position, previous/next, Open as
  page, Close), view mode first (name, state badge, facts, Edit and next
  actions, overflow menu with Delete last), Edit in the same panel with
  labels above fields, footer status · Cancel · Apply ▾ (Add to change
  set), discard question in the footer, ResizeObserver placement.
* **ObjectPicker** (`components/object-picker.js`, the first ES module):
  every list reference in the forms and every multi-choice in the wizards;
  rule fields merged in the form (Source + Source networks, Destination +
  Destination networks, Services + Destination ports) with canonical
  literals (`10.20.0.0 255.255.0.0` › `10.20.0.0/16`, `8000:8100` ›
  `8000-8100`); inline "Create host". Storage still split (D6 not built).
* **Vocabulary and Taste** over the console's strings (kernel terms only
  in Diagnostics; verdicts, directions and NAT types in admin words).
* **EmptyState, Feedback, DataTable** look and the seven bugs of audit §2.
* `scripts/ui-smoke.mjs` (34 checks) and `scripts/ui-sheet.mjs` pass.

Second slice (2026-11-24):

* **D5 search**: `GET /api/v1/search` (`internal/confapi/search.go`, in
  openapi.json, `search_test.go`): names, descriptions, identifying
  values, addresses both ways, canonical literals, per-object read
  permission. The ObjectPicker and the command palette use it.
* **Single references** (zones, gateways, interfaces) are ObjectPickers
  with one chip; a rule's From/To offers "This firewall", which sets the
  direction.
* **Command palette**: combobox ARIA, focus kept and returned, objects from
  the search, typed addresses as actions (Diagnose, Show logs), pages
  filtered at once.
* **AppShell top bar**: scope (node, role, health dot), the `.cmdk`
  search; nothing wraps or overflows at 1440, 1100 or 390 px; tab bars
  scroll inside themselves.
* **Firewall rules**: Allow / Block / Reject badges, sections "Traffic to
  this firewall / through / from this firewall" and "zone › zone", Default
  rows, ObjectPills (three, then "+N more"), ports as 443/TCP, the state
  line as badges and an error banner.
* **OverviewGrid / KpiTile / ChartPanel**: `Charts.kpi`, `Charts.panel`
  span and height; Firewall, Traffic and Sessions Overviews with four KPI
  tiles and rows filled to 12; the Sankey back on the Traffic Overview
  (12 wide); the Dashboard opens with its KPI row (Firewall, Sessions,
  Open alerts, Network quality); cards carry their heading inside.
* **URL state** for eight more live tables (health, devices, neighbours,
  grants, captures, history, top talkers, engine rule set).

Third slice (2026-11-24):

* **D6 built** for `filter_rule`: `model.Match` (`{ref}` | `{literal}`,
  `negate` refused until the renderer supports it), fields `source`,
  `destination`, `services`; `SchemaVersion` 2 with the migration
  `internal/confstore/matchmig.go`; the API and stored schema-1 records
  still read the old field names (legacy-tolerant, strict decoder). Mixed
  clusters: the existing schema gate refuses changes until every member
  knows schema 2. Renderers (fwrender, policylookup, LB hints, legacy
  import, engine summary) read the merged lists; the golden rulesets are
  unchanged. App rules and policy-set rules keep split storage (the form
  merges them).
* `ui.json`: `fact=1..4` and `literals=address|port` ui tag keys; facts
  tagged on twelve kinds; `widget=match-picker`.
* **Overviews**: VPN, Interfaces, Routing, Devices and Health with four
  KPI tiles and rows filled to 12 (all eight areas now).
* **DataTable**: right-click row menu, double-click opens, Delete asks,
  Ctrl+C copies the selected rows as text.
* **Wizard** in the SideSheet: stepper, Back · "Step n of m" · Next,
  review with New / Changed, "Create and apply", an end that links what
  was made and Diagnose.
* **Stores** (D4): `components/store.js` (`createStore`, `fixtureStore`,
  `pausedStore`, `jstest/store.test.cjs`), `components/stores.js`
  (`apply` polled once for the top bar and the Dashboard; `live` for the
  Dashboard, the Overviews and the topology).
* **TopologyView**: token styles, firewall tile, zone chart colours,
  legend, zoom, Pause, View as table, site and view in the address, click
  opens the object in the SideSheet (`openInspector`).
* **Component gallery** at `/console/_gallery` (administrators only).
* Clean-up: legacy rules of removed markup deleted; `docs/webui.md`
  points to `docs/design/`.

Fourth slice (2026-11-24):

* **Negation** (G8): `negate` on address entries of a rule's source or
  destination; `fwrender.negTerms` renders `ip saddr != { … }` /
  `!= @set` on every line of the family, and a line with no address term
  of its own gets `meta nfproto ipv4|ipv6` so the other family cannot slip
  past; services cannot be negated; not with the SYN proxy. The policy
  lookup and Diagnose honour it; `TestNegatedMatches`,
  `TestNegatedRulesLoadIntoAKernel` (in the suite's pattern),
  `TestLookupHonoursNot`. The picker: a leading `!` adds "not …", a click
  on an address chip toggles it; the rule table shows negated pills.
* **Next actions from the model**: `model.Actions(kind)` in `ui.json`
  `actions` ({id}, {name}, {address} filled in by the console); the icon
  test covers them.
* **DataTable**: the toolbar in the guide's order (filter, quick filters,
  Columns, Export, primary), the count, last update and Pause in a
  footer, the row menu a Lucide icon.
* **URL state** on pages with several tables: `o.urlKey` prefixes their
  keys (`procs.q=`, `counters.sort=`); ten more tables.

Fifth slice (2026-11-24, "continue with Still open"):

* Layers: `@layer vendor, legacy, markup, components, pages`. uPlot's
  sheet is imported into `vendor` (it was unlayered and beat every
  rule); `markup` holds the guide's look for elements the scripts draw
  without component classes, under the components so a component class
  always wins.
* config.css left `legacy`: rewritten in guide values (buttons, inputs,
  tables, cards, banners) in the `markup` layer; its generic control rules
  apply only to unclassed controls.
* Dead legacy rules removed (combo, old WireGuard modal, trend cells,
  old palette parts, old dashboard chart grid, uPlot legend table,
  `btn-go`/`btn-warn`/`btn-small` and the legacy BUTTONS block;
  `btn-danger` now means the guide's filled button, row actions use
  `btn-danger-outline`).
* Cards drawn by scripts (`.card > h2`, `.card > .card-head > h2`) are
  the guide's Card: padded, the title as the head, a DataTable inside
  edge to edge; the TUI-panel tick and the title on the border are gone.
* ChartPanel: legend swatches above the plot that hide and show a line,
  a tooltip with every shown line's value and the nearby change, change
  marks dashed, `chart-1`…`chart-8` in a stable order, lines that break
  over gaps, plots that fill the fixed panel height, redraw on theme and
  resize. The Dashboard's "Over time" is an OverviewGrid row of four
  ChartPanels on the chart module (baselines dashed); charts.js lost its
  own engine. The range picker is the guide's SegmentedControl.
* Settings pane rebuilt in guide markup (`card-head`/`card-body`,
  FormFields, guide buttons); pages.css (`pages` layer) for page rules.
* EmptyStates for a node outside a cluster and for no change sets.
* Stores: `objects(plural)` per kind with `get(maxAge)` and
  `invalidate()`; the ObjectPicker sources, the names in tables, inline
  creates and the firewall Overview read through it, and the model's
  change events invalidate the kinds they touch.
* Guide additions G1–G11 written into docs/design (tokens `object-title`,
  `scrim`, the type shorthands; bundle.css token-clean; nine new
  component READMEs; navigation as built; decisions G4, G7, G9, G10).

Sixth slice (2026-11-24, "continue with Still open"):

* The `legacy` layer is gone: `@layer vendor, markup, components, pages`.
  app.css, shell.css and table.css hold only guide values now (every raw
  colour, size, radius, shadow and duration replaced by tokens) and sit
  in `markup` beside config.css. Sections the components already cover
  (the old sidebar, the TUI-panel cards) were deleted; the header that
  described the old TUI look describes the guide's.
* The design lints have an empty baseline: every console file is clean.
  The raw-shadow rule now flags any pixel size inside a box-shadow (a
  zero offset is no design value), so marker shadows use the new
  `marker-w` token.
* New guide tokens: `marker-w` (3 px, the left-edge marker) and
  `qr-ground` (white behind QR codes in either theme).
* The infrastructure map draws its device classes with Lucide icons read
  from the sprite (printer, smartphone, cctv, cpu, hard-drive, terminal,
  brick-wall, radio-tower, split, monitor-smartphone added to icons.txt,
  sprite rebuilt from lucide-static 1.70.0) instead of hand-drawn ones.
* Stores: the live snapshot reaches every view through the live store
  only (`Testudo.onLive`, `Testudo.liveState`; the `testudo:snapshot`
  event and `window.liveSnap` are gone). The paged object list reads
  through `list(plural, limit)`; every write this page makes and every
  change event invalidates the stores, and a failed load is tried again
  on the next read.

Seventh slice (2026-11-24, "solve the Still open"):

* Live readouts emit guide components: states are the StatusBadge's dot
  and word (`.status`, `.status-ok|warn|bad`), alert severities are
  badges with icon and word (Info, Warning, Error, Critical); old words
  ("capture OFF", "DUPLICATE", "● live", "DEFAULT-DENY") became
  sentences in admin language.
* No component lives in an old sheet any more: shell.css and table.css
  are gone. Their rules moved into the owning component's file in the
  components layer (AppShell: appshell.css; DataTable: datatable.css;
  Tabs and Wizard: sheet.css; ChartPanel: overview.css; Feedback and
  EmptyState: feedback.css) or into pages.css, ahead of the component's
  own rules so those win; rules that contradicted a component (the old
  underlined `.pill`, the ink-filled `.rule-views`, `.card.lead`, the
  generic KPI readout sizes) were dropped. app.css keeps only element
  defaults, the page frame, plain tables and forms and the drawer.
* Dialog: Cancel first, the action last as `btn-danger` or `btn-primary`;
  toasts sit bottom-left beside the sidebar (rail and drawer aware).
* Hit targets raised to 24 px for the filter chips' remove and the copy
  button (audit findings).

Since done: the old Dashboard cards (grade, key indicators, WireGuard,
bandwidth, probes) are gone with their scripts and rules; the Overview of
prompt 8 took the page (dashboards/adr-overviews.md, As built).
