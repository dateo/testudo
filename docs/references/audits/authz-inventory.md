---
type: Reference
title: "Authorization inventory"
description: "All paths are relative to the repository root."
status: deprecated
tags: [moved]
timestamp: "2026-11-26T14:17:52Z"
generated: { by: docs-agent/1, at: 2026-11-26T14:17:52Z }
---

# Authorization inventory

Status: audit, 2026-11-26. Read-only review of the code on branch `feat/r14-audit`; nothing was changed.

All paths are relative to the repository root. Line numbers are those of this branch. In the tables, a bare file
name is in `internal/confapi` (section 3.1) or `internal/web` (sections 3.2 to 3.4) unless a directory is given.

## 1. Method

* Every route registered on an HTTP mux in `internal/web`, `internal/confapi`, `internal/cluster` and `internal/nac`
  was listed by script (all `HandleFunc` / `Handle` calls in non-test files), and for each the handler and every
  authorization call inside it or in a helper it calls (`Can`, `CanAnywhere`, `CanObject`, `authorize`, `perm.*`,
  `rec.principal.Can`, role checks) was extracted, then read by hand.
* `internal/model/schema/openapi.json` was compared with the registered routes. It has 622 paths and 893
  operations, declares no security scheme and no permission per operation, and lacks the 11 `/api/v1/` routes the
  console mux serves (section 3.2); a generated permission per operation would have to start from the table below.
* Severity in the gap column: **high** (a principal can do or see clearly more than its permissions say),
  **medium** (coarser than the permission model, or a bypass of a stated rule that needs an already strong
  permission), **low** (data or metadata visible beyond the permission, or a check that is safe but in the wrong
  unit), **none**.

## 2. Two authorization systems side by side

Testudo makes authorization decisions in two unrelated ways.

**A. The permission model** (`internal/perm`, used by `internal/confapi`). A permission is `<area>:<read|write>`,
optionally `@site:<uuid>` or `@node:<uuid>`; `*` is every area; write includes read.

| Decision point | file:line | what it decides |
|---|---|---|
| `perm.Has` | internal/perm/perm.go:51 | area:verb with an unscoped permission (everything that is not a model object) |
| `perm.HasAnywhere` | internal/perm/perm.go:61 | area:verb with any permission, scoped or not (gate before per-object checks) |
| `perm.HasAt` | internal/perm/perm.go:74 | area:verb on an object of a given scope; site permissions reach their nodes' objects; reads go upward to global and to the node's site |
| `perm.Within` | internal/perm/perm.go:114 | a permission is no more than the holder's (token creation) |
| `confapi.Identity.Can` / `CanAnywhere` / `CanObject` | internal/confapi/api.go:55, :59, :65 | wrappers of the three above |
| `confapi.Area` | internal/confapi/api.go:86 | the area of a kind is the first segment of its menu (`firewall/rules` -> `firewall`) |
| `confapi.Server.kind` | internal/confapi/api.go:482 | gate of every generic route: `CanAnywhere(area, verb)` |
| `confapi.authorize` | internal/confapi/api.go:499 | write on every op of a change: on the object's current scope and on its new scope |
| `confapi.Server.readable` | internal/confapi/api.go:630 | object read: `CanObject(area, read, scope)`; answers 404 when not allowed |
| `unlimitedReader` / `unlimitedWriter` / `canWriteAnything` | internal/confapi/ops.go:184-213 | "some area without scope" gates for history, change sets, confirm, rollback |
| `mayRead` (jobs) | internal/confapi/jobs.go:15 | job visible to its actor or to a reader of its area |
| `identity.Principal.Can` | internal/identity/identity.go:80 | used by the few console handlers that check permissions (walls, summary, anomalies) |
| `consoleAccess` | internal/web/session.go:20 | at login: a principal whose permissions are all `self:*` (vpn-user) gets no console session |

**B. The legacy role model** (`internal/auth.Role`: viewer < approver < operator < admin), used by
`internal/web.protect` (internal/web/web.go:443) for every route outside `/api/v1/` and for the `/api/v1/` routes
registered on the console mux.

* GET, HEAD, OPTIONS: any session (any role).
* Other methods: same-origin check, then operator; `adminOnly` (internal/web/web.go:423) needs admin;
  `approverOnly` (web.go:431) needs approver or admin; `selfService` (web.go:435) needs a login.
* The role is not stored anywhere; it is derived from the permissions by `identity.Principal.LegacyRole`
  (internal/identity/identity.go:86): `*:write` -> admin; unscoped `firewall:write` -> operator; unscoped
  `access:write` -> approver; **any other permission ending in `:write`, scoped or not -> operator**; everything
  else -> viewer. The same derivation applies to API tokens (internal/web/session.go:117) and cluster-forwarded
  identities (internal/web/config.go:151).

Sessions reach both systems the same way: cookie session (internal/web/web.go:509), bearer API token
(internal/web/session.go:108), control socket (internal/web/control.go:49, break-glass admin), or a cluster member
forwarding a request with the caller's identity in a header (internal/web/config.go:141).

## 3. Entry points

### 3.1 Configuration API (`internal/confapi`, mounted at internal/web/config.go:116)

The mount checks for a session (config.go:117), rejects cross-origin writes (config.go:123) and forwards writes to
the leader in a cluster (config.go:132). `who(r)` is built by `apiIdentity` (config.go:158).

| Entry point | file:line (registration / handler) | check today | gap |
|---|---|---|---|
| GET /api/v1/schema/openapi.json, /schema/ui.json | api.go:355-356 | session | none (public schema) |
| GET /api/v1/whoami | api.go:357 | session | none |
| GET /api/v1/events (SSE) | api.go:359 / ops.go:416 | session; change events keep only kinds with unscoped area read (ops.go:447); before/after stripped (internal/confstore/store.go:24) | low: apply notices (actor, reason, error text) go to every subscriber unfiltered (ops.go:483); a site-scoped reader gets no change events at all |
| GET /api/v1/rulebase | api.go:360 / rulebase.go:129 | firewall:read unscoped (rulebase.go:130) | none |
| GET /api/v1/enforcement | api.go:361 / enforcement.go:13 | area read per kind (enforcement.go:26, :38) | none |
| POST /api/v1/diagnose | api.go:362 / diagnose.go:13 | firewall:read (diagnose.go:14) | none (reads only) |
| GET /api/v1/scan-profiles | api.go:366 / discovery.go:54 | discovery:read (discovery.go:55) | none |
| POST /api/v1/scans (scan start) | api.go:367 / discovery.go:72 | discovery:write unscoped (discovery.go:43) | medium: active scanning of any target; no limit to the principal's sites or networks, no action of its own |
| GET /api/v1/scans, /scans/{id} | api.go:368-369 / discovery.go:98, :119 | discovery:read | low: every user's scans and results |
| DELETE /api/v1/scans/{id} | api.go:370 / discovery.go:139 | discovery:write | low: stops anyone's scan |
| GET /api/v1/logs, /logs/histogram, /logs/top | api.go:371-374 / logs.go:74, :90, :134 | area of the category, unscoped (logs.go:37, map at logs.go:21) | low: records not limited by site or node; identity and NAC records are personal data readable with system:read or nac:read |
| GET /api/v1/logs/stats | api.go:373 / logs.go:119 | system:read (logs.go:120) | none |
| GET /api/v1/settings/effective, POST .../test | api.go:375-376 / naming.go:21, :33 | system:read (naming.go:22, :34) | none |
| GET /api/v1/jobs, /jobs/{id} | api.go:377-378 / jobs.go:19, :58 | per job `mayRead` (jobs.go:15, :52) | none |
| DELETE /api/v1/jobs/{id} | api.go:379 / jobs.go:69 | owner or area write (jobs.go:80) | none |
| GET /api/v1/runtime | api.go:380 | firewall:read, else empty (api.go:382) | none |
| POST /api/v1/wg/tunnel-key, /wg/preshared-key, /wg/client-keypair | api.go:388-390 / wg.go:37, :49, :61 | vpn:write unscoped (wg.go:30) | none |
| GET /api/v1/wg-peers/{id}/client-config | api.go:391 / wg.go:76 | vpn:read unscoped (wg.go:77); keys are placeholders (wg.go:91) | none |
| POST /api/v1/pki/issue, /pki/import | api.go:392-393 / lb.go:44, :71 | system:write (lb.go:34; certificate is a `system/...` kind) | medium: issuing a certificate needs the same right that edits users and roles, so load-balancer operators must be given admin-equivalent rights |
| GET /api/v1/pki/ca | api.go:394 / lb.go:94 | system:read (lb.go:99) | none |
| GET /api/v1/lb/firewall-hints | api.go:395 / lb.go:115 | loadbalancer:read and firewall:read (lb.go:116) | none |
| GET /api/v1/intel/catalog, /intel/lookup | api.go:396-397 / intel.go:23, :38 | firewall:read | none |
| POST /api/v1/intel-sources/{id}/upload | api.go:398 / intel.go:62 | firewall:write unscoped (intel.go:64) | none |
| POST /api/v1/intel/preview | api.go:399 / intel.go:86 | firewall:write (intel.go:88) | none |
| GET /api/v1/intel-sources/{id}/export (export) | api.go:400 / intel.go:118 | firewall:read (intel.go:120) | none |
| GET /api/v1/policy-lookup, /zone-matrix | api.go:401-402 / lookup.go:14, :54 | firewall:read | none |
| GET /api/v1/services/catalog | api.go:403 / lookup.go:71 | session | none (static catalogue) |
| POST /api/v1/oidc/client-secret | api.go:404 / auth.go:41 | system:write (auth.go:46) | none |
| POST /api/v1/tokens | api.go:405 / auth.go:69 | not a token (auth.go:71); each permission `perm.Within` the caller's (auth.go:90) | none here; bypassed through the generic create of `api-tokens` (below) |
| GET /api/v1/audit | api.go:406 / auth.go:156 | system:read (auth.go:161) | low: every row of every actor and area |
| GET /api/v1/cluster | api.go:407 / cluster.go:52 | cluster:read (cluster.go:57) | none |
| GET /api/v1/flows/sites | api.go:408 / cluster.go:185 | cluster:read (cluster.go:190) | none |
| GET /api/v1/dhcp/leases | api.go:409 / api.go:984 | services:read unscoped (api.go:989) | low: MACs and host names of every site (personal data) |
| GET /api/v1/users/{id}/credentials | api.go:410 / users.go:37 | system:read (users.go:18) | none |
| POST /api/v1/users/{id}/password, POST and DELETE /users/{id}/totp | api.go:411-413 / users.go:47, :71, :86 | system:write (users.go:18) | medium: system:write may reset any user's password and MFA, including an administrator's; system:write is therefore admin-equivalent |
| POST /api/v1/cluster/init, /join, /token, /transfer, /snapshot | api.go:414-418 / cluster.go:64, :70, :87, :122, :130 | cluster:write (cluster.go:34) | none (backup action: `snapshot`) |
| POST /api/v1/ha/stonith | api.go:419 / cluster.go:198 | cluster:write (cluster.go:199) | low: powers a member off with the same right as editing a site; no confirmation step |
| GET /api/v1/fence-devices/{id}/status | api.go:420 / cluster.go:216 | cluster:read (cluster.go:217) | none |
| GET /api/v1/voucher-batches/{id}/codes | api.go:421 / cluster.go:235 | access:write (cluster.go:236) | none |
| POST, DELETE /api/v1/cluster/members/{id}... | api.go:422-423 / cluster.go:111 | cluster:write | none |
| POST /api/v1/cluster/override | api.go:424 / cluster.go:141 | cluster:write and break-glass (cluster.go:146) | low: "break-glass" is also every local user holding `*:write` (internal/web/config.go:163), not only the built-in account |
| DELETE /api/v1/cluster/override | api.go:425 / cluster.go:169 | cluster:write | none |
| GET /api/v1/changesets | api.go:426 / ops.go:44 | own sets, or all sets for an unscoped reader of any area (ops.go:54) | medium: a reader of one area (say `nac:read`) lists every user's change sets |
| POST /api/v1/changesets | api.go:427 / ops.go:63 | session | none (an empty set) |
| GET /api/v1/changesets/{id} | api.go:428 / ops.go:86 | own, or unscoped reader of any area (ops.go:88) | medium: the masked diff of every op is shown (ops.go:31) whatever the reader's areas: pending changes to users, roles and tokens are visible to a `discovery:read` holder |
| DELETE /api/v1/changesets/{id} | api.go:429 / ops.go:95 | owner or system:write (ops.go:102) | none |
| POST /api/v1/plan, /impact | api.go:430-431 / ops.go:140, impact.go:40 | write on every op (`applyInput`, ops.go:133) | none |
| POST /api/v1/rule-impact | api.go:432 / ruleimpact.go:26 | area read anywhere (ruleimpact.go:28) | low: a site-scoped reader is answered over all rules |
| GET /api/v1/identity-bindings | api.go:433 / identities.go:16 | system read anywhere (identities.go:18) | low: a site-scoped system reader sees who is at which address everywhere (personal data) |
| GET /api/v1/apply | api.go:434 / ops.go:174 | session | low: pending change's actor and note to everyone |
| POST /api/v1/apply | api.go:435 / ops.go:160 | write on every op of the combined sets (ops.go:133) | none (may apply another user's set if allowed every op) |
| POST /api/v1/apply/confirm | api.go:436 / ops.go:217 | any write permission (ops.go:219); another user's change needs an unscoped write of some area (ops.go:223) | medium: someone with only `discovery:write` confirms a pending firewall or identity change of another user that they could not have made; confirm should need write on every op of the pending change |
| POST /api/v1/apply/rollback | api.go:437 / ops.go:234 | any write permission anywhere (ops.go:235) | medium: a site-scoped writer rolls back anyone's pending change in any area |
| GET /api/v1/history | api.go:438 / ops.go:269 | unscoped reader of any area (ops.go:272); changes filtered by area and masked (ops.go:321) | low: record metadata (actor, note) of every record |
| GET /api/v1/history/verify | api.go:439 / ops.go:256 | unscoped reader (ops.go:257) | none |
| POST /api/v1/history/{index}/revert | api.go:440 / ops.go:332 | write on every op (ops.go:340) | none |
| GET /api/v1/export (backup export) | api.go:441 / ops.go:359 | system:write (ops.go:360) | none (unmasked by design: the backup format) |
| POST /api/v1/import | api.go:442 / ops.go:372 | system:write (ops.go:374) and write on every op (ops.go:390) | none |
| GET /api/v1/search | api.go:444 / search.go:52 | per kind area read anywhere (search.go:65), per object scope (search.go:71), masked (search.go:75) | none |
| GET /api/v1/{plural} | api.go:445 / api.go:574 | gate area read anywhere (api.go:489); per object scope (api.go:586); `model.Mask` | low: whole objects; no field is withheld except `secret:"true"` (personal data, server fields) |
| POST /api/v1/{plural} | api.go:446 / api.go:777 | gate area write (api.go:489); `authorize` (api.go:888) | **high**: fields shown read-only are accepted from the client and kept (no server-side read-only); `access_grant` can be created directly with access:write, which bypasses the request/approval flow, the no-self-approval rule, `approved_by` and the break-glass limits; `api_token` can be created with system:write and any `permissions`/`hash`, bypassing `perm.Within` (auth.go:90); `wall_display` with a chosen `hash` |
| GET /api/v1/{plural}/{id} | api.go:447 / api.go:641 | `readable` (api.go:633) | none |
| PUT /api/v1/{plural}/{id} | api.go:448 / api.go:819 | gate; `authorize` on old and new scope | **high**: as for create: an `access_grant`'s `ends`, `user` or `approved_by` can be changed by an access writer; read-only fields are not enforced |
| DELETE /api/v1/{plural}/{id} | api.go:449 / api.go:872 | gate; `authorize` | none |
| GET /api/v1/{plural}/{id}/used-by, /uses (reference lookup) | api.go:450-451 / api.go:649, :661 | `readable` on the object only | low: names, kinds and fields of referring or referenced objects in areas and scopes the caller may not read |
| GET /api/v1/{plural}/{id}/references | api.go:452 / api.go:687 | `readable`; other kinds filtered by unscoped area read (api.go:712) | none |
| GET /api/v1/{plural}/{id}/effective | api.go:465 / api.go:726 | `readable` | none |
| POST /api/v1/policy-sets/{id}/sync, /policy-set-instances/{id}/sync, .../detach | api.go:453, :457, :461 / policysets.go:97, :126 | firewall:write unscoped (policysets.go:99, :128) | none |
| PUT /api/v1/credentials/{id}/value | api.go:462 / credentials.go:46 | `authorize` update of the credential (credentials.go:76): objects:write | none (see role mapping: operators lack objects:write) |
| POST /api/v1/credentials/{id}/test (credential use) | api.go:463 / credentials.go:97 | objects:write unscoped (credentials.go:104) | low: sends the secret to every referring object's target; whoever may edit those targets in other areas is not checked here |
| GET /api/v1/credentials/status | api.go:464 / credentials.go:139 | session | low: last test results of every credential to any session |
| GET /api/v1/infra, /infra-devices/{id}, /infra-changes, /infra-devices/{id}/{snapshots,config,diff,macs,traffic}, /wlc, /infra-findings, /infra-locate | infra.go:63-139 | discovery:read unscoped (infra.go:51) | low: MAC tables and "where is this address" (personal data) for every site |
| POST /api/v1/infra-devices/{id}/read, /infra-poll | infra.go:168, :178 | discovery:write (infra.go:51) | none (uses stored SNMP/controller credentials on the devices the model names) |
| GET /api/v1/nac/sessions, /nac/impact, /nac/engine | nac.go:52-62 | nac:read unscoped (nac.go:40) | low: sessions with MAC and user name of every site |
| POST /api/v1/nac/certificates, /nac/enrolment-codes, /nac/certificates/{serial}/revoke | nac.go:84, :104, :126 | nac:write unscoped | none |
| POST /api/v1/nac/sessions/{mac}/reauthenticate, /disconnect | nac.go:140-141 / nac.go:67 | nac:write unscoped (nac.go:69) | none (quarantine is a change of the `nac_endpoint` object through the generic routes) |
| GET, PUT, DELETE /api/v1/preferences[/{key}] | prefs.go:48-105 | session; keyed by the caller's name | none |
| GET /api/v1/topology | topology.go:34 | discovery:read for the physical view (topology.go:49); area read per kind shown (topology.go:54) | none |

### 3.2 `/api/v1/` routes on the console mux (legacy roles; not in openapi.json)

These are registered in internal/web/web.go:309-322 and win over the configuration API's catch-all, so the
permission model is not consulted unless the handler does it itself.

| Entry point | file:line (registration / handler) | check today | gap |
|---|---|---|---|
| GET /api/v1/metrics | web.go:309 / metricsapi.go:21 | session (protect) | medium: time series of every area and site to any console session |
| GET /api/v1/overviews | web.go:310 / overviews.go:41 | session | low |
| GET /api/v1/overviews/{area} | web.go:311 / overviews.go:50 | session, or a wall display limited to its overviews and site (overviews.go:63) | medium: a session reads every overview (NAC, identity, firewall, cluster) for every site whatever its permissions |
| POST /api/v1/wall-displays/pair | web.go:315 / walls.go:286 | operator (protect) and system:write (walls.go:288) | none |
| GET /api/v1/summary | web.go:316 / summary.go:307 | session | low: the morning summary of every area |
| POST /api/v1/summary/send | web.go:317 / summary.go:307 | operator and `settings:write` (summary.go:320) | low: `settings` is no kind's area, so only `*:write` passes; inconsistent with node settings being `system` |
| GET /api/v1/anomalies, /anomalies/{id} | web.go:318, :321 / anomaliesapi.go:21, :44 | session | low: not filtered by the anomaly's area |
| POST /api/v1/anomalies/{id}/{action} | web.go:322 / anomaliesapi.go:79 | operator and area write or `*:write` (anomaliesapi.go:96) | none (area `logs` is no kind's area: only `*:write` decides log anomalies) |
| GET /api/v1/changes/since | web.go:319 / changes.go:181 | session | low: inventory changes (devices new, gone) of every site |
| POST /api/v1/changes/seen | web.go:320 / changes.go:206 | operator via protect; writes the caller's own preference | low: a viewer cannot mark changes seen (role too strict for a self-service write) |

### 3.3 Console and operational routes (`internal/web`, legacy roles)

| Entry point | file:line (registration / handler) | check today | gap |
|---|---|---|---|
| GET /api/snapshot | web.go:303 / web.go:785 | session (any role) | **high**: the whole live state (flows with process and DNS names, probes, alerts, WireGuard peers, sessions) to any principal with any console permission, e.g. `nac:read@site:<id>` |
| GET /api/live (SSE) | web.go:304 / live.go:232 | session (any role); re-checked periodically | **high**: the same snapshot pushed continuously; no per-principal filtering |
| GET /api/sessions, /api/session/detail, /api/session/snapshot | web.go:323-325 / probes.go:89, :131, :236 | session (any role) | medium: recorded sessions (historical flows and snapshots) to any role |
| GET /api/series | web.go:308 / series.go:106 | session | low |
| GET /api/firewall/view, /api/firewall/rendered | web.go:338-339 / firewall.go:13, :19 | session (any role) | medium: the node's rendered nftables ruleset without firewall:read |
| POST /api/capture/start, /stop, /clear (capture) | web.go:328-330 / mutate.go:69, :83, :92 | operator (any write permission) | **high**: starts capture on any interface; held by anyone with any write permission, even one scoped to a node of another site |
| POST /api/tcpdump/start, /stop, /remove | web.go:343-345 / mutate.go:157, :196, :210 | operator (any write permission) | **high**: full packet capture with an arbitrary BPF filter on any interface; stop or remove anyone's capture; no netops write gate, no area check |
| POST /api/conntrack/flush | web.go:340 / mutate.go:129 | operator; netops write switch (netops writer) | medium: kills connections with any write permission; no firewall:write check |
| POST /api/firewall/reset-counter | web.go:337 / mutate.go:109 | operator; netops write switch | low |
| POST /api/device/scan, /api/device/nmap-scan (scan start) | web.go:348-349 / connect.go:21, :63 | operator (any write permission) | **high**: active port scans of arbitrary targets outside discovery:write |
| POST /api/probe | web.go:307 / probes.go:21 | operator (any write permission) | medium: ICMP, TCP, UDP, DNS and throughput probes to arbitrary targets |
| GET /api/connect | web.go:350 / connect.go:147 | session (any role) | low: redirect to the Guacamole template or a native URI for any host; the broker authenticates |
| POST /api/baseline/reset | web.go:306 / mutate.go:44 | operator; netops write switch (mutate.go:49) | low |
| POST /api/settings | web.go:305 / web.go:793 | admin (adminOnly) | none (switches kernel writes on or off) |
| GET /api/ip/{addr} | web.go:353 / maxmind.go:13 | session | none |
| GET /api/pam | web.go:295 / pam.go:62 | session | low: every user's grants and requests to any role; launch URLs only for own grants (pam.go:81) |
| POST /api/pam/request | web.go:296 / pam.go:131 | operator (any write permission) | medium: who may request is the legacy role, not the access policy's requesters or an `access:*` permission |
| POST /api/pam/approve, /api/pam/deny | web.go:297-298 / pam.go:153, :172 | approver or admin (web.go:460; internal/pam/pam.go:247); not one's own (pam.go:257) | low: an approver decides for every resource and site; approver is derived from unscoped access:write |
| POST /api/pam/revoke | web.go:299 / pam.go:192 | operator; requester or approver (internal/pam/pam.go:304) | none |
| POST /api/pam/breakglass | web.go:300 / pam.go:212 | admin (adminOnly; internal/pam/pam.go:327) | none |
| POST /api/pam/ssh/cert (credential use) | web.go:301 / pam.go:110 | operator; grant belongs to the caller and is active (internal/engine/pam.go:151) | none |
| GET /api/me; POST /api/me/passwd, /api/me/totp/enroll, /api/me/totp/disable | web.go:286-289 / web.go:697, users.go:34, :60, :86 | session; current password (users.go:48, :73, :99) | none |
| /console/_gallery | web.go:359 / web.go:774 | admin (web.go:775) | none |
| / and /config | web.go:360, config.go:28 | session | none |

### 3.4 Unauthenticated and machine entry points

| Entry point | file:line | check today | gap |
|---|---|---|---|
| /login, /api/logout, /access/login | web.go:217, :276, :277 | none by design; failed logins limited per address (session.go:121) | none |
| /auth/oidc/login, /callback, /backchannel-logout; SAML login, ACS, metadata, SLO | web.go:279-285 | none by design; IdP signature and state checks; `consoleAccess` at the end (oidc.go:177, saml.go:263) | none |
| /healthz, /readyz | web.go:218, :274 / metrics.go:12, :20 | none by design | none |
| /metrics | web.go:275 / metrics.go:34 | session or API token (metrics.go:39) | low: every metric for any token or session |
| GET /.well-known/est/cacerts, GET /pki/{file} | web.go:221, :264 | none by design (public CA certificates and CRLs) | none |
| POST /.well-known/est/simpleenroll, /scep, /cgi-bin/pkiclient.exe | web.go:231, :260-261 / scep.go:20 | one-time enrolment code as password or challenge | none |
| GET /console/wall, /console/wall/state, /console/wall/pair | web.go:312-314 / walls.go:213, :222, :250 | wall cookie (hash in the model) or a pairing code with nonce | none |
| Captive portal `/`, `/portal/style.css` (own listener) | portal.go:231, :235 | none by design; vouchers, sign-up | none |
| Forward auth for published services | web.go:278 / access.go:107 | session and required groups | none |
| Cluster member API /cluster/v1/* | internal/cluster/manager.go:876-940 | member certificate (`m.peer`, manager.go:835); join needs a join token | medium: `/cluster/v1/forward/` (manager.go:940) runs the request as the identity in `X-Testudo-Identity` (internal/web/config.go:141); any member, or anyone holding a member certificate, can act as any user including break-glass |
| NAC decision API (FreeRADIUS) | internal/nac/api.go:72-75 | UNIX socket mode 0660 (nac/api.go:87) | none |
| Control socket `<storage>/control.sock` | internal/web/control.go:57 | SO_PEERCRED uid 0 or the daemon's uid (control.go:43); socket 0600 (control.go:64); acts as break-glass admin `host-root` (control.go:52) on the whole console mux | none (by design: no more than root) |

## 4. Change sets (`internal/confapply`, `internal/confstore`)

* `internal/confapply` makes no authorization decision; it trusts its caller.
* A change set can only receive ops the owner may write: `addToChangeSet` runs `authorize` (internal/confapi/api.go:951)
  and refuses another user's set without system:write (api.go:959).
* Apply, plan, impact and revert run `authorize` again over the combined ops at the time of the request
  (internal/confapi/ops.go:133, :340), so **a change set cannot carry a change to an area the applying principal may
  not write**, even when the set's owner had more rights or the rights changed in between.
* Gaps: confirm and rollback do not look at the ops of the pending change (section 3.1); the view of a change set
  is not filtered by the reader's areas (ops.go:31); and objects produced by a change (an interface object made for a
  device name, internal/confstore/refs.go:395; the filter rule a NAT rule owns via `made_with`) are not authorized
  separately.

## 5. Reads, field visibility and secrets

* Object reads withhold nothing per principal: there is no field-level permission. The only filter is
  `model.Mask` (internal/model/reflect.go:100), which replaces every non-empty `secret:"true"` string with
  `********`; `KeepMaskedSecrets` (reflect.go:112) restores it on update.
* `Mask` is applied on: generic get, list and effective (internal/confapi/api.go:571, :589, :738), search (search.go:75), history and
  change-set diffs (`Change.Masked`, internal/confstore/state.go:533), plan (ops.go:152, stages hide session
  passwords through `Display`). It is not applied on export (ops.go:359, by design) and the SSE change events carry
  no bodies (internal/confstore/store.go:24).
* Secret values mostly live outside the model: credentials in the secret store (ADR 0007), WireGuard keys and
  OIDC client secrets by reference (`*_ref` fields), local passwords and TOTP in `localauth`. API token and wall
  display secrets are stored as hashes. WireGuard client configs are returned with placeholders (wg.go:91).
* Gaps: `secret:"true"` is only honoured on string fields of the entity and of structs nested directly in it
  (reflect.go:126), so a secret in a slice element would not be masked; free-form fields that may carry secrets
  (`fence_device.options`, `middleware.settings`, `node_settings.summary_webhook`, feed URLs) are not masked (see
  annotation-report.md); personal data (`user.email`, MACs, `dhcp` leases, NAC sessions) is returned to every reader
  of the area. The console routes of sections 3.2 and 3.3 do not go through `Mask` or any filter at all.

## 6. The current role and permission model

**Areas** are not declared; they are the first segment of each kind's menu (internal/confapi/api.go:86), plus a
few names used directly in handlers. From the 87 registered kinds:

| Area | kinds |
|---|---|
| firewall (13) | zone, alias, filter_rule, nat_rule, firewall_policy, ips_policy, ips_rule_source, app_rule, xdp_filter, intel_source, geo_region, policy_set, policy_set_instance |
| system (16) | data_defaults, user, group, role, certificate, oidc_provider, ldap_directory, radius_server, radius_accounting, tacacs_server, saml_provider, api_token, wall_display, node_settings, log_export, certificate_authority |
| discovery (8) | device_class, snmp_profile, infra_discovery, network_device, check_exception, firmware_baseline, wireless_controller, scan_schedule |
| services (8) | dhcp_scope, router_advert, dns_resolver, dns_record, ntp_service, dhcp_relay, snmp_user, snmp_agent |
| routing (7) | gateway, route, bgp_neighbor, ospf_area, vrf, policy_route, path_policy |
| interfaces (6) | interface, bond, bridge, vlan, pppoe, dhcpv6_client |
| cluster (6) | site, cluster_node, rollout_policy, fabric, ha_pair, fence_device |
| nac (6) | radius_client, nac_scope, nac_settings, nac_role, nac_policy, nac_endpoint |
| objects (5) | credential, host, host_group, service, service_group |
| access (5) | access_resource, access_policy, captive_portal, voucher_batch, access_grant |
| loadbalancer (4) | lb_service, lb_backend_pool, lb_router, middleware |
| vpn (3) | ipsec_tunnel, wg_tunnel, wg_peer |
| not a kind's area | `settings` (summary.go:320), `logs` (anomaliesapi.go:94), `self` (vpn-user) |

**Actions** are only `read` and `write`. Every operational action is folded into one of them: scans, captures,
STONITH, credential tests, NAC disconnects, password resets and confirm/rollback all reuse the write of some area
or the legacy operator role.

**Built-in roles** exist twice and disagree:

* `identity.BuiltinRoles` (internal/identity/identity.go:47), the role objects of the model: admin `*:write`;
  operator `*:read` plus write on firewall, routing, vpn, loadbalancer, interfaces, access, services, discovery;
  read-only `*:read`; approver `*:read` plus `access:write`; vpn-user `self:read`.
* `confapi.RolePermissions` (internal/confapi/api.go:94), for the older user store: the same, but its operator also
  has `nac:write`.

Neither operator holds `objects:write` (hosts, services, credentials that firewall rules reference), `system:write`
(certificates for the load balancer) or `cluster:write`.

**How the roles map to resources x actions today** (W = write, R = read, - = none; "legacy" is the role the console
routes of 3.2 and 3.3 see):

| Role | firewall, routing, vpn, lb, interfaces, services, discovery | access | nac | objects | system (users, roles, tokens, certs, settings) | cluster | legacy role | operational actions (capture, tcpdump, device scan, probe, conntrack) | PAM |
|---|---|---|---|---|---|---|---|---|---|
| admin | W | W | W | W | W | W | admin | yes | request, approve, break-glass |
| operator | W | W | W (old store) / R (model role) | R | R | R | operator | yes | request |
| approver | R | W | R | R | R | R | approver | no | approve, deny |
| read-only | R | R | R | R | R | R | viewer | no (but sees snapshot, live, sessions, rendered ruleset) | view |
| vpn-user | - | - | - | - | - | - | none (no console) | no | - |
| custom `x:write@site:S` | W on x at S | | | | | | **operator** | **yes, on every interface and target** | request |
| custom `x:read@node:N` | R on x at N and upward | | | | | | **viewer** | no (but sees everything in 3.2 and 3.3) | view |

Observations for the target model:

1. The legacy role derivation (identity.go:94) is the root of most high findings: any write permission becomes
   operator for every console route, and any permission at all becomes viewer of all live data.
2. `system:write` is admin-equivalent: it edits roles, users, passwords and tokens, so site- or area-limited
   administration cannot exist while certificates and node settings share that area.
3. Read-only UI fields are not server-enforced, which turns `access:write` into self-service access grants.
4. There is no per-action permission for operational actions and no field-level read permission; personal data and
   secrets are separated only by `secret:"true"`.

## 7. Totals and the most serious gaps

Route registrations found: 204 HTTP routes (115 in `internal/confapi`, where the five infra sub-routes share one
loop registration and the nine generic `{plural}` patterns serve all 87 kinds; 73 on the console mux including the
captive portal; 12 on the cluster member API; 4 on the NAC socket) plus the control socket and forward auth. They are
grouped into 124 table rows above. Rows with a gap: **7 high, 15 medium, 31 low** (53 of 124); 71 rows have none.
Static assets are not listed.

Most serious, ranked:

1. internal/confapi/api.go:446 and :448 (generic create/update): read-only fields not enforced; `access_grant` can be
   created or extended directly with `access:write`, bypassing approval, the no-self-approval rule and break-glass
   limits; `api_token` with arbitrary permissions bypasses `perm.Within` (auth.go:90).
2. internal/web/web.go:343-345 (tcpdump start/stop/remove): full packet capture on any interface for any principal
   with any write permission (legacy operator via identity.go:94).
3. internal/web/web.go:328-330 (capture start/stop/clear): same derivation; capture on any interface.
4. internal/web/web.go:348-349 (device scan, nmap scan): active scans of arbitrary targets without discovery:write.
5. internal/web/web.go:304 (/api/live) and :303 (/api/snapshot): all live data to any console principal, unfiltered by
   area or scope.
6. internal/identity/identity.go:86-98 (`LegacyRole`): scoped or unrelated write permissions become operator, any
   permission becomes viewer, for every route outside the configuration API.
7. internal/confapi/ops.go:217 and :234 (confirm, rollback): any writer settles another user's pending change in areas
   they cannot write.
8. internal/confapi/ops.go:86 and :44 (change sets): an unscoped reader of one area sees every user's pending
   changes, including identity and token changes.
9. internal/web/web.go:311, :309 (overviews, metrics), :323-325 (recorded sessions), :338-339 (rendered ruleset):
   reads with no permission check at all.
10. internal/confapi/users.go:18 with lb.go:34 (password/TOTP reset and certificate issue both under system:write):
    `system` mixes identity administration with ordinary configuration, so delegating certificates or settings grants
    full control; and internal/cluster/manager.go:940 lets any member act as any identity.
