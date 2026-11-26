# ADR: test architecture and gates (prompt 14, step 2)

Status: **proposed 2026-11-26, waiting for approval** (questions QT1–QT4
at the end). Context: [coverage-map.md](coverage-map.md) (overall Go
statement coverage 45.1 %; 765 of 893 OpenAPI operations never requested
by a test; 28 of 51 pages without a Playwright assertion; 7 of 9 wizards
untested; no browser suite, visual, accessibility or performance check in
CI; no single command) and [defects.md](defects.md).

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
