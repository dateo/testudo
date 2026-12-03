---
type: Reference
title: "security-engine: AI integration"
description: "How the security engine integrates AI: agent loop, MCP tools, A2UI, safety and pseudonymisation."
status: draft
tags: [ai, research]
timestamp: "2026-12-03T14:15:21Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# security-engine: AI integration

Snapshot 2026-11-26, commit `748daa96a3eb` (security-engine). The A2UI renderer sits in a
second repo: `dashboards-plugin` at commit `b87e80f18`. Skill contract types
come from `plugin-sdk` at commit `2ced2cd1`. Read-only analysis. I did not open `.env*`
files or keys and certificates in `config/` or `deploy/`. Refs use the form `repo:path:line`.

## Summary

security-engine is the platform's scan and ingest engine, written in Go. Its large AI layer
(`ai.enabled`, `security-engine:pkg/<core>/config/config.go:1022`) adds four parts:

- an SSE chat endpoint `/ai/chat` with a tool-calling agent loop;
- an MCP server with about 200 tools;
- gRPC plugin "skills" (async jobs that can call tools and models);
- an optional A2UI surface channel.

All models are reached through langchaingo's OpenAI-compatible client (Chat Completions,
or the Responses API). A pure-function selector routes requests by task, confidentiality
clearance, context size and cost, speed and capability tiers.

The headline for Testudo: this is mature, production-hardened prior art. The A2UI
catalog and validator are server-side Go and all-or-nothing, and they repair common
model slips. Button actions come back as a fixed-format user message. "Propose, never
apply" exists in several forms: active-response approvals, compliance docblock
proposals, and an editor loop where the UI decides whether to apply. The code is full
of documented, measured failure modes of small open models (gpt-oss-120b, Qwen).
Licence: proprietary, all rights reserved (`security-engine:LICENCE:1-3`). It is usable
only as a pattern.

## 1. Purpose and users

- **Product.** security-engine is the core engine of the platform: scanners, ingest pipeline,
  post-processors and streaming (`security-engine:README.md:1-5`). The users are SOC and IT
  operators of a platform deployment, through an OpenSearch Dashboards (OSD) plugin.
- **Where AI sits.** AI is an add-on layer inside the same binary, switched on by
  `ai.enabled` ("Master switch for the whole AI layer (MCP, chat, pseudonymisation, LLM)",
  `security-engine:pkg/<core>/config/config.go:1022`). Several product features depend on it:
  - SOC/ops triage, which also works without a model through built-in heuristics
    (`security-engine:docs/soc-triage.md` §"Out of the box: heuristic triage");
  - AI editor turns for Sigma, YARA, workflows and plugin config
    (`security-engine:pkg/<core>/module/chat_editor.go:1-14`);
  - CVE enrichment and compliance-docs skills (`security-engine:Dockerfile.Skills:19-27`).
- **AI surfaces:**
  - `/ai/chat`, guarded by `authz.PermChatUse` (`security-engine:pkg/<core>/module/http_server.go:269`);
  - the `/mcp` server (`security-engine:pkg/mcp/server.go`);
  - the `<product>-ai` CLI/TUI plus a stdio MCP bridge for external agents
    (`security-engine:cmd/<product>-ai/main.go:1-5`);
  - an "external chat" hand-off of pseudonymized tasks to browser chats
    (`security-engine:pkg/externalchat/`);
  - AI channels for automation (`security-engine:pkg/<core>/module/automation_skills.go`).

## 2. Stack

| Item | Value | Ref |
|---|---|---|
| Language | Go 1.27.3 | `security-engine:go.mod:3` |
| LLM library | `github.com/tmc/langchaingo` v0.1.14 (openai provider only) | `security-engine:go.mod:98`, `security-engine:pkg/<core>/llm/client.go:10` |
| MCP | `github.com/modelcontextprotocol/go-sdk` v1.7.0 (server and client) | `security-engine:go.mod:87` |
| Plugins/skills | `hashicorp/go-plugin` v1.8.0, gRPC subprocesses | `security-engine:go.mod:75` |
| Script engine | goja (JS), with `llm_*` functions | `security-engine:go.mod:61`, `security-engine:pkg/<core>/script/fn_llm.go:86` |
| State | OpenSearch (recordings, web cache), NATS KV (memory, asset store) | `security-engine:pkg/<core>/memory/memory.go:1-5` |
| Metrics | Prometheus client | `security-engine:go.mod:93` |
| Web UI | the separate OSD plugin (React/TypeScript), e.g. `dashboards-plugin:public/components/ai-chat/` | — |
| Deploy | container images; the AI CLI and MCP images are `scratch` plus one static binary | `security-engine:Dockerfile.AICli`, `security-engine:Dockerfile.MCP` |
| Licence | proprietary, the vendor, "All rights reserved"; the plugin has the same notice | `security-engine:LICENCE:1-3`, `dashboards-plugin:LICENSE:1-3` |

## 3. Model access

**Providers.** One client constructor, `llm.New`, builds a langchaingo `openai` model
against any OpenAI-compatible `baseUrl`. Its doc comment names LiteLLM, vLLM and Ollama
(`security-engine:pkg/<core>/llm/client.go:18-21`). The second wire protocol, `api: responses`,
uses a hand-written Responses API client: stateless `store:false`, system messages sent
as input messages, streaming, tools, `text.format` schema
(`security-engine:pkg/<core>/llm/client.go:40-48`, `security-engine:pkg/<core>/llm/responses.go`,
`security-engine:docs/llm-model-selection.md` §"Responses API").

There is no native vendor SDK (Bedrock, Azure or others). Those would go through a gateway
(LiteLLM is the expected one; probe test data sits in
`security-engine:pkg/<core>/llm/probe/testdata/litellm/`).

**Model registration.** Models are registered as `ai.llm.models[]` (`LLMModel`,
`security-engine:pkg/<core>/config/config.go:1334`):

| Group | Fields and refs (`config.go`) |
|---|---|
| Endpoint | `name`, `model`, `baseUrl`, `token` (`:1341-1344`), `api` (`:1427`), `extraParams` merged raw into each request body (`:1429`) |
| Routing | `default`, `fallback` (`:1345`, `:1352`), `confidentiality` 0-3 (`:1512`), `contextSize` (`:1518`), `cost`/`speed`/`capability`/`thinking` (`:1524-1540`), `tasks` (`:1556`) |
| Tools | `tools` allow-list, `lazyTools` (`:1391`, `:1410`), per-model `toolLimits` (`:1569`) |
| Timeouts | `requestTimeout`, `idleTimeout` (`:1487`, `:1497`) |
| Privacy | `<pseudo>` pseudonymization threshold (`:1451`) |
| Logging | `logPrompts`, `logResponses` (`:1459`, `:1467`) |
| Other | `echo` debug pseudo-model (`:1549`), `hosted` for the platform's billed gateway (`:1359`) |

**Keys.** A key is the `token` field in YAML. Its metadata marks it as a password-type
field with confidentiality 3 (`config.go:1344`). An empty token becomes the placeholder
`"no-key"`. The comment says this is so langchaingo never falls back to an ambient
`$OPENAI_API_KEY` (`security-engine:pkg/<core>/llm/client.go:28-37`). How the token reaches
the YAML (a Helm secret, the config store) is not visible here.

**Switching and selection.** `llm.SelectWithDecision` is a pure function
(`security-engine:pkg/<core>/llm/selector.go:189-240`):

1. An explicit name is used as-is.
2. An unconstrained request goes to the default model.
3. Otherwise the selector filters, then relaxes, then ranks.

The confidentiality gate is never relaxed: `max(0, dataConf − <pseudo>Threshold) ≤
model.confidentiality` (`security-engine:docs/llm-model-selection.md` §"Selection
algorithm"). Ranking follows `ai.llm.routing.<task>.prefer`, one of cheapest, fastest,
capability or balanced (`config.go:2064`). The balanced score is speed + capability −
cost with equal weights (`security-engine:pkg/<core>/llm/selector.go:405-424`). Each selection
produces a recorded `Decision` explaining the choice (`selector.go:137-187`).

The chat itself does not route: it uses the default model
(`security-engine:pkg/<core>/llm/selector.go:176-187`).

**Wrapper stack.** Each wrapper is one decorator on `llms.Model`:

| Concern | Behaviour | Ref |
|---|---|---|
| Fallback | one retry on the `fallback` model, skipped if the context is done | `security-engine:pkg/<core>/llm/fallback.go:10-48` |
| Retry | 3 attempts, 30 s per attempt, non-streaming only; retries on timeouts, connection errors, 5xx and "overloaded"; never retries the spend-limit refusal | `security-engine:pkg/<core>/llm/retry.go:15-24`, `:151-171` |
| Idle timeout | streaming forced; aborts after 20 s of silence or 300 s total | `security-engine:pkg/<core>/llm/idletimeout.go:22-45` |
| Concurrency | process-wide LLM gate (default 3) and per-principal fair share | `security-engine:pkg/<core>/llm/egress.go:62-90`, `config.go:1658`, `:1665` |
| Spend limit | the hosted gateway's refusal blocks hosted models for 5 min; the user gets a localized message (DE/EN) | `security-engine:pkg/<core>/llm/limit.go:19-37` |
| Egress registry | each model is declared as an egress at startup; undeclared destinations are refused | `security-engine:pkg/<core>/llm/egress.go:15-31`, `security-engine:pkg/<core>/llm/client.go:70-76` |
| Template shaping | rewrites requests to a single leading system message (Qwen templates reject later ones) | `security-engine:pkg/<core>/llm/system_shape.go:10-33` |
| Structured output | per-context `response_format` JSON schema, strict | `security-engine:pkg/<core>/llm/response_schema.go:10-29` |
| Token estimate | crude rune count, used only to pre-filter models | `security-engine:pkg/<core>/llm/estimate.go:11-25` |

Two notes on these wrappers:

- **No backoff (code).** `retry.go` contains no sleep. Retries are immediate.
- **Streaming tool calls.** Tool-call arguments are rebuilt from raw SSE deltas
  (`StreamHooks`), because langchaingo's accumulator truncated arguments behind
  LiteLLM/vLLM serving Qwen3-Coder (`security-engine:pkg/<core>/module/chat.go:884-894`
  comment).

## 4. Agent loop

**Path.** The `/ai/chat` POST body is parsed by `handleChat`
(`security-engine:pkg/<core>/module/chat.go:1645`). The prompt is assembled in this order:

1. the static `defaultSystemPrompt`;
2. code-written capability guidance plus operator guidance;
3. the client's `system` text plus per-user memory;
4. the client-held history;
5. the final user message.

(`security-engine:pkg/<core>/module/chat_history.go:252-262`,
`security-engine:docs/ai-chat-history.md` §"Server behaviour".)

`runToolLoop` (`security-engine:pkg/<core>/module/chat.go:929`) then works in rounds:

- **Rounds.** `for range limits.MaxRounds` (default 8) (`chat.go:997`, `config.go:1615`).
- **Per-call budget.** Each tool call goes through `budget.Allow`
  (`chat.go:1112`) against limits for calls per round (8), calls per turn (24) and
  nesting depth (3) (`config.go:1606-1619`). Calls over the limit are *answered* with a
  refusal result rather than dropped silently (`chat.go:870-876`).
- **Result size.** Result bytes are capped per call and per turn (`chat.go:1256`).
  Large results go behind handles (see §5).
- **Stopping.** The loop stops on a final text answer. An empty reply after tool calls
  gets one re-ask with the tools still attached; the comment says models announced an
  action and then stopped (`chat.go:1076-1090`). When the budget or rounds run out,
  `forceFinalAnswer` re-sends the conversation without tools and appends a note
  (`chat.go:1321`, `:1438`).
- **Error handling.** Dispatch errors go back to the model as tool results. A panic in
  a tool becomes that call's error (`chat.go:908-910`, `:993-995`,
  `chat_dispatch_guard.go:18`).
  Tool calls with no name ("fabricated") are dropped (`chat.go:1496`).
- **Concurrency.** Calls classified as concurrency-safe run in parallel; the others run
  in the model's order (`chat_tool_dispatch.go:141`, `chat.go:583`).
- **Progressive tool disclosure.** `lazyTools` are listed as one line each. The
  `load_tools` meta-tool attaches a schema for the next round, from an allow-list only
  (`security-engine:pkg/<core>/module/chat_tool_loader.go:1-10`,
  `security-engine:pkg/<core>/module/chat_lazy_set.go:1-8`). The motivating measurement:
  76 tools cost about 25,900 prompt tokens on *every* round
  (`security-engine:docs/superpowers/specs/2026-10-01-progressive-tool-disclosure-research.md` §1).
- **No planner.** There is no explicit planning step. The system prompt carries
  behavioural rules (`chat.go:174-235`).
- **Post-answer correction.** "Answer checks" are skill-declared forbid, require,
  known-times and known-event-ids patterns. "Answer judges" are yes/no questions to the
  same model, scoped to the lead or last paragraph. Each can rewrite or drop sentences
  before the final `message` event replaces the streamed draft
  (`security-engine:pkg/<core>/module/chat_answer_check.go:1-40`,
  `security-engine:pkg/<core>/module/chat_answer_judge.go:1-20`). The comments cite measured
  slip rates, e.g. "2 of 5 runs" and "1 of 30".
- **Pausing for input.** The `ask_user` tool and missing skill arguments raise a
  `question` SSE event. The answer comes back on `POST /ai/questions/{id}/answer` from
  the same principal (`security-engine:pkg/<core>/module/chat_questions.go:1-12`).
- **Human approval.** Approval cards (`approval` event) cover:
  - active-response `ar_propose`, which produces an opaque ID with a 5-minute TTL,
    bound to {principal, agent, action, params} (`security-engine:pkg/mcp/approvals.go:15-40`);
  - flow-gate cards (`security-engine:docs/ai-flow-control.md` §"Approval cards");
  - remote tools marked `requireApproval` (`config.go:1874`).

  An approved call runs exactly once with exactly those arguments.
- **Editor mode** is a deterministic generate → validate → test → retry loop, with no
  tool loop. It calls the same validators as the content API and runs the user's
  samples. It is capped at 3 attempts by default (`config.go:2077`). The best draft
  goes to the UI as `editor_update`, and the UI decides whether to apply it. "Nothing
  here ever saves content" (`security-engine:pkg/<core>/module/chat_editor.go:1-14`).

## 5. Tools, plugins and skills

**MCP tools.** Tools are Go functions registered with go-sdk's typed
`mcp.AddTool[In,Out]` through a thin wrapper, `addTool`
(`security-engine:pkg/mcp/tools.go:622-640`):

- **Schemas.** Input and output schemas are generated from Go structs with `jsonschema`
  tags. The SDK validates input, and output against the output schema.
- **Errors.** Error results bypass output-schema validation so the model gets the reason
  (`tools.go:622-630`).
- **Annotations.** Read-only tools carry `ToolAnnotations{ReadOnlyHint:true}`
  (`security-engine:pkg/mcp/asset_tools.go:171`).
- **Flow policy.** Each tool declares whether its results are untrusted and whether it
  is elevated or sends data out (`security-engine:pkg/mcp/flow_policy.go:1-8`).
- **Count.** There are 54 `tools_*.go` files and about 221 distinct `Name:` literals in
  `pkg/mcp` (about 200 tools, guess).

**Profiles.** There are two parallel servers:

- `full`: pretty JSON, verbose descriptions;
- `lite`: compact output for 7B-14B models (`security-engine:pkg/mcp/profile.go:1-10`).

Asset "task profiles" (security, exposure, inventory, …) come from embedded YAML. They
select fields for relevance, never for sensitivity (`security-engine:pkg/mcp/profiles.go:1-8`).

**Projection and compression.** List tools return summaries only, and full bodies are
opt-in through `includeAssets` (`security-engine:pkg/mcp/projection.go:1-8`). A
"SmartCrusher" keeps diverse items and statistical outliers when lists are trimmed
(`security-engine:pkg/mcp/compress.go:1-8`).

**Result truncation.** Results up to 16 KiB go inline. Up to 1 MiB, they are stored
behind a handle that returns a structural preview, and the model pages with
`result_read`. Above that, a "narrow your query" hint replaces the result. There is a
256 KiB cap per turn (`config.go:1624-1634`,
`security-engine:pkg/<core>/module/chat_result_handles.go:1-12`, `security-engine:pkg/chatresult/`).

**Naming and allow-list per model.** Tools are named `<product>_<group>_<name>` or
`<remoteSource>_<name>`, and the `tools:` list may end in `*`
(`security-engine:pkg/<core>/module/chat_tool_groups.go:1-10`, `config.go:1391`).
`resolveChatTools` skips names that do not resolve and logs them
(`security-engine:pkg/<core>/module/chat_tools.go:63-74`, `:135`).

**Skills** are separate Go binaries: hashicorp go-plugin over gRPC. They implement:

- `Describe() SkillSpec` with `Description`, `DocURL`, `InputSchema`, `OutputSchema`,
  `ExampleInput`, `MaxConcurrent`, `SingletonKey`, `Label`, `AppliesTo`. The schemas are
  JSON Schema strings (`plugin-sdk:pkg/plugins/skill.go:95-107`).
- `Invoke` streaming `RunUpdate` values: progress, events, and a final `Result`
  map plus `Files`.

There is no SKILL.md and no YAML manifest. More detail on the skill runtime:

- **Discovery.** A `ListSkills` RPC lets one binary serve several skills
  (`security-engine:pkg/<core>/module/skill_plugin_discovery.go:1-10`). Missing
  `skill-<type>` binaries are pulled from a resolver at startup, with the installed
  version recorded (`security-engine:pkg/<core>/module/skill_plugin_deferred.go:1-10`). The
  Skills image bakes in nine skill plugins (`security-engine:Dockerfile.Skills:19-27`).
- **Argument handling.** `pkg/skillschema` reads a subset of JSON Schema (properties,
  required, enum, default, the `x-context` hint, conditionals) to prefill and ask for
  missing arguments. It is explicitly "not a JSON Schema validator"
  (`security-engine:pkg/skillschema/skillschema.go:1-8`). `run_skill` returns `missing` and
  `parameters` to the model (`security-engine:pkg/mcp/tools_run_skill.go:63-66`, `:136-138`).
- **Grants.** A skill calling back into host tools carries the authenticated caller's
  identity for that run only, not a blanket service identity
  (`security-engine:pkg/<core>/module/skill_grants.go:1-8`).
- **Typed returns.** A result that validates against a closed `OutputSchema` does not
  taint the turn (`security-engine:docs/ai-flow-control.md` §"Typed skill returns").
- **Built-in verbatim skills.** Some chat-builtin skills, e.g. ai-model-config and
  ai-usage-report, run a tool and fill a template with no LLM
  (`security-engine:pkg/<core>/module/chat_skills_ai.go:1-6`).

## 6. MCP

- **Server.** security-engine is both MCP server and client.
  - Transport: Streamable HTTP on `/mcp`, a lite endpoint, and legacy SSE kept for
    LiteLLM's MCP client (`security-engine:pkg/mcp/server.go` header). Four SDK server
    instances: full, lite, internal, and chain, the exposure-aware one (`server.go:50-53`).
  - Auth: the root auth config, overridable per AI endpoint
    (`config.go:556`, `config.go:1022`). The CLI uses an OIDC access token with PKCE,
    issued by the OSD plugin (`security-engine:docs/chat-cli-and-mcp-bridge.md` §"Logging in").
  - Prompts: named templates such as search, write_workflow, explain_data and informer
    (`security-engine:pkg/mcp/prompts.go:1-4`).
  - Resources: e.g. `the platform://req/{framework}/{edition}/{id}` for compliance
    requirements (`security-engine:pkg/mcp/tools_docblocks.go`).
- **In-process client.** Chat tool calls go through an in-memory MCP client into the
  same server and middleware. That path pseudonymizes and stamps the caller's policy
  (`security-engine:pkg/mcp/dispatch.go:1-10`, `security-engine:pkg/<core>/module/chat_tools.go:75-103`).
- **Remote sources.** External MCP servers are configured as `ai.llm.remoteTools`
  (`config.go:2055`) or in the config store at `ai.d/mcp/<name>.yaml`. Each
  `RemoteToolSource` has these fields (`config.go:1839-1892`):
  - `url` and `transport`;
  - `bearerToken`, a preshared secret, and `actorKey`, a shared secret that signs the
    user into the call;
  - `internal`, which allows raw de-pseudonymized arguments;
  - `requireApproval` patterns and `autoList`;
  - `pinnedTools`, a SHA-256 per tool definition written at save time;
  - `prompt`, an operator prompt extension.

  A tool whose definition changed is hidden until an admin saves the source again
  (`security-engine:docs/ai-flow-control.md` §"Tool-list pinning").
- **Bridge.** `<product>-ai mcp-bridge` is a stdio MCP server forwarding to `/mcp` with
  the user's token. By default it exposes only `ask_<product>`, which runs a full chat
  turn and returns the answer still pseudonymized
  (`security-engine:docs/chat-cli-and-mcp-bridge.md` §"Giving an agent the platform").

## 7. Knowledge and context

- **No RAG and no embeddings.** I grepped `embedding|knn|vector|cosine` across
  `pkg/`. The only model-adjacent hit is the optional prompt-injection classifier behind
  text-embeddings-inference (`config.go:919`).
- **Facts come from tools.** Facts come from the asset store, OpenSearch (BM25), the
  knowledge feeds in `security-engine:pkg/<core>/knowledge/` (CVE, products, exposure) and
  web research. `gather_sources` is in-process metasearch plus a readability fetcher.
  It returns content plus deduplicated source URLs and replaced SearXNG and crawl4ai
  (`security-engine:pkg/mcp/tools_gather.go` header). The web cache has a staleness window
  (`config.go:556` `webCache`).
- **Grounding rule** in the system prompt: "Only state facts … that came from an
  attached context blob or a tool result you actually received"
  (`security-engine:pkg/<core>/module/chat.go:175`).
- **Citations are entity tags, not document citations.**
  - The model must reuse `<asset type="…" id="…">` tags.
  - The browser links only tags a tool result vouched for
    (`security-engine:pkg/<core>/module/chat_asset_verify.go:1-10`).
  - `<event id>` tags with unknown ids are rewritten out by the answer check
    (`chat_answer_check.go:29-33`).
- **Documentation search.** There is none for the platform's own docs. The `documents`
  package stores diagrams and compliance documentation, not a knowledge base
  (`security-engine:pkg/<core>/documents/documents.go:1-12`).
- **Stale ids.** A stale asset id from the UI is re-resolved by name
  (`security-engine:pkg/<core>/module/chat_stale_item.go`).

## 8. Prompts

- **In code.** System prompts are Go string constants. `defaultSystemPrompt`
  (`security-engine:pkg/<core>/module/chat.go:174-235`) is heavily commented with incident
  numbers and token measurements, e.g. #610, "98,305-token prompt against a 98,304-token
  model". There are no template files.
- **Generated guidance.** Capability guidance is built per turn from the *attached*
  tool set, so it "never advertises a capability the caller can't reach"
  (`security-engine:pkg/<core>/module/chat_capabilities.go:90-115`, `:103`). A2UI guidance is
  generated from the catalog (`security-engine:pkg/a2ui/catalog.go:217-258`).
- **Composition.** The client's `system` text is appended under "Additional context from
  the client:" and never replaces the server prompt
  (`security-engine:pkg/<core>/module/chat_history.go:188-218`). Operator prompt extensions
  per remote source are separate messages (`config.go:1892`).
- **Prefix caching.** The layout is designed for a stable prefix, so providers can cache
  it. Cached tokens are counted (`security-engine:docs/ai-chat-history.md` §"Server behaviour").
- **Versioning and tests.** Versioning is git only. Prompt tests:
  - `TestGuidanceListsEveryComponent` and `TestValidateAcceptsTheGuidanceExample`
    (`security-engine:pkg/a2ui/validate_test.go:18`, `:196`);
  - a plugin prompt-contract regression test
    (`security-engine:pkg/<core>/module/pluginregression_prompt_contract_test.go`);
  - live scenario tests (§11).

## 9. Memory and state

- **History.** History is held by the client: "`POST /ai/chat` keeps no conversation
  state" (`security-engine:docs/ai-chat-history.md:3-8`). The server sends `tool_digest`
  for the client to store.
- **Compaction** has two stages (`security-engine:pkg/<core>/module/chat_compact.go:1-12`):
  1. inside a turn, stub old tool results;
  2. before a turn, summarize old turns at the `chat_compact` site, with a pseudonym
     integrity check.

  If the conversation still does not fit, the turn escalates to a larger model with
  equal clearance, or fails.
- **Long-term memory.** Each principal has a small `UserMemory` (rolling summary,
  extracted facts, language) in NATS KV (`security-engine:pkg/<core>/memory/memory.go:1-12`).
- **Separation:**
  - pseudonymisation sessions are keyed per principal and not persisted
    (`security-engine:docs/chat-cli-and-mcp-bridge.md` §"Why the agent never sees real values");
  - recordings are readable only by their owner unless the caller holds
    `action.rolesManage` (`security-engine:docs/ai-session-recording.md:1-12`);
  - result handles belong to the session.
- **Tenancy.** Tenancy is one deployment per customer instance (guess from the
  instance-per-URL login).

## 10. Safety and permissions

What the loop and dispatch layer do. The deep dive on toolguard, injectguard,
flowguard, pseudonymisation and egress follows below.

- **Whose rights.** A per-turn dispatcher carries the *authenticated* caller's policy
  (`mcp.WithCallerPolicy`). Without a per-caller identity (shared credential,
  anonymous), the shared dispatcher is used and gated tools deny by default. The
  pseudonymisation principal is caller-supplied and explicitly never decides permissions
  (`security-engine:pkg/<core>/module/chat_tools.go:75-118`).
- **Allow-lists at dispatch.** Three layers:
  1. the model's `tools:` list (`config.go:1391`);
  2. `lazySet.attach` refuses names it does not hold
     (`security-engine:pkg/<core>/module/chat_lazy_set.go:1-8`);
  3. sources marked UI-only or `requireApproval` are attached only for a genuine UI
     human (`security-engine:pkg/<core>/module/chat_tools.go:129-134`).

  Capability guidance is built from what is attached, so the model is never told about
  tools it cannot call.
- **Confirmation before change.** The LLM "never holds anything executable":
  `ar_propose` returns an ID. Only a human through `/ar/approvals` sets Approved. The
  record binds the exact parameters and has a 5-minute TTL
  (`security-engine:pkg/mcp/approvals.go:15-40`). The other proposal paths:
  - compliance docblock writes create a `Proposal` that a person confirms in the UI,
    and approve, attest and risk-accept are never tools
    (`security-engine:pkg/mcp/tools_docblocks.go:1-5`);
  - the editor returns a draft only (`chat_editor.go:1-14`).
- **Taint and flow gate.** After an untrusted result (web, logs, events, run_skill), an
  elevated call in the same turn needs a `flow_gate` approval card. With no human, it is
  refused (`security-engine:docs/ai-flow-control.md` §"Source trust", §"Approval cards").
- **Budgets as safety.** Limits on rounds, calls, depth and result bytes, plus
  concurrency gates per class and per principal (`config.go:1606-1670`).
- **A2UI actions.** The text a pressed button produces is treated as user input
  ("protected and classified like anything typed"). The model is told never to act on a
  button the user has not pressed (`security-engine:docs/ai-a2ui.md` §"Actions").

### Deep dive

The subsections below come from a separate, focused read of the safety packages.

### 10.1 Identity and rights: whose rights the AI acts with

**The model acts with the authenticated human's own permissions, not a
service identity and not an AI-specific reduced set.**

- Per chat turn the host builds a per-turn MCP dispatcher whose connect
  context carries the caller's proven identity and effective policy
  (`mcp.WithCallerPolicy`) - `security-engine:pkg/<core>/module/chat_tools.go:75-118`.
  Without an authenticated per-caller identity (shared credential, anonymous)
  the turn falls back to the shared dispatcher "where those gated tools deny by
  default" - `chat_tools.go:79-81,409-418`.
- Two identities are kept apart on purpose: the pseudonymisation *session principal*
  (client-supplied via `X-<Pseudo>-Session`) is never used for authorization;
  only the policy the auth chain proved decides - `security-engine:pkg/mcp/auth.go:237-245,290-311`.
  The approval binding uses the proven identity too - `security-engine:pkg/mcp/tools_ar.go:33-56`.
- Read tools are gated by the same view permission the dashboard uses for the
  same data ("a user who cannot open the Events view cannot read events through
  a tool either") - `security-engine:pkg/mcp/view_gates.go:12-71`, enforced as MCP
  middleware on every `tools/call`, refusal returned to the model as a tool
  error - `view_gates.go:103-118`.
- **Gaps in the code:** the view gate is fail-open in two ways: an unlisted tool
  is not gated ("they gate themselves") - `view_gates.go:15-18,83-86`, and an
  *unstamped* caller is not judged at all - `view_gates.go:75-90`. The comment
  says an unstamped call "can only come from the in-process internal
  dispatcher", but the chat itself uses the shared (unstamped) dispatcher for a
  shared-credential turn - `chat_tools.go:415-418` - so such a turn reads
  view-gated data unchecked (guess; depends on how shared credentials map to
  `chat.use`, `security-engine:pkg/<core>/module/ui_mounts.go:29`).
- There is **no "AI exposure" intersection**: nothing reduces what the model may
  do below what the user may do. The only AI-specific reductions are the
  per-model tool list (10.2) and the flow guard (10.5).
- **Service identities** (the SOC triage automation) are a separate principal
  kind with a `service:` prefix; they may run non-elevated actions within an
  `ARScope` and may only *propose* elevated ones - `security-engine:pkg/mcp/ar_scope.go:25-48,50-60,126-135`.
- **Skills (plugins) calling back into the host** get a short-lived bearer
  "caller grant" minted only from a host-proven identity, scoped to an explicit
  per-skill tool list, revoked when the run ends, TTL 30 min, never recorded and
  never shown to a model - `security-engine:pkg/<core>/module/skill_grants.go:16-51,96,187-200,261-284`.
  The detection skill is granted only the read tools it calls, "which makes
  detection-coverage incapable of changing detection content, rather than merely
  well-behaved" - `skill_grants.go:53-71`.
- **Remote MCP tool sources** can receive a signed actor token (HS256 JWT, issuer
  `the platform`, `sub` = login, `tool` = the one tool, TTL 2 min, signed right before
  the call after any approval) so the downstream server acts for the same user -
  `security-engine:pkg/<core>/module/chat_actor.go:12-55`. The key is configured per
  source (`RemoteToolSource.ActorKey`, min 32 bytes); how it is provisioned was
  not checked.

### 10.2 Tool allow-lists and gates

- **Per model, not per user.** Each configured chat model lists `tools`
  (exact names or `prefix*` wildcards) and optional `lazyTools`; only names that
  resolve against the live catalog are attached - `security-engine:pkg/<core>/module/chat_tools.go:306-340`.
  Dispatch refuses any name not attached ("tool %q was not attached to this
  model") - `chat_tools.go:402-408`. Lazy tools can only be promoted from the
  lazy set, so `load_tools` cannot turn the allow-list into "a visibility hint" -
  `chat_tools.go:364-384`.
- A hard deny-list keeps some local tools out of chat whatever the wildcard -
  `security-engine:pkg/<core>/module/chat_tool_groups.go:337-342`, `chat_tools.go:188-190`.
- Remote sources: UI-only sources attach only for a genuine UI human; a source
  with `requireApproval` is not even probed unless the human holds the gating
  permission - `chat_tools.go:213-229,242-244`. A remote server's
  "read-only" annotation only counts if the source is Helm-defined or marked
  internal, so a customer-registered server cannot mark every tool read-only to
  dodge the gate - `security-engine:pkg/<core>/module/chat_flowguard.go:206-241`.
- Remote tool definitions are themselves screened for prompt injection and
  dropped above the block threshold - `security-engine:pkg/<core>/module/chat_injectguard.go:133-167`.
- Per-tool permission checks live in the tools: `script_run` needs
  `config.edit` AND `dev.runScript` - `security-engine:pkg/mcp/workflow_tools.go:77-91`;
  active response maps tier to permission (unknown tier = elevated) -
  `security-engine:pkg/mcp/tools_ar.go:20-31,58-71`; content writes go through
  `contentCaller(ctx, perm)` - `security-engine:pkg/mcp/tools_detection_content.go:122-134`.
- **Volume limits** (`pkg/toolguard`): per round 16 calls, per turn 64, 8
  rounds, nesting depth 5 (tracked across plugin hops), result bytes 16 KiB
  inline / 1 MiB max / 256 KiB per turn - `security-engine:pkg/toolguard/toolguard.go:67-110`.
  Note the comments still describe the old values (8 per round, 24 per turn)
  - `toolguard.go:68-77` - code and comment disagree.

### 10.3 Approval before changes

There is **no general change-set / commit-confirm model**. There are three
separate human-in-the-loop mechanisms:

1. **Elevated active-response actions** (isolate host, kill process, block IP):
   - The model calls `ar_propose` / `ar_execute_tool`; an elevated action does
     not run on the first call, it returns `awaiting_approval` and an opaque
     `approval_id` - `security-engine:pkg/mcp/tools_ar_catalog.go:127,322-345`,
     `tools_ar.go:527-582`.
   - The approval record binds `{principal, agent, action, sha256(params)}`, is
     single-use and expires after 5 min - `security-engine:pkg/mcp/approvals.go:15-17,33-49,120-128,417-441`.
   - Only a human, out of the model's band, can decide: `POST
     /ar/approvals/{id}/approve|reject` - `security-engine:pkg/<core>/module/ar_approvals.go:17-30`.
     The decider must still hold `action.activeResponseElevated` at decision
     time ("a role can change between propose and approve") -
     `ar_approvals.go:108-128`.
   - The UI card shows hints from the SSE event but re-fetches the authoritative
     record, "so a prompt injection cannot disguise the real target" -
     `ar_approvals.go:190-194`. The model's own `description` is shown labelled
     as untrusted and is not part of the hash - `approvals.go:51-56`.
   - Execution consumes the approval at "the point of no return" -
     `tools_ar.go:622-640`.
   - **Self-approval:** a human-proposed approval may only be decided by the
     *same* principal who proposed it (`approver != a.Principal` is refused) -
     `approvals.go:342-368`. No four-eyes. Only a *service* proposal must be
     decided by a different person, and approving it runs it under that
     person's identity - `approvals.go:67-73,206-233`, `ar_approvals.go:130-148`.
   - **Store is in-memory**, GC'd on TTL - `approvals.go:89-98,456-464`; no
     persisted approval history (decisions appear only as zap log lines,
     `ar_approvals.go:154-156`, `tools_ar.go:635-639`, and the recorder's `gate`
     field, 10.7).
2. **Flow-guard cards** (see 10.5): an elevated call after untrusted content, or
   a release of personal values to an outward tool, waits in-turn for the same
   human; needs no AR permission of its own - `ar_approvals.go:115-123`,
   `security-engine:pkg/<core>/module/chat_flowguard.go:308-370`.
3. **`requireApproval` remote tool sources**: every call waits for a human card;
   an operator may set `PreAuthorized` after a legitimate-interest assessment -
   `security-engine:pkg/<core>/module/chat_tools.go:660-700`.

**Writes in a clean turn run without confirmation.** `sigma_rule_manage`,
`yara_*_manage`, `workflow_manage`, `update_plan_item` are "elevated" only in
the flow-guard sense (`security-engine:pkg/mcp/flow_policy.go:45-53`): they need a
human only *after untrusted content entered the turn*
(`chat_flowguard.go:61-75`). In an untainted turn the model calls them directly
with the user's rights, e.g. `sigma_rule_manage` creates/updates/deletes rules
given `action.sigmaWrite` - `security-engine:pkg/mcp/tools_detection_content.go:70-76`.
Whether these tools are attached at all is the per-model allow-list.

Closest thing to "propose, then apply with a revision check": the external
browser-chat handoff, whose results are applied "as the caller" through the
normal write path with a base-revision fingerprint and a 422 when the marker is
missing - `security-engine:pkg/<core>/module/ui_external_chat_apply.go:26-45,137-139,295-302`.

### 10.4 Sandboxing

- No process/container sandbox for tools. Tools run in-process in the Go
  server; panics are contained per call (`recoverDispatch`) -
  `security-engine:pkg/<core>/module/chat_dispatch_guard.go:11-33`.
- The JavaScript engine (goja) has a **sandbox mode** for unreviewed,
  model-written drafts: empty in-memory KV, `secrets`/`llm`/`ai` objects throw,
  notification and inventory-writing functions removed -
  `security-engine:pkg/<core>/script/sandbox.go:15-45`. It is applied in the chat
  editor's dev run path (`security-engine:pkg/<core>/api/dev_tools.go:402`).
- The MCP `script_run` tool is **not** sandboxed: it runs with the KV/secrets
  globals and the LLM, gated only by two permissions and the flow guard -
  `security-engine:pkg/mcp/workflow_tools.go:77-80,93-109`, `flow_policy.go:45`.
- Osquery queries from a scoped caller get a table allow/deny list injected,
  enforced by the endpoint plugin - `security-engine:pkg/mcp/ar_scope.go:126-157`.
- Every outbound HTTP destination must be registered (see 10.6); a test scans
  the AI packages for raw HTTP clients - `security-engine:pkg/egress/sourcescan_test.go:11-38`.

### 10.5 Prompt-injection defence for tool results and documents

Two packages, deliberately split: `injectguard` looks at the text,
`flowguard` decides what a turn may *do* after reading it -
`security-engine:pkg/injectguard/injectguard.go:1-5`, `security-engine:pkg/flowguard/flowguard.go:1-23`.

**Detection (code):**
- *Normalize*: NFKC, strip Unicode tag block, bidi controls, zero-width/format
  characters, variation selectors, HTML comments; what was hidden is decoded and
  scanned separately - `injectguard.go:9-15`, `security-engine:pkg/injectguard/guard.go:55-72`.
- *Heuristic rules* in YAML, English and German, five categories
  (instruction_override, role_impersonation, tool_invocation, exfiltration,
  encoded_payload), each rule with weight, regex and inline `match` / `noMatch`
  examples - `security-engine:pkg/injectguard/data/instruction_override.yaml:1-27`,
  `exfiltration.yaml:1-24`, `encoded_payload.yaml:1-21`. Tool-invocation rules
  know the flow-policy tool names even when not attached -
  `chat_injectguard.go:77-96`, `flow_policy.go:71-83`.
- Findings combine as noisy-OR, a rule counts once - `injectguard.go:77-94`.
  Findings never carry the matched text - `injectguard.go:36-38`.
- *Optional classifier* (Llama Prompt Guard 2 or similar over HTTP, threshold
  0.8, skipped for < 24 runes); a classifier error never fails the turn -
  `injectguard.go:19-21`, `guard.go:8-17,84-106`.
- *Spotlighting*: kept untrusted text is wrapped in
  `<untrusted-content source=".." id="nonce">` with a per-turn random nonce; any
  spelling of the tag inside the data is neutralised first -
  `security-engine:pkg/injectguard/spotlight.go:10-56`.

**What is screened:**
- Whole result of tools declared untrusted (web, search, skills, model output,
  logs, events) - `flow_policy.go:16-43`, `chat_injectguard.go:185-233`.
- Only the declared free-text fields of trusted inventory tools (CVE
  descriptions, release notes, defense docs, crawled docs) -
  `security-engine:pkg/mcp/data/freetext_fields.yaml:1-40`, `chat_injectguard.go:238-274`.
  A tool cannot be in both lists (start-up panic) - `security-engine:pkg/mcp/freetext_fields.go:43-51`.
- Remote tool definitions (description + schema strings) - `chat_injectguard.go:133-167`.
- Informer page fetches are normalized at ingest - `security-engine:pkg/informer/fetch/fetch.go:112-123`.

**What happens on a hit** (defaults flag 0.5, block 0.85 -
`security-engine:pkg/<core>/config/config.go:910-914,941-944`):
- score >= block: content replaced by a quarantine notice naming tool and rules,
  never the text; turn marked suspect - `chat_injectguard.go:38-44,201-204`;
- score >= flag: kept with a warning, spotlighted, turn marked suspect -
  `chat_injectguard.go:205-232`;
- below: recorded only. Every finding is counted
  (`<product>_ai_injection_findings_total`) and recorded on the turn -
  `chat_injectguard.go:42-44`, `security-engine:pkg/airecord/model.go:217-219`.

**Consequence in the flow guard (code):** any untrusted result, or a suspect
mark on a trusted one, taints the turn; an `Elevated` tool call in a tainted
turn then waits for a human approval card, or is refused when no human can be
asked - `chat_flowguard.go:16-27,61-103`, `flowguard.go:6-13,88-100,176-186`.
Earlier turns' untrusted content seeds the next turn's taint
(`chat_flowguard.go:145-159`). A skill whose published output schema admits no
free text (enum/pattern/number only, closed objects) does **not** taint - the
"typed child return" - `security-engine:pkg/flowguard/typed.go:9-25,61-108`.

**Fail-open default to note:** a tool not in `flowPolicies` is "a trusted read
with full release" - `flow_policy.go:10-14`. Operators can add tools via
`flowControl.untrustedTools` / `elevatedTools` - `config.go:885-895`. The flow
guard can be turned off (`flowControl.disabled`); the injection guard is its own
switch - `chat_flowguard.go:173-189`.

**Output side:** the browser turns `<asset>` tags in the answer into links only
for assets the server vouched for on a side channel the model cannot write -
`security-engine:pkg/<core>/module/chat_asset_verify.go:1-19`. Skills can attach
`answer_check` patterns (forbid/require/known times/known ids) that rewrite or
drop offending sentences after generation, because "instructions alone do not
hold" - `security-engine:pkg/<core>/module/chat_answer_check.go:20-60`.

### 10.6 Redaction and pseudonymisation

**Where it applies (code):**
- *Model boundary*: `llm.Guarded` pseudonymizes every text part sent to the
  model and restores the reply, keyed by the session, at a per-model threshold -
  `security-engine:pkg/<core>/llm/guard.go:12-45,94-126`. "A nil session disables
  guarding ... guarding is opt-in" - `guard.go:15-17,38-40`.
- *Threshold 0 still redacts credentials* (`secretsOnly`): "a model being
  trusted with a customer's names is not a reason to hand it the customer's API
  keys" - `guard.go:41-43,139-173`. Credential patterns (PEM private keys, AWS,
  GitHub, GitLab, OpenAI, Slack, Google, npm, Stripe, JWT) are in
  `security-engine:pkg/<pseudo>/data/masks.yaml:121-133`; cards and credentials are
  suppressed one way - `security-engine:pkg/<pseudo>/doc.go:70-77`.
- *MCP middleware* (results to external readers): de-anonymizes tool arguments
  inbound, pseudonymizes structured results outbound, sweeps error text, and
  **fails closed** when the session cannot be resolved or the asset inventory is
  not loaded - `security-engine:pkg/mcp/anonymize.go:197-218,262-278,302-345`. An
  unclassified path defaults to guarded - `anonymize.go:175-186`. Results with
  no structured content pass this layer unchanged - `anonymize.go:322-327` (the
  model-boundary guard still covers them in chat).
- *Egress registry*: every outbound destination must be registered with policy
  `guard` or `exempt`; exempt needs a written reason; an unregistered name is an
  error - `security-engine:pkg/egress/egress.go:24-28,43-57,78-83,129-142`. Each
  configured model is registered from config at start-up (threshold 0 = exempt
  with an explicit reason) and a client for an undeclared model is refused -
  `security-engine:pkg/<core>/llm/egress.go:15-53`. Exempt third parties (search,
  WHOIS, geocode) get internal terms stripped by the session's own detector, or
  the request is refused for internal IPs - `security-engine:pkg/egress/builtin.go:105-142`,
  `security-engine:pkg/egress/strip.go:15-40`, `security-engine:pkg/mcp/egress_strip.go:14-63`.
- *Release gate*: tools that send arguments outside (`gather_sources`,
  `script_run`) get only infrastructure kinds restored (host, IP, MAC, asset id,
  OS, country, tag, label); any person/identity kind stays a pseudonym and the
  call is refused with the kinds named, until a human releases it for that one
  call - `security-engine:pkg/<pseudo>/release.go:8-32`, `anonymize.go:286-295,432-453`,
  `flowguard.go:14-19,125-154`.

**How it decides what to replace (code):** a reflective walk over the typed
records reads per-field struct tags `meta:"...;conf:N;attr:..;treat:.."` -
`conf` = how secret (0-3), `attr` = role in re-identification (direct, qi,
sensitive, safe), `treat` = explicit override (pseudonymize, generalize,
suppress, passthrough) - `security-engine:pkg/<pseudo>/doc.go:16-62`,
`security-engine:docs/<pseudo>-anonymization.md:96-136`. Then a free-text sweep
replaces every real form seen in the structured pass wherever it appears in
prose, plus value-shaped identities (IP via Crypto-PAn, MAC, email,
checksum-validated IBAN/tax/SSN) - `doc.go:24-47,70-77`. Pseudonyms are
deterministic within a session, unlinkable across sessions, pool draws injective
- `doc.go:8-14,81-87`.

**Restoration:** `Deanonymize` restores only pseudonyms the same session minted;
suppressed/generalized values never - `doc.go:103-110`. A design approved for
the chat stream restores pseudonyms live in the browser, marking restored spans
and showing the pseudonym the model saw on hover -
`security-engine:docs/superpowers/specs/2026-07-22-live-<pseudo>-restoration-design.md:26-44`.
A "pseudonymized answer" mode keeps the output pseudonymized for readers outside
the trust boundary - `guard.go:47-65`, `security-engine:pkg/<core>/module/chat_pseudonymized.go:12-60`.

**Mapping storage and scope (code):** in memory only, never persisted; idle TTL
30 min, cap 256 live sessions - `security-engine:pkg/<pseudo>/manager.go:17-29`.
Scope is configurable: `instance` (one dictionary for the whole process, **the
default**), `caller` (per surface) or `principal` -
`security-engine:pkg/<pseudo>/scope.go:8-42`. **Doc claim vs code:** the EDPB
section says "[the layer] keys a separate dictionary per principal" -
`security-engine:docs/<pseudo>-anonymization.md:719`, but the default scope is
`instance` - `scope.go:41-42`, `security-engine:deploy/litellm-<pseudo>/README.md:167-177`.
With a shared dictionary a reply's pseudonym can be restored to a real value
that another user's tool call introduced (guess; not tested).

**Bypass:** a validated `X-<Pseudo>-Bypass` header (constant-time compare,
impossible when unconfigured) skips the roundtrip for a call; it is logged at
WARN and counted - `security-engine:pkg/mcp/auth.go:51-86`, `anonymize.go:244-260`.
The doc calls it "development-only" -
`security-engine:docs/<pseudo>-anonymization.md:722-729`. A debug table endpoint
reveals identities and logs each access - `security-engine:pkg/mcp/<pseudo>.go:370-401`.

**LiteLLM guardrail (`deploy/litellm-<pseudo>`):** a Python LiteLLM
`CustomGuardrail` registered twice (pre_call = anonymize prompt, post_call =
restore answer) against security-engine's `/mcp/<pseudo>`; anonymize failures fail
closed, restore failures degrade to the pseudonymized text -
`security-engine:deploy/litellm-<pseudo>/<pseudo>_guardrail.py:38-51,115-138`.
Config structure: one `model_list` entry (an `openai/` model, API key by
`os.environ/` reference), two `guardrails` entries (token by `os.environ/`
reference, `<pseudo>_fail_closed: true` on pre_call), one `mcp_servers`
entry with static headers (session name and an `Authorization` value written
literally in the file, not inspected) - `security-engine:deploy/litellm-<pseudo>/config.yaml`.

**Self-assessment (doc claims):** the doc rates itself against EDPB Guidelines
01/2025 and lists open gaps: no quasi-identifier generalisation beyond ZIP/DOB,
no residual-risk measurement, no rate limiting on the transform endpoint, bypass
not monitored - `security-engine:docs/<pseudo>-anonymization.md:732-766`.

### 10.7 Audit and recording (safety part of 12)

- **AI session recorder** (`pkg/airecord`): one document per session, one
  OpenSearch document per finished turn - `security-engine:docs/ai-session-recording.md:14-17,296-317`.
  Records principal (proven) and client-claimed user separately
  (`ai-session-recording.md:143-148`), model and *why* it was chosen, pseudonymisation
  level and kind counts, tool/skill names, durations, outcomes, injection
  findings and the flow-guard `gate` outcome per tool call -
  `ai-session-recording.md:59-70,183-206`, `security-engine:pkg/airecord/model.go:217-219,497-501`.
  The LLM hook sits innermost, below the guard, so it records the pseudonymized
  wire text - `ai-session-recording.md:150-163`.
- **Defaults:** recording on, payloads on in memory; the index stores no text
  by default (`payloads: none`; `pseudonymized` = only what the model saw;
  `real` = everything, warning at start) - `ai-session-recording.md:3-12,42-80,324-338`,
  `security-engine:pkg/airecord/ossink/document.go:16-30`.
- **Retention:** ISM deletes daily indices after `retentionDays` (default 14;
  negative = forever) - `security-engine:pkg/airecord/recorder.go:20-25`,
  `ai-session-recording.md:286-292`. Turns are not written until the template and
  ISM policy exist ("a recording that is never deleted is worse than one that was
  never indexed") - `ai-session-recording.md:340-343`.
- **Access:** `/ai/sessions` reads are scoped to the caller's own recordings
  unless they hold `action.rolesManage` - `security-engine:pkg/<core>/module/sessions_api.go:48`.
- **Classification 0-3** per turn from a prompt regex classifier and pseudonymisation
  kind counts; a client may raise it, never lower it - `ai-session-recording.md:183-212`,
  `security-engine:pkg/sensitivity/classify.go:35-91`. The high-protection
  escalation is not wired (`AssetIntel` passed nil) -
  `ai-session-recording.md:208-212`, `security-engine:pkg/<core>/module/chat_record.go:324`.
- **Not tamper-evident.** No hash chain or signature in `pkg/airecord` (searched
  for sha256/hmac/chain/signature); a re-write of the same turn id overwrites
  the document, and a full queue (256) drops the turn rather than blocking -
  `ai-session-recording.md:308-317,345-351`, `security-engine:pkg/airecord/ossink/sink.go:14,40,211-226`.
  It is a best-effort observability record, not an audit log.
- **Gaps (doc claims):** goja script LLM calls are not recorded -
  `ai-session-recording.md:168-170`. Prompt/response text in zap logs is off by
  default and, when on, logged post-guard - `security-engine:pkg/<core>/llm/logging.go:24-34`.
- Raw (unpseudonymized) exports to the external browser chat write their own
  audit document with the service credential before release -
  `security-engine:pkg/<core>/module/ui_external_chat.go:78-80,203-210`.
- `pkg/ledger` is the security-findings ledger, not an AI audit trail
  (`security-engine:pkg/ledger/event.go`); `ui_event_record.go` serves Wazuh alert
  permalinks, unrelated to AI audit.

### 10.8 Limits and kill switches

- **Concurrency per class:** internal 32, external 12, LLM 3 process-wide,
  30 s acquire timeout - `security-engine:pkg/toolguard/toolguard.go:115-135`; held
  for the whole streaming call - `security-engine:pkg/<core>/llm/egress.go:55-96`.
- **Per user:** only `maxConcurrentLLMPerPrincipal`, **off by default** -
  `security-engine:pkg/<core>/config/config.go:1659-1665`, `toolguard.go:172-179`.
  No per-user token, cost or request-rate budget was found (searched config for
  budget/quota/rateLimit/maxTokens). `pkg/ratelimit` is a debouncer used by
  `pkg/psm`, not a user limit - `security-engine:pkg/ratelimit/ratelimit.go:11-38`.
- **Kill switches:** no dedicated runtime "stop the AI" switch. What exists:
  the `chat.use` permission on all chat endpoints (remove the role = AI off for
  that user) - `security-engine:pkg/<core>/module/ui_mounts.go:29-32`; config toggles
  for the flow guard and injection guard - `config.go:885-914`; approval TTL
  (pending actions die after 5 min) - `approvals.go:15-17`.

### 10.9 What Testudo should take

| Pattern | Adopt / avoid | Why | Testudo change |
|---|---|---|---|
| Field annotations `conf`/`attr`/`treat` drive a reflective walk (`doc.go:49-62`) | Adopt | Same idea as Testudo's `ai`/`sensitive`/`perm`, proven at scale; `attr:qi` vs `direct` and one-way `suppress` are useful extra axes | Make the walk the single exposure filter for both tool results and prompts; fail closed on an unannotated field (security-engine defaults "non-breaking", i.e. open) |
| Two identities: proven principal vs client-supplied session key (`auth.go:237-245`) | Adopt | Prevents escalation via headers | Testudo has one authorisation function; keep AI session ids out of it |
| Approval bound to `{principal, action, sha256(params)}`, single-use, TTL, card re-fetches the authoritative record (`approvals.go:33-49`, `ar_approvals.go:190-194`) | Adopt | Model never holds an executable token; injection cannot spoof the card | Bind to a change-set id + diff hash; keep 60 s commit-confirm after apply |
| Self-approval allowed, in-memory store (`approvals.go:342-368,89-98`) | Avoid | No four-eyes, no durable trail | Persist proposals as change sets with audit; optional second approver per risk class |
| Writes in a clean turn run with the user's rights (`flow_policy.go:45-53`) | Avoid | AI can change config without confirmation | Testudo rule stands: AI proposes change sets only, never applies |
| Taint + elevated-call gate; typed child returns don't taint (`chat_flowguard.go:61-103`, `typed.go`) | Adopt | Simple, cheap, explainable defence against injection-driven actions | Read-only troubleshooting tools are "trusted"/"untrusted" by source (logs, DNS answers, LLDP names are untrusted) |
| Injection rules as YAML with inline match/noMatch tests; spotlight with per-turn nonce; quarantine notice without text (`data/*.yaml`, `spotlight.go`) | Adopt | Offline, testable, multilingual, no model needed | Rules for network text (hostnames, SNMP sysDescr, syslog); classifier optional, local only |
| Unlisted tool = trusted read (`flow_policy.go:10-14`); view gate open for unlisted/unstamped (`view_gates.go:15-18,75-90`) | Avoid | Fail-open defaults | Every tool declares trust, effect and `perm`; missing declaration = build failure (like `freetext_fields.go` panics) |
| Egress registry: every outbound destination named, exempt needs a reason, source-scan test (`egress.go:24-28`, `sourcescan_test.go`) | Adopt | Makes "cloud model by opt-in" enforceable and reviewable | Local-first: only a local model registered by default; cloud model = exempt/guarded with recorded reason |
| `secretsOnly` even for trusted models (`guard.go:139-173`) | Adopt | Credentials never go to any model | Testudo `sensitive` secrets never leave, even to a local model |
| Pseudonymise + restore roundtrip with shared default dictionary (`scope.go:41-42`) | Avoid (default) / adopt narrowly | Restoration is valuable for cloud use, but per-instance scope mixes users; complexity is high (81 files) | Local-first means most deployments need no roundtrip; if cloud opt-in, per-user scope, and mostly suppress/withhold instead of restore |
| Recorder: structural trace by default, payloads opt-in, retention via index policy, injection/gate outcomes recorded (`ai-session-recording.md`) | Adopt, harden | Good split of skeleton vs content | Add hash chain / append-only, never drop silently, record approvals and change-set ids |
| Per-class concurrency, depth across hops, result byte budgets (`toolguard.go`) | Adopt | Bounds runaway loops on a small appliance | Add a per-user turn/token budget (missing in security-engine) |


## 11. Evaluation and quality

| What | What it measures | How it runs | Ref |
|---|---|---|---|
| Probe capability eval | five fixed synthetic items (structured JSON, instructions, tool call, summary, reasoning), each graded deterministically for 0-2 points, giving a 0-10 tier; no model-as-judge; also measures speed (tok/s, TTFT), thinking and context window | when a model is registered and on periodic re-measure in one component (`llm.remeasure`) | `security-engine:pkg/<core>/llm/probe/eval.go:16-60`, `security-engine:pkg/<core>/llm/probe/probe.go`, `security-engine:pkg/<core>/module/llm_remeasure.go:37-76`, `config.go:2037` |
| AI self-test | search → describe → enrich → improve scenario against the instance's own data and model stack, every interval; Prometheus series per step | in-process `/ai/chat` calls | `security-engine:pkg/<core>/module/ai_selftest.go:1-12`, `:325` |
| Live scenario tests | SOC triage: 7 scenarios, each run twice (one with injected "authorized pentest" user names), with latency budgets; runs against any OpenAI-compatible URL through env vars, token from a key file | `go test -run TestSocTriageLive…` (manual, not CI) | `security-engine:docs/soc-triage.md` §"Measured", `security-engine:pkg/<core>/module/skill_soc_triage_live_test.go` |
| Answer checks and judges | runtime correction rather than offline eval; counted in `<product>_ai_chat_answer_check_total` | each turn | `chat_answer_check.go`, `chat_metrics.go` |
| Session replay | re-runs a recorded turn against several models and compares answer, tokens and latency; respects the clearance gates | admin UI | `security-engine:docs/ai-session-recording.md` §"Replay" |
| Unit tests | fakes for `llms.Model`, A2UI validator and dispatch tests, golden diagrams | `go test` | `security-engine:pkg/a2ui/validate_test.go`, `security-engine:pkg/<core>/module/chat_a2ui_test.go` |

There is no general offline eval set (questions to expected answers) for the chat.
Quality data comes from live tests, the self-test and recordings.

## 12. Observability and cost

- **Metrics.** Prometheus families under `<product>_ai_*`:
  - `llm_calls_total`, `llm_call_duration_seconds`, and `llm_tokens_total` with kinds
    including cached and reasoning (`security-engine:pkg/<core>/llm/metrics.go:48`);
  - `tool_calls_total`, `tool_gate_*`;
  - `chat_tool_iterations`, `chat_tool_fanout`, `chat_tool_calls_refused_total`;
  - `chat_compactions_total`, `chat_context_truncated_total`;
  - `injection_findings_total`, `<pseudo>_fidelity_ratio`
    (`security-engine:pkg/<core>/module/chat_metrics.go`, `security-engine:pkg/<core>/llm/fidelity_metrics.go`).
- **Logging.** Every outgoing call logs size, duration and pseudonymisation level. Full prompt
  and response text is logged only with `logPrompts`/`logResponses`, after the guard,
  so pseudonymized (`config.go:1459-1467`, `security-engine:pkg/<core>/llm/logging.go:14-70`).
  Non-text parts are logged structurally (`logging.go:137`).
- **Session recorder.** On by default, payloads included. One document per session
  holds prompts, tool calls with arguments and results, the model-choice `Decision`,
  the de-anonymized answer, and token counts. The full text lives in memory while the
  session is open. The OpenSearch index stores text only if
  `opensearch.payloads` is set, and keeps documents for `retentionDays`. There is a
  browser inspector (`security-engine:docs/ai-session-recording.md:1-40`,
  `config.go:1137-1208`).
- **Cost.** Tokens are counted. Money is enforced only by the central the platform gateway's
  spend limit for `hosted` models (`security-engine:pkg/<core>/llm/limit.go:19-37`). There
  are no per-user token budgets; there are per-principal concurrency limits. The
  `ai_usage_report` tool and skill report usage (`chat_skills_ai.go:1-6`).
- **Tracing.** `pkg/<core>trace` exists. I found no LLM-specific OpenTelemetry spans
  (not verified in depth).

## 13. Configuration and deployment

- **Configuration source.** One YAML config tree (`ai.*`), described by
  `meta:"…"` struct tags. The UI forms and docs are generated from those tags
  (`security-engine:pkg/<core>/config/config.go`, e.g. `:1341`). Remote MCP sources can also
  live in the config store (`ai.d/mcp/<name>.yaml`). Secrets (`token`, `bearerToken`,
  `actorKey`) are YAML fields of password type. The injection is outside this repo
  (Helm, guess).
- **Images:**
  - `-ai-cli` and `-mcp`: `scratch`, about 15 MB, one static binary, uid 65532
    (`security-engine:Dockerfile.AICli`, `security-engine:Dockerfile.MCP`);
  - `Skills`: the engine image plus nine prebuilt skill plugins
    (`security-engine:Dockerfile.Skills:19-30`).
- **Offline.** Nothing in the code needs a cloud model:
  - any OpenAI-compatible endpoint works, and an empty token is allowed (`client.go:28-37`);
  - a `fallback` model is meant as "typically the on-prem model" (`config.go:1352`);
  - `gather_sources` has no external service dependency, but still needs internet for
    search;
  - the docs show a local vLLM (DGX Spark) serving gpt-oss-120b and Qwen
    (`security-engine:docs/soc-triage.md` §"Measured").
- **Resource needs.** Not documented for local models in this repo. The lite MCP profile
  targets 7B-14B CPU models (`security-engine:pkg/mcp/profile.go:7-9`). The `echo` model
  allows QA with no model at all (`config.go:1549`).

## 14. UX

- **Clients:**
  - OSD plugin chat panel (`dashboards-plugin:public/components/ai-chat/`);
  - a minimal built-in chat page (`security-engine:pkg/<core>/module/chat_ui.go`);
  - the `<product>-ai` TUI, a pseudonymized MCP bridge, and external-chat hand-off.
- **TUI.** Markdown and mermaid rendering, `/skill` and `@asset` completion,
  `/pseudo`, `/tokens`, collapsed step log ("7 steps · 41s · ↑17k ↓1.2k tokens"),
  approve and reject in the terminal (`security-engine:docs/ai-cli-user-guide.md`
  §"The interactive chat", `security-engine:docs/chat-cli-and-mcp-bridge.md` §"Chatting").
- **Protocol.** SSE events are listed in a manifest that a test keeps complete:
  `message, done, error, status, thinking, restore, asset, task_start, task_progress,
  task_end, approval, question, question_closed, file, reasoning, a2ui, editor_update,
  features, tool_digest, compacted, history_dropped` (`security-engine:docs/ai-chat-events.json`).
  Clients opt in by feature (`history, questions, files, reasoning, a2ui`)
  (`security-engine:pkg/chatclient/history.go:82`).
- **Review of proposed changes:**
  - approval cards bound to exact arguments;
  - editor drafts the UI chooses to apply;
  - docblock proposals confirmed in the compliance UI.
- **Uncertainty and sources:**
  - asset chips only for tool-vouched ids;
  - `forceFinalAnswer` appends a note when the answer was forced (`chat.go:1438`);
  - the triage caps self-rated confidence at 0.6 when no check backs a verdict, marks
    it `confidence_capped`, and lists `overruled` decisions
    (`security-engine:docs/soc-triage.md` §"How sure a verdict is").

  There is no general confidence display in the chat.
- **Generative UI:** A2UI only (details in part E of the summary returned with this
  report, and §"A2UI deep dive" below). No MCP Apps and no other JSON-to-UI format.

### A2UI deep dive

**Wiring.**

- The client sends `features:["a2ui"]` (`security-engine:pkg/chatclient/a2ui.go:12`).
- The server then adds `a2ui.Guidance()` to the built-in system guidance
  (`security-engine:pkg/<core>/module/chat.go:2275-2278`). It attaches the `render_ui` tool
  even to models without data tools (`security-engine:pkg/<core>/module/chat_a2ui.go:32-38`).
- It sets a per-turn sink that emits `a2ui` SSE events (`chat.go:2097-2101`).

**Spec and catalog.**

- The code claims "A2UI v1.0" (`security-engine:pkg/a2ui/catalog.go:17-18`).
- Basic catalog ID: `https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json`.
  Own catalog ID: `https://<product>/a2ui/catalogs/<product>/v1/catalog.json`
  (`catalog.go:20-25`).
- The catalog is a Go map, not a JSON file served at that URL (`catalog.go:80-195`):
  - basic components: Text (Markdown), Icon, Image, Row, Column, List, Card, Tabs,
    Divider, Button, TextField, CheckBox, ChoicePicker, Slider, DateTimeInput;
  - the platform components: Table, Chart, Stat, Badge, AssetLink.
- Each prop has a kind (`catalog.go:27-50`): literal, dynamic (`{"@path"}`/`{"@call"}`),
  enum, child id, children (ids or `{componentId,path}` template), action, rows, tabs,
  options, columns, series, and `kBinding`, which accepts `{"@path"}` only.
- Functions: `formatString`, `formatNumber`, `formatDate`, `required`, `openUrl`
  (`catalog.go:199-205`).
- Unverified: whether `{"@path"}`/`{"@call"}` matches the upstream spec's binding
  syntax (open question).

**Message envelopes.** `createSurface {surfaceId, catalogId, components, dataModel,
sendDataModel, metadata}`, `updateComponents {surfaceId, components}`,
`updateDataModel {surfaceId, path, value}` (null deletes), `deleteSurface {surfaceId}`
(`security-engine:pkg/a2ui/validate.go:21-22`, `:117-122`).

**Validation** (`validate.go`):

- **All or nothing.** Any problem means nothing is shown (`:81-83`).
- **Limits.** 20 messages, 300 components, 1000 rows per call (`:11-13`).
- **Ids.** Pattern `^[A-Za-z0-9_.:-]{1,64}$`, unique within a component list
  (`:17`, `:206-211`). Action names match `^[A-Za-z][A-Za-z0-9_.-]{0,63}$` (`:18`).
- **Messages.** Exactly one envelope per message. Unknown top-level and body keys are
  refused (`:51-64`, `:123-127`). `version` must be "1.0" and is stamped on output (`:48`, `:75`).
- **Catalog.** Only the two catalog IDs are accepted, also per component through
  `@catalogId`. A surface on the basic catalog may not use the platform components
  (`:130-139`, `:213-234`).
- **Components and props.** Unknown components and props are refused, and required props
  are enforced (`:227-261`).
- **New surfaces** need a `root` component, no dangling child references, and, if they
  contain inputs, at least one Button (`:269-282`).
- **URLs.** Image URLs must be http(s), `data:image/` or relative, never `javascript:`,
  `//host`, `file:` or `blob:` (`:263-267`, `:717-727`). `openUrl` takes http(s) only and
  is allowed only as a Button `functionCall` (`:665-669`, `:678-685`, `:730-733`).
- **Actions.** `event {name, userMessage, context}` only. Context values are dynamic
  values (`:672-709`).
- **Updates.** `updateComponents` for a surface not created in this call is checked
  against the platform catalog (`:169-172`). `updateDataModel.path` must be a JSON
  pointer (`:174-183`).

**Repairs** (deliberate, for small models):

- A Button whose `child` is its label text, or an inline component, gets a generated
  `<id>-label` Text (`validate.go:307-357`).
- `sendDataModel:true` is set automatically on new surfaces that contain inputs
  (`:290-305`).
- A ChoicePicker with options bound to the data model gets them written in. When the
  bound list is empty, it becomes a TextField (`:359-390`).

**Error handling.**

- `render_ui` returns `{"status":"invalid","problems":[…max 15…],"message":"Nothing was
  shown. Fix the problems and call render_ui again."}` so the model can self-correct
  (`security-engine:pkg/<core>/module/chat_a2ui.go:106-118`). Problem strings carry JSON-path
  locations, e.g. `messages[0].createSurface.components[3] (id btn).child`.
- If the client cannot render, the result is `{"status":"unavailable"}` (`:119-122`).
  On success, the model is told "Do not repeat its data in your answer" (`:125-126`).
- `uiMessages` accepts an array, a single message, or stringified JSON (`:130-146`).

**Three sources of surfaces:**

1. the `render_ui` tool;
2. JSON in the answer text: fenced, `<a2ui-json>`, or bare at line start. It is shown and
   removed from the text only if it validates (`chat_a2ui.go:148-209`);
3. a skill result's `a2ui` key. The surface is validated, shown, and replaced by an
   `a2ui_note` the model reads (`chat_a2ui.go:211-245`).

**Pseudonymization.** On a guarded turn, `a2ui.MapText` restores readable strings and
skips structural keys (ids, paths, enum values) so references do not break
(`security-engine:pkg/a2ui/strings.go:1-43`, `chat_a2ui.go:123`).

**Actions back.**

- The client posts `a2ui_action {name, surfaceId, sourceComponentId, timestamp,
  userMessage, context}` (`security-engine:pkg/chatclient/a2ui.go:14-25`).
- The OSD server route re-validates the shape and lengths
  (`dashboards-plugin:server/routes/ai_route.ts:186-200`).
- `a2uiActionMessage` checks the name and surfaceId and caps the context at 16 KiB. It
  builds the turn message `"<userMessage or typed text>\n\n[UI action "x" on surface
  "y" (component "z")] context: {…}"` (`chat_a2ui.go:247-288`, `chat.go:1659-1665`).

**Renderer (web).**

- **State.** `dashboards-plugin:public/components/ai-chat/a2ui/state.ts`. A new
  surface becomes a transcript card; updates patch it; delete removes it (`:75-141`).
  Once a form has been sent, it is frozen into a summary (`markSent`, `formSummary`,
  `:144-197`). `buildAction` resolves context bindings at press time and attaches the
  whole data model when `sendDataModel` is set (`:341-364`).
- **Defence in depth.** The renderer re-checks link and media URLs (`state.ts:376-390`).
  Unknown functions resolve to nothing (`:319-320`).
- **Rendering.** `a2ui_surface.tsx`:
  - unknown components render `null` (`:444-445`);
  - recursion is capped at `MAX_DEPTH = 24` against reference cycles (`:53-54`, `:159`);
  - Text uses `react-markdown` with `remark-gfm` only, and no raw-HTML plugin is loaded
    (`:2-3`, `:51`, `:271`);
  - AssetLink uses an internal link scheme (`:436-441`);
  - charts and tables use OSD/EUI controls (guess, from the imports).

**Tests.** Validator (`security-engine:pkg/a2ui/validate_test.go`), dispatch
(`security-engine:pkg/<core>/module/chat_a2ui_test.go`), plugin state and surface
(`dashboards-plugin:public/components/ai-chat/__pure_tests__/a2ui_*.test.ts*`).

## 15. Reuse potential for Testudo

**Licence.** security-engine, dashboards-plugin and (by context) plugin-sdk are
proprietary the vendor code, "All rights reserved". No code may be copied into
MPL-2.0 Testudo (Apache-2.0 since 2026-12-03). Everything below is a
pattern to reimplement from scratch.

| Pattern | Effort | What Testudo must change |
|---|---|---|
| A2UI catalog as data plus one Go validator that is all-or-nothing, path-located, limit-bounded, with repairs, and generates the model guidance from the same table | M | Use the dateo components, not EUI. The renderer is vanilla JS under strict CSP, so no Markdown-to-HTML via innerHTML; use a safe Markdown subset or text only. Pin the upstream A2UI version and check the binding syntax. Add Testudo components (ChangeSetPreview, DiffTable, NavLink to a console route). |
| `render_ui` tool returning `{status:invalid, problems}` for self-repair; also accept surfaces written into the text | S | Same. Cap the problems and repair rounds. |
| Button actions → fixed-format user message, treated as user input; the model is told never to act on unpressed buttons | S | Map the action names to change-set *proposal* intents; commit-confirm stays in the console, never in the agent. |
| Pseudonym-aware text mapping (structural keys untouched) | S | Only if Testudo pseudonymizes for cloud opt-in; otherwise use the same walker to redact `sensitive` fields. |
| Model registry with confidentiality clearance × redaction threshold; never-relaxed gate; recorded `Decision` | M | Use the `ai`/`sensitive` field annotations as the data classification. Default to local-only. Cloud only by explicit opt-in. |
| Decorator stack on one model interface (gate, retry, idle-timeout, single-system shaping, egress registry, logging) | M | No langchaingo needed; a small own OpenAI-compatible client covers Ollama, vLLM and llama.cpp. Add backoff. |
| Tool loop with three limits (per round, per turn, depth), refusal-as-result, empty-reply re-ask, forced final answer, result handles plus paging | M | Same; tune for small local models. |
| Lazy tool disclosure (`load_tools` with allow-list) | S | Important for local models with small windows. |
| Capability guidance generated from attached tools only | S | Generate from the intersection of user rights and AI exposure. |
| Editor loop (generate → validate with production validators → test → retry → UI applies) | M | This is the template for the firewall/NAC proposal path: draft a change set, run Testudo's render and dry-run (`nft -c`) plus impact preview, retry on failure, then hand over as a proposal. |
| Approval record bound to exact args, TTL, human out of band | S | Testudo's change sets already do this. Reuse the "LLM never holds anything executable" invariant. |
| Answer checks and judges (deterministic post-filters) | M | Useful for citations: drop sentences that cite unknown doc ids, like `known_event_ids`. |
| Capability probe (fixed synthetic items, deterministic grading, 0-10 tier) | S-M | Network-domain items (parse `ip route`, propose an nft rule as JSON, a tool call). Runs offline against a local model. |
| Session recorder with replay against other models | L | Must respect "secrets never in SQLite"; record only redacted payloads, or structure only. |
| Tool-definition pinning (SHA-256 per remote tool) | S | Only if Testudo ever consumes external MCP servers. |

**Do not adopt:**

- the retry loop with no backoff;
- the client-held full history: Testudo's server-side sessions are simpler under
  commit-confirm (guess);
- payloads recorded by default;
- the very long prose system prompt;
- the 200-tool surface.

## Strengths, weaknesses, surprises

**Strengths**

- Every guard is in code, not in the prompt. Examples: verification in the editor, the
  A2UI validator, answer checks, the approval binding.
- Measured engineering. Comments quote slip rates and token counts, e.g. "76 tools ≈
  25,900 tokens", "2 of 5 runs", "98,305 vs 98,304".
- Small-model realism: Qwen template quirks, gpt-oss output stuck in the reasoning
  channel, streaming tool-call delta bugs, Responses-vs-Chat latency.
- The A2UI design is clean: one table drives validation, model guidance and tests.

**Weaknesses**

- Huge surface: `chat.go` alone is 2,668 lines and the chat package has about 29k lines
  across `chat*.go`. Much complexity comes from pseudonymization round trips.
- No RAG or document Q&A with citations.
- No offline eval set for chat answers.
- Retries without backoff.
- Secrets are inline YAML fields.

**Surprises**

- The A2UI catalog ID is a URL that is not served. The catalog lives only in Go.
- The answer text is scanned for A2UI JSON because "some models never call the tool".
- The judge uses the *same* model to check its own answer.
- External chat can export a task unpseudonymized after a confirmation per task
  (`config.go` `allowRaw`).

## Relevance to Testudo's goals

| Goal | What transfers | Gaps |
|---|---|---|
| Navigate the console | A2UI AssetLink and action pattern; `@asset` focus; capability guidance from attached tools | No "navigate to route" component; Testudo needs a NavLink and console-route catalog entries |
| Firewall/NAC proposals | Editor validate-and-retry loop; approval binding; docblock "Proposal only, person confirms"; flow-gate taint rule | Nothing renders a change-set diff; Testudo's impact preview plus commit-confirm is stronger; add a ChangeSetPreview component |
| Docs Q&A with citations | Grounding rule; tool-vouched tag linking; `known_*` id post-check | No RAG, no doc index, no citation format; Testudo must build this on the OKF bundle and its eval set |
| Troubleshooting (read-only) | Tool-loop limits, result handles, lite profile for small models, probe tiers, "stored data first, live only when needed" rule | Domain differs (SOC vs network ops); tool set to be designed |
| A2UI | Full prior art: catalog kinds, validator rules, repairs, actions, renderer state model, depth cap, URL allow-lists | Must be reimplemented in vanilla JS under strict CSP with dateo; verify the upstream spec version |
