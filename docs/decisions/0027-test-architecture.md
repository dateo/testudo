---
type: Architecture Decision
title: "ADR: test architecture and gates (prompt 14, step 2)"
description: "The product stays build-step-free; Node and @playwright/test are a development and CI dependency only, pinned in tests/e2e/package.json with its lockfile (QT1)."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-26T15:53:40Z"
generated: { by: docs-agent/1, at: 2026-11-26T15:53:40Z }
---

# ADR: test architecture and gates (prompt 14, step 2)

Status: **approved 2026-11-26** with the recommended answers to QT1–QT4;
the infrastructure is built (see As built), the missing tests follow. Context: [coverage-map.md](../development/testing/coverage-map.md) (overall Go
statement coverage 45.1 %; 765 of 893 OpenAPI operations never requested
by a test; 28 of 51 pages without a Playwright assertion; 7 of 9 wizards
untested; no browser suite, visual, accessibility or performance check in
CI; no single command) and [defects.md](../references/audits/webui-defects.md).

## T1. The ten layers and where each lives

| Layer | Where | How |
| --- | --- | --- |
| 1 Go unit | next to the code | as today; `internal/testutil` gains a fixed clock and seeded fixtures |
| 2 Renderer golden | `internal/<renderer>/testdata/<case>/{model.yaml,out/...}` | one table-driven test per renderer, `-update` rewrites the files; every rendered kind appears in at least one case; migration cases are `old.yaml` + `new.yaml` with one expected output. New: Kea, Unbound, chrony, keepalived, strongSwan, Suricata, XDP |
| 3 Apply | `internal/confapply` | fake stages that succeed, fail, fail half-way or time out; dry run, diff, commit, commit-confirm, rollback, HA replication through the in-process 3-node cluster, enforcement status |
| 4 API contract | `internal/confapi/contract_test.go`, generated table | for every OpenAPI operation: a valid request from the schema's examples, every documented error, and the role matrix (allowed and denied for each built-in role, from prompt 15's catalogue, today's roles until then); paging, filter and sort on every list; every write leaves an audit row |
| 5 netns integration | real-kernel tests, run by `scripts/netns-tests.sh` | **discovered, not listed**: real-kernel tests are named `TestNetns...` (or carry a `netns` build tag) and the script runs all of them; a test fails when a kernel test exists that the suite would not run. Fixes the orphans the map found (`TestModelDrivesTheKernel` gone, `TestFabricConfigPassesFRRCheck` never run, `TestBenchmarkGate` run by nothing). New traffic tests: rules by interface and by location, IPS drop, NAC through `radclient`/`eapol_test` |
| 6 Playwright E2E | `tests/e2e/` (one Playwright Test project) | the `scripts/ui-*.mjs` walks move here as specs; one spec per page and wizard: create, view, edit, delete; empty, loading, error, stale and read-only states; keyboard walk; URL restore; light and dark |
| 7 Live data | `tests/e2e/live/` | a test-only hook (`--test-hooks`, never in a release build) pushes live messages; the assertions of the UI state ADR |
| 8 Visual | `tests/e2e/visual/` | `toHaveScreenshot`, baselines in the repo, tolerance 0.2 % of pixels; baselines change only with `make test-update-snapshots`, and the PR shows the diff images for review |
| 9 Accessibility | every E2E page visit | `@axe-core/playwright`, zero serious and critical findings; the guide's review gate (Vercel web-design-guidelines) runs on changed UI files in review |
| 10 Performance | `tests/e2e/perf/` | first paint from cache < 400 ms, 60 fps pan and zoom on the topology scale fixture, no long task > 50 ms during live updates; measured through the DevTools protocol |

The product stays build-step-free; Node and `@playwright/test` are a
development and CI dependency only, pinned in `tests/e2e/package.json`
with its lockfile (QT1).

## T2. Determinism

* **Clock**: Go code under test takes a `clock.Clock`; the browser's
  `Date` and timers are fixed by an init script per test.
* **Data**: seeded fixtures (the topology scenarios, a model fixture per
  page); no test depends on the machine's interfaces or time zone.
* **Network**: none outside test namespaces; Playwright blocks every
  request that is not to the console under test.
* **Flaky tests** are fixed or quarantined: `testutil.Quarantine(t,
  "<issue>")` and `test.fixme(..., "<issue>")`, both listed in
  `docs/testing/quarantine.md`, which CI checks for open issues. No
  silent retries: Playwright `retries: 0`, no `-count` loops.

## T3. Gates in CI

* **Coverage**: 80 % overall; 90 % for `model`, `confapply`, every
  renderer and `policylookup`. Real-kernel runs count: the netns suite
  writes coverage (`GOCOVERDIR`) and `scripts/coverage-gate.sh` merges it
  with the unit profile before checking (QT3).
* **Routes**: a test fails when an OpenAPI operation or a registered
  route (including the 66 console routes and 11 `/api/v1/` routes outside
  `openapi.json`) has no contract-test entry; the console routes move into
  `openapi.json`.
* **Pages**: a test reads the UI's route table and fails when a page or
  wizard has no spec.
* **Bug rule**: a fix commit names the test that failed before it (the
  audit's failing tests are the first such tests).

## T4. One command, two schedules

A `Makefile` (none today, QT2) with `test-fast` (vet, unit, golden,
contract, generated-file staleness), `test-netns`, `test-e2e`,
`test-visual`, `test-perf`, `test-scale` and `test-all`.

* **Every pull request**: `test-fast`, `test-netns`, `test-e2e` (Chromium,
  light, all pages), accessibility, coverage and completeness gates.
* **Nightly**: everything, plus dark mode, visual regression, performance
  budgets, scale tests, the OIDC and PAM end-to-end scripts and the
  FreeRADIUS suite.

## T5. Traceability tests

* Every write through the API and the console handlers leaves an audit
  row with actor, time and diff: one table-driven test over all kinds and
  all write routes.
* Every stage reports an enforcement result per object (ADR 0013); the
  results are kept beyond memory, and the per-rule "not in the kernel"
  check is built.
* Every generated object names its owner: a test over every generator.
* Every log record links to its rule or object: one test per log
  category (firewall, IPS, identity, network devices, NAC); IPS, identity
  and network-device records gain the object ID they lack today.

## Order of work (after approval)

As in the brief: the UI state work and topology first (with the failing
tests of the audit), then the missing tests layer by layer in the order of
the coverage map's gaps, then the CI gates (switched on per layer once the
layer passes, so main never goes red on a gate that has no tests yet).

## Questions for approval

* **QT1 Playwright Test.** Recommended: move the `scripts/ui-*.mjs` walks
  into one `@playwright/test` project under `tests/e2e/` (fixtures,
  parallel workers, screenshots, axe, reports). Alternative: keep plain
  Node scripts with the `playwright` library (no runner, every feature by
  hand).
* **QT2 Makefile.** Recommended: a `Makefile` as the one entry point.
  Alternative: `scripts/test-all.sh`.
* **QT3 Coverage from real-kernel tests.** Recommended: count them
  (merged profiles), since the kernel-facing code is only reachable
  there. Alternative: unit coverage only, with lower gates for the
  kernel-facing packages.
* **QT4 Performance budgets in CI.** GitHub's hosted runners are noisy.
  Recommended: budgets run nightly with three runs and the median, and
  fail only on a clear breach; a pull request runs them as a warning.
  Alternative: a self-hosted runner with fixed hardware.

## As built

* **One entry point:** `Makefile` with `test-fast`, `test-netns`,
  `test-e2e`, `test-e2e-dark`, `test-visual`,
  `test-update-snapshots`, `test-perf`, `test-scale`, `coverage` and
  `test-all`.
* **Real-kernel tests are found, not listed**
  (`internal/testnet/kerneltests`): a test that calls `testnet.Isolate`
  (directly or through its package's helpers), is named `TestNetns...` or
  carries `//testudo:netns` runs in `scripts/netns-tests.sh`. A test that
  checks for root, makes a namespace of its own or looks for a tool of the
  netns image without being found fails the unit tests; one run by another
  suite says so with `//testudo:suite <script>`. The two FRR checks (one
  never ran before), the snmpd agents, the XDP capability test and the
  namespace helper of `netops` are marked; `TestModelDrivesTheKernel` no
  longer exists and is no longer asked for.
* **Coverage:** `scripts/coverage-gate.sh` merges the unit tests' coverage
  with the suite's (`TESTUDO_COVERDIR`, `go tool covdata`) and checks
  `docs/testing/coverage-gates.txt`: gates already met are enforced
  (`svcrender`, `harender`, `radrender/v3`); the others are targets that
  fail when coverage drops more than a point below the recorded figure.
  Unit coverage today: 45.7 %.
* **Completeness:** `internal/confapi/contract_test.go` (the role matrix
  for today's roles, 7 of 119 routes so far) and
  `internal/web/completeness_test.go` (4 of 169 pages and wizards, 10 of
  68 console routes); what has nothing yet is listed in
  `docs/testing/*-missing.txt`, which may only shrink.
* **Browser tests:** `tests/e2e` (Playwright Test 1.65.1, axe 4.11,
  pinned with a lockfile): a global setup builds and starts a console with
  `--test-hooks` (refused by a release build; `POST /api/test/live-push`)
  and `--topology-fixtures`; every test runs with a fixed clock, no request
  outside the console, no retries, and fails on a script error in the
  page. Specs: the Overview, a host list with its sheet, the live state
  (pushes through the hook, Pause, a change made elsewhere), the topology,
  a visual baseline of the Overview and the topology's first render.
  Light and dark both pass; the accessibility check found and fixed a
  section bar whose buttons lacked the tab role.
* **Golden cases:** `internal/testutil/goldencase`
  (`testdata/cases/<case>/{model.yaml,out/...}`, `-update`); the WireGuard
  renderer is the first one moved (same output).
* **Quarantine:** `testutil.Quarantine(t, "<issue>")`,
  `docs/testing/quarantine.md` (empty) and a test that every quarantined
  test names an issue and is listed.
* **The gate is local:** the repository has no paid CI runners, so
  `make ci` (what a pull request must pass: vet, unit, golden, contract,
  completeness, the real-kernel suite with coverage, the merged coverage
  gate, the browser tests with accessibility) is run before a push, and
  `make nightly` (dark, visual, performance three times, the log
  benchmark, scale) when the machine is free. The workflows below stay
  for when runners are available; the nightly one starts by hand only.
* **CI:** the pull-request workflow runs the unit tests with coverage,
  the real-kernel suite with coverage, the merged gate and the browser
  tests (light, accessibility); the performance spec only warns. The
  nightly workflow runs dark mode, visual regression, the topology budgets
  three times (failing when two runs breach), the log store's benchmark
  gate and the scale tests.

Open: the tests themselves, layer by layer in the order of the coverage
map's gaps (the gates' missing lists say what is left).
