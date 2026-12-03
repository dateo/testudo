---
type: Reference
title: "Documentation audit (prompt 18, step 1)"
description: "Step 1 of prompt 18: audit only, no code."
tags: [documentation, okf, audit]
status: draft
timestamp: "2026-11-26T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-26T00:00:00Z }
sources:
  - id: okf
    resource: https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md
    title: Open Knowledge Format v0.2
  - id: archify
    resource: https://github.com/tt-a1i/archify
    title: Archify
---

# Documentation audit

Step 1 of prompt 18: audit only, no code. It counts what exists, maps it
to the new layout, lists every feature, technology and tool, drafts the
type list and the layout, and ends with the questions that need
approval. All counts were taken on `main` at 2b6f6f1.

## 1. OKF v0.2: what the spec requires and what we add

| | OKF v0.2[^okf] | Testudo, stricter |
| --- | --- | --- |
| Concept | Every non-reserved `.md` has YAML frontmatter with a non-empty `type` | Also `title`, a one-sentence `description` and `generated`. `type` must come from `docs/okf-types.md` |
| `index.md` | Optional, no frontmatter (root may carry `okf_version`) | Required in every directory; generated |
| `log.md` | Optional, date groups, newest first | Required at the root; appended by tooling |
| Links | Broken links tolerated | Bundle-absolute links preferred; a broken one fails CI |
| Trust | `generated`, `verified` (actors `human:`, `<tool>/<ver>`, `process:`) | docgen writes `process:docgen`; written concepts `human:<id>` or `<agent>/<ver>`; reviewed concepts get `verified` |
| Lifecycle | `status`, `stale_after` (absolute instant) | CI sets `stale_after` when a concept's code `sources` changed after its `generated.at` |

Consequence for the existing tree: **every `.md` under `docs/` becomes a
concept**, design-system component READMEs included. That is 150 Markdown
files today, and each needs frontmatter, or the bundle is not conformant.

## 2. What exists today

356 files under `docs/` (150 Markdown, about 191,000 words), plus the root
`README.md` (13,550 words), `DEVELOPER.md`, two package READMEs and the
CLI's help text.

| Source | Files | What it is | Goes to |
| --- | --- | --- | --- |
| `docs/phase-1…21-*.md` | 21 | Build history per phase: goals, design, what was built, tests | Split. Durable design goes to `architecture/` and `features/`; decisions go to `decisions/` as ADRs; the rest stays as `references/history/phase-*` (`type: Reference`, `status: deprecated`, kept for links) |
| `docs/adr/0001…0019` | 19 | ADRs | `decisions/` (type `Architecture Decision`), IDs kept as `decisions/0001-…` |
| ADRs inside `docs/design/**/adr-*.md`, `docs/testing/adr-testing.md`, `docs/model/adr-annotations-permissions.md` | 13 | Round ADRs (prompts 7–17) | `decisions/`, numbered 0020+ in date order, with a stub at the old path |
| `docs/design/**/audit.md`, `gap.md`, `perf.md`, `docs/testing/*audit*`, `defects.md`, `docs/webui-audit.md`, `GAP-ANALYSIS.md`, `docs/design/audit/*` | 15 | Audits | `references/audits/` (Reference, deprecated once acted on) |
| `docs/webui-*.md` (concept, concept-3, concept-4, ia, feedback, references) | 6 | Console design rounds | Durable rules go to `development/design-system/`; the rounds go to `references/history/` |
| `docs/webui.md` | 1 | Console reference (6,583 words) | Split into `features/*` (one per navigation entry) |
| `docs/design/*.md` (Taste, UX-laws, Vocabulary, Review-gate, Component-architecture, list-fields, rules) | 11 | Design system | `development/design-system/`; Vocabulary also feeds `glossary/` |
| `docs/design/components/*/README.md` | 41 | Component specs | `development/design-system/components/` (type `Component`, subtype UI) |
| `docs/firewall.md`, `pam.md`, `identity.md`, `wireguard.md`, `alerts.md`, `replay.md`, `storage.md`, `topology.md`, `intel-import-export.md` | 9 | Subsystem guides | `architecture/` and `features/` |
| `docs/architecture.md`, `ARCHITECTURE-current.md` | 2 | Architecture | `architecture/` (rewritten; the current one is partly out of date) |
| `docs/operations.md` | 1 | Operating guide (2,939 words) | `operations/` (install, upgrade, backup, HA, monitoring) and `how-to/` |
| `docs/THIRD_PARTY.md` | 1 | Licences | Facts move into `technologies/*`; the file stays as the generated licence list |
| `docs/testing/coverage-map.md`, `quarantine.md` | 2 | Test docs | `development/testing/` |
| `docs/model/annotation-report.md`, `authz-inventory.md` | 2 | Generated reports | `model/` (report stays generated) |
| `docs/README.md` | 1 | Docs index | Replaced by generated `index.md` |
| Root `README.md` | 1 | Everything at once (13,550 words) | Rewritten to the six sections of the prompt, about 1,500 words. Feature list, glossary, CLI reference, configuration and quality grade move into the bundle |
| `DEVELOPER.md` | 1 | Developer setup | `development/` |
| `cmd/testudo` usage text | 1 | CLI help | `cli/` (generated) |
| `internal/web/assets/vendor/README.md`, `internal/infra/mibs/README.md` | 2 | Package notes | Stay beside the code; their facts go into `technologies/` |

Not on `main` yet: `docs/integration/` (prompt 17 journeys and ADR, branch
`feat/p17-journeys`). It moves to `decisions/` and `development/testing/`.

## 3. Features (console navigation and wizards)

From `internal/web/assets/index.html` (32 entries) and
`internal/web/assets/wizards.js` (9 wizards). Each gets a `Feature`
concept; a test compares this list with the bundle.

| Group | Entries |
| --- | --- |
| (top) | Dashboard, Sites |
| Policy | Firewall rules, NAT & port forwarding, Threat prevention, Network access, Zero-trust access, Guest access |
| Objects | Hosts & groups, Services & groups, Dynamic lists |
| Logs & monitoring | Logs, Traffic, Sessions, Replay |
| Network | Interfaces, Routing, DHCP, DNS, NTP, VPN, Load balancing |
| Inventory | Devices, Network devices, Topology |
| System | Users & authentication, Health, Diagnostics, Changes, Cluster & HA, Certificates & credentials, Settings |
| Wizards | Port forward, Publish a web service, Load balancing, Internet access for a zone, Site-to-site VPN, Remote access VPN, Threat protection, New network segment, Set up network access |

Plus the TUI (its own Feature concept) and the CLI (`cli/`).

## 4. Technologies and tools

Each item below gets a `Technology` concept. The facts (version,
licence, where it is configured) are generated; the text is written. A
test fails when a dependency has no concept.

- **Daemons and kernel features** (packaging `Depends`/`Recommends`/`Suggests`, plus what the code drives): nftables, iproute2, conntrack/conntrackd, keepalived (VRRP), FRR, WireGuard, strongSwan (charon, swanctl), Kea DHCPv4/v6, Unbound, chrony, radvd, dhcpcd / isc-dhcp-client, ppp (PPPoE), dnsmasq, snmpd, Suricata, fence-agents, FreeRADIUS (own package), nmap, tcpdump, Traefik, Apache Guacamole, Linux PAM, AppArmor, systemd, eBPF/XDP, AF_PACKET, NFLOG.
- **Go modules:** 40 direct (`go.mod`), among them hashicorp/raft and raft-boltdb, google/nftables, vishvananda/netlink, mdlayher/netlink and wifi, wgctrl, cilium/ebpf, gopacket, gosnmp, layeh.com/radius, go-ldap, gldap, go-oidc, crewjam/saml, go-jose, smallstep/scep and pkcs7, strongswan/govici, maxmind (geoip2, maxminddb, mmdbwriter), modernc sqlite, bubbletea/lipgloss, sentry-go, validator, yaml.v3, x/crypto, net, oauth2, sys, psx. Indirect modules (46) are listed in a generated table, not one concept each.
- **Frontend (vendored):** Cytoscape, d3 (array, path, selection, shape, sankey), TanStack table-core, uPlot, Lucide icons, qrcode.js, IBM Plex Sans and Mono.
- **Build, test and docs tools:** Go toolchain, Make, Docker (the netns test image), Playwright, axe-core (accessibility checks), Debian packaging, Archify, Mermaid.

**Correction to the prompt:** Testudo does not use HAProxy. The
application load balancer is **Traefik** (ADR 0001), and layer-4 load
balancing is nftables in the kernel. HAProxy gets no concept unless you
want a "not used, and why" note.

## 5. Generated concepts: sources and counts

| Directory | Source | Count | Finding |
| --- | --- | --- | --- |
| `model/` | kind descriptors and field annotations (prompt 15) | 88 kinds | complete; annotation report is at 100 % |
| `api/` | `internal/model/schema/openapi.json` | 624 paths, 895 operations | **74 routes are not in `openapi.json`**: the console's own routes (`/api/snapshot`, `/api/live`, `/api/pam/*`, `/api/capture/*`, `/api/me/*`, EST …). docgen also reads the route table (`internal/web/routeneeds.go`), and these routes get an OpenAPI entry so there is one source |
| `permissions/` | `internal/model/schema/perm.json` | 87 resources, 624 resource actions | one concept per resource, its actions as a table |
| `logs/` | `internal/logstore` categories | 8 (traffic, threat, alert, system, audit, netdev, identity, nac) | fields come from the log record types; examples written |
| `cli/` | `cmd/testudo` usage and subcommands | about 40 commands and subcommands | help text is a hand-written `usage()`; docgen needs a structured command table to read |
| `components/` | `go list ./...` and package docs | 119 packages | skeleton generated (imports, imported by, doc comment); responsibility written |
| `technologies/` facts | `go.mod`, `go.sum`, packaging, vendor `LICENSE-*` | about 90 | versions and licences generated |

## 6. Type list (draft of `docs/okf-types.md`)

The prompt's 18 types, plus one:

| `type` | Purpose |
| --- | --- |
| `Overview`, `Architecture`, `Architecture Decision`, `Feature`, `How-to`, `Tutorial`, `Explanation`, `Technology`, `Component`, `Data Model Kind`, `API Endpoint`, `Permission`, `Log Category`, `CLI Command`, `Runbook`, `FAQ`, `Glossary Term`, `Reference` | as in the prompt |
| `Design Rule` | added: design-system rules and UI component specs (Taste, UX laws, Vocabulary, the 41 component specs), so they are not mixed with Go components |

Audits and build history are `Reference` with `status: deprecated` once
acted on.

## 7. Layout

As in the prompt, with these sub-structures:

```
docs/
  index.md  log.md  okf-types.md
  overview/        what-is-testudo, principles, by-dateo, feature-map
  architecture/    system-context, process-model, privilege-separation,
                   config-pipeline, cluster-and-ha, storage-and-retention,
                   live-channel, identity-and-permissions, discovery-and-inventory,
                   nac, observability, security-model, daemons/<one per managed daemon>
  features/        <navigation group>/<entry>.md, wizards/<wizard>.md, tui.md
  how-to/  tutorials/  explanations/
  technologies/    daemons/, go/, frontend/, tools/
  components/      <package path>.md (generated skeleton)
  model/  api/  permissions/  logs/  cli/   (generated)
  operations/      install, upgrade, backup-restore, ha, monitoring, troubleshooting/
  development/     contributing, testing/, design-system/, release, documentation (docgen, CI)
  decisions/       0001-… (all ADRs)
  faq/  glossary/
  diagrams/        <name>.<type>.json, rendered/<name>.html
  references/      history/ (phases, rounds), audits/, upstream/ (mirrors with licence)
```

`docs/design/assets`, `fonts` and screenshots move to
`development/design-system/assets/`. Binary files are allowed in a
bundle; only `.md` files are concepts.

Size: about 1,400 concepts, mostly generated (about 700 API, 88 model,
87 permissions, 119 components). There are about 300 written concepts.

## 8. Findings that shape the work

1. **No issue history for FAQs.** The GitHub repository has 0 issues, so
   "questions users actually ask" cannot be collected from issues. The
   FAQ seed is the questions in this project's prompts and design
   reviews, plus whatever support channel you name.
2. **Archify:** the skill installed here is 2.11.0 and has `render`,
   `validate` and `check` but no Architecture Delta. Upstream `main` has
   `compare architecture base.json head.json` (Apache-2.0). CI pins
   upstream as a dev dependency in `tests/docs/` (npm, like the
   Playwright setup).
3. **No hosted CI** (no paid runners): "CI" means `make ci`. The docs
   checks become `make docs-check` inside `make ci`. "Opens a task" for
   stale concepts becomes a generated `docs/development/stale.md` list,
   since there is no bot to open issues.
4. **The root README** carries much of the product documentation. The
   new README is short, so its content must land in the bundle first, or
   it is lost.
5. **Phase docs and concept rounds are history, not truth.** Several
   describe states that later rounds changed. Moving them to
   `references/history/` marked deprecated keeps the links without a
   chatbot citing them as current behaviour.
6. **Citations to code at a commit:** `sources` entries use
   `https://github.com/dateo/testudo/blob/<commit>/<path>`. docgen
   refreshes the commit when a concept is re-verified.
7. **Retrieval check:** a BM25 retriever in Go (no model, no network) over
   title, description, headings and body. The question's expected
   concept must be in the top 5 for at least 90 % of the evaluation set.
   It runs offline in `make ci`.

## 9. Questions for approval

| # | Question | Recommendation |
| --- | --- | --- |
| D1 | Language | English now; German later as a parallel bundle `docs/de/`, translated from stable concepts only |
| D2 | Old docs | Move phase docs, rounds and audits to `references/history/` and `references/audits/` (deprecated, kept for links). Leave a stub at each old path for one release |
| D3 | API granularity | One concept per path, with its methods inside (about 700), not one per operation (about 970) |
| D4 | Missing OpenAPI routes | Add the 74 console routes to `openapi.json` (generated from the route table) so docgen has one source |
| D5 | Added type `Design Rule` | Yes, for design-system rules and UI component specs |
| D6 | FAQ sources | Seed from the prompts and reviews; you name a support channel later |
| D7 | Archify version | Pin upstream (with `compare`) as a dev dependency for CI; keep the skill for authoring |
| D8 | Who verifies | You (`human:noahzmr`) for architecture, security and NAC concepts, as the prompt says; nothing is marked verified before you review it |
| D10 | Actor for agent-written concepts | `docs-agent/<n>`: the commit hooks reject the assistant's product and company names in staged files, so the actor names the role, not the model |
| D9 | Order against prompts 16 and 17 | Prompt 17 (approval pending) first, then 18, then 16. The docs bundle builds on the final shape of devices and journeys |

# Citations

- `okf`: [Open Knowledge Format v0.2](https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md)
- `archify`: [Archify](https://github.com/tt-a1i/archify)

[^okf]: Open Knowledge Format v0.2, §3–§11.
