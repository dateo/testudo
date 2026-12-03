---
type: Reference
title: "AI research: inventory and reading plan"
description: "What the four internal code bases contain and the order they were read in."
status: draft
tags: [ai, research]
timestamp: "2026-12-03T14:15:21Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# AI research: inventory and reading plan

Part 1, step 1 of the AI-integration research. Lists what each of the four
code bases contains and which files will be read in depth. Nothing has been
read in depth yet; nothing in those repositories has been changed.

Snapshot: 2026-11-26. Paths are relative to the internal source tree.

## What the four paths turned out to be

| Path | Kind | Last commit | Licence |
| --- | --- | --- | --- |
| `security-engine` | one Git repo, Go, 4,217 files | 2026-11-26 | `LICENCE`: proprietary, the vendor, all rights reserved |
| `ml` | **not a repo**: a folder with 2 small repos | 2026-11-16 / 2026-09-24 | no licence file |
| `skill-plugins` | **not a repo**: a folder with 10 repos (9 skill plugins, 1 empty and marked for deletion) | 2026-11-23..25 | no licence file |
| `molekai` | **not a repo**: a folder with 12 repos; 3 are relevant to AI | 2026-11-21..26 | `molekai-web/LICENSE-NOTICE.md` lists third-party licences only; no licence for molekai's own code |

The licence position matters for reuse: Testudo is MPL-2.0 (Apache-2.0
since 2026-12-03), and none of the four declares a licence that would let
code be copied into it. See the question at the end.

## 1. `security-engine` (the main subject)

AI is a core function here, not an add-on. It is also the only code base that
already has a **Go A2UI package**.

| Area | Files | Size (Go, excl. tests) |
| --- | --- | --- |
| Model client: providers, streaming, retry, fallback, limits, cost estimate, egress guard | `pkg/<core>/llm/*` (32 files), `pkg/<core>/llm/probe/*` | 4.3k + 0.8k lines |
| Chat agent loop, tool dispatch, skills, history, compaction, answer judging | `pkg/<core>/module/chat_*.go` (49 files), `skill_*.go`, `skillrun.go`, `llm_models.go`, `mcp.go`, `ui_ai.go` | part of a 69k-line package |
| MCP server and the tool catalogue | `pkg/mcp/*` (115 files: `registry.go`, `dispatch.go`, `server.go`, `tools_*.go`, `prompts.go`, `view_gates.go`, `approvals.go`, `egress_strip.go`) | 32k lines |
| **A2UI** | `pkg/a2ui/catalog.go`, `validate.go`, `strings.go`; `pkg/<core>/module/chat_a2ui.go`; `pkg/chatclient/a2ui.go`; `docs/ai-a2ui.md` | 1.1k lines |
| Safety: tool guard, prompt-injection guard, flow guard, sensitivity, rate limit, egress | `pkg/toolguard`, `pkg/injectguard` (+ `data/`), `pkg/flowguard`, `pkg/sensitivity`, `pkg/ratelimit`, `pkg/egress` | 3.2k lines |
| Pseudonymisation before data leaves (the pseudonymisation layer) | `pkg/<pseudo>/*`, `deploy/litellm-<pseudo>/*` (LiteLLM guardrail in Python), `docs/<pseudo>-*.md` | 14k lines |
| Recording and audit of AI sessions | `pkg/airecord/*` (+ `ossink`), `pkg/ledger`, `docs/ai-session-recording.md` | 6.5k lines |
| Skill schema (plugin skills) | `pkg/skillschema` | 0.6k lines |
| Clients: CLI/TUI chat, external chat, result handles | `cmd/chat.go`, `cmd/<product>-ai`, `pkg/chatclient/*` (+ `tui`), `pkg/externalchat`, `pkg/chatresult` | 7.9k lines |
| Triage skills (an AI use case comparable to troubleshooting) | `pkg/<core>/triage/*`, `skill_soc_triage*.go`, `docs/soc-triage.md`, `docs/triage-skill.md` | 3.8k lines |
| Docs and design records | `docs/ai-*.md` (7 files: A2UI, chat events, history, CLI containers, user guide, flow control, tool-call limits), `docs/llm-model-selection.md`, `docs/chat-cli-and-mcp-bridge.md`, `docs/superpowers/specs/2026-08-26-ai-*`, `2026-10-01-progressive-tool-disclosure-research.md` | — |
| Deployment | `Dockerfile.AICli`, `Dockerfile.MCP`, `Dockerfile.Skills`, `config/` (structure only) | — |
| Developer skills for a coding agent (not product) | 12 `SKILL.md` folders in the agent configuration directory | — |

**Skipped:** `.env` (present at the repo root) and anything in `config/` or
`deploy/` that holds keys; for those only *that* a secret is needed and how it
is supplied will be recorded.

## 2. `ml` (two small experiments)

| Repo | Contents | Read |
| --- | --- | --- |
| `openwebui-gdx-spark-setup` | `README.md`, `docker-compose.yaml`, `litellm-config.yaml`, `start.sh`: Open WebUI + LiteLLM on a local GPU box (DGX Spark, judging by the name) | all 4 files (keys in the LiteLLM config are skipped) |
| `chat-prototype` | Python prototype: `app/tool_calling_agent.py`, `app/all_tools.py`, `app/vuln_tools.py`, `app/app.py`, `basic_chat_handler.py`, `evals/correctness.py`, `static/chat.html`, `static/decision_board.html`, mock data | all 22 files |

These matter mainly for local-model hosting (resources, runtime) and for an
early eval approach.

## 3. `skill-plugins` (nine skill plugins)

Each skill is a **separate Go repo built as a security-engine plugin**
(`main.go`, `pkg/…`, `gendoc.yaml`), not a `SKILL.md` folder. Some run their
own MCP server (`osint`).

| Repo | Files | Note |
| --- | --- | --- |
| `skill-basics` | 217 | the largest; `pkg/skill/*`: describe asset, blast radius, lateral movement, certificate expiry, compose report |
| `skill-visualize` | 115 | diagrams; vendors archify (`THIRD_PARTY_NOTICES.md`) |
| `skill-osint` | 82 | own MCP server, **GDPR gate per data source** (`pkg/gdpr/rating.go`, `config/sources.yaml`) |
| `skill-compliance-report` | 67 | |
| `skill-cve-enrich` | 58 | |
| `skill-compliance-docs` | 47 | |
| `skill-cra-triage` | 41 | |
| `skill-active-response` | 38 | active response: the one skill that changes things, so the approval path matters |
| `skill-detection-rule` | 36 | generates detection rules: closest to "propose a firewall rule" |
| `skill-cve-visualize-deletion_scheduled-1857` | 1 | empty README; skipped |

Plan: read `skill-basics` in full (manifest, registration, inputs, results,
tests), then `osint`, `skill-active-response` and `detection-rule` for the GDPR gate,
the approval path and the proposal pattern. Skim the other five for
differences only. Together with `security-engine/pkg/skillschema` and
`skill_plugin_discovery.go` this answers how skills are packaged, discovered
and selected at runtime.

## 4. `molekai` (three of twelve repos are relevant)

molekai is a chemistry/biology data platform. Nine repos are data exports,
ingestion and indexing plugins with no AI code (`alloy-plugins`,
`molekai-alloy`, `chembl-export`, `drugcentral-export`, `hcop-export`,
`smile-ingest`, `ci-image`, `molekai-stack`); they are skipped.

| Repo | AI-related files | Note |
| --- | --- | --- |
| `molekai-web` | `internal/llm/*` (model registry, openai-go streaming, daily token quota), `internal/llm/llmtest` (scripted fake model for CI), `internal/chat/*`, `internal/chat/a2ui/*` (**Go A2UI with `catalog.json`**, actions, diagnosis surfaces), `internal/chat/store` (owner-only conversations, retention), `internal/api/chat/*`, `internal/mcp/*` (34 files), `internal/e2e/cmd/mcpcheck`, `web/src/chat/*` and `web/src/chat/a2ui/*` (React renderer), `design-system-additions/`, `LICENSE-NOTICE.md` | the closest architectural match to Testudo: one Go binary, fine-grained policy model, **dateo Design System**, A2UI |
| `molekai-go` | `pkg/plugins/skill.go`, `skill_host.go`, `proto/skill.proto` (gRPC skill plugins) | a third skill format, to compare |
| `molekai-py` | `proto/skill.proto`, `src/molekai_sdk/skill.py` | Python SDK for the same format |
| `documentation` | `specs/2026-11-17-molekai-chat-design.md`, `…-mcp-design.md`, `specs/2026-11-22-molekai-chat-a2ui-design.md`, matching plans | design intent to compare against the code |

## Proposed order of reading

1. **security-engine**: A2UI, model client, agent loop and tool dispatch, MCP
   registry, the safety packages, the pseudonymisation layer, recording. Largest and most
   mature.
2. **molekai-web** + `documentation` specs: A2UI catalog and React renderer,
   dateo fit, conversation store, the CI fake model.
3. **skills**: format, packaging, runtime selection; GDPR gate; approval path.
4. **molekai-go / molekai-py**: the gRPC skill format, for the comparison.
5. **ml**: local hosting and the prototype's eval.

Given the size (security-engine's `pkg/mcp` alone is 32k lines), tool catalogues
will be sampled: registry and dispatch in full, then a representative set of
`tools_*.go` (flows, events, search, plan/plan-write, run-skill, ask), not
all 60.

## Questions before reading in depth

1. **Anything to add or drop?** For example, is there a documentation repo
   for the platform (referenced from the osint README)
   that holds design decisions on AI and should be read too?
2. **Reuse and licence.** security-engine is proprietary (the vendor) and the
   others carry no licence. Can code be copied into MPL-2.0 Testudo
   (Apache-2.0 since 2026-12-03) at all, or should the reports treat these
   code bases as *patterns to reimplement* only?
