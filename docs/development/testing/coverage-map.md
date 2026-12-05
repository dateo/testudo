---
type: Reference
title: "Test coverage map"
description: "An inventory of what Testudo can do, the tests that hold each capability, the layer each test is at, and what is missing."
status: stable
tags: [development, testing, reference]
timestamp: "2026-11-26T14:17:52Z"
generated: { by: docs-agent/1, at: 2026-11-26T14:17:52Z }
---

# Test coverage map

An inventory of what Testudo can do, the tests that hold each capability,
the layer each test is at, and what is missing. It is an audit: nothing in
it changes code or tests.

* Date: 2026-11-26. Commit: `173c9ca` (origin/main). Uncommitted test
  files that other work added to the working tree after the measurement
  (flow-counter audit tests, `scripts/ui-livestate.mjs`,
  `scripts/ui-topology-perf.mjs`, two new names in
  `scripts/netns-tests.sh`) are not counted.
* Capabilities were taken from the code, not from the docs: the kind
  registry (`internal/model`, `model.Kinds()`), the generated
  `internal/model/schema/openapi.json` and `ui.json`, the routes registered
  in `internal/confapi/api.go` and `internal/web/web.go`, each stage's
  `Kinds()`, `internal/netops/daemons.go`, the `OpKind` constants of
  `internal/netops`, and the pages and wizards in `internal/web/assets`.
* Tests were mapped by searching the 302 `*_test.go` files, the golden
  files under `testdata/`, `scripts/netns-tests.sh`, the `scripts/ui-*.mjs`
  browser suites and the other scripts. The mapping of tests to kinds and
  routes is by name (a test that builds `model.FilterRule{…}`, names
  `KindFilterRule`, or requests `/api/v1/filter-rules/…`). It finds what a
  test touches, not how deeply it checks it; read "tested" as "every layer
  this capability needs has at least one test that exercises it".
* Go statement coverage was measured with
  `GOMAXPROCS=2 GOGC=50 go test -p 2 -count=1 -coverprofile=cover.out ./...`
  as an unprivileged user without Docker. Every real-kernel, FreeRADIUS,
  OIDC, PAM and scale test skips in that run (66 skipped tests, listed in
  [Skipped in the coverage run](#skipped-in-the-coverage-run)), so the
  numbers are the unit-test numbers. Packages whose only tests are
  real-kernel tests show 0 %.

**Update 2026-12-05.** Four loops now take every feature through a test,
and a new one fails until it has one:

* every model kind through the configuration API
  (`confapi.TestEveryKindThroughTheAPI`, one fixture per kind under
  `internal/confapi/testdata/kinds/`):
  - create, read, list, effective, references, uses, used-by, change with
    If-Match, delete;
  - refused to a reader;
  - no secret field or credential value in any answer.
  91 kinds pass. 5 are skipped with the reason: the server makes them
  (access grants, API tokens, device certificates, wall displays), or the
  kind is retired (radius accounting);
* every configuration API route in the role matrix (`contract`,
  `contract_rig_test.go` sets every hook so the check is reached): all
  111;
* every console route through the real mux and `protect()`
  (`web.TestEveryConsoleRouteChecksItsPermission`): no session, wrong
  area, no permission and cross-origin are refused. An open route is
  listed in `publicRoutes` with why;
* every pane, object list (and its new-object form) and wizard in the
  browser (`tests/e2e/specs/smoke-every-page.spec.mjs`): it draws, with no
  script error, no server error and no serious accessibility finding.

`pages-missing.txt`, `console-routes-missing.txt` and
`api-routes-missing.txt` are empty. Go
statement coverage is 53.7 % in total.

Layers (from the brief): 1 Go unit, 2 renderer golden, 3 apply, 4 API
contract, 5 netns integration, 6 Playwright E2E, 7 live-data stability,
8 visual regression, 9 accessibility, 10 performance budgets.

## Summary

### By layer

| Layer | What is counted | Tested | Partly | Untested | Notes |
|---|---|---|---|---|---|
| 1 Go unit | Go packages (111) | 41 (≥ 80 %) | 51 (1–79 %) | 19 (0 % or no test files; 6 of them are tooling) | 83 of 87 kinds have a test that builds or names them |
| 2 Renderer golden | renderers (11) | 5 (fwrender, frrender, lbrender, wgrender, radrender/v3) | 6 (svcrender, harender, ipsecstage, ipsstage, xdpstage, ifstage: content assertions, no golden file) | 0 | 28 of the 42 kinds read by fwstage, frrstage, lbstage, wgstage or radstage appear in a golden input |
| 3 Apply | the 9 apply behaviours of the brief | 7 | 2 (HA replication, enforcement status) | 0 | `internal/confapply` is at 47.6 %; `confapply/cluster.go` is at 0 % |
| 4 API contract | 893 operations in openapi.json | 91 (a Go test outside the end-to-end suites requests it) | 37 (only end-to-end tests of the binary request it) | 765 | 66 console routes and 4 decision-API routes are served outside openapi.json; about 40 of them have no test at all |
| 5 netns integration | the 12 traffic topics of the brief | 10 | 2 (rules by interface, by location: they load, no traffic) | 0 | 56 tests run by `scripts/netns-tests.sh`; 1 stale name; 5 real-kernel or external tests not run by any suite in CI |
| 6 Playwright E2E | 51 page routes + 9 wizards | 0 | 23 pages, 2 wizards | 28 pages, 7 wizards | no suite runs in CI; 6 of 87 kinds' list/sheet pages are driven with assertions |
| 7 Live-data stability | live stream, wall | 0 | 1 (`internal/web/live_test.go`) | – | no long-running browser test, no stale-data test |
| 8 Visual regression | – | 0 | 0 | all | 8 suites take light and dark screenshots; none compares them |
| 9 Accessibility | – | 0 | 0 | all | no axe; keyboard checks in 4 suites |
| 10 Performance budgets | – | 0 | 1 (`fwrender.TestRenderAtScale`, 30 s budget, only with `TESTUDO_SCALE`) | – | `logstore.TestBenchmarkGate` is run by nothing |

Model kinds (87), all layers together: **9 tested, 77 partly, 1 untested**
(`device_class`). Tested: `credential`, `zone`, `alias`, `filter_rule`,
`group`, `role`, `oidc_provider`, `host`, `service`.

### Go statement coverage against the gates

| Scope | Coverage | Gate | Result |
|---|---|---|---|
| All packages (merged profile, 54 851 statements) | **45.1 %** | 80 % | fails |
| `internal/model` | 74.2 % | 90 % | fails |
| `internal/model/schema` | 93.8 % | 90 % | passes |
| `internal/confapply` | 47.6 % | 90 % | fails |
| `internal/policylookup` | 86.4 % | 90 % | fails |
| `internal/fwrender` | 84.8 % | 90 % | fails |
| `internal/frrender` | 87.7 % | 90 % | fails |
| `internal/svcrender` (Kea, Unbound, chrony, radvd, snmpd) | 93.1 % | 90 % | passes |
| `internal/harender` (keepalived, conntrackd) | 93.0 % | 90 % | passes |
| `internal/lbrender` (Traefik) | 79.2 % | 90 % | fails |
| `internal/wgrender` | 82.8 % | 90 % | fails |
| `internal/radrender` (27 statements, no test files) | 0.0 % | 90 % | fails |
| `internal/radrender/v3` (FreeRADIUS) | 94.6 % | 90 % | passes |
| the eight renderer packages together | 86.4 % | 90 % | fails |

Stages that render inside the stage (no separate renderer package), for
reference: `ifstage` 78.0 %, `ipsecstage` 71.8 %, `ipsstage` 68.1 %,
`xdpstage` 63.1 %, `wgstage` 85.7 %, `radstage` 73.5 %, `svcstage`
29.0 %, `fwstage` 22.2 %, `lbstage` 11.1 %, `hastage` 0.0 %, `frrstage`
0.0 % (the last five are mostly real-kernel tests, which skip here).

<details><summary>Per-package coverage (unit run)</summary>

| Coverage | Packages |
|---|---|
| 0 % (no test files) | internal/events, internal/firewall, internal/incidents, internal/integrations/maxmind, internal/integrations/sentry, internal/pamauth (tests need the `pam` build tag), internal/probes, internal/radrender, internal/topology, internal/model/gen, internal/services/ianagen, internal/testnet, internal/testutil/golden, internal/web/designtokens/cmd, scripts/drill |
| 0 % (tests skip without root or tools) | cmd/testudo, internal/capture, internal/frrstage, internal/hastage |
| 1–49 % | analyzers 3.9, tui 6.7, collectors 6.8, web 10.3, xdp 10.8, config 10.9, lbstage 11.1, replay 18.4, fwstage 22.2, engine 22.5, discovery 26.6, netops 27.2, svcstage 29.0, flows 44.3, metrics 45.3, confapply 47.6, storage 48.1 |
| 50–79 % | nac 52.1, privsep 56.8, nflog 57.4, confapi 58.4, secrets 60.9, ipfix 62.8, xdpstage 63.1, web/designtokens 63.2, icmpecho 67.3, pki 67.6, ipsstage 68.1, telemetry 69.9, wireguard 70.0, mailer 70.8, backup 71.1, ipsecstage 71.8, radstage 73.5, diagnose 74.0, cluster 74.1, model 74.2, radbuild 74.4, samlauth 76.0, anomaly 76.2, lbhealth 76.2, aliasfeed 77.0, dirauth 77.0, auth 77.1, pam 77.8, ifstage 78.0, query 78.3, confstore 78.8, lbrender 79.2, integrations/guacamole 79.3, sshca 79.7 |
| 80–89 % | invsnap 80.2, infra 80.5, resolv 80.5, lanid 80.9, localauth 81.4, intel 82.1, logstore 82.5, overview 82.5, wgrender 82.8, doctor 83.1, fwrender 84.8, logexport 85.4, wgstage 85.7, mesh 86.4, policylookup 86.4, wlc 86.8, oidcauth 87.0, gwmon 87.5, frrender 87.7, tsdb 88.2, promtext 88.4, netcheck 88.5, ips 89.3, topograph 89.4 |
| ≥ 90 % | fence 90.2, jobs 90.5, confimport 90.8, identity 90.9, harender 93.0, svcrender 93.1, perm 93.5, model/schema 93.8, services 94.3, radrender/v3 94.6, flowattr 95.0, pathmon 95.1, health 95.6, quality 96.2, netlabel 97.6, portal 98.4, flowcorr 98.8 |

In `internal/model` the uncovered code is mostly the per-kind `Rules()`
validators (infra, NAC, several entities), the match helpers in
`match.go` (`SplitMatches`, `MatchRefs`, `SourceParts` …, exercised only
from other packages) and the reference marshalling in `meta.go`. In
`internal/confapply` it is `cluster.go` (canary policy, `Sync`,
`convergeLocked`, `leadLocked`, `Override`, `Repair`: all 0 %).

</details>

## How tests are run

* **CI** (`.github/workflows/ci.yml`): job `freeradius` builds Testudo's
  FreeRADIUS for Ubuntu 24.04 and Debian 12, checks the manifest, runs
  `scripts/freeradius/tests.sh`, compiles the AppArmor profile and runs
  `scripts/freeradius/unit-test.sh`; job `test` checks commit messages,
  runs `go build`, `go vet`, `go test -count=1 ./...`, builds the netns
  image and runs `scripts/netns-tests.sh`. `freeradius-watch.yml` watches
  upstream releases weekly.
* **Not in CI**: the Playwright suites (`scripts/ui-*.mjs`,
  `scripts/freeradius/ui-walk.sh`), `scripts/oidc-test/run.sh`,
  `scripts/pam-test/run.sh`, `scripts/scale-tests.sh`,
  `scripts/flow-baseline.sh` (run by the pre-commit hook),
  `scripts/drill` (cluster upgrade drill), `scripts/deb-install-test.sh`.
  CI measures no coverage and enforces no gate.
* **No single command runs everything.** There is no Makefile; the full
  set is `go test ./...` plus seven scripts, three of which need Docker
  images that are never pulled implicitly, and eight browser suites that
  each need a running console, a password and a Playwright install.

### Real-kernel tests and `scripts/netns-tests.sh`

`scripts/netns-tests.sh` runs only the tests named in its `pattern=` in the
17 packages of its `pkgs=`. The pattern names 56 tests; 55 exist and run.

| Finding | Test | Where | Effect |
|---|---|---|---|
| stale name | `TestModelDrivesTheKernel` | named in `scripts/netns-tests.sh`, exists nowhere (mentioned in `docs/phase-2-packet-filter.md`) | nothing runs; the bridge path it described has no real-kernel test |
| orphaned | `TestFabricConfigPassesFRRCheck` | `internal/frrender/fabric_test.go` | needs `vtysh`; its package is in `pkgs=` but the name is not in `pattern=`, so it never runs (the netns image has FRR: its sibling `TestGoldenConfigPassesFRRCheck` runs there) |
| orphaned from CI | `TestOIDCLoginEndToEnd`, `TestProviderIsUp` | `cmd/testudo/oidc_e2e_test.go` | run only by `scripts/oidc-test/run.sh` (Keycloak container) |
| orphaned from CI | `TestPAMLoginEndToEnd` and all of `internal/pamauth` | `cmd/testudo/pam_e2e_linux_test.go`, `internal/pamauth/pam_test.go` | run only by `scripts/pam-test/run.sh` (`-tags pam`) |
| orphaned | `TestBenchmarkGate` | `internal/logstore/logstore_test.go` | needs `TESTUDO_LOGBENCH=1`, which no script or workflow sets |
| scale variants | `TestRenderAtScale`, `TestIndexAtScale`, and the `TESTUDO_SCALE` sizes of `TestScaleOnARealKernel`, `TestListsAtScale` | `internal/fwrender`, `internal/intel`, `internal/fwstage`, `internal/xdp` | full sizes only in `scripts/scale-tests.sh`, not in CI |
| conditional | nmap tests in `internal/discovery/scanjob_test.go`, `internal/engine/scans_test.go` | – | skip when nmap is missing (not installed on the CI runner by the workflow) |

FreeRADIUS tests that need Docker images (`TestRadiusdAcceptsTheConfig`,
`TestMABFlows`, `TestZoneFallback` in `internal/radrender/v3`,
`TestEndToEnd` in `internal/radstage`, `TestCoAAgainstFreeRADIUS` and
`TestTagsAgainstDictionaries` in `internal/nac`) are run by
`scripts/freeradius/tests.sh` in CI.

### Skipped in the coverage run

66 tests skipped (no root, no Docker, tools missing): every test named in
`scripts/netns-tests.sh` except the stale one, plus
`TestFabricConfigPassesFRRCheck`, `TestOIDCLoginEndToEnd`,
`TestProviderIsUp`, `TestPAMLoginEndToEnd`, `TestBenchmarkGate`, the six
FreeRADIUS tests above, and the netops integration tests
(`TestIntegrationHelperQueryPath` skips without a user/network namespace;
`TestNftAvailabilityNeedsRealKernelAccess` runs only as non-root and ran).

## Model kinds

Required layers per kind: 1, 4 and 6 for every kind; 2 when a rendering
stage with a renderer package reads it (fwstage, frrstage, lbstage,
wgstage, radstage); 5 when any stage reads it. "Where" is the model file
and the stages whose `Kinds()` include the kind (from ADR 0013); "engine
only" means no stage reads it and the engine acts on it.

Loops over all kinds that hold for every row and are not repeated below:
`model.TestTagLint` (struct tags), `schema.TestOpenAPI*`/`TestUI*`
(schema and paths per kind), `confapi.TestOpenAPIDescribesEveryRoute`
(route parity), `confstore.TestReverseIndexAfterRandomChanges`
(references), `engine.TestEveryKindIsEnforcedOrStoredOnly` (a stage or
the engine claims it).

| Kind | Where | Tests | Layers present | Status | Missing layers |
|---|---|---|---|---|---|
| `credential` | `internal/model/credentials.go` → engine only | internal/confstore/credmig_test.go; internal/confstore/radacctmig_test.go; internal/engine/credentials_test.go; cmd/testudo/cluster_e2e_linux_test.go; cmd/testudo/dir_e2e_linux_test.go; internal/confapi/credentials_test.go,users_test.go; scripts/ui-smoke.mjs | 1,4,5,6 | tested | - |
| `data_defaults` | `internal/model/datadefaults.go` → engine only | internal/engine/defaults_test.go | 1 | partly | 4,6 |
| `interface` | `internal/model/entities.go` → frrstage, ifstage, svcstage, ipsstage, fwstage, radstage | internal/confimport/legacy_test.go; internal/confstore/refs_test.go; internal/confstore/store_test.go; cmd/testudo/services_e2e_linux_test.go; internal/flowattr/integration_linux_test.go; golden: internal/fwrender/testdata | 1,2,5 | partly | 4,6 |
| `bond` | `internal/model/entities.go` → ifstage | internal/ifstage/stage_test.go; internal/model/model_test.go; internal/netops/links_test.go; internal/ifstage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `bridge` | `internal/model/entities.go` → ifstage | internal/ifstage/stage_test.go; internal/infra/poll_test.go; internal/infra/topology_test.go; internal/ifstage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `vlan` | `internal/model/entities.go` → ifstage, radstage | internal/engine/infrasched_test.go; internal/ifstage/stage_test.go; internal/infra/configsnap_test.go; internal/ifstage/integration_linux_test.go; internal/radstage/e2e_test.go | 1,5 | partly | 2,4,6 |
| `pppoe` | `internal/model/entities.go` → ifstage | internal/ifstage/stage_test.go; internal/ifstage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `dhcpv6_client` | `internal/model/entities.go` → ifstage, svcstage, fwstage | internal/ifstage/stage_test.go; internal/svcrender/render_test.go; internal/ifstage/integration_linux_test.go | 1,5 | partly | 2,4,6 |
| `ipsec_tunnel` | `internal/model/entities.go` → frrstage, ifstage, fwstage, ipsecstage | internal/ipsecstage/stage_test.go; internal/ipsecstage/integration_linux_test.go | 1,5 | partly | 2,4,6 |
| `zone` | `internal/model/entities.go` → fwstage | internal/anomaly/anomaly_test.go; internal/anomaly/correlate_test.go; internal/backup/backup_test.go; cmd/testudo/access_e2e_linux_test.go; cmd/testudo/fabric_e2e_linux_test.go; internal/confapi/api_test.go,direct_test.go; scripts/ui-sheet.mjs; golden: internal/fwrender/testdata | 1,2,4,5,6 | tested | - |
| `alias` | `internal/model/entities.go` → xdpstage, ipsstage, fwstage, lbstage | internal/aliasfeed/feed_test.go; internal/cluster/apply_test.go; internal/cluster/cluster_test.go; internal/fwstage/integration_linux_test.go; internal/fwstage/scale_linux_test.go; internal/confapi/api_test.go,lookup_test.go; scripts/ui-shots.mjs, scripts/ui-smoke.mjs; golden: internal/fwrender/testdata | 1,2,4,5,6 | tested | - |
| `filter_rule` | `internal/model/entities.go` → fwstage, lbstage | internal/anomaly/correlate_test.go; internal/confimport/legacy_test.go; internal/confstore/maint_test.go; cmd/testudo/cluster_e2e_linux_test.go; cmd/testudo/e2e_linux_test.go; internal/confapi/api_test.go,impact_test.go; scripts/ui-identity.mjs, scripts/ui-policy.mjs; golden: internal/fwrender/testdata | 1,2,4,5,6 | tested | - |
| `nat_rule` | `internal/model/entities.go` → fwstage | internal/confimport/legacy_test.go; internal/diagnose/diagnose_test.go; internal/fwrender/render_test.go; internal/fwstage/integration_linux_test.go; scripts/ui-smoke.mjs; golden: internal/fwrender/testdata | 1,2,5,6 | partly | 4 |
| `gateway` | `internal/model/entities.go` → frrstage | internal/confstore/store_test.go; internal/doctor/doctor_test.go; internal/frrender/render_test.go; internal/frrstage/integration_linux_test.go; golden: internal/frrender/testdata | 1,2,5 | partly | 4,6 |
| `route` | `internal/model/entities.go` → frrstage | internal/confstore/maint_test.go; internal/confstore/store_test.go; internal/diagnose/diagnose_test.go; cmd/testudo/fabric_e2e_linux_test.go; internal/frrstage/integration_linux_test.go; internal/confapi/enforcement_test.go; golden: internal/frrender/testdata | 1,2,4,5 | partly | 6 |
| `bgp_neighbor` | `internal/model/entities.go` → frrstage | internal/confstore/store_test.go; internal/engine/credentials_test.go; internal/frrender/render_test.go; internal/frrstage/integration_linux_test.go; internal/confapi/api_test.go; golden: internal/frrender/testdata | 1,2,4,5 | partly | 6 |
| `ospf_area` | `internal/model/entities.go` → frrstage | internal/frrender/render_test.go; internal/fwrender/render_test.go; golden: internal/frrender/testdata | 1,2 | partly | 4,5,6 |
| `vrf` | `internal/model/entities.go` → frrstage | internal/confstore/maint_test.go; internal/confstore/store_test.go; internal/frrender/fabric_test.go; internal/frrstage/integration_linux_test.go | 1,5 | partly | 2,4,6 |
| `wg_tunnel` | `internal/model/entities.go` → frrstage, fwstage, wgstage | internal/confimport/legacy_test.go; internal/confstore/maint_test.go; internal/confstore/store_test.go; scripts/ui-smoke.mjs; golden: internal/wgrender/testdata | 1,2,6 | partly | 4,5 |
| `wg_peer` | `internal/model/entities.go` → frrstage, fwstage, wgstage | internal/confimport/legacy_test.go; internal/engine/identityrules_test.go; internal/flowattr/flowattr_test.go; cmd/testudo/vpn_e2e_linux_test.go; golden: internal/wgrender/testdata | 1,2,5 | partly | 4,6 |
| `user` | `internal/model/entities.go` → fwstage | internal/confapply/impact_test.go; internal/confimport/legacy_test.go; internal/engine/access_test.go; cmd/testudo/access_e2e_linux_test.go; cmd/testudo/cluster_e2e_linux_test.go; internal/confapi/api_test.go,direct_test.go; scripts/ui-identity.mjs | 1,4,5,6 | partly | 2 |
| `group` | `internal/model/entities.go` → fwstage | internal/engine/identityrules_test.go; internal/engine/nac_groups_test.go; internal/engine/remoteusers_test.go; cmd/testudo/dir_e2e_linux_test.go; cmd/testudo/oidc_e2e_test.go; internal/confapi/search_test.go; scripts/ui-identity.mjs; golden: internal/fwrender/testdata, internal/lbrender/testdata | 1,2,4,5,6 | tested | - |
| `role` | `internal/model/entities.go` → engine only | internal/confimport/legacy_test.go; internal/engine/nac_sessions_test.go; internal/localauth/localauth_test.go; cmd/testudo/access_e2e_linux_test.go; cmd/testudo/cluster_e2e_linux_test.go; internal/confapi/direct_test.go,enforcement_test.go; scripts/ui-smoke.mjs | 1,4,5,6 | tested | - |
| `certificate` | `internal/model/entities.go` → radstage, lbstage | internal/invsnap/invsnap_test.go; internal/lbrender/render_test.go; internal/logexport/logexport_test.go; internal/lbstage/integration_linux_test.go; internal/radstage/e2e_test.go; internal/confapi/api_test.go; golden: internal/lbrender/testdata | 1,2,4,5 | partly | 6 |
| `lb_service` | `internal/model/entities.go` → fwstage, lbstage | internal/confstore/maint_test.go; internal/confstore/store_test.go; internal/flowattr/flowattr_test.go; internal/fwstage/balance_linux_test.go; internal/lbstage/integration_linux_test.go; internal/confapi/api_test.go; golden: internal/lbrender/testdata | 1,2,4,5 | partly | 6 |
| `lb_backend_pool` | `internal/model/entities.go` → fwstage, lbstage | internal/confstore/maint_test.go; internal/confstore/store_test.go; internal/flowattr/flowattr_test.go; internal/fwstage/balance_linux_test.go; internal/lbstage/integration_linux_test.go; golden: internal/lbrender/testdata | 1,2,5 | partly | 4,6 |
| `lb_router` | `internal/model/entities.go` → lbstage | internal/confstore/maint_test.go; internal/confstore/store_test.go; internal/flowattr/flowattr_test.go; internal/lbstage/integration_linux_test.go; golden: internal/lbrender/testdata | 1,2,5 | partly | 4,6 |
| `middleware` | `internal/model/entities.go` → lbstage | internal/lbrender/render_test.go; internal/lbstage/integration_linux_test.go; golden: internal/lbrender/testdata | 1,2,5 | partly | 4,6 |
| `site` | `internal/model/entities.go` → engine only | internal/cluster/manager_test.go; internal/confimport/legacy_test.go; internal/confstore/credmig_test.go; cmd/testudo/fabric_e2e_linux_test.go; cmd/testudo/ips_e2e_linux_test.go; internal/confapi/api_test.go,scope_test.go; golden: internal/fwrender/testdata | 1,2,4,5 | partly | 6 |
| `cluster_node` | `internal/model/entities.go` → frrstage, ifstage, svcstage, hastage, radstage | internal/confimport/legacy_test.go; internal/confstore/maint_test.go; internal/confstore/refs_test.go; cmd/testudo/fabric_e2e_linux_test.go; internal/flowattr/integration_linux_test.go; internal/confapi/scope_test.go; golden: internal/fwrender/testdata | 1,2,4,5 | partly | 6 |
| `firewall_policy` | `internal/model/entities.go` → fwstage | internal/confimport/legacy_test.go; internal/confstore/maint_test.go; internal/diagnose/diagnose_test.go; internal/fwstage/balance_linux_test.go; internal/fwstage/integration_linux_test.go; internal/confapi/rulebase_test.go; golden: internal/fwrender/testdata | 1,2,4,5 | partly | 6 |
| `access_resource` | `internal/model/entities.go` → fwstage | internal/engine/access_test.go; internal/fwrender/render_test.go | 1 | partly | 2,4,5,6 |
| `policy_route` | `internal/model/entities.go` → frrstage | internal/frrender/render_test.go; internal/frrstage/integration_linux_test.go; golden: internal/frrender/testdata | 1,2,5 | partly | 4,6 |
| `access_policy` | `internal/model/entities.go` → fwstage | internal/fwrender/render_test.go; cmd/testudo/vpn_e2e_linux_test.go | 1,5 | partly | 2,4,6 |
| `oidc_provider` | `internal/model/entities.go` → engine only | internal/oidcauth/*_test.go; internal/confapi/api_test.go; scripts/ui-smoke.mjs | 1,4,6 | tested | - |
| `ldap_directory` | `internal/model/entities.go` → engine only | internal/confstore/credmig_test.go; internal/engine/nac_groups_test.go; cmd/testudo/cluster_e2e_linux_test.go; cmd/testudo/dir_e2e_linux_test.go | 1,5 | partly | 4,6 |
| `radius_server` | `internal/model/entities.go` → engine only | internal/engine/credentials_test.go; cmd/testudo/dir_e2e_linux_test.go | 1,5 | partly | 4,6 |
| `radius_accounting` | `internal/model/entities.go` → engine only | internal/confstore/radacctmig_test.go | 1 | partly | 4,6 |
| `ips_policy` | `internal/model/entities.go` → ipsstage, fwstage | internal/diagnose/diagnose_test.go; internal/fwrender/render_test.go; internal/intel/model_test.go; internal/ipsstage/integration_linux_test.go | 1,5 | partly | 2,4,6 |
| `ips_rule_source` | `internal/model/entities.go` → engine only | internal/confstore/credmig_test.go; internal/ipsstage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `app_rule` | `internal/model/entities.go` → ipsstage | internal/ipsstage/stage_test.go; internal/ipsstage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `rollout_policy` | `internal/model/entities.go` → engine only | internal/cluster/apply_test.go (build rollout; canary policy code in confapply/cluster.go at 0%) | 1 | partly | 4,6 |
| `xdp_filter` | `internal/model/entities.go` → xdpstage | internal/xdpstage/stage_test.go | 1 | partly | 4,5,6 |
| `intel_source` | `internal/model/entities.go` → engine only | internal/confstore/credmig_test.go; internal/engine/credentials_test.go; internal/engine/defaults_test.go; internal/confapi/credentials_test.go | 1,4 | partly | 6 |
| `tacacs_server` | `internal/model/entities.go` → engine only | internal/dirauth/tacacs_tls_test.go (protocol only) | 1 | partly | 4,6 |
| `saml_provider` | `internal/model/entities.go` → engine only | internal/samlauth/saml_test.go; internal/samlauth/logout_test.go; cmd/testudo/dir_e2e_linux_test.go | 1,5 | partly | 4,6 |
| `api_token` | `internal/model/entities.go` → engine only | internal/confapi/api_test.go | 4 | partly | 1,6 |
| `wall_display` | `internal/model/entities.go` → engine only | internal/web/walls_test.go; scripts/ui-wall.mjs | 1,6 | partly | 4 |
| `fabric` | `internal/model/entities.go` → engine only | internal/confstore/maint_test.go; internal/flowattr/flowattr_test.go; internal/flowcorr/flowcorr_test.go; cmd/testudo/fabric_e2e_linux_test.go | 1,5 | partly | 4,6 |
| `path_policy` | `internal/model/entities.go` → frrstage | internal/confstore/maint_test.go; internal/frrender/fabric_test.go | 1 | partly | 2,4,5,6 |
| `ha_pair` | `internal/model/entities.go` → svcstage, hastage | internal/confstore/maint_test.go; internal/engine/stonith_test.go; internal/fwrender/render_test.go; internal/hastage/fencing_linux_test.go; internal/hastage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `fence_device` | `internal/model/entities.go` → engine only | internal/engine/stonith_test.go | 1 | partly | 4,6 |
| `captive_portal` | `internal/model/entities.go` → fwstage | internal/engine/portal_test.go; internal/fwrender/render_test.go; internal/web/portal_test.go | 1 | partly | 2,4,5,6 |
| `voucher_batch` | `internal/model/entities.go` → engine only | internal/engine/portal_test.go | 1 | partly | 4,6 |
| `dhcp_scope` | `internal/model/entities.go` → svcstage | internal/confstore/refs_test.go; internal/confstore/svcchecks_test.go; internal/fwrender/render_test.go; internal/svcstage/failover_linux_test.go; internal/svcstage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `router_advert` | `internal/model/entities.go` → svcstage | internal/confstore/svcchecks_test.go; internal/fwrender/render_test.go; internal/svcrender/render_test.go; internal/svcstage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `dns_resolver` | `internal/model/entities.go` → svcstage | internal/confstore/refs_test.go; internal/confstore/svcchecks_test.go; internal/fwrender/render_test.go; internal/svcstage/filtering_linux_test.go; internal/svcstage/integration_linux_test.go; scripts/ui-smoke.mjs | 1,5,6 | partly | 4 |
| `dns_record` | `internal/model/entities.go` → svcstage | internal/confstore/refs_test.go; internal/confstore/svcchecks_test.go; internal/svcrender/render_test.go; internal/svcstage/filtering_linux_test.go; internal/svcstage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `ntp_service` | `internal/model/entities.go` → svcstage | internal/confstore/svcchecks_test.go; internal/engine/naming_test.go; internal/fwrender/render_test.go; internal/svcstage/integration_linux_test.go | 1,5 | partly | 4,6 |
| `dhcp_relay` | `internal/model/entities.go` → svcstage | internal/svcrender/render_test.go; internal/svcstage/relay_linux_test.go | 1,5 | partly | 4,6 |
| `snmp_user` | `internal/model/entities.go` → svcstage | internal/svcrender/render_test.go; internal/svcstage/snmp_linux_test.go | 1,5 | partly | 4,6 |
| `snmp_agent` | `internal/model/entities.go` → svcstage | internal/svcrender/render_test.go; internal/svcstage/snmp_linux_test.go | 1,5 | partly | 4,6 |
| `access_grant` | `internal/model/entities.go` → fwstage | internal/engine/access_test.go; internal/fwrender/render_test.go | 1 | partly | 2,4,5,6 |
| `node_settings` | `internal/model/entities.go` → engine only | internal/engine/naming_test.go; internal/engine/nodesettings_test.go; internal/svcrender/render_test.go | 1 | partly | 4,6 |
| `log_export` | `internal/model/entities.go` → engine only | internal/logexport/logexport_test.go | 1 | partly | 4,6 |
| `geo_region` | `internal/model/georegion.go` → fwstage | internal/engine/defaults_test.go; internal/fwrender/fromto_test.go; internal/policylookup/fromto_test.go | 1 | partly | 2,4,5,6 |
| `device_class` | `internal/model/infra.go` → engine only | only the loops over all kinds | - | untested | 1,4,6 |
| `snmp_profile` | `internal/model/infra.go` → engine only | internal/engine/infrasched_test.go; internal/engine/repair_test.go | 1 | partly | 4,6 |
| `infra_discovery` | `internal/model/infra.go` → engine only | internal/engine/repair_test.go | 1 | partly | 4,6 |
| `network_device` | `internal/model/infra.go` → engine only | internal/engine/infrasched_test.go; internal/engine/nac_ports_test.go | 1 | partly | 4,6 |
| `check_exception` | `internal/model/infra.go` → engine only | internal/netcheck/netcheck_test.go | 1 | partly | 4,6 |
| `firmware_baseline` | `internal/model/infra.go` → engine only | internal/netcheck/netcheck_test.go | 1 | partly | 4,6 |
| `wireless_controller` | `internal/model/infra.go` → engine only | internal/wlc/unifi_test.go | 1 | partly | 4,6 |
| `radius_client` | `internal/model/nac.go` → radstage | internal/confstore/radacctmig_test.go; internal/engine/nac_groups_test.go; internal/engine/nac_ports_test.go; internal/radstage/e2e_test.go; golden: internal/radrender/v3/testdata | 1,2,5 | partly | 4,6 |
| `nac_scope` | `internal/model/nac.go` → radstage | internal/nac/decide_test.go; internal/nac/ports_test.go; internal/radstage/stage_test.go; internal/radstage/e2e_test.go; golden: internal/radrender/v3/testdata | 1,2,5 | partly | 4,6 |
| `nac_settings` | `internal/model/nac.go` → radstage | internal/lbrender/render_test.go; internal/nac/decide_test.go; internal/radstage/runtime_test.go; internal/radstage/e2e_test.go; golden: internal/radrender/v3/testdata | 1,2,5 | partly | 4,6 |
| `nac_role` | `internal/model/nac.go` → radstage | internal/nac/decide_test.go; internal/radstage/stage_test.go; internal/radstage/e2e_test.go; scripts/ui-nac.mjs; golden: internal/radrender/v3/testdata | 1,2,5,6 | partly | 4 |
| `nac_policy` | `internal/model/nac.go` → radstage | internal/nac/decide_test.go; internal/radstage/e2e_test.go; golden: internal/radrender/v3/testdata | 1,2,5 | partly | 4,6 |
| `nac_endpoint` | `internal/model/nac.go` → engine only | internal/nac/decide_test.go; internal/radstage/stage_test.go; cmd/testudo/nac_portal_e2e_linux_test.go; internal/radstage/e2e_test.go; scripts/ui-nac.mjs | 1,5,6 | partly | 4 |
| `certificate_authority` | `internal/model/nac.go` → radstage | internal/engine/nac_pki_test.go; internal/nac/decide_test.go; internal/radstage/runtime_test.go; internal/radstage/e2e_test.go; golden: internal/radrender/v3/testdata | 1,2,5 | partly | 4,6 |
| `host` | `internal/model/objects.go` → fwstage | internal/aliasfeed/feed_test.go; internal/anomaly/correlate_test.go; internal/cluster/harness_test.go; cmd/testudo/cluster_e2e_linux_test.go; cmd/testudo/services_e2e_linux_test.go; internal/confapi/api_test.go,lookup_test.go; scripts/ui-nac.mjs, scripts/ui-smoke.mjs; golden: internal/fwrender/testdata | 1,2,4,5,6 | tested | - |
| `host_group` | `internal/model/objects.go` → fwstage | internal/confstore/objchecks_test.go; internal/fwrender/render_test.go; internal/model/model_test.go | 1 | partly | 2,4,5,6 |
| `service` | `internal/model/objects.go` → fwstage | internal/confstore/objchecks_test.go; internal/engine/svcnames_test.go; internal/fwrender/render_test.go; cmd/testudo/access_e2e_linux_test.go; internal/confapi/api_test.go,lookup_test.go; scripts/ui-smoke.mjs; golden: internal/fwrender/testdata | 1,2,4,5,6 | tested | - |
| `service_group` | `internal/model/objects.go` → fwstage | internal/confstore/objchecks_test.go; internal/fwrender/render_test.go; internal/policylookup/objects_test.go | 1 | partly | 2,4,5,6 |
| `policy_set` | `internal/model/policysets.go` → engine only | internal/confapi/policysets_test.go | 4 | partly | 1,6 |
| `policy_set_instance` | `internal/model/policysets.go` → engine only | internal/confapi/policysets_test.go | 4 | partly | 1,6 |
| `scan_schedule` | `internal/model/scanschedule.go` → engine only | internal/engine/schedules_test.go | 1 | partly | 4,6 |

Observations:

* The generic CRUD handler serves 87 kinds × 8 operations (list, create,
  get, put, delete, effective, references, used-by/uses). Requests in tests
  reach 21 kinds for create, 11 for put, 11 for get, 8 for list, 4 for
  delete, 2 for references and 1 each for effective, used-by and uses.
* Kinds the engine alone acts on (31) have no apply stage and no
  real-kernel test unless an end-to-end test of the binary happens to
  create them (`site`, `role`, `credential`, `fabric`, `nac_endpoint`).
  Their behaviour is tested in the subsystem packages (`samlauth`,
  `dirauth`, `logexport`, `wlc`, `netcheck`, `infra`), not through the
  object.
* `device_class` is read by `internal/nac` and the engine and appears in
  no test.

## API routes

### openapi.json (served by `internal/confapi`)

`confapi.TestOpenAPIDescribesEveryRoute` holds the served routes and the
document to each other, so every `confapi` route is described. Contract
coverage by operation:

| Group | Operations | With a Go contract test | Only in real-kernel end-to-end tests | None |
|---|---|---|---|---|
| per-kind generic (`/api/v1/{plural}…`) | 799 | 49 | 22 | 728 |
| other | 94 | 42 | 15 | 37 |
| all | 893 | 91 | 37 | 765 |

Operations outside the generic CRUD without any test request:

| Area | Operations |
|---|---|
| infrastructure | `GET /api/v1/infra`, `GET /api/v1/infra-changes`, `GET /api/v1/infra-devices/{id}` and its `/config`, `/diff`, `/macs`, `/snapshots`, `/traffic`, `POST /api/v1/infra-devices/{id}/read`, `GET /api/v1/infra-findings`, `GET /api/v1/infra-locate`, `POST /api/v1/infra-poll`, `GET /api/v1/wlc` |
| network access | `GET /api/v1/nac/engine`, `GET /api/v1/nac/impact`, `GET /api/v1/nac/sessions`, `POST /api/v1/nac/sessions/{mac}/disconnect`, `POST /api/v1/nac/sessions/{mac}/reauthenticate`, `POST /api/v1/nac/certificates`, `POST /api/v1/nac/certificates/{serial}/revoke`, `POST /api/v1/nac/enrolment-codes` (some reached by `scripts/ui-nac.mjs` through the page) |
| cluster and HA | `DELETE /api/v1/cluster/members/{id}`, `POST /api/v1/cluster/members/{id}/{action}`, `POST /api/v1/cluster/snapshot`, `POST /api/v1/cluster/transfer`, `POST /api/v1/ha/stonith` |
| discovery | `GET /api/v1/scans`, `DELETE /api/v1/scans/{id}`, `GET /api/v1/scan-profiles` |
| logs and intelligence | `GET /api/v1/logs/stats`, `GET /api/v1/logs/top`, `GET /api/v1/intel/catalog`, `GET /api/v1/intel/lookup` |
| other | `GET /api/v1/history/verify` (the hash-chain check), `GET /api/v1/identity-bindings`, `POST /api/v1/rule-impact` (only `scripts/ui-policy.mjs`), `GET /api/v1/schema/openapi.json` |

Cross-cutting contract properties:

| Property | Tests | Status | Missing |
|---|---|---|---|
| RBAC per role | `confapi/api_test.go:TestPermissionsAreEnforcedPerKind` (operator, viewer, area-limited user on 6 routes), `scope_test.go:TestPermissionsLimitedToASite`, `enforcement_test.go:TestEnforcementAsksOnlyForWhatTheCallerMayRead`, `jobs_test.go:TestJobsBySight`, `api_test.go:TestTokensCarryNoMoreThanTheirCreator`, `intelpreview_test.go:TestIntelPreviewNeedsWrite`, `api_test.go:TestCertificateEndpointsKeepKeysOutOfAnswers` | partly | no route × role matrix; `perm` is at 93.5 % but which permission each route demands is not tested per route |
| pagination, filter, sort | `api_test.go:TestCRUDWithETagAndIfMatch` (`q=`, `sort=`, `offset=`, `limit=`, `Testudo-Total` on aliases), `logs_test.go:TestLogsAPI`, `lookup_test.go:TestObjectHistory` (`limit`) | partly | one kind only; no test over every list route |
| optimistic concurrency | `TestCRUDWithETagAndIfMatch`, `TestTwoAdminsGetACleanConflict`, `confstore:TestStaleWriteGetsConflictWithFieldDiff` | tested | – |
| write → audit | `users_test.go:TestLocalUserCredentials` (credential audit rows), `lookup_test.go:TestObjectHistory`, `api_test.go:TestRollbackRevertAndImport` | partly | no test asserts an audit entry for every write route |
| secrets never answered | `TestSecretsNeverLeaveAndSurviveARoundTrip`, `credentials_test.go:TestCredentialValuesAreWriteOnly`, `TestClientSecretGoesToTheNodeAndStaysThere` | tested | – |

### Routes served outside openapi.json (a gap in itself)

`internal/web` registers 66 routes of its own (plus the catch-alls `/` and
`/api/v1/`), and the decision API for FreeRADIUS (`internal/nac/api.go`)
serves 4; none is in `openapi.json`, so the route-parity test does not see
them. Eleven of them are under `/api/v1/` and look like part of the
documented API. About 40 have no test of any kind.

| Route | Tests |
|---|---|
| `GET /api/v1/metrics` | `scripts/ui-wall.mjs` only |
| `GET /api/v1/overviews`, `GET /api/v1/overviews/{area}` | `internal/web/walls_test.go`, `scripts/ui-wall.mjs` |
| `POST /api/v1/wall-displays/pair` | none (ui-wall pairs through the page) |
| `GET /api/v1/summary`, `POST /api/v1/summary/send` | none over HTTP (`summary_test.go` tests the functions) |
| `GET /api/v1/anomalies`, `GET /api/v1/anomalies/{id}`, `POST /api/v1/anomalies/{id}/{action}` | none |
| `GET /api/v1/changes/since`, `POST /api/v1/changes/seen` | none |
| `/api/me`, `/api/logout`, `/login`, `/healthz`, `/readyz`, `/metrics` | real-kernel end-to-end tests |
| `/api/pam`, `/api/pam/request`, `/approve`, `/deny`, `/revoke` | `cmd/testudo/vpn_e2e_linux_test.go`, `cluster_e2e_linux_test.go` |
| `/api/pam/breakglass`, `/api/pam/ssh/cert` | none |
| `/api/me/passwd`, `/api/me/totp/enroll`, `/api/me/totp/disable` | none |
| `/access/login` | `cmd/testudo/access_e2e_linux_test.go` |
| `/auth/oidc/login`, `/auth/oidc/callback` | `cmd/testudo/oidc_e2e_test.go` (not in CI) |
| `/auth/oidc/backchannel-logout` | none |
| `/scep`, `/cgi-bin/pkiclient.exe` | `internal/web/scep_test.go`, `internal/engine/nac_scep_test.go` |
| `GET /.well-known/est/cacerts`, `POST /.well-known/est/simpleenroll`, `GET /pki/{file}` | none over HTTP |
| `/api/snapshot`, `/api/live` | real-kernel end-to-end tests, `scripts/ui-wall.mjs`; `internal/web/live_test.go` tests the stream |
| `/api/settings`, `/api/baseline/reset`, `/api/probe`, `/api/series` | none |
| `/api/sessions`, `/api/session/detail`, `/api/session/snapshot` | none |
| `/api/capture/start` | `cmd/testudo/vpn_e2e_linux_test.go`, `fabric_e2e_linux_test.go` |
| `/api/capture/stop`, `/api/capture/clear` | none |
| `/api/firewall/reset-counter`, `/api/firewall/view`, `/api/firewall/rendered`, `/api/conntrack/flush` | none |
| `/api/tcpdump/start`, `/stop`, `/remove` | none |
| `/api/device/scan`, `/api/device/nmap-scan`, `/api/connect` | none |
| `GET /console/wall`, `/console/wall/state`, `/console/wall/pair` | `scripts/ui-wall.mjs` (the page) |
| `/console/_gallery` | `scripts/ui-policy.mjs` (ListInput) |
| `/static/` | `internal/web/static_test.go` |
| `/config` | none |
| portal: `/`, `/portal/style.css` | `internal/web/portal_test.go`, `cmd/testudo/portal_e2e_linux_test.go` |
| decision API for FreeRADIUS (`internal/nac/api.go`): `POST /v1/post-auth`, `/v1/authenticate`, `/v1/accounting`, `/v1/cert` | through FreeRADIUS in `radrender/v3:TestMABFlows`, `radstage:TestEndToEnd` (Docker); no direct HTTP test of `/v1/cert` |

## Renderers and stages

| Capability | Where | Tests | Layers present | Status | Missing |
|---|---|---|---|---|---|
| nftables ruleset | `internal/fwrender` | `render_test.go:TestRenderGolden` (`testdata/site.nft`), `TestGoldenSiteAfterTheAliasMigration`/`TestSchema3RulesRenderTheSame` (`schema3.nft`), `TestRenderIsDeterministic`, `listing_test.go:TestListingMatchesTheRenderedText`, ~30 more; `kernel_linux_test.go:TestGoldenRulesetLoadsIntoAKernel`, `TestNegatedRulesLoadIntoAKernel`, `TestObjectsLoadIntoAKernel`, `TestFromToLoadsIntoAKernel`; `scale_test.go:TestRenderAtScale` | 1,2,5,10 | tested | coverage 84.8 % < 90 % |
| firewall stage (load, drift, offload, synproxy, kernel balancing) | `internal/fwstage` | `TestAModelWithoutPolicyNeedsNoPrivileges`; real kernel: `TestRulesetOnARealKernel`, `TestKernelBalancingOnARealKernel`, `TestFlowOffloadOnARealKernel`, `TestLateDeviceJoinsTheFlowtable`, `TestSynProxyOnARealKernel`, `TestScaleOnARealKernel` | 1,5 | partly | unit tests of apply/rollback/drift paths (22.2 %) |
| FRR (static, policy routes, VRF, BGP, OSPF, fabric) | `internal/frrender` | `TestRenderGolden` (`testdata/frr.conf`), `TestGatewayGroupFailover`, `TestFabric*`, `TestSiteToSiteTunnelRoutes`; `TestGoldenConfigPassesFRRCheck` (netns) | 1,2,5 | partly | `TestFabricConfigPassesFRRCheck` never runs; no golden for the fabric; OSPF and path policies only in the one golden |
| routing stage | `internal/frrstage` | `TestRoutingOnARealKernel` | 5 | partly | no unit tests (0 %) |
| Kea, Unbound, chrony, radvd, snmpd, DHCP relay | `internal/svcrender` | 13 tests in `render_test.go` (`TestEveryServiceOnTheLAN`, `TestPairSharesLeases`, `TestFiltering`, `TestSNMPAgent` …) | 1 | partly | no golden files |
| services stage | `internal/svcstage` | `TestBlocklistZone`, `TestWriteBlocklist`, `TestDesiredNames`, `TestRedactHidesSNMPPasswords`, `TestNoServicesNeedNoWrites`, `TestKeaCheckWithoutMissingDevices`, `TestWriteFileIgnoresUmask`; real kernel: `TestServicesOnARealKernel`, `TestDHCPFailoverOnARealKernel`, `TestDHCPRelayOnARealKernel`, `TestFilteringOnARealKernel`, `TestSNMPv3OnARealKernel` | 1,5 | partly | unit coverage 29.0 % |
| keepalived, conntrackd, fencing | `internal/harender` | `TestBothMembersRenderMirroredConfigs`, `TestPreemptAndExplicitPriority`, `TestNodesOutsideAPairRenderNothing`, `TestFencing`, `TestStonith` | 1 | partly | no golden files |
| HA stage | `internal/hastage` | `TestPairOnARealKernel`, `TestFencingOnARealKernel` | 5 | partly | no unit tests (0 %) |
| Traefik (proxy, ACME, middlewares) | `internal/lbrender` | `TestRenderGolden` (`testdata/proxy.golden`), `TestBackendsAtOtherSitesTakeOver`, `TestACME*` | 1,2 | partly | 79.2 % < 90 % |
| proxy stage | `internal/lbstage` | `TestSeedStoresPutsTheCopyIntoTheStore`; `TestProxyOnARealKernel`, `TestProxyPrefersLocalBackends` | 1,5 | partly | 11.1 % |
| WireGuard devices and client config | `internal/wgrender` | `TestRenderGolden` (`testdata/devices.json`), `TestClientConfig` (`client-split.conf`), `TestConflictsAreNamed` | 1,2 | partly | no real-kernel test of the stage outside `TestVPNEndToEnd` |
| WireGuard stage | `internal/wgstage` | `TestStage` | 1 | partly | real kernel only through `cmd/testudo:TestVPNEndToEnd` |
| FreeRADIUS configuration | `internal/radrender/v3` (`internal/radrender` has no tests) | `TestGolden` (65 golden files), `TestDeterministic`, `TestSecretsAreMarked`, `TestValidateRefuses`; Docker: `TestRadiusdAcceptsTheConfig` (`radiusd -XC`), `TestMABFlows` (radclient), `TestZoneFallback` | 1,2,5 | tested | `internal/radrender` 0 % |
| network access stage | `internal/radstage` | `TestCertificatesAreRuntime`, `TestEAPWaitsForItsCertificate`, `TestRenderCheckApplyRefresh`, `TestBuildRefused`, `TestDisabledStops`; Docker: `TestEndToEnd` (eapol_test, radclient) | 1,3,5 | tested | – |
| network access decisions, CoA | `internal/nac` | `TestDecideAsInTheDrafts`, `TestCoA`, `TestZone*`, `TestPEAPCheck`, …; Docker: `TestCoAAgainstFreeRADIUS`, `TestTagsAgainstDictionaries` | 1,5 | partly | 52.1 %; `/v1/cert` |
| IPsec (strongSwan) | `internal/ipsecstage` | `TestRenderDefaultsAndSecrets`, `TestRenderRefusesClashes`, `TestKeyFromACredential`, `TestRollbackStopsACharonThatNeverAnswered`, `TestReconcileLoadsTheTunnelsIntoANewCharon`; `TestIPsecOnARealKernel` | 1,3,5 | partly | no golden of swanctl configuration |
| IPS (Suricata) | `internal/ipsstage`, `internal/ips` | `TestAppRulesRender`, `TestARunningSuricataIsAdopted`, `TestAnUnchangedConfigurationIsNotCheckedAgain`; `TestIPSOnARealKernel`, `cmd/testudo:TestIPSEndToEnd` | 1,5 | partly | no golden of `suricata.yaml` |
| XDP early drop | `internal/xdpstage`, `internal/xdp` | `TestStage`, `TestPortsAndRate`, `TestKey`, `TestParsePort`; `TestDropOnARealKernel`, `TestPortsAndSYNRateOnARealKernel`, `TestListsAtScale`, `TestLoadsWithTheServiceCapabilities`, `cmd/testudo:TestEarlyDropEndToEnd` | 1,5 | partly | `xdp` 10.8 % in the unit run |
| interfaces, bonds, bridges, VLANs, PPPoE, DHCP clients | `internal/ifstage` | 12 unit tests incl. `TestRollbackRestoresTheDevice`, `TestAFailedLinkSyncLeavesNothing`; `TestInterfacesOnARealKernel`, `TestLinksOnARealKernel`, `TestPPPoEOnARealKernel`, `TestPrefixDelegationOnARealKernel` | 1,3,5 | tested | – |
| policy lookup ("what is blocking me") | `internal/policylookup` | `TestLookup*`, `TestMatrixAgreesWithTheLookup`, `TestAliasMigrationKeepsEveryVerdict`, `TestDefaultsOpenTheFirewall` | 1 | partly | 86.4 % < 90 %; no comparison with a real kernel verdict |

## Apply engine (layer 3)

| Behaviour | Where | Tests | Status | Missing |
|---|---|---|---|---|
| dry run | `internal/confapply/engine.go` | `engine_test.go:TestFailedDryRunChangesNothing`, `pending_test.go:TestOnlyTheStagesAChangeAltersAreChecked` | tested | – |
| diff / plan / impact | `confapply`, `confapi/impact.go` | `TestManualRollbackAndPlan`, `impact_test.go:TestConfirmationByImpact`, `confapi/impact_test.go:TestImpactNamesTheConnectionsAChangeStops`, `confapi/direct_test.go:TestDirectApply` | tested | – |
| commit | `confapply` | `TestApplyThenConfirm`, `TestStartAppliesTheModel`, `TestUntouchedStagesAreLeftAlone`, `TestOutsideInputCountsAsAChange` | tested | – |
| commit-confirm (60 s, restart) | `confapply` | `TestUnconfirmedChangeRollsBackAutomatically`, `TestRestartInsideTheWindowRollsBack`, `TestConfirmationByImpact` | tested | no real-kernel test lets a change lapse |
| rollback | `confapply` | `TestManualRollbackAndPlan`, `TestRollbackContinuesPastABrokenStage`; stages: `ifstage:TestRollbackRestoresTheDevice`, `ipsecstage:TestRollbackStopsACharonThatNeverAnswered` | tested | stage-level rollback tests for fwstage, svcstage, lbstage, hastage, frrstage, wgstage, xdpstage |
| stage failure | `confapply` | `TestFailedApplyRestoresEveryStage`, `status_test.go:TestStatusReportsKindsSyncAndFailures` | tested | – |
| partial failure | `confapply` | `TestRollbackContinuesPastABrokenStage` | tested | – |
| HA replication | `confapply/cluster.go`, `internal/cluster`, `confstore/replicate.go` | `confstore:TestReplicatedStoresStayIdentical`, `TestLosingTheRaceForAnIndexIsReported`, `cluster/apply_test.go`, `pending_test.go:TestAMemberAnswersPendingDuringAnApply`, `cmd/testudo:TestClusterEndToEnd` | partly | `confapply/cluster.go` 0 % in unit tests (canary, sync, override, repair) |
| enforcement status (ADR 0013) | `internal/engine/enforcement.go`, `confapi/enforcement.go` | `engine:TestEveryKindIsEnforcedOrStoredOnly`, `TestKindStatesFollowTheStages`, `confapi:TestEnforcementAsksOnlyForWhatTheCallerMayRead` | partly | the ADR's per-rule kernel check ("not in the kernel") is not implemented or tested; per-object state (`?ids=`) not tested |

## Daemons and privileged operations

Managed daemons (`internal/netops/daemons.go`) and where they really run:

| Daemon | Unit tests | Real runs |
|---|---|---|
| keepalived, conntrackd | `netops/daemons_test.go`, `harender` | `hastage:TestPairOnARealKernel`, `TestFencingOnARealKernel` |
| kea-dhcp4, kea-dhcp6 | `netops/daemons_test.go:TestKeaRunsAsItsUnit`, `svcrender` | `svcstage` real-kernel tests, `cmd/testudo:TestServicesEndToEnd` |
| unbound | `svcrender`, `svcstage/stage_test.go` | `TestServicesOnARealKernel`, `TestFilteringOnARealKernel` |
| chronyd | `svcrender` | `TestServicesOnARealKernel`, `TestServicesEndToEnd` |
| radvd | `svcrender` | `TestServicesOnARealKernel`, `TestPrefixDelegationOnARealKernel` |
| suricata | `netops/daemons_test.go:TestSuricataRunsAsItsUnit`, `ipsstage/stage_test.go` | `TestIPSOnARealKernel`, `TestIPSEndToEnd` |
| radiusd (Testudo's FreeRADIUS) | `radrender/v3` | Docker tests, `TestNACPortalEndToEnd`, `TestLANIdentityEndToEnd`, `scripts/freeradius/unit-test.sh` |
| charon | `ipsecstage/stage_test.go` | `TestIPsecOnARealKernel` |
| snmpd | `svcrender:TestSNMPAgent` | `TestSNMPv3OnARealKernel`, `infra:TestPollsARealAgent` |
| dnsmasq | – | `svcstage:TestDHCPRelayOnARealKernel` (as the relayed-to server) |
| dhclient, dhcpcd, dhcpcd6 | `netops/daemons_test.go:TestDHCPClientRequestsAreChecked`, `TestDHCPClientsRunAsUnitsUnderSystemd`, `ifstage/stage_test.go` | `TestInterfacesOnARealKernel`, `TestPrefixDelegationOnARealKernel` |
| pppd | `ifstage/stage_test.go:TestAPPPoESession` | `TestPPPoEOnARealKernel` |
| traefik (proxy op) | `lbrender` | `lbstage` real-kernel tests, `TestPublishedServiceNeedsLogin` |
| FRR (zebra, bgpd, …) | `frrender` | `TestRoutingOnARealKernel`, `TestFabricEndToEnd` |

Privileged operations (`OpKind` in `internal/netops`, 34): 13 have a unit
test in `internal/netops/backend_test.go` (`addr_add`, `addr_del`,
`ct_flush`, `ct_list`, `fw_reset_counter`, `fw_rules`, `fw_summary`,
`iface_down`, `iface_up`, `mtu_set`, `nft_apply`, `wg_devices`, plus
`sysctl` in `cmd/testudo/fabric_e2e_linux_test.go`). The other 21
(`daemon_control`, `daemon_status`, `frr_available`, `frr_check`,
`frr_reload`, `frr_show`, `ipsec_status`, `ipsec_sync`, `links_sync`,
`netplan_list`, `nft_available`, `nft_check`, `nft_list`, `pam_auth`,
`proxy_control`, `proxy_status`, `routing_sync`, `socket_owners`,
`wg_sync`, `xdp_status`, `xdp_sync`) are reached only indirectly through
stage real-kernel tests. The privilege-separation path itself is tested by
`internal/privsep` (`TestServeMutateRoundTrip`, `TestPeerUID`,
`TestPeerRejection`, `TestFDPassing`, `TestDropPrivilegesSubprocess`,
chunking tests) and end to end by `cmd/testudo:TestPrivilegedPathEndToEnd`
and `TestLoadsWithTheServiceCapabilities`. No test checks that every
`OpKind` is refused without `--allow-netops-write`.

## Real traffic (layer 5)

| Topic | Tests | Status | Missing |
|---|---|---|---|
| rules by zone | `fwstage:TestRulesetOnARealKernel` | tested | – |
| rules by interface | `fwrender:TestFromToLoadsIntoAKernel` (loads only) | partly | real connections through a zone narrowed to interfaces |
| rules by address (hosts, ranges, groups, services) | `TestRulesetOnARealKernel`, `TestObjectsLoadIntoAKernel` | tested | – |
| rules by location (GeoIP) | `TestFromToLoadsIntoAKernel` (loads, refreshes the set) | partly | traffic from a country set |
| rules by user | `cmd/testudo:TestLANIdentityEndToEnd`, `TestVPNEndToEnd`, `TestCaptivePortalEndToEnd`, `TestDirectoryLoginEndToEnd` | tested | – |
| NAT | `flowattr:TestNATAttributionOnARealKernel`, `TestRulesetOnARealKernel`, `TestLegacyFirewallMovesIntoTheModel` | tested | SNAT/one-to-one NAT traffic not seen in a test name |
| routing and failover | `frrstage:TestRoutingOnARealKernel`, `hastage:TestPairOnARealKernel`, `TestFencingOnARealKernel`, `cmd/testudo:TestFabricEndToEnd`, `TestClusterEndToEnd` | tested | – |
| DHCP and DNS | `svcstage:TestServicesOnARealKernel`, `TestDHCPFailoverOnARealKernel`, `TestDHCPRelayOnARealKernel`, `TestFilteringOnARealKernel`, `cmd/testudo:TestServicesEndToEnd` | tested | – |
| VPN | `cmd/testudo:TestVPNEndToEnd` (WireGuard), `ipsecstage:TestIPsecOnARealKernel` | tested | – |
| load balancing | `fwstage:TestKernelBalancingOnARealKernel`, `lbstage:TestProxyOnARealKernel`, `TestProxyPrefersLocalBackends`, `cmd/testudo:TestPublishedServiceNeedsLogin` | tested | – |
| IPS drop | `ipsstage:TestIPSOnARealKernel`, `cmd/testudo:TestIPSEndToEnd`, `xdp:TestDropOnARealKernel`, `cmd/testudo:TestEarlyDropEndToEnd` | tested | – |
| NAC with radclient / eapol_test | `radstage:TestEndToEnd`, `radrender/v3:TestMABFlows` (Docker, `scripts/freeradius/tests.sh`); `cmd/testudo:TestNACPortalEndToEnd` (netns) | tested | – |

## Console pages and wizards (layer 6 and up)

Browser suites: `scripts/ui-smoke.mjs` (main paths, old-address
redirects, diagnose, hosts list filter/keyboard/sheet/reload, port-forward
wizard to its review), `ui-sheet.mjs` (side sheet at three widths, focus,
Escape, `j`), `ui-policy.mjs` (ListInput, rule table filter in the
address, rule editor sentence), `ui-identity.mjs`, `ui-nac.mjs`,
`ui-topology.mjs`, `ui-wall.mjs`, and `ui-shots.mjs` (screenshots of every
sidebar page in light and dark, no assertions). All run against a live
console; none runs in CI. JavaScript units run in Go:
`internal/web/js_test.go:TestConsoleScripts` runs the 8 files in
`internal/web/jstest` (table, store, empty, norows, feedback, glossary,
templates, topolayout); `lint_test.go`, `sections_test.go`,
`config_test.go`, `listinput_test.go` check the assets statically.

| Page (`#/live/…`) | Implemented in | Playwright with assertions | Status | Missing |
|---|---|---|---|---|
| dashboard | `overview-page.js` | ui-smoke | partly | states, URL restore |
| firewall, firewall-overview | `overview-page.js`, `config.js`, `rules.js` | ui-smoke, ui-policy | partly | CRUD apply path, empty/error states |
| nat | `config.js`, `wizards.js` | ui-smoke (redirect, wizard start) | partly | CRUD |
| logs, alerts | `logs.js`, `app.js` | ui-smoke (redirects with `q=`) | partly | filter, paging, live tail |
| sessions, connections, talkers, probes, kroutes, routes, wireguard | `app.js`, `config.js` | ui-smoke (redirects and active nav only) | partly | content checks |
| diagnose | `diagnose.js` | ui-smoke | partly | – |
| nac-overview, nac-sessions, nac-policies, nac-settings | `nac.js` | ui-nac | partly | not in CI; needs FreeRADIUS for sessions |
| netdev-device, netdev-port | `netdev-pages.js` | ui-nac | partly | – |
| topology, infrastructure (redirect) | `topology.js`, `topolayout.js` | ui-topology | partly | live (non-fixture) data |
| signed-in | `identity-pages.js` | ui-identity | partly | – |
| sites, ips, access, guests, objects, svccat, intel, flows, history, ifaces, dhcp, dns, ntp, lb, devices, netdev-overview, identity, health, diagnostics, changes, cluster, certs, settings (23) | `config.js`, `overview-page.js`, `identity-pages.js`, `netdev-pages.js`, `app.js` | screenshot only (ui-shots) | untested | everything |
| anomalies, neighbours, scans, netdev-devices, tcpdump (5) | `anomalies.js`, `netdev-pages.js`, `scans.js`, `app.js` | none | untested | everything |
| object lists and sheets (`#/<plural>`, one generic page per kind) | `config.js`, `table.js`, `sheet.js` | driven for `zones`, `filter-rules`, `nat-rules`, `hosts`, `users`, `groups`; screenshot of `aliases`; `credentials`, `wg-tunnels` only as redirect targets | partly | 79 of 87 kinds' pages never opened with an assertion |
| wall (`/console/wall`) | `wall.js` | ui-wall | partly | – |
| login | `login.js` | every suite signs in; `loginstep_test.go` | partly | MFA step in a browser |

| Wizard (`wizards.js`) | Playwright | Status |
|---|---|---|
| Port forward | ui-smoke (to the review, then discarded); ui-shots screenshot | partly |
| Set up network access | ui-nac (first step and its validation error) | partly |
| Publish a web service, Load balancing, Internet access for a zone, Site-to-site VPN, Remote access VPN, Threat protection, New network segment | none | untested |

State and quality coverage across the console:

| Aspect | Where tested | Status |
|---|---|---|
| CRUD through the UI | create/apply in ui-identity, ui-nac, ui-policy, ui-wall (mostly through `fetch` setup, then the page) | partly |
| empty / loading / error / stale / read-only states | `jstest/empty.test.cjs`, `norows.test.cjs`, `feedback.test.cjs` (units); ui-wall (read-only wall cookie) | partly |
| keyboard | ui-sheet, ui-smoke, ui-topology, ui-policy, ui-identity, ui-nac | partly |
| URL restore (filter in the address, reload) | ui-smoke, ui-policy, ui-topology | partly |
| light / dark | screenshots in every suite; no assertion | untested |
| live-data stability (7) | `internal/web/live_test.go` (5 tests: diffs only, urgent news at once, one build for all viewers, slow viewer dropped, stream ends with the session) | partly |
| visual regression (8) | none | untested |
| accessibility (9) | none (no axe) | untested |
| performance budgets (10) | `fwrender:TestRenderAtScale` (30 s, `TESTUDO_SCALE`), `scripts/scale-tests.sh` (prints timings, no budgets), `logstore:TestBenchmarkGate` (not run), `metrics` benchmarks (2), `scripts/flow-baseline.sh` | partly |

## Gaps by layer

1. **Go unit.** Overall 45.1 % against 80 %. Below the 90 % gate:
   `model` 74.2 %, `confapply` 47.6 %, `policylookup` 86.4 %, `fwrender`
   84.8 %, `frrender` 87.7 %, `lbrender` 79.2 %, `wgrender` 82.8 %,
   `radrender` 0 %. Large untested packages: `web` 10.3 %, `engine`
   22.5 %, `netops` 27.2 %, `tui` 6.7 %, `collectors` 6.8 %,
   `analyzers` 3.9 %, `replay` 18.4 %, `storage` 48.1 %; no tests at all in
   `events`, `incidents`, `probes`, `topology`, `firewall`,
   `integrations/maxmind`, `integrations/sentry`.
2. **Renderer golden.** No golden files for svcrender (Kea, Unbound,
   chrony, radvd, snmpd), harender (keepalived, conntrackd), ipsecstage
   (swanctl), ipsstage (Suricata), xdpstage. 14 kinds read by a stage with
   a golden renderer are in no golden input: `access_grant`,
   `access_policy`, `access_resource`, `captive_portal`, `dhcpv6_client`,
   `geo_region`, `host_group`, `ips_policy`, `ipsec_tunnel`, `path_policy`,
   `service_group`, `user`, `vlan`, `vrf`.
3. **Apply.** `confapply/cluster.go` (canary rollout, sync, override,
   repair) at 0 % in unit tests; no stage-level rollback test for fwstage,
   svcstage, lbstage, hastage, frrstage, wgstage, xdpstage; the ADR 0013
   kernel check is missing.
4. **API contract.** 765 of 893 operations have no test request; 37
   non-CRUD operations (infrastructure, NAC sessions and certificates,
   cluster members, scans, `history/verify`) have none; no RBAC matrix over
   routes and roles; list paging/filter/sort tested on one kind; 66 console
   routes (eleven under `/api/v1/`) and the 4 decision-API routes are
   outside openapi.json and the parity test.
5. **netns.** Stale `TestModelDrivesTheKernel`; orphaned
   `TestFabricConfigPassesFRRCheck`; OIDC and PAM end-to-end tests outside
   CI; no traffic test for rules by interface or by location; SNAT and
   one-to-one NAT without a named traffic test.
6. **Playwright.** No suite in CI; 28 of 51 pages and 7 of 9 wizards have
   no assertion; 79 of 87 kinds' object pages are never driven.
7. **Live data.** Only server-side stream tests; no browser test of a page
   kept open while data changes, reconnects or goes stale.
8. **Visual regression.** None; screenshots are produced and never
   compared.
9. **Accessibility.** None; no axe run, no contrast check outside the
   design lints.
10. **Performance.** No budget runs in CI; `TestBenchmarkGate` is run by
    nothing; no page-load or API-latency budget.

## Traceability

| Requirement | Implemented in | Proven by | For all kinds/routes? |
|---|---|---|---|
| (a) every change produces an audit entry with actor, time and diff | Model writes: `confstore.Record` (`Time`, `Actor`, `Changes` with `Before`/`After`, hash-chained `Prev`/`Hash`) in `internal/confstore/state.go`; read through `GET /api/v1/history`, checked by `GET /api/v1/history/verify`; apply outcomes go to the audit log through `engine.configNotice` (`internal/engine/confcore.go`); each change also becomes a log record (`engine/logs.go`, category `audit`, `kind`, `id`, `actor`). Non-model actions: `storage.InsertAudit` (`AuditEntry`: time, op, args, peer uid, actor, result), called by the privsep helper and about 40 `Audit` call sites in `internal/web` and `internal/engine`. | `confstore:TestTheLogIsChained`, `TestCreateSetsMetaAndVersionIsLogIndex`, `TestHistoryRevertAndReplay`, `TestCorruptLogIsRefused`; `confapi:TestObjectHistory`, `TestRollbackRevertAndImport`, `TestLocalUserCredentials` (credential audit rows); `engine:TestLogsAreFed` (audit record with actor); `storage/audit_test.go` | **Only some.** Model writes share one commit path, so the record exists for every kind by construction, but tests use a handful of kinds and no test walks all kinds or all write routes. `history/verify` has no test. The web handlers' audit calls (capture, tcpdump, conntrack flush, counter reset, PAM approve/deny/break-glass, password and TOTP changes, settings) are untested; `configNotice` has no test. |
| (b) every enforcement result is recorded (ADR 0013) | `confapply` keeps per-stage state in memory (`recordApplied`, `stageFailed`, `Status()` in `internal/confapply/status.go`); `engine/enforcement.go` derives per-kind state; `GET /api/v1/enforcement`; apply outcomes (`Notice`: applied, confirmed, rolled_back, rollback_failed) are audited by `engine.configNotice` | `confapply:TestStatusReportsKindsSyncAndFailures`, `engine:TestEveryKindIsEnforcedOrStoredOnly` (all kinds), `TestKindStatesFollowTheStages`, `confapi:TestEnforcementAsksOnlyForWhatTheCallerMayRead` | **Kind level for all kinds; nothing per object.** Stage state is not persisted (lost on restart until the next apply); the per-object answer (`?ids=`) and the per-rule kernel check of the ADR are not tested and the kernel check is not implemented; that every `Notice` reaches the audit log is not tested. |
| (c) every generated object names its owner | Objects: `Meta.MadeWith` (`internal/model/meta.go`), set by policy sets (`confapi/policysets.go`), the RADIUS accounting migration (`confstore/radacctmig.go`), default data (`engine/defaults.go`) and the console wizards (`wizards.js`, `rules.js`). Kernel: each nft rule's comment carries its object id or owner (`fwrender`); access grants are their own objects. | `confstore:TestReferencesDirectGeneratedDerived`, `confapi:TestPolicySetSyncAndDetach`, `engine/defaults_test.go`, `fwrender:TestListingMatchesTheRenderedText` (every line of the golden ruleset has an owner) | **Only some.** Objects the engine makes as `system` (built-in roles, fabric keys, local users, voucher batches, access grants, cluster voter changes in `engine/*.go`) do not set `MadeWith`, and no test requires it. The nft owner check runs on the golden ruleset only. Other rendered configurations (FRR, Kea, Unbound, Traefik, keepalived, Suricata, FreeRADIUS) are not checked for owner ids. |
| (d) every log record links back to its rule or object | `logstore.Record.RuleID`/`Rule`: traffic records from NFLOG prefixes `t:<rule id>` (`fwrender.LogRulePrefix`, `engine/fwlog.go:describe`); NAC records carry the policy id (`engine/nac.go`); config audit records carry `kind` and `id` in `Extra` | `nflog:TestLoggedPacketsOnARealKernel` (prefix reaches the reader), `engine:TestLogsAreFed` (publishes a record without a rule id) | **No.** `describe` (prefix → rule id → rule name) has no test; no test asserts `RuleID` on a stored record; identity, netdev, system and alert records carry no object link; IPS events keep Suricata's `signature_id` but are not linked to the `ips_policy` or `ips_rule_source` object. |
