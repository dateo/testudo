---
type: Reference
title: "AI research: reusable assets"
description: "What of the four code bases could be reused; the decision is to reuse none of it and reimplement the patterns."
status: draft
tags: [ai, research]
timestamp: "2026-12-03T14:15:21Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# AI research: reusable assets

**Decision of 2026-11-26:** no code is copied from the four code bases.
security-engine is proprietary (the vendor, all rights reserved); the
skills repos and `ml` carry no licence; molekai-web says `UNLICENSED`.
Everything below in part A is a **design to reimplement** in Testudo
(MPL-2.0; Apache-2.0 since 2026-12-03). Part B lists open-source
components Testudo could take directly, with their licences to verify
before use.

Effort: S ≤ 2 days, M ≤ 2 weeks, L > 2 weeks, for one engineer, including
tests.

## A. Designs to reimplement

| # | Design | Source | Effort | What Testudo changes |
| --- | --- | --- | --- | --- |
| A1 | **Go A2UI v1.0 envelope types + catalog validator** (all-or-nothing, located problems, limits on messages/components/rows, id and action regexes, no dangling children, URL allow-lists, repairs for common model slips) | `security-engine:pkg/a2ui/validate.go`, `molekai-web:internal/chat/a2ui/a2ui.go:196-281` | M | Generate types from the upstream v1.0 JSON schemas (`agent_to_renderer.json`, `renderer_to_agent.json`, `common_types.json`); catalog generated from the dateo components' props; emit the `@catalogId`/`@metadata`/`@accessibility`/`@checks` keys the current spec requires |
| A2 | **Server-built surfaces** from a typed `render_*` call (kind + ids → server re-reads as caller → builds → validates) | `molekai-web:internal/chat/a2ui/surfaces.go:28-210`, `ui.go:115-206` | M–L | Surface kinds for Testudo: `nav_target`, `rule_proposal`, `nac_proposal`, `change_set_review`, `diagnose_result`, `evidence`, `doc_answer`, `clarify` |
| A3 | **Action handling as untrusted selector**: strict decode, surface must belong to the last unanswered answer, server writes the follow-up message | `molekai-web:internal/chat/a2ui/action.go:60-105`, `ui.go:530-647` | S | Actions map to Testudo routes and APIs (navigate, open object, start Diagnose, open change set), each authorised as the person |
| A4 | **Vanilla-JS renderer** on a state model like the platform plugin's (transcript cards, forms freeze once sent, depth cap 24, unknown component renders nothing) | `dashboards-plugin:public/components/ai-chat/a2ui/state.ts` (via security-engine report) | M | Either `@a2ui/web_core` + Lit bundled at dev time, or a minimal renderer mapping to dateo components; decided by ADR under the CSP |
| A5 | **Bounded tool loop** with refusal results, forced final answer, two-stage compaction | `security-engine:pkg/<core>/module/chat.go:929-1321`, `molekai-web:internal/chat/loop.go:156-340` | M | Lower limits for local models; stub earlier |
| A6 | **Result budgets and handles** | `skill-basics:pkg/skill/shared.go:778-836`, `security-engine:pkg/mcp/tools.go:622-640` | S | Size for a 32k context |
| A7 | **Progressive tool disclosure** (core set + `load_tools`, guidance from attached tools only) | `security-engine:docs/superpowers/specs/2026-10-01-progressive-tool-disclosure-research.md`, `chat_lazy_set.go` | S–M | Tool groups per goal: navigate, docs, diagnose, propose |
| A8 | **Proposal loop**: draft → validators → retry with problems → draft for the UI | `security-engine:pkg/<core>/module/chat_editor.go:1-14`, `compliance-docs:block_draft.go:287-336` | M | Validators are confapi + fwrender + `nft -c` + impact preview; output is a draft change set |
| A9 | **Approval binding** (person + action + hash of the diff, single use, short TTL, card re-reads the record) | `security-engine:pkg/mcp/approvals.go:33-128` | S | Bind "accept proposal into draft" to the proposal's hash; commit-confirm unchanged |
| A10 | **Taint flow gate** (untrusted results taint the turn; typed outputs don't) | `security-engine:pkg/flowguard`, `chat_flowguard.go:61-103` | S–M | Taint sources from annotations: free-text fields (hostnames, DHCP names, log lines, LLDP, sysDescr, DNS answers) |
| A11 | **Injection rules with inline examples** (normalise, score, wrap untrusted text in a per-turn random tag, quarantine above a threshold) | `security-engine:pkg/injectguard`, `chat_injectguard.go:186-274` | M | Rules as test data; network-specific cases (log lines, SSIDs, hostnames) |
| A12 | **Egress registry** (every outbound model endpoint declared; test scans for raw HTTP clients) | `security-engine:pkg/egress/egress.go`, `pkg/<core>/llm/egress.go` | S | Default registry holds the local model only |
| A13 | **Model registry with confidentiality gate and recorded decision** | `security-engine:pkg/<core>/llm/selector.go:189-240`, `molekai-web:internal/llm` (`external`, `may_train`) | M | Model objects in Testudo's model; classification from `ai`/`sensitive` |
| A14 | **Verified citations + answer checks** | `security-engine:chat_asset_verify.go`, `cve-enrich:grounded.go:17-27`, `remediate_asset.go:480-497` | M | OKF concept ids and object UUIDs; troubleshooting claims need evidence |
| A15 | **Scripted fake model + leak tests** | `molekai-web:internal/llm/llmtest/fake.go`, `internal/chat/leaks_test.go` | S–M | Runs in `make ci` offline; leak tests per role from `perm.json` |
| A16 | **Golden tool-call files + gold set with replay** | `skill-basics:golden_test.go`, cve-enrich | M | The ≥ 200-scenario set of Part 2, on journey fixtures (prompt 17) |
| A17 | **Capability probe** (deterministic items, tiered score) | `security-engine:pkg/<core>/llm/probe/eval.go:16-60` | S–M | Network items; offline; shown when a model is configured |
| A18 | **Per-user daily token quota** | `molekai-web:internal/llm/quota.go:17-30` | S | SQLite; per site kill switch beside it |
| A19 | **Owner-only conversation store with retention, tool digests not bodies** | `molekai-web:internal/chat/store/store.go:5-7` | S–M | Node-local SQLite or replicated, decided by ADR |
| A20 | **Skill spec fields worth keeping** (`AppliesTo`, i18n, context binding) | `plugin-sdk:pkg/plugins/skill.go:97-120` | S | Becomes "Ask about this" entry points per kind |
| A21 | **vLLM serving profile** (tool and reasoning parsers, request logging off, pinned revision, one model at a time) | `gdx-spark:docker-compose.yaml:23-130` | S | Documentation for the optional local-model box; offline weight bundling |

## B. Open-source components Testudo could use directly

Licences as stated by the projects; each must be confirmed (and recorded in
`docs/THIRD_PARTY.md`) before it is added.

| Component | Use | Licence | Note |
| --- | --- | --- | --- |
| A2UI v1.0 JSON schemas | Generate Go types and validation | Apache-2.0 (per the prompt) | Pin a commit; spec page last updated 2026-06-08 |
| `@a2ui/web_core` | Renderer state, messages, expressions | Apache-2.0 (verify) | Pre-1.0 package line; bundle at dev time |
| `@a2ui/lit` + `lit` | Web-component renderer | Apache-2.0 / BSD-3-Clause (verify) | Must work under `script-src 'self'` without inline styles; ADR decides |
| `github.com/openai/openai-go` | OpenAI-compatible client (vLLM, Ollama, LiteLLM, cloud) | Apache-2.0 (verify) | molekai uses v3; alternatively a small hand-written client |
| `github.com/modelcontextprotocol/go-sdk` | Optional MCP server for outside agents | verify | Both prior arts use it; not needed for the in-binary assistant |
| A JSON Schema validator for Go (e.g. `santhosh-tekuri/jsonschema`) | Validate tool arguments and A2UI messages | Apache-2.0 (verify) | Or generated validators |
| uPlot | ChartPanel in the catalog | MIT | Already vendored (`internal/web/assets/vendor/uPlot.iife.min.js`) |
| vLLM / llama.cpp / Ollama | Local model runtime (outside the binary) | Apache-2.0 / MIT / MIT | Appliance add-on or separate box; see questions |

## C. Formats

* **Skill format:** none of the three skill formats (engine gRPC plugins,
  molekai gRPC contract, agent `SKILL.md` folders) fits a single offline
  binary. Recommendation: no plugin format in Testudo for now; tools are
  generated from the annotated model, and "skills" are named recipes in Go.
  Whether a dateo-wide standard is wanted is an open question.
* **Catalog format:** the A2UI v1.0 catalog JSON Schema (as molekai's
  `catalog.json`), generated from `components/index.d.ts`.
* **Documentation:** the OKF bundle (prompt 18) as the only knowledge
  source; citations are concept ids.
