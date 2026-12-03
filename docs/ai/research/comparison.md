---
type: Reference
title: "AI research: comparison matrix"
description: "How the four internal code bases compare on model access, tools, safety, UI and evaluation."
status: draft
tags: [ai, research]
timestamp: "2026-11-26T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# AI research: comparison matrix

One line per topic and code base, with one reference each. Details and
further references are in the per-repo reports:
[security-engine](security-engine.md), [skill-plugins](skill-plugins.md),
[molekai](molekai.md), [ml](ml.md).

Snapshot 2026-11-26. References use `repo:path[:line]`.

| # | Topic | security-engine | skill-plugins | molekai (molekai-web, -go, -py) | ml (chat-prototype, gdx-spark) |
| --- | --- | --- | --- | --- | --- |
| 1 | Purpose, where AI sits | Security scan/ingest engine; AI is a large add-on (`ai.enabled`): SSE chat, MCP server, skills, CLI — `security-engine:pkg/<core>/config/config.go:1022` | Chat and event skills for the platform; AI moved out of the core into plugins — `skill-basics:pkg/skill/shared.go:1-8` | Biomedical knowledge-graph web app; AI is an add-on, off by default: in-app chat + MCP endpoint — `molekai-web:config/molekai-web.yaml:58-76` | Prototype IT/CVE chat assistant (AI is the product) + a GPU box serving models — `chat-prototype:app/tool_calling_agent.py:17` |
| 2 | Stack, licence | Go 1.27, langchaingo, MCP Go SDK, go-plugin, OpenSearch, NATS; **proprietary** — `security-engine:LICENCE:1-3` | Go, hashicorp go-plugin over gRPC, one binary per repo pulled from OCI; no licence file — `security-engine:Dockerfile.Skills:19-27` | Go single binary + embedded React 19, openai-go v3, MCP go-sdk; `UNLICENSED` — `molekai-web:web/package.json` | Python 3.12, FastAPI, LlamaIndex; Docker Compose + vLLM; no licence file — `chat-prototype:Dockerfile` |
| 3 | Model access | Any OpenAI-compatible endpoint (Chat Completions or Responses); selector by confidentiality, task, context, cost; 1 fallback, 3 retries without backoff — `security-engine:pkg/<core>/llm/client.go:18-48` | Only via host tool `llm_complete` by model name; no SDK — `skill-basics:pkg/skill/hunt_cve.go:530-548` | OpenAI-compatible (LiteLLM, vLLM); registry with `external`/`may_train` flags; 2 retries before first token, 90 s idle timeout, no fallback — `molekai-web:internal/llm/client.go:173-203` | Self-hosted vLLM via `OpenAILike`; no retries, fallback or streaming — `chat-prototype:app/tool_calling_agent.py:131` |
| 4 | Agent loop | ≤ 8 rounds, 24 calls/turn, 8/round, depth 3; over-limit calls get a refusal result; forced final answer — `security-engine:pkg/<core>/module/chat.go:929,997,1112,1321` | A skill is one fixed job inside the host loop; nested `run_skill` depth 3; elevated actions need two runs with approval between — `security-engine:pkg/mcp/tools_run_skill.go:22` | ≤ 6 rounds, 8/round, 24/turn, 4 parallel; errors returned as results; final tool-less call; compaction at 50/75 % — `molekai-web:internal/chat/loop.go:156-191` | Delegated to LlamaIndex; no caps, no approvals — `chat-prototype:basic_chat_handler.py:326` |
| 5 | Tools / skills format | ~200 typed Go In/Out tools on MCP `AddTool`, schemas from struct tags; results > 16 KiB behind handles — `security-engine:pkg/mcp/tools.go:622-640` | Go `Skill` interface + `SkillSpec` (JSON Schema with `x-i18n`/`x-context`); catalogue in system prompt; no host-side schema validation; 200 KB / 16 KiB caps — `plugin-sdk:pkg/plugins/skill.go:97-120` | 22 read-only MCP tools gated by policy actions, schemas from Go types, `truncated` flag + handles; gRPC skill contract (host not built) — `molekai-go:pkg/plugins/proto/skill.proto` | 9 hand-listed Python functions; docstrings as routing text; no validation — `chat-prototype:app/all_tools.py:76` |
| 6 | MCP | Server (Streamable HTTP, OIDC) and client of remote sources (bearer, tool-definition pinning) — `security-engine:pkg/<core>/config/config.go:1839-1892` | Skills call host MCP over gRPC; osint runs its own MCP server with per-process bearer — `osint:pkg/skill/server.go:140` | Own server `/mcp` (Streamable HTTP, OAuth 2.1/PAT); chat uses it **in-process with the caller stamped** — `molekai-web:internal/mcp/inprocess.go:27-85` | Packages installed, unused; LiteLLM config has credentials inline in a URL — `gdx-spark:litellm-config.yaml` |
| 7 | Knowledge | No RAG; tools + web research; entity tags linked only if a tool vouched for the id — `security-engine:pkg/<core>/module/chat_asset_verify.go:1-10` | No RAG; cve-enrich does grounded synthesis with citations checked in code — `cve-enrich:pkg/skill/grounded.go:17-27` | No RAG; `<node id>` citations shown only for ids a tool returned — `molekai-web:internal/chat/links.go:12-17` | No RAG; "Quelle: X" label only — `chat-prototype:app/tool_calling_agent.py:25` |
| 8 | Prompts | Go constants with rationale; guidance generated from attached tools and A2UI catalog — `security-engine:pkg/<core>/module/chat.go:174-235` | Embedded en/de JSON catalogues; tests check language parity — `skill-basics:pkg/skill/prompt_i18n.go:14-55` | Go constants; probe runs them on a real model, report-only — `molekai-web:internal/chat/prompt.go:14-25` | German constant with few-shots — `chat-prototype:app/tool_calling_agent.py:17` |
| 9 | Memory, state | Client holds history, server compacts; small per-user memory in NATS KV — `security-engine:docs/ai-chat-history.md:3-8` | Stateless per run; host keeps a run registry — `security-engine:pkg/<core>/module/skillrun.go:163` | Server-side, owner-only (admins too); tool digests not bodies; 90-day retention — `molekai-web:internal/chat/store/store.go:5-7` | In-memory dict keyed by client-supplied id — `chat-prototype:app/tool_calling_agent.py:188` |
| 10 | Safety, permissions | Acts with the user's **full** rights; per-model tool lists; approvals bound to args hash, 5 min, single use; injection scoring + taint flow gate; egress registry; pseudonymisation — `security-engine:pkg/mcp/approvals.go:33-49` | Run-scoped grants with per-skill tool lists; proposal-only writes; GDPR egress gate — `security-engine:pkg/<core>/module/skill_grants.go:14-106` | Acts as caller; field denies; **AI ceiling** per purpose (internal/external model); leak tests; no injection scanning — `molekai-web:internal/licensing/request.go:126-208` | None: no auth, CORS `*` — `chat-prototype:app/app.py:246` |
| 11 | Evaluation | 5-item capability probe, self-test, triage scenario tests, replay; no chat eval set — `security-engine:pkg/<core>/llm/probe/eval.go:16-60` | Golden files pin every tool call; gold set + replay in cve-enrich — `skill-basics:pkg/skill/golden_test.go:18-22` | Scripted fake model in CI, e2e and leak tests; no eval set — `molekai-web:internal/llm/llmtest/fake.go:1-16` | DeepEval GEval over 10 pairs, local judge, not in CI — `chat-prototype:evals/correctness.py:46` |
| 12 | Observability, cost | `<product>_ai_*` metrics incl. cached/reasoning tokens; recorder on with payloads; spend limit only at gateway — `security-engine:docs/ai-session-recording.md:1-12` | Events, counters, run spans; no budgets — `security-engine:pkg/<core>/module/chat_skill_async.go:74-86` | Prometheus, no prompt logging; per-user daily token quota — `molekai-web:internal/llm/quota.go:17-30` | MLflow autolog; no cost tracking — `chat-prototype:app/tool_calling_agent.py:125` |
| 13 | Config, deploy | YAML `ai.*` with `meta` tags; secrets inline in YAML; scratch images; works local-only — `security-engine:pkg/<core>/config/config.go:1334-1670` | `meta:`-tagged YAML, secrets from env — `osint:pkg/skill/config.go:16-23` | `chat:` block; api_key must be `${VAR}`; air-gap possible, no model packaged — `molekai-web:internal/config/config.go:752-763` | Env vars; DGX Spark GB10, ~120 GiB unified memory; weights downloaded on first start — `gdx-spark:docker-compose.yaml:134` |
| 14 | UX, generative UI | Chat panel + TUI; editor drafts the UI applies; **A2UI v1.0** catalog (basic + Table, Chart, Stat, Badge, AssetLink), React renderer in another repo — `security-engine:pkg/a2ui/catalog.go:17-25` | Picker, slash commands, approval card, "undetermined" states; skills emit A2UI — `compliance-report:report_a2ui.go:10-75` | Chat page + docked panel; **A2UI v1.0** built on the server from `render_ui{kind, ids}`; own React renderer on dateo components — `molekai-web:internal/chat/a2ui/a2ui.go:22` | Plain chat; unsanitised Markdown→innerHTML — `chat-prototype:static/chat.html:155` |
| 15 | Reuse for Testudo | Patterns only (proprietary) | Patterns only (no licence) | Patterns only (`UNLICENSED`) | Patterns only (no licence) |

## Where they agree

* **No RAG anywhere.** All four feed the model through tools; citations
  are ids that a tool returned, checked in code before the UI links them.
* **OpenAI-compatible endpoints** as the only provider interface, usually
  behind LiteLLM or vLLM.
* **Bounded tool loops** with a forced final answer (security-engine and
  molekai land on 24 calls per turn independently).
* **A2UI v1.0** where there is generative UI (security-engine, molekai), with
  validation in Go before anything reaches the browser.

## Where they disagree

| Question | Option seen | Option seen | Recommendation for Testudo |
| --- | --- | --- | --- |
| Who writes A2UI | The model writes envelopes; Go validates and repairs (security-engine) | The model names a surface *kind* and ids; Go builds the UI (molekai) | **molekai's way** as the default (small local models, no free-form UI), security-engine's validator as the second line. See [patterns](patterns.md#a2ui) |
| AI rights | User's full rights (security-engine) | User's rights ∩ a ceiling per AI purpose (molekai) | **Ceiling**; Testudo already has it as `authz.DecideAI` |
| Skills | Separate plugin binaries over gRPC (engine, molekai-go) | Typed in-process tools (security-engine MCP, molekai MCP) | **In-process**, generated from the model annotations |
| Injection defence | Scoring rules + taint gate (security-engine) | Instructions only (molekai) | **Delimit + taint gate**; scoring as an extra signal |
| Recording | Full payloads by default (security-engine) | Metadata only (molekai) | **Metadata by default**, content opt-in, redacted |
