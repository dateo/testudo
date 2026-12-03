---
type: Reference
title: "AI research: fit with Testudo"
description: "How the research findings fit Testudo: the annotated model, authorisation, redaction and the console."
status: draft
tags: [ai, research]
timestamp: "2026-11-26T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# AI research: fit with Testudo

How the findings map onto Testudo's constraints and the groundwork that
already exists. References to Testudo are to `origin/main` at 2b6f6f1
unless a branch is named.

## Summary

Testudo is in a better position than any of the four code bases was when it
added AI: the permission model for AI (`authz.DecideAI`), the AI schema
(`ai.json`), redaction by annotation (`model.Redact`), change sets with
drafts and commit-confirm, read-only diagnostics (Diagnose, policy lookup)
and a planned OKF documentation bundle already exist. What is missing is
the assistant itself: model client, tool generation, loop, A2UI on both
sides, conversation store, audit wiring, evaluation.

## Constraint by constraint

### Deployment: one Go binary, appliance image, offline; cloud by opt-in

| Finding | Fit | Consequence |
| --- | --- | --- |
| All four talk to models over an OpenAI-compatible HTTP API (vLLM, LiteLLM, Ollama) | Good | One small client in Go; the model runs **outside** the binary (local box, appliance add-on, or opt-in cloud) |
| No code base packages a model; molekai and security-engine work "air-gapped with an internal vLLM" | Gap | Testudo must decide what "offline" means: (a) a local runtime on the appliance, (b) a model box on the LAN, (c) assistant off. See questions |
| The only measured hardware is a DGX Spark (~120 GiB unified memory) running 27B–120B models (`gdx-spark:docker-compose.yaml`) | Gap | A firewall appliance will not have that. Small models (7–14B) need fewer tools per turn, typed surfaces and lower limits |
| security-engine's egress registry | Good | Model endpoints become model objects; only `local` is enabled by default; a cloud endpoint is an explicit opt-in object with a reason, audited |
| Skill plugins as separate binaries pulled from OCI (engine) | Bad | Not adopted; tools live in the binary |
| No RAG/vector store anywhere | Good | No embedding model or vector DB to ship; the OKF bundle is navigated by `index.md` → concept, plus SQLite FTS5 if search is needed (`modernc.org/sqlite` is already a dependency) |

### Annotations (prompt 15)

Every kind and field carries `ai` (`read`, `read,propose`, `none`),
`ai_risk`, `sensitive` (`secret`, `personal`, `none`), `perm`, `audit`.
Generated: `internal/model/schema/ai.json` (kinds and fields an AI may read
or propose, with docs, units and risk), `perm.json`, `redaction.json`.

| Finding | Fit |
| --- | --- |
| security-engine drives pseudonymisation from struct tags and fails on unclassified free text | Same idea, already built: `model.Redact(e, ForAI, personal)` |
| molekai derives tool schemas from Go types | Testudo goes further: **read and propose tools generated from `ai.json`**, with descriptions from `doc`, units, enums and risk |
| security-engine's free-text field list for injection | Derive taint sources from the annotations: add a marker (or reuse `sensitive`/a new `trust:"external"`) for fields filled from the network: hostnames, DHCP names, LLDP/CDP names, SNMP sysDescr, log messages, DNS answers |
| Tool descriptions as routing text ("use when asked for …", ml) | The kind's `doc` already says what an object is; tool descriptions are generated from it |

### Permissions: one authorisation function, AI = person ∩ exposure

`internal/authz/ai.go` already implements the rule:

* viewing needs the kind exposed to AI;
* a proposal needs the feature to propose, the kind to be
  `read+propose`, the risk within the feature's ceiling, and every changed
  field group proposable;
* then the person's own `Decide`;
* a proposal on a `high`-risk kind returns `NeedsPerson`.

| Finding | Fit |
| --- | --- |
| molekai's in-process, caller-stamped tool calls | Adopt: every tool call carries the session principal into `DecideAI` |
| molekai's ceiling per AI purpose (internal vs external model) | Add a second ceiling to `authz.Feature`: what a **cloud** model may see (e.g. no `personal` fields at all, regardless of `view.personal`) |
| security-engine acting with full rights; fail-open gates | Rejected; a tool without annotations cannot be generated |
| Results filtered by policy before the model sees them (molekai) | `model.Redact(ForAI)` on every result, then field-level `perm` drop |

### Changes: change sets, diff, impact, commit-confirm, audit; AI proposes only

ADR 0017: edits collect in a **draft change set**; one commit applies them;
a commit whose rendered output differs or that touches access kinds runs the
60 s countdown.

| Finding | Fit |
| --- | --- |
| security-engine editor (draft → validators → retry → UI applies) and compliance-docs block draft | The proposal path: `propose_*` tools build objects, run confapi validation, render (fwrender, NAC), `nft -c`, impact preview; the result is a proposal the person accepts **into their draft**; commit and confirm stay human |
| Approval binding to a hash of exact parameters | "Accept into draft" is bound to the proposal's hash so a later turn cannot swap content |
| security-engine writes without confirmation in a clean turn | Not applicable: Testudo has no AI write path at all |
| molekai has no write path; security-engine's only applies are endpoint actions | No prior art for config proposals as change sets; Testudo builds it new on its own change-set API |

### Documentation (prompt 18): OKF bundle with an evaluation set

The audit on `feat/p18-docs` (`docs/development/documentation-audit.md`)
plans every `.md` as an OKF concept with `type`, `title`, `description`,
`generated`/`verified` trust fields and `stale_after`; `index.md` in every
directory.

| Finding | Fit |
| --- | --- |
| No code base uses RAG; citations are ids verified in code | Answer from the bundle by **progressive loading** (`index.md` → concept), cite concept ids, verify every cited id was loaded in this turn |
| cve-enrich grounded synthesis (each fact quotes its source) | For docs answers: each claim cites a concept; drop uncited sentences or mark "not in the documentation" |
| Trust and freshness fields | Show `verified` vs `generated` and `stale_after` next to each citation |
| Prompt 18's evaluation set | Becomes the documentation part of the ≥ 200-scenario set |

### Data: identity map, observations (P17), external data (P16), anomalies, logs

| Finding | Fit |
| --- | --- |
| security-engine's ~200 tools over events, flows, assets, graph | Testudo's read tools: search objects, get object, references, policy lookup (`internal/policylookup`), Diagnose (`internal/diagnose`, `confapi/diagnose.go`), topology path, NAC decision trace (`internal/engine/nac*.go`), logs and flows with relations, anomalies, interface/gateway health, DNS/DHCP state, external data lookup (P16, not built yet) |
| Troubleshooting needs evidence, not claims | Every troubleshooting answer cites tool results (flow ids, log record ids, rule ids); answer checks flag claims without evidence |
| Log lines, hostnames and DHCP names are attacker-controlled | Taint gate and delimiting (patterns 15, A10, A11) |

### Design: dateo Design System

| Finding | Fit |
| --- | --- |
| molekai renders A2UI on dateo components and already filed chat components as change requests to the shared design system, marked "Testudo impact: none until Testudo has an assistant" (`molekai-web:design-system-additions/CHANGE-REQUESTS.md:181-189`) | Align with those requests rather than inventing a second set: ConversationThread, Message, Trace |
| Testudo's `docs/design/components/index.d.ts` (35 exported types) and SideSheet, CommandPalette, ChartPanel, DataTable, ConfigDiffRow exist | The catalog is generated from `index.d.ts`; panel = SideSheet; palette accepts questions |
| Both renderers are React; Testudo is vanilla JS, no build, strict CSP (`script-src 'self'`, `internal/web/static.go:288`) | Either bundle `@a2ui/web_core` + Lit at dev time into `internal/web/assets/vendor/` (as cytoscape, uPlot, table-core are today) or write a minimal renderer; ADR in Part 2 |

## What Testudo has vs needs

| Piece | Status |
| --- | --- |
| AI permission rule (`DecideAI`), AI schema, redaction | **Built** (P15) |
| Change sets, drafts, commit-confirm, audit | **Built** |
| Diagnose, policy lookup, NAC engine, topology | **Built** (tools need wrappers) |
| OKF bundle + eval set | **Approved, not built** (P18) |
| External data lookup | **Approved, not built** (P16) |
| Journey fixtures for troubleshooting scenarios | **In progress** (P17) |
| Model client, model objects, egress registry | To build |
| Tool generation from `ai.json` + API | To build |
| Loop, budgets, handles, disclosure | To build |
| A2UI Go side (types, catalog, validator, surfaces) | To build |
| Renderer, panel, entry points | To build |
| Conversation store, quota, kill switch | To build |
| Evaluation harness, fake model, leak tests | To build |

Ordering consequence: Part 2's first slice (documentation Q&A) depends on
P18's bundle; the troubleshooting slice benefits from P17's fixtures; the
P16 lookup is one more read tool and does not block.
