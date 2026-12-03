---
type: Reference
title: "molekai: AI integration"
description: "How molekai integrates AI: agent loop, server-built A2UI surfaces and tools."
status: draft
tags: [ai, research]
timestamp: "2026-12-03T14:15:21Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# molekai: AI integration

Snapshot 2026-11-26. Read-only analysis. molekai is a folder of 12 Git
repositories; the AI-relevant ones and their commits:

| Repo | Commit | Date | Note |
|---|---|---|---|
| molekai-web | `18632d0` | 2026-11-26 | working tree: untracked agent tooling folders and `skills-lock.json` only |
| molekai-go | `9e34bd5` (local `main`) | 2026-11-21 | molekai-web builds against molekai-go `origin/dev` `b3af805` (2026-11-26) through `go.work` (`molekai-web:ci/repos.txt`); `authz.Principal.Ceiling` exists only on `dev` |
| molekai-py | `87a8ec9` | 2026-11-21 | |
| documentation | `d81f5df` | 2026-11-25 | specs and plans |

The other eight (alloy-plugins, molekai-alloy, chembl-export,
drugcentral-export, hcop-export, smile-ingest, ci-image, molekai-stack)
contain no AI code: a grep for openai/llm/a2ui/ollama/litellm/
langchain/embedding/mcp hits only DOIs such as `10.1074/mcp.…` in UniProt
fixtures (e.g. `molekai-alloy:e2e/sources/uniprotkb-function/fixtures/uniprot_sprot_human.xml:10361`).

`repo:path:line` references below use the directory name as the repo.
"Code" means what the source does; "docs claim" means a README, spec or
comment says so and the code was not checked further.

## Summary

molekai is a biomedical knowledge graph (genes, proteins, chemicals,
diseases) with a Go web app (`molekai-web`) that embeds a React SPA and
enforces a fine-grained policy model. AI is an **add-on, off by default**:
an MCP server for external agents (`/mcp`) and an in-app chat
(`chat.enabled: false`). The headline is how strictly both run **as the
user**: the chat opens an in-process MCP session to molekai's own MCP
server stamped with the caller's principal, so tools/list, every tool's
scoping, field denies, rate limits, budgets and audit are exactly those of
an external agent; there is no unstamped path. Data scope is narrowed
further per model (internal vs external, may-train) by a licence "ceiling"
on the principal. Model access is any OpenAI-compatible endpoint via
`openai-go`, with a per-user daily token quota and a scripted fake model
for CI. The chat renders **A2UI v1.0** surfaces that the **server builds
from tool results**; the model only names a surface kind, a title and
already-verified ids, never components. No RAG, no write tools, no memory;
the planned skill plugins exist as a gRPC contract with Go and Python SDKs
but are not wired into the chat yet.

## 1. Purpose and users

- molekai-web: "one Go binary serving a JSON API and an embedded React SPA
  over the unified molekai index, gated by a fine-grained policy model"
  (`molekai-web:README.md:1-5`). Users are researchers, curators, admins
  (built-in roles `molekai-web:config/bootstrap/roles.yaml`).
- AI surfaces:
  - **MCP endpoint** for agents such as coding agents, desktop chat clients,
    hosted connectors, scripts (`documentation:specs/2026-11-17-molekai-mcp-design.md:7-14`).
  - **AI chat** in the web UI: natural-language questions answered by an
    LLM that calls molekai's MCP tools as the user
    (`documentation:specs/2026-11-17-molekai-chat-design.md:8-16`).
  - **A2UI surfaces** in the chat: pickers, comparisons, evidence, graph
    views, diagnosis ranking (`molekai-web:README.md:681-768`).
- Where AI sits: add-on. `chat.enabled: false`, `chat.ui: false` by
  default (`molekai-web:config/molekai-web.yaml:58-76`); actions
  `mcp:use`, `chat:use`, `chat:external` gate it
  (`molekai-go:pkg/authz/catalog.go:34-36`). The rest of the product works
  without it.

## 2. Stack

| Part | What | Ref |
|---|---|---|
| Backend | Go 1.27, single binary, SPA embedded via `embed.go` | `molekai-web:go.mod:1-3`, `molekai-web:README.md:12-31` |
| LLM client | `github.com/openai/openai-go/v3` v3.100.0 (Apache-2.0), Chat Completions | `molekai-web:go.mod`, `molekai-web:internal/llm/client.go:11-13` |
| MCP | `github.com/modelcontextprotocol/go-sdk` v1.8.0, Streamable HTTP + in-memory transports | `molekai-web:README.md:328-337` |
| Schema validation | `github.com/google/jsonschema-go` v0.4.3 | `molekai-web:internal/chat/a2ui/a2ui.go:19` |
| Store | OpenSearch (conversations, usage, audit, data) | `molekai-web:README.md:608-650` |
| Frontend | Vite 8 + React 19.3 + TypeScript, markdown-it 15, dateo Design System in `web/src/ds` | `molekai-web:web/package.json` |
| Plugins | hashicorp go-plugin over gRPC (skills), Python SDK | `molekai-go:pkg/plugins/proto/skill.proto`, `molekai-py:src/molekai_sdk/skill.py` |
| CI | GitLab CI: go vet/test, web lint/typecheck/vitest/build/licences, smoke with `mcpcheck` | `molekai-web:.gitlab-ci.yml:1-20,161-175` |

Deployment: one container (`molekai-web:Dockerfile`), Kubernetes manifests
in `molekai-web:deploy/` (not analysed in depth).

**Licence.** molekai-web, molekai-go, molekai-py and documentation have no
licence file; `web/package.json` says `"private": true, "license":
"UNLICENSED"`; `molekai-py:pyproject.toml` has no licence field. Treat all
as proprietary, internal (vendor/dateo). `molekai-web:LICENSE-NOTICE.md`
covers only third-party dependencies (allow-list MIT/BSD/Apache-2.0/ISC/0BSD,
OFL for fonts). Nothing may be copied into Testudo (MPL-2.0; Apache-2.0 since
2026-12-03); everything below is a pattern to reimplement.

## 3. Model access

- **Providers**: any OpenAI-compatible endpoint; the docs name LiteLLM as
  the usual gateway (keys, routing, spend live there), vLLM for local
  models, Qwen, Mistral and hosted commercial models behind LiteLLM
  (`molekai-web:README.md:556-583`,
  `documentation:specs/2026-11-17-molekai-chat-design.md:18-23`). The
  probe used `scaleway-qwen3.5-397b`
  (`documentation:specs/2026-11-22-molekai-chat-a2ui-design.md:84-86`).
  No Ollama-specific code; an Ollama `/v1` endpoint would fit the same
  client (guess; untested whether it streams `include_usage`).
- **Abstraction**: `config.ChatModel` → `llm.Model{Name, BaseURL, APIKey,
  Model, Default, External, MayTrain, ContextWindow, MaxOutputTokens,
  Temperature, RequestTimeout}`; an immutable `Registry` with exactly one
  default (`molekai-web:internal/llm/models.go:26-92`). One `Client`
  serves all models (`client.go:104-115`). Switching = config change.
- **Per-user model choice**: `Registry.Allowed(engine, principal)` returns
  nothing without `chat:use`, and external models only with
  `chat:external`; the model picker (`GET /api/v1/chat/models`) and the
  turn use the same function (`models.go:109-125`, `Resolve` `:130-152`).
- **Streaming**: `Client.Stream` yields text deltas, then complete tool
  calls (assembled by `openai.ChatCompletionAccumulator`), then one Done
  event with usage from `stream_options.include_usage`
  (`client.go:163-299`). Missing `finish_reason` = truncated stream error
  (`client.go:282-284`).
- **Retries/timeouts**: 2 retries on 429/5xx/broken stream, back-off 1 s
  doubling, `Retry-After` honoured up to 30 s, **only before the first
  token** (`client.go:16-29,177-201`); idle timeout 90 s that runs only
  while waiting for the endpoint (`client.go:234-273`); per-model
  `request_timeout` per attempt; 10 min per turn
  (`molekai-web:internal/chat/turn.go:30-43`). `openai-go`'s own retries
  off, `OPENAI_*` env vars ignored (`client.go:205-220`). `max_tokens`
  instead of `max_completion_tokens` for vLLM/LiteLLM compatibility
  (`client.go:339-343`).
- **Errors** classified: `quota`, `rate_limited`, `upstream`, `timeout`,
  `cancelled`; messages never carry the key or conversation text
  (`molekai-web:internal/llm/errors.go:16-54`).
- **Rate limits**: concurrency 2 turns per user and 16 per server with a
  30 s acquire timeout (`molekai-web:README.md:576-583`,
  `turn.go:30-43`). **Fallbacks**: none between models; a conversation
  whose model is no longer configured falls back to the default
  (`turn.go:388-391`).

## 4. Agent loop

Code: `molekai-web:internal/chat/loop.go:153-191` (`turn.run`), setup in
`turn.go:370-500`.

1. Resolve model (as caller) → quota check (`turn.go:404`) → concurrency
   slot → bind licence ceiling to the principal (`turn.go:441`) → open
   in-process MCP connection as that principal (`turn.go:446`).
2. Tools offered: the caller's `tools/list` + `result_read` + (with
   `chat.ui`) `render_ui` restricted to kinds whose tools the caller has +
   ToolProvider tools (`turn.go:462-485`).
3. Prompt: one system message + history (stored turns with tool-name notes
   and surface descriptions) + the user message prefixed by page/screen
   context (`prompt.go:52-118`).
4. Round: stream the model; deltas go to the browser as SSE `delta`.
5. Execute calls: at most 8 per round, 24 per turn, 4 in parallel; excess
   calls get an error result, not silence (`loop.go:251-295`). Errors are
   `{"error": …}` results the model can correct from (`mcpconn.go:93-136`).
   Results > 16 KiB go behind a `result_handle` with a 2 KiB preview
   (`results.go:15-20,132-141`); > 1 MiB refused "narrow the query"
   (`loop.go:322-331`).
6. Repeat until no tool calls or `max_rounds` 6 / call limit; then **one
   forced final call without tools** with a nudge "Answer now … say what
   remains open" (`loop.go:157-168`, `prompt.go:130-131`).
7. A shown picker or diagnosis surface is a question to the user: the next
   call is the last and has no tools (`loop.go:158-168`, `ui.go:241-250`).
8. Context management before every call: estimate bytes/4; ≥ 50 % of the
   window → older tool results become stubs; ≥ 75 % → one LLM summary of all
   but the last 4 entries (stored as a `compacted` turn); still ≥ 75 % →
   `context_full` error (`compact.go:13-30,73`).
9. Persist the turn (user message, digests, answer, links, surfaces, usage)
   in one optimistic write; audit; metrics (`turn.go:512-569`).

Planning: none explicit (no planner, no scratchpad). Stopping: no tool
calls, limits, stop button (`POST …/stop`), turn timeout. **Human
approval**: there are no write tools, so none is needed for data; the
only user-confirmed actions are browser-side (Save to collection asks
which collection first, `README.md:739-746`).

## 5. Tools, plugins, skills

**MCP tools (built).** 22 tools registered with the actions a caller must
hold (`molekai-web:internal/mcp/read_tools.go:811-820`,
`graph_tools.go:29-43`, `diagnosis_tools.go:113-135`):

| Group | Tools | Actions |
|---|---|---|
| read | search_nodes, get_node, resolve_ids, get_edges, get_structure, search_substructure, list_sources, get_statistics | nodes:search / nodes:read / edges:read / structures:read / sources:read+provenance:read |
| multi-hop (bounded) | neighbourhood, find_paths, hierarchy, explain_path, subgraph | edges:read + nodes:read |
| graph engine | search_paths, expand_graph, shared_annotations, group_nodes, cluster_graph, evidence_trail | edges:read + nodes:read |
| diagnosis (research only) | diagnosis_start, diagnosis_answer, diagnosis_state | edges:read + nodes:read; sessions are the caller's own |

Plus the resource template `molekai://node/{id}`
(`molekai-web:internal/mcp/resources.go:17-38`).

- **Format**: Go generics `addTool[In, Out]`; input schema derived from
  the Go input type (`jsonschema.For[In]`) with per-field caps
  (`maxLen`, `intRange`), annotations `readOnlyHint`, `idempotentHint`,
  `openWorldHint=false` (`tools.go:145-187`, `read_tools.go:825-831`).
- **Discovery**: `tools/list` filtered per caller; a tool the caller lacks
  answers exactly like a non-existent one (`unknown tool`, -32602)
  (`tools.go:61-75,222-240`).
- **Result**: two text contents (one-line summary, then JSON) plus
  `structuredContent` (`tools.go:189-220`). Every output embeds
  `truncated`/`truncated_reason` (size, budget, timeout, max_nodes,
  max_paths, fanout); `fit` halves lists until the result fits
  `max_result_bytes` (256 KiB default) (`tools.go:189-220`,
  `limits.go:18-43`, `config/config.go:191-198`).
- **Chat-side tools**: `result_read` (handles, paged by byte offset,
  `results.go:31-48`) and `render_ui` (section 14).
- **Argument validation**: the SDK validates against the input schema;
  chat side rejects non-object JSON (`mcpconn.go:101-106`); `render_ui` is
  schema-validated (`a2ui.go:174-194`).

**Skill plugins (contract built, host not built).**
- gRPC contract `Skill{Describe, Invoke(stream RunUpdate)}` and host
  callbacks `HostCallbacks{CallTool, LLMComplete, Progress}`
  (`molekai-go:pkg/plugins/proto/skill.proto`). `SkillSpec` = name (also
  the slash command), label, description, `input_schema` (JSON Schema),
  `applies_to`, declared `tools`, required `actions`, preferred `model`,
  `max_concurrent`, `version`, `sdk_version`.
- Security model: a per-run random **grant**; every callback carries
  run_id + grant; PERMISSION_DENIED after the run or for undeclared tools;
  "skill plugins hold no credentials" (`skill.proto` header,
  `molekai-go:pkg/plugins/skill_host.go:23-31`).
- Limits enforced on both sides: schema 64 KiB, args 64 KiB, context_json
  200 KiB, instruction 16 KiB, 8 files ≤ 5 MiB / 20 MiB total, tool result
  1 MiB (`molekai-go:pkg/plugins/skill.go:39-55,117-200`).
- Separate go-plugin cookie value `skill` so a stage binary cannot run as a
  skill (`skill.go:22-37`). Tests: round trip, progress then result,
  forged grant, after-run refusal, oversize, concurrency, cancel, host death
  (`molekai-go:pkg/plugins/skill_test.go:116-390`,
  `skill_internal_test.go:108-196`).
- Python SDK with the identical proto (`diff` shows no difference) and
  matching tests (`molekai-py:proto/skill.proto`,
  `molekai-py:src/molekai_sdk/skill.py:1-30,193-260`,
  `molekai-py:tests/test_skill.py`).
- **Not built**: molekai-web's skills host (`internal/skills`, `run_skill`,
  slash commands, admin enable/roles) and the `molekai-skills` repo. Only
  the hook exists: `chat.ToolProvider` and `Deps.Providers`
  (`molekai-web:internal/chat/loop.go:29-58`, `turn.go:62-63`);
  nothing in the binary passes a provider. Plan Tasks 5 and 7
  (`documentation:plans/2026-11-17-molekai-chat-plan.md:86-112`).

`molekai-web:skills-lock.json` (untracked) pins two coding-agent skills
(`shadcn`, `migrate-radix-to-base` from shadcn-ui/ui): developer tooling,
not product AI.

## 6. MCP

- **Server** at `/mcp`, Streamable HTTP only (POST JSON-RPC, GET stream,
  DELETE ends the session); no SSE or stdio (`molekai-web:README.md:328-337`,
  `documentation:specs/2026-11-17-molekai-mcp-design.md:16-36`).
- **Auth**: route gate `mcp:use` (403 / 401 before MCP); OAuth 2.1
  resource server against the OIDC provider (RFC 9728 metadata, `aud` per
  route group per RFC 8707, local JWKS verification, tokens never passed
  on) **or** personal access tokens `mkp_…` (`README.md:462-552`).
- **Sessions** in memory, bound to the principal that created them;
  another principal's session id → 404; idle 30 min
  (`molekai-web:internal/mcp/server.go:22-24`, `session.go:44-111`).
- **Per call**: per-principal rate limit (10/s, burst 20), 2 concurrent
  multi-hop calls, OpenSearch request budget (32), 10 s timeout, 256 KiB
  result cap; on budget/timeout/size the call returns what it has with
  `truncated` (`server.go:17-20`, `config/config.go:191-205`).
- **Server instructions** sent at initialize name the tools, the CURIE
  format and say results are untrusted third-party data
  (`server.go:51-57`).
- **Client**: only the chat's in-process client (`mcp.Server.Connect`,
  `sdk.NewInMemoryTransports`); every message read by the server side is
  stamped with the caller (`stampedConn.Read` overwrites `req.Extra`), so
  a client cannot spoof identity (`molekai-web:internal/mcp/inprocess.go:27-85`).
  No connection to third-party MCP servers.
- Not in scope: MCP prompts, sampling, server-initiated requests, A2UI
  over MCP (`mcp-design.md:29-36`, `a2ui-design.md:47`).
- **CI smoke** `internal/e2e/cmd/mcpcheck`: OAuth metadata, PAT creation,
  exact tool list of the reader role, several tool results, token revoke
  (`molekai-web:internal/e2e/cmd/mcpcheck/main.go:1-25`).

## 7. Knowledge and context

- **No RAG, no embeddings, no vector store** (grep for embedding/knn/rag
  in `internal/` and `web/src` finds nothing AI-related). Knowledge is the
  structured graph in OpenSearch, reached only through MCP tools
  (lexical/ranked search, graph traversal).
- **Grounding rule**: "State facts only from tool results of this
  conversation … never fill gaps from memory"
  (`molekai-web:internal/chat/prompt.go:14-25`).
- **Citation = verified links**: the model writes `<node id="CURIE">` and
  `<structure smiles="…"/>`; the server collects ids/SMILES from tool
  results (`links.go:12-130`) and returns the verified subset with the
  turn; the UI links only those, everything else stays plain text
  (`molekai-web:web/src/chat/ChatMarkdown.tsx:24-40`). Test
  `TestLinkVerification` (`turn_test.go:178`).
- **Source attribution**: with the licence gate on, each answer stores the
  data sources that contributed (`asst.Sources = lic.Contributing()`,
  `turn.go:524-526`).
- **Page/screen context**: the node in view, or on a graph view a
  sanitised summary (counts, facets, filters, highlight, selection); capped
  at 16 KiB, unknown keys refused, ids re-resolved as the caller; the
  prompt labels it as a description of the user's screen
  (`molekai-web:internal/chat/context.go:16-23,66-71,142-264`).
- **Stale knowledge**: data freshness is the index's job; nodes carry
  `record_status` (obsolete/withdrawn/merged) and the prompt tells the model
  to say so and name the replacement (`prompt.go:19`). Conversations
  rebuild surfaces on load as the caller now, so revoked access drops
  nodes (`ui.go:649-690`).

## 8. Prompts

- System prompt: one Go constant (`molekai-web:internal/chat/prompt.go:14-25`);
  `render_ui` section `uiPrompt` (`ui.go:61-74`); tool-result notices
  for surfaces (`ui.go:76-82`); compaction prompt (`compact.go:73`); final
  nudge (`prompt.go:131`); MCP server instructions (`mcp/server.go:53-57`);
  tool descriptions in Go (`read_tools.go:825-831`, `diagnosis_tools.go:107-110`).
- Templating: string concatenation of sections; one system message only
  (deliberately, versus security-engine's `SystemShaped` hack,
  `chat-design.md:38-40`).
- Versioning: none beyond Git.
- Testing: the **probe** tests (`internal/chat/probe_test.go:27,286`) run
  the real prompt against a real model with stub tools, budget 20 / 10
  calls, report outcomes (expected surface, validity, verified ids, extra
  ids) as JSON; they log rather than fail and are skipped unless
  `MOLEKAI_A2UI_PROBE_URL/_KEY/_MODEL` are set. Results recorded in the
  spec (`a2ui-design.md:74-124`): over-inclusion fell from 3 extra ids to 1
  after prompt tuning.

## 9. Memory and state

- **History**: server-side, one OpenSearch document per conversation
  (`<prefix>-chat-v1`), owner-only; another user's conversation is 404 for
  admins too, no admin read path (decision C5)
  (`molekai-web:internal/chat/store/store.go:5-7,165-180`,
  `chat-design.md:340-342`).
- Stored per turn: role, content, model, tool **digests** (name, args
  summary ≤ 512 chars, bytes, error, truncated, duration), usage, verified
  ids, links, A2UI surface specs (kind/title/ids only); **never tool
  result bodies** (`README.md:608-625`).
- Limits: 500 turns, 8 MiB per conversation, 128 KiB per turn
  (`store/conversation.go:30-48`). Optimistic writes with `if_seq_no`.
- Retention: hourly sweep, default 90 days since last update
  (`store/retention.go`, `README.md:644-650`). Export as Markdown.
- Result handles: in memory, per owner+conversation, 1 h TTL, ≤ 64 per
  conversation (`results.go:15-30`).
- **Long-term memory**: none, explicitly (`chat-design.md:47`).
- Tenancy: per user (subject); no tenant concept beyond the policy model.

## 10. Safety and permissions

- **Whose rights**: the caller's, always. The chat opens the MCP session
  with the caller's principal; a principal-less or anonymous caller is
  refused before the connector is asked (`mcpconn.go:32-44`,
  `inprocess.go:15-37`); test `TestNoPrincipalNoTools`
  (`turn_test.go:328`).
- **Policy model** (`molekai-go:pkg/authz/doc.go:1-40`): fixed action
  catalog `resource:verb`; subject → bindings → roles → policies →
  statements; allow/deny within scopes of families, categories, sources;
  default deny, deny wins; **field denies** remove attribute paths from
  responses. Example: a legal-hold deny on `attributes.sentence` removes
  every copy from API, UI, MCP and chat (`molekai-web:README.md:186-212`).
- **Tool results filtered by policy**: every read goes through
  `internal/search` with the caller's `search.Access`; hidden nodes are
  "not found", denied fields and sources absent; the MCP layer never adds
  its own filters (`molekai-web:internal/mcp/server.go:8-15`,
  `internal/search/access.go`).
- **AI exposure intersected with rights** (closest to Testudo's rule):
  the licence gate binds each turn to purposes `ai_internal` or
  `ai_external` (+ `training` when the model `may_train`) and puts an
  `authz.Ceiling` of permitted sources on the principal; every scope is
  then bounded by it (`molekai-web:internal/licensing/licensing.go:1-14`,
  `request.go:126-208`, `molekai-go@origin/dev:pkg/authz/model.go:88-90`).
  Modes off / monitor / enforce.
- **External models**: `external: true` models require `chat:external`,
  not granted to the built-in reader (C4) (`models.go:17-24`,
  `config/bootstrap/policies.yaml:7-11`).
- **Allow-lists**: tools by action; `render_ui` kinds by the tools they
  read with (`ui.go:84-93`); skills (planned) by declared tools.
- **Confirmation before change**: no write tools exist. Browser actions:
  Save to collection always asks which collection first (decision 5);
  graph view state is applied by the user as one undo step
  (`a2ui-design.md:38-39`, `README.md:739-760`).
- **Sandboxing**: skill plugins as separate processes with grants
  (contract only). Tool calls are bounded (rate, budget, timeout, size).
- **Prompt injection**: system prompt and MCP instructions say tool data is
  untrusted (`prompt.go:24`, `mcp/server.go:57`); screen context sanitised
  and resolved as the caller (`context.go:142-230`); A2UI action
  envelopes are selectors among server-stored options, the next message is
  written by the server, `userMessage`/`metadata` ignored
  (`a2ui/action.go:20-105`, `ui.go:530-604`); model-provided titles are
  plain text (`a2ui.go:290-301`). No delimiting/spotlighting of tool
  results beyond that.
- **Redaction**: none; decision "no pseudonymization (molekai data is
  public reference data)" (`chat-design.md:48`). API keys only as `${VAR}`
  references, enforced by config parsing
  (`molekai-web:internal/config/config.go:225-230,752-763`).
- **Audit**: `chat.turn` records metadata only (result, model, rounds,
  tool names, tokens, duration), `chat.quota` refusals
  (`turn.go:566-569,606-611`); every tool call `mcp.call` with result,
  argument summary (≤ 2000 chars), bytes, truncation, OpenSearch requests
  (`molekai-web:internal/mcp/audit.go:15-110`). Note: chat-driven tool
  calls run through MCP, so their **argument summaries** (e.g. search
  strings) are in the audit log, although the chat README says "No
  conversation text reaches logs, metrics or audit records"
  (`README.md:648-650`). Test `TestAuditHasNoText` covers the turn record
  (`turn_test.go:380`).
- **Leak tests** (the strongest safety asset): `TestChatScopeLeaks`
  (genes-only user; the fake model asks for chemicals, hidden genes,
  aliases, a missing tool, paths through chemicals; nothing sent to the
  model, streamed or stored names a hidden node/source/field)
  (`molekai-web:internal/chat/leaks_test.go:1-30`), `TestRenderUIScopeLeaks`
  (`ui_test.go:499`), `TestMCPScopeLeaks`, `TestGraphScopeLeaks`
  (`mcp/scope_leaks_test.go:201,340`), REST/MCP parity tests
  (`mcp/rest_parity_test.go`).

## 11. Evaluation and quality

- **Scripted fake model** `internal/llm/llmtest`: an `httptest`
  OpenAI-compatible server; scripts of turns (text pieces, parallel tool
  calls with arguments split across interleaved deltas, finish reasons,
  usage chunk only when requested, HTTP errors with Retry-After, in-stream
  errors, stalls, cuts); records requests for assertions; fails the test on
  an unscripted request (`molekai-web:internal/llm/llmtest/fake.go:1-280`).
  No real model in CI (`README.md:604-606`).
- Go end-to-end tests drive the full loop over the real in-process MCP
  server with fixtures (`internal/chat/e2e_test.go:22`), plus loop, limits,
  compaction, stop, quota, concurrency, owner-only tests
  (`loop_test.go`, `turn_test.go`).
- A2UI: catalog shape, build, envelope validation, action parsing, Go/TS
  type contract (`a2ui/a2ui_test.go:20,159,249,331,375`); Vitest for every
  surface and action (`web/src/chat/a2ui/*.test.tsx`).
- TS ↔ Go contract tests (`internal/tscontract`, `chat/contract_test.go`).
- Real-model **probe** (report-only, see 8). No eval dataset, no scoring,
  no answer-quality regression set, no citation-accuracy metric.
- Not built: Playwright chat smoke (the fake exists only inside Go tests)
  (`README.md:762-768`).

## 12. Observability and cost

- Metrics: `molekai_web_chat_turns_total{model,result}`,
  `…_chat_tokens_total{model,kind}`, `…_chat_turn_duration_seconds`,
  `…_chat_tool_calls_total{tool}` (`internal/chat/metrics.go`);
  `molekai_web_mcp_calls_total`, `…_call_duration_seconds`,
  `…_opensearch_requests`, `…_sessions` (`internal/mcp/metrics.go`);
  retention metrics (`README.md:644-650`).
- Logging: JSON slog; retries logged without content (`client.go:132-134`);
  no prompt/response logging at all.
- Tracing: none (no OpenTelemetry).
- **Token quota**: per user and UTC day, one OpenSearch document
  `<subject>:<YYYY-MM-DD>` in `<prefix>-chat-usage-v1`, atomic scripted
  upsert; `Check` before the turn (refusal = `quota_exceeded` with
  `Retry-After` to midnight UTC, audited), `Add` after every model call
  including compaction and provider calls; concurrent turns may overshoot
  by at most `turns_per_user` turns; 0 = unlimited but still recorded
  (`molekai-web:internal/llm/quota.go:17-170`, `turn.go:404-418`). UI quota
  indicator via `GET /api/v1/chat/usage`.
- Cost in money: left to LiteLLM (`chat-design.md:92-95`).

## 13. Configuration and deployment

- `chat:` block: `enabled`, `models[]` (name, base_url, api_key, model,
  default, external, may_train, context_window, max_output_tokens,
  temperature, request_timeout), `quota`, `limits` (max_rounds 6,
  max_calls_per_round 8, max_calls_per_turn 24, parallel_calls 4,
  inline_result_bytes 16384, max_result_bytes 1 MiB, result_ttl 1h,
  max_concurrent_turns 16, turns_per_user 2), `retention`, `ui`
  (`molekai-web:README.md:562-586`, `config/molekai-web.yaml:58-76`).
- Secrets: `api_key` must be a `${VAR}` reference or absent; an unset
  `${VAR}` is a config error (`config/config.go:225-230,752-763`). The LLM
  endpoint needs one key via an environment variable (e.g.
  `MOLEKAI_LLM_API_KEY`); MCP OAuth needs the OIDC client secret via
  `${MOLEKAI_OIDC_CLIENT_SECRET}` (`config/molekai-web.yaml:27`).
- Offline/air-gapped: possible in principle (internal vLLM, `external:
  false`, no key); nothing calls home; `OPENAI_*` ignored. No packaged
  local model, no resource sizing.
- `mcp:` block: path, resource, session_idle, limits, traversal
  (`config/molekai-web.yaml:50-56`).

## 14. UX and generative UI

**Chat UI** (`molekai-web:web/src/chat/*`, `README.md:654-680`):
- `/chat` page with conversation list (search, rename, delete, quota) and
  a docked panel from the header on every page; on an entity page the node
  in view becomes removable context; on a graph view the screen context is
  sent.
- SSE over `fetch` POST (`stream.ts:1-9`): events `turn`, `delta`,
  `tool_call`, `tool_result`, `usage`, `a2ui`, `error`, `done`.
- Markdown without raw HTML (markdown-it `html:false`, rendered as React
  elements, no innerHTML); links only http(s)/mailto; images not loaded;
  Mermaid shown as code (licence) (`ChatMarkdown.tsx:1-24`).
- Tool steps described **in words** ("Searched for entities"), collapsible
  with durations and bytes; Details line with model and tokens
  (`toolWords.ts`, `ToolSteps.tsx`).
- Copy, regenerate last, edit-and-resend last, stop, model picker
  ("(external)" marked, `Composer.tsx:25`), Markdown export.
- Not built: slash commands, skill parameter forms, skill progress, admin
  pages for skills and usage (planned, `chat-design.md:280-292`).
- **Uncertainty**: the model is told to say when results are `truncated`
  and what remains open; the UI shows `truncated` on tool steps. The
  diagnosis surface is labelled "research only" with a computed label;
  prompt forbids words like "strong", scores, percentages for evidence
  trails (`ui.go:69-72`). No confidence display.
- **Design system**: molekai proposes core dateo DS cards for assistants:
  ConversationThread, Message, Bubble, Marker, Trace, MessageScroller
  (CR-19, "Testudo impact: none until Testudo has an assistant")
  (`molekai-web:design-system-additions/CHANGE-REQUESTS.md:181-189`,
  `components/ConversationThread/README.md`, `components/Trace/README.md`),
  plus DiagnosisCard, EvidenceBadge, CompareTable, DiffView cards.

**A2UI** (`molekai-web:internal/chat/a2ui/*`, `web/src/chat/a2ui/*`,
`documentation:specs/2026-11-22-molekai-chat-a2ui-design.md`):

*Spec version.* A2UI **v1.0** subset, `Version = "1.0"`
(`a2ui.go:1-27`). The spec note says v1.0 was "Current" (created
2025-11-20, updated 2026-06-08), not called final, v0.9.1 previous
(docs claim, `a2ui-design.md:126-131`). Messages used: `createSurface`
(with inline `dataModel`), `updateComponents`; types for
`updateDataModel` and `deleteSurface` exist and the renderer handles them,
but the server never emits them (grep). No `callRendererFunction`,
`agentFunctionResponse`, no `theme`.

*Generation: tool-based, server-built.* The model calls `render_ui
{surface, title, nodes, predicate?, route?, state?, options?}`; it never
writes components (decision 3, `a2ui-design.md:197-231`). Kinds:
`node_picker` 2–8, `compare` 2–4, `evidence` 1–2, `structure` 1,
`graph_view` 1–2, `path_list` 2, `group_summary` 2–8, `evidence_trail` 2,
`diagnosis` 0 (`render_ui.schema.json`, `surfaces.go:28-70`). The
schema's surface enum is cut to the kinds the caller's tools allow
(`a2ui.go:153-167`).

*Catalog shape* (`catalog.json`, id `urn:molekai:a2ui:catalog:v1`, not
published or fetched): JSON Schema 2020-12 document with `catalogId`,
`protocolVersion: "1.0"`, `title`, `description`, `instructions`,
`components`, `functions`, `$defs`.
- Components (12): basic-catalog subsets `Column` (children),
  `Text` (plain text, variant body/caption), `Button` (child + action);
  molekai's `NodeCard`, `CompareTable`, `EvidenceTable`, `StructureCard`,
  `GraphViewCard`, `DiagnosisCard`, `PathList`, `EvidenceTrail`,
  `GroupTable`. Each: `additionalProperties: false`, `component` const,
  required props.
- Functions (3): `openNode`, `openInGraph`, `saveToCollection`, each
  `allowedCallers: "rendererOnly"`, `requiresUserActivation: true`,
  `returnType: "void"`, `@call` const + strict `args`.
- `$defs`: `anyComponent`/`anyFunction` (oneOf + discriminator),
  `ComponentId` (`^[A-Za-z_][A-Za-z0-9_]{0,63}$`), `DataBinding`
  (`{"@path"}` ≤ 200), `DynamicString` (string ≤ 2000 or binding),
  `ChildList` (≤ 50 ids or template `{path, componentId}`), `GraphView`
  (v1 / v2 with route enum and state), `Action` (event `choose`|`answer`
  with `context {value?, nodeId?}`, or `functionCall` with the three
  names), `Actions` (≤ 4), `AnswerActions` (≤ 8).

*Go-side validation before sending* (layers, in order):
1. `render_ui` args against `render_ui.schema.json`
   (`additionalProperties:false`, title 1–200, ≤ 8 unique ids, predicate
   pattern, route enum) plus "nodes [] only for diagnosis"
   (`a2ui.go:172-194`).
2. Kind-specific options (`graphsurfaces.go:62-125`), kind availability,
   node bounds, predicate/route/state only for their kinds
   (`ui.go:115-134`).
3. `graph_view` state against the browser's own JSON Schema embedded from
   `web/src/graph/graphViewState.schema.json`, then chat rules: every id
   verified, ≤ 50 ids, ≤ 20 values per filter as plain words, no `styles`,
   no `overlay` (`viewstate.go:17-22,150-235`, `README.md:748-760`).
4. Per-answer caps: ≤ 3 surfaces, ≤ 1 picker (`ui.go:141-152`).
5. Ids not in the conversation's verified set are rejected and reported
   back; evidence, graph_view and path_list are never shown with a subset
   of the asked ids (`ui.go:166-187`).
6. Every kept id is read with the caller's tools over the turn's MCP
   connection (`callerReader`, `ui.go:258-440`); unreadable ids dropped;
   too few → not shown (`surfaces.go:192-210`).
7. Strings from data or model pass `plain()`: control characters to
   spaces, valid UTF-8, length caps (`a2ui.go:290-301`).
8. `ValidateMessage` on every envelope: version, exactly one message key,
   `catalogId`, each component against its catalog schema, every
   `functionCall` against its function schema (`a2ui.go:196-281`), called
   from `Build` (`surfaces.go:184-188`). "It guards against the server's
   own mistakes."

*Invalid messages.* Model mistakes → a tool **error result** the model can
read: `{"error": "...", "rejected": [{id, reason}]}`; nothing is emitted
(`ui.go:194-206`). A server-side build/validation failure is logged and
also "not shown" (`ui.go:199-202`). On success the tool result tells the
model what was shown and not to repeat it (`ui.go:76-82,210-224`).

*Transport.* SSE event `a2ui`, one envelope per event, interleaved with
deltas; actions via `POST /api/v1/chat/conversations/{id}/actions`
answering with an SSE turn; both routes only with `chat.ui: true` and
`chat:use`; body ≤ 16 KiB (`turn.go:150-162`, `ui.go:42-50`).

*Persistence.* Surfaces stored as `{id, kind, title, nodes, predicate,
route, state, options}` only, never node data; `GET …/turns/{n}/ui`
rebuilds them as the caller (decision 1) (`ui.go:639-690`).

*React renderer* (own, not `@a2ui/react` 0.15: +158 kB gzip, Lit, pre-1.0
churn; own = ~5.5 kB, `a2ui-design.md:168-195`):
- `surface.ts` folds envelopes into surfaces and **re-checks**: version
  `1.0`, exactly one message key and nothing else, unique `createSurface`,
  only known catalog (`supported`), component id regex, ≤ 200 components,
  JSON Pointer bindings (absolute or template-relative), `__proto__`
  guarded (`web/src/chat/a2ui/surface.ts:1-135`).
- `ChatSurfaces.tsx` maps catalog → dateo/molekai components: `Column` →
  `SurfaceStack`, `Text` → `SurfaceText`, `Button` → ds `Button`,
  `NodeCard` → `ObjectPill` + node link, `CompareTable` → shared molekai
  CompareTable, `EvidenceTable` → `DataTable` + `EvidenceBasisBadges`,
  `StructureCard` → `StructureView`, `PathList` → `PathChain`,
  `GraphViewCard` → `GraphViewThumbnail`, `DiagnosisCard` → molekai
  DiagnosisCard; unknown types render nothing; depth ≤ 12, ≤ 50 items
  (`ChatSurfaces.tsx:1-60,144-209`).
- Links and actions only for **verified** ids from the answer's `links`
  (undefined while streaming → nothing linked) (`ChatSurfaces.tsx:67-76,225-236`).

*Actions and authorisation.*
- Renderer-local functions on user click: `openNode` (verified id
  only), `openInGraph` (parsed and verified view; applies state to the
  current view as one undo step or navigates with `?vs=`),
  `saveToCollection` (only with `collections:use`, verified ids, dialog
  naming the collection) (`ChatSurfaces.tsx:77-110,346-372`).
- Events to the server: `choose` (picker) and `answer` (diagnosis).
  Server: strict decode (`DisallowUnknownFields`, no trailing data,
  version, name, id regexes, RFC 3339 timestamp, context exactly
  `{nodeId}` or `{value}`) (`a2ui/action.go:60-105`); surface must belong
  to the **last answer** and be unanswered; `nodeId` must be one of the
  stored ids and still readable now; for `answer` the value must be one of
  the session's current question's answers as read now; the message
  ("I choose NAME (ID).") is built by the server; the turn then runs with
  the normal gates (owner, quota, concurrency) (`ui.go:530-647`). Test
  `TestActionRoundTrip` (`ui_test.go:301`).

## 15. Reuse potential for Testudo (patterns only)

Licence: all four repos are proprietary/unlicensed internal code (no
LICENSE file, `"license": "UNLICENSED"`). Reimplement, do not copy. The
dateo design-system cards are shared between molekai and Testudo and can be
adopted through the DS itself.

| Pattern | Fit for Testudo | Effort | What Testudo must change |
|---|---|---|---|
| In-process MCP session stamped with the caller; chat reads only through it; no unstamped path | Exactly Testudo's "one authorisation function"; one tool surface for chat and external agents | M | Tools derived from Testudo's model annotations (`ai`, `perm`); intersect with AI exposure (below); SDK choice (go-sdk is Apache-2.0) |
| Ceiling on the principal per AI purpose (internal/external model) bounding every scope | Maps to "user rights ∩ AI exposure"; external model = narrower ceiling (e.g. drop `sensitive`, `ai: none` fields) | M | Ceiling over fields/objects instead of data sources; driven by `ai`/`ai_risk`/`sensitive` annotations |
| Server-built A2UI: model names kind + verified ids; server reads as caller, builds, validates against the catalog, streams; renderer re-checks | Core of goal 1/2/4 UI; add kinds like `change_proposal` (built from a change-set id), `nav_target`, `diagnostic_result` | M–L | Vanilla JS renderer (no React); dateo components in Testudo's console; CSP-safe (no eval) |
| Proposal → user applies (graph_view state as one undo step; Save asks first) | Template for "AI proposes change sets, never applies": surface carries a change-set id; Apply runs commit-confirm as the user | M | Change set created server-side by a propose tool, shown as diff/impact surface; apply is a normal user action, not an A2UI event |
| Actions as untrusted selectors among server-stored options; server writes the follow-up message | Picker/disambiguation for interfaces, zones, peers | S | Same rule set; Testudo object UUIDs instead of CURIEs |
| Verified-citation links (`<node id>` only if a tool returned it) | Goal 3 (doc citations) and 4 (object links) | S | Verify doc-chunk ids from the OKF search tool and object UUIDs |
| Scripted OpenAI-compatible fake (`httptest`, split deltas, errors, stalls) + leak tests with a restricted user | CI without a model, required offline | S–M | Write own fake; add leak tests per role and per `ai` annotation |
| Bounded loop: rounds/calls caps, error results instead of failures, result handles, forced final answer, two-stage compaction | Directly reusable design | M | Limits per appliance size; local models have small context windows, so stub earlier |
| Per-user daily token quota (check before, add after each call) | Useful even offline (CPU/GPU budget) | S | Store in SQLite/model store instead of OpenSearch; overshoot rule documented |
| Skill plugin contract (Describe/Invoke stream, per-run grant, declared tools, size limits) | Optional later for vendor-specific troubleshooting skills | L | Only if out-of-process skills are wanted; MPL-compatible go-plugin choice |

## Strengths, weaknesses, surprises

Strengths
- Identity and scope are enforced in one place for REST, MCP and chat;
  leak tests prove it end to end (`leaks_test.go`, `scope_leaks_test.go`).
- A2UI kept small and safe: server-built surfaces, schema validation on
  both ends, ids-only persistence rebuilt as the caller, decisions recorded
  with measured probe results.
- Tight engineering of the LLM client (retries only before first token,
  idle timer that ignores consumer time, env vars ignored, error kinds).
- Design and code agree closely; README documents every rule with tests.

Weaknesses
- No RAG/doc knowledge, no eval set, no answer-quality metrics; the probe
  is manual and report-only.
- No write path at all, so no proven change-proposal flow to copy.
- Skills host, slash commands, admin pages and `molekai-skills` are
  planned but unbuilt; the plan's checkboxes are all unticked although
  most tasks are done (`plans/2026-11-17-molekai-chat-plan.md`).
- Prompt-injection defence is mostly instructional; tool results are not
  delimited or scanned.
- Quota can be overshot by concurrent turns (documented).

Surprises
- molekai-web depends on molekai-go `dev`, not the local `main` checkout
  (`Ceiling` only on `dev`).
- MCP audit stores tool-argument summaries, so chat search terms do reach
  the audit log despite the "no conversation text in audit" claim.
- The chat UI uses markdown-it, not `react-markdown` as the design said
  (`chat-design.md:285` vs `web/package.json`).
- The example config still calls `chat.ui` a "spike"
  (`config/molekai-web.yaml:76`) while README documents nine built kinds.
- molekai explicitly proposes chat components to the shared dateo DS with
  "Testudo impact: none until Testudo has an assistant" (CR-19).

## Relevance to Testudo's goals

| Goal | What molekai offers | Gap |
|---|---|---|
| 1 Navigate the console | `openNode` / `openInGraph` renderer functions; screen-context object (sanitised, ids re-resolved as caller) so the model knows what the user sees; graph view state applied as one undo step | No generic "navigate to page X" kind; Testudo needs route allow-list + object UUID verification |
| 2 Firewall/NAC proposals | Pattern only: propose-then-user-applies, server-built surfaces, strict action selectors | No write tools, no diff/impact surface in code (a `DiffView` DS card exists as a design); Testudo must add a `propose_change_set` tool and `change_proposal` kind tied to commit-confirm |
| 3 Docs Q&A with citations | Verified-link mechanism; grounding prompt | No RAG, no doc index, no eval set; Testudo must build OKF retrieval + evals |
| 4 Read-only troubleshooting | Bounded read-only MCP tools with truncation semantics, budgets, rate limits, result handles; diagnosis surface as an interactive Q&A pattern (question → answer buttons → server-checked message) | Domain tools differ (netops, flows, alerts); same envelope rules apply |
| A2UI | The most directly reusable part: v1.0 subset, catalog design, two-sided validation, ids-only persistence, actions as selectors | Renderer must be vanilla JS under Testudo's strict CSP; catalog components from dateo |
