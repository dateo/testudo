---
type: Reference
title: "skill-plugins: AI integration"
description: "How the skill plugins package knowledge and tools for an agent."
status: draft
tags: [ai, research]
timestamp: "2026-11-26T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# skill-plugins: AI integration

Snapshot 2026-11-26. Read-only analysis. Commits per sub-repo:

| Repo (directory) | Commit | Date | Version (CHANGELOG) |
| --- | --- | --- | --- |
| skill-basics | 62dd29d | 2026-11-23 | 1.1.75 (pending) |
| skill-osint | 95e8a8d | 2026-11-23 | 1.1.63 (pending) |
| skill-active-response | e1b0892 | 2026-11-23 | 1.1.28 |
| skill-detection-rule | 0e529a6 | 2026-11-23 | 1.1.25 |
| skill-compliance-docs | 2146683 | 2026-11-23 | 1.1.4 (pending) |
| skill-compliance-report | 405a338 | 2026-11-25 | 1.1.76 (pending) |
| skill-cra-triage | c029149 | 2026-11-23 | 1.1.54 |
| skill-cve-enrich | f317176 | 2026-11-23 | 1.1.74 (pending) |
| skill-visualize | ad3ca64 | 2026-11-23 | 1.1.27 |
| skill-cve-visualize-deletion_scheduled-1857 | 9c5351a | 2026-09-30 | skipped (README only) |

Host side read for context (read-only): `security-engine` at 748daa96a (2026-11-26), and the
SDK the plugins pin, `plugin-sdk@89de029af0b5` (Go module cache,
`v0.0.0-20261123064748-89de029af0b5`). References to the SDK are written
`plugin-sdk@89de029af0b5:path:line`.

## Summary

The skills are Go binaries that the security-engine host runs as hashicorp/go-plugin
subprocesses over gRPC. A skill is not a prompt file. It is code that publishes a
`SkillSpec` (description, JSON Schema input, label, `AppliesTo` tags), gathers
evidence by calling the host's own MCP tool catalog back through a gRPC broker
(`HostModule.CallTool`), and returns one result map. Most results are
"evidence + `instruction`": the skill does not write the answer, the chat
turn's model does, guided by an instruction the skill composed from a
localized prompt catalog. A few skills call a model themselves, always through
the host tool `llm_complete`, never a provider SDK. The safety work is
concentrated in deterministic code around the model: result byte budgets with
recorded truncation, an `answer_check` the host applies to the finished answer
(regex rewrites plus an optional judge), run-scoped caller grants that allow
a skill a named list of tools, proposal-only writes, and a GDPR rating gate
for OSINT egress. The headline for Testudo: the strongest reusable ideas are
the deterministic guards (budgets, answer checks, grant lists, proposal
objects with checks in code, grounded citation checks), not the plugin
transport.

## 1. Purpose and users

- What it is: ten repositories, nine live, each a security-engine "skill" plugin
  for the platform (a security/asset platform). Users are SOC/IT operators in the
  the platform chat and UI flyouts, plus the event engine for unattended runs
  (`skill-cra-triage/README.md:16-17`: "invoked explicitly by the
  event engine ... not through UI chat").
- AI sits as an add-on that moved out of the core: the basics bundle says
  skills "used to live in-process in security-engine ... they moved here so core
  security-engine doesn't accumulate skill business logic"
  (`skill-basics/pkg/skill/shared.go:1-8`).
- Skill catalogue (from each `main.go` / `Factories()`):

| Repo | Skills | Uses a model itself? | Writes anything? |
| --- | --- | --- | --- |
| skill-basics | describe-asset, improve-asset, mitigate-cve, evaluate-certificate, detect-lateral-movement, threat-analysis, triage, compose-report, remediate-asset, hunt-cve, investigate-window (`skill-basics/main.go:25-35`) | Only hunt-cve (signature extraction, `pkg/skill/hunt_cve.go:537`); the rest return evidence + instruction | No |
| osint | assess-exposure, osint-account, osint-identity + own MCP server (`skill-osint/pkg/skill/factories.go:8`) | Yes, report synthesis (`pkg/skill/asset_skills.go:263`) | No (external lookups) |
| skill-active-response | ar-execute, ar-osquery, ar-velociraptor, ar-sysmon, ar-compliance (`skill-active-response/README.md:21-27`) | No | Yes, endpoint actions, elevated ones only after human approval |
| detection-rule | detection-coverage (`skill-detection-rule/README.md:8`) | No | No (deliberately) |
| compliance-docs | isms-interview, block-draft, mapping-review | Yes (`pkg/skill/shared.go:382`) | Proposals only (`fact_request`, `block_propose`, `contribution_propose`) |
| compliance-report | compliance-report, describe-asset-compliance, describe-compliance-check, device-compliance-report | Yes, summaries (`pkg/skill/summary.go:36`) | Ingests report documents |
| cra-triage | cra-triage | Yes, classification (`pkg/skill/classify.go:28`) | Records a verdict; "A human decides and files" (`README.md:7-8`) |
| cve-enrich | enrich-cve | Yes, grounded synthesis (`pkg/skill/skill.go:1304`) | Ingests an ADP container |
| visualize | visualize | No (D2 layout, SVG/drawio) | Diagram files |

Note: the brief calls detection-rule "generates detection rules". The code
does not: it is a read-only coverage check, and rule adoption is explicitly
absent (`skill-detection-rule/README.md:69-87`). The real
"propose a change" analogue is compliance-docs `block-draft` (section 4 / 10).

## 2. Stack

- Go only (go 1.27.3, `skill-basics/go.mod:3`).
  hashicorp/go-plugin v1.8.0 + gRPC; the SDK is `plugin-sdk/pkg/plugins`.
  osint adds `github.com/modelcontextprotocol/go-sdk` for its own MCP server
  (`skill-osint/pkg/skill/server.go:14`). visualize embeds D2 as a
  Go library (`skill-visualize/pkg/archify/spec.go:16-17`).
- Build: `go build`, `go generate` runs `gendoc` to regenerate the config i18n
  catalog and the capability pages `docs/<type>.md` from `gendoc.yaml`
  (`skill-basics/generate.go:8`,
  `skill-basics/gendoc.yaml:1-3`).
- CI: shared GitLab templates (Sonar + `engine-plugin-publish`)
  (`skill-basics/.gitlab-ci.yml:1-7`).
- Deployment form: a binary per repo published to an OCI plugin registry;
  `security-engine:Dockerfile.Skills:19-27` downloads all nine
  (`security-engine plugin download --version ... skill-skill-basics ...`) into
  `/config/plugins` of a derived image. At runtime the host can also pull an
  unserved skill type on demand (`security-engine:pkg/<core>/module/skill_plugin_deferred.go`,
  `pullUnservedSkillTypes`).
- Licence: no LICENSE file in any of the ten repos (checked with `ls` per
  repo). Proprietary/internal (guess). Only third-party notice:
  `skill-visualize/THIRD_PARTY_NOTICES.md` (Material Design Icons,
  Apache-2.0, in `pkg/archify/the platform-marks.json`; archify MIT pinned v3.0.1
  "in the render image", embedding JetBrains Mono OFL-1.1). The archify spec
  builder exists but no non-archify package imports it, and the README still
  lists "the archify HTML backend" as to come
  (`skill-visualize/README.md:21`); it is exercised only by an
  integration test that shells out to node (`pkg/archify/archify_integration_test.go:1-8`).

## 3. Model access

- Skills never talk to a provider. A skill that needs a model calls the host
  tool `llm_complete` with `systemPrompt`, `prompt` and optionally `model`,
  `responseFormat: "json_object"` or `jsonSchema`
  (`skill-basics/pkg/skill/hunt_cve.go:530-537`,
  `skill-cra-triage/pkg/skill/classify.go:28-33`).
- Switching models: a skill config field names an entry from the host's
  `ai.llm.models` ("empty = host default")
  (`skill-osint/pkg/skill/config.go:23`).
- Baseline model the skills are sized for: "the DGX Spark's 32k gpt-oss-120b"
  (comment, `skill-basics/pkg/skill/shared.go:58-62`).
  cve-enrich's gold-set test talks to an OpenAI-compatible vLLM endpoint
  (`VLLM_BASE_URL`, `VLLM_MODEL` default `technical-de`, key from env
  `VLLM_API_KEY`, "never logged") (`skill-cve-enrich/pkg/skill/goldset_test.go:35-50`).
- Robustness lives in code: reasoning traces are cut at `</think>` and a bare
  word is accepted when the model ignores the schema
  (`skill-cra-triage/pkg/skill/classify.go:46-60`); when the model
  is unavailable or unparseable, hunt-cve falls back to a record-derived
  signature and records a `gap` ("llm_unavailable",
  "llm_response_unparseable") (`skill-basics/pkg/skill/hunt_cve.go:538-548`);
  osint returns graph + severity even when synthesis fails
  (`skill-osint/pkg/skill/asset_skills.go:268-274`).
- Timeouts: host-to-plugin and plugin-to-host gRPC calls are bounded
  ("high, but never infinite") (`plugin-sdk@89de029af0b5:pkg/plugins/grpc_host_module.go:313-319`);
  ListSkills discovery 10 s (`security-engine:pkg/<core>/module/skill_plugin_discovery.go:15`);
  osint outbound HTTP 30 s (`skill-osint/pkg/skill/server.go:30`).
  No retries on actions: ar-execute "never retries an invoke"
  (`skill-active-response/pkg/skill/execute.go:21-23`).
- Concurrency: `SkillSpec.MaxConcurrent` / `SingletonKey` enforced by the host
  run registry (`security-engine:pkg/<core>/module/skillrun.go:226-236`); e.g.
  cve-enrich `MaxConcurrent: 1`, visualize 2, compliance-report singleton.
  Streaming to the user is SSE progress events relayed by the host
  (`security-engine:pkg/<core>/module/chat_skill_async.go:116-160`).

## 4. Agent loop

- A skill is one job, not an agent loop. The host chat loop owns the model
  iterations; a skill run is a tool-like step inside it. Two entry paths:
  1. User/UI picks a skill explicitly (`skill` field on `/ai/chat`, flyout
     button, slash command). The host pre-fills arguments, runs the skill,
     and folds the result into the turn message: `Skill %q finished. ...`
     (`security-engine:pkg/<core>/module/chat_skill_async.go:230`).
  2. The model calls `run_skill` (MCP tool) after seeing the skill catalogue in
     its system prompt (section 5).
- Inside a skill the flow is fixed code: progress updates, a sequence of host
  tool calls, at most one or two `llm_complete` calls, one final result
  (`skill-basics/pkg/skill/describe_asset.go:71-149`).
- Nesting: a skill may call another skill through `run_skill`; depth max 3 and
  no identical re-invocation (hash of params) (`security-engine:pkg/mcp/tools_run_skill.go:22`, `:95`).
  The chain rides in the input as `_skill_chain` because go-plugin's broker
  cannot carry OTel baggage (`security-engine:pkg/mcp/tools_run_skill.go:24-31`).
  Example: describe-asset calls `describe-asset-compliance` with `prose=false`
  to avoid an extra reasoning-model call
  (`skill-basics/pkg/skill/shared.go:711-737`).
- Stopping: the skill closes its channel; host marks done/error/cancelled
  (`security-engine:pkg/<core>/module/skillrun.go:378-400`). A soft failure is
  `{"error": ...}` in a successful result; the host appends guidance telling
  the model not to guess with other tools, naming the missing parameters and
  allowed values, and to ask the user (`security-engine:pkg/<core>/module/chat_skill_async.go:365-406`).
- Human approval: elevated active-response actions are two runs. Run 1
  returns `approval_id`, `summary`, `agent`, `action`, `status:
  awaiting_approval` at top level; the host turns that shape into an approval
  card; run 2 passes the `approval_id` and the same params, which the host
  binds to the approval (`skill-active-response/pkg/skill/execute.go:13-23`,
  `pkg/skill/shared.go:287-299`, `security-engine:pkg/<core>/module/chat_skill_async.go:197-201`).

## 5. Tools, plugins, skills: format, discovery, selection, validation, results

### Format (code, not manifest)

- The contract is the Go interface `Skill` with `Configure`, `GetName`,
  `GetType`, `Describe() SkillSpec`, `Invoke(ctx, runID, input) <-chan RunUpdate`
  (`plugin-sdk@89de029af0b5:pkg/plugins/skill.go:114-120`).
- `SkillSpec`: `Description`, `DocURL`, `InputSchema` (JSON Schema as a
  string), `OutputSchema`, `ExampleInput`, `MaxConcurrent`, `SingletonKey`,
  `Label`, `AppliesTo []string` (`plugin-sdk@89de029af0b5:pkg/plugins/skill.go:97-107`).
- `RunUpdate` kinds: Progress (0..1 + message + optional structured `Data`),
  Event, Result (`map[string]any` + `Files`), Error
  (`plugin-sdk@89de029af0b5:pkg/plugins/skill.go:15-66`). `File` bytes reach
  the caller only on an internal exposure chain; the host strips them
  otherwise (`plugin-sdk@89de029af0b5:pkg/plugins/skill.go:43-54`).
- The input schema carries extensions the host reads:
  `x-i18n` (per-language label/description/titles/enum labels), `x-context`
  (fill from the item in view), `x-context-default`, and `x-external`
  (eligibility for the customer's own browser chat)
  (`skill-basics/pkg/skill/describe_asset.go:51-64`,
  `security-engine:pkg/skillschema/skillschema.go:24-60`).
- No SKILL.md anywhere (`find -name SKILL.md`: none). Human docs are generated
  capability pages from `gendoc.yaml`.
- One binary can serve many skills ("bundle"): `SkillPlugin.Skills` map,
  reported by the `ListSkills` RPC (`plugin-sdk@89de029af0b5:pkg/plugins/skill_plugin.go:130-147`,
  `skill-basics/main.go:16-36`).

### Discovery, versioning, loading

- Host spawns each plugin file eagerly, asks `ListSkills` and `DescribeAll`,
  and registers every served name against one shared subprocess
  (`security-engine:pkg/<core>/module/skill_plugin_discovery.go:50-80`, `:96-130`).
  Older SDKs without the RPCs fall back to a filename-derived name.
- Versioning is the binary: ldflags `Version/Commit/BuildDate`
  (`skill-basics/main.go:9-14`), OCI tag at download, and
  freshness-aware replacement by mtime when the same name appears twice
  (`security-engine:pkg/<core>/module/skill_plugin_discovery.go:82-95`). Data
  contracts version themselves: external mode `"version":"1"`, result kinds
  `report@1`, `finding-verdict@1`
  (`skill-basics/pkg/skill/triage_external.go:33-37`).
  A plugin that emits an unknown `RunUpdate` kind is ignored by older hosts
  (`plugin-sdk@89de029af0b5:pkg/plugins/skill.go:32-35`).
- The skill names are security-relevant keys: renaming an AR skill "silently
  drops that skill's permission" because the host's grant table is keyed by
  name (`skill-active-response/main.go:16-21`).

### Selection at runtime

- Model side: when `run_skill` is attached, the host adds a catalogue of ALL
  skills to the system prompt, one line each: `name(signature) — description`,
  sorted by name for a stable prompt; signature marks required `*`, enum
  values, conditions, and counts other optionals as `+N`
  (`security-engine:pkg/<core>/module/chat_capabilities.go:45-77`,
  `security-engine:pkg/skillschema/skillschema.go:351-395`). This is not
  progressive disclosure: names + signatures + full descriptions always ride
  along; there is no load-on-demand body. (Tools, by contrast, have a lazy
  `load_tools` mechanism, mentioned at `chat_capabilities.go:96-99`.)
- `list_skills` MCP tool exposes the same registry with label, description,
  `AppliesTo`, input/output schema (`security-engine:pkg/mcp/tools_skills.go:15-70`).
- UI side: `AppliesTo` tags ("device", "cve", reserved "automation" for
  unattended AI channels) let a flyout suggest skills without hard-coding
  (`security-engine:pkg/mcp/tools_skills.go:28-31`, `:52-55`).
- Argument pre-fill for an explicit invocation: one extra model call (20 s
  cap) may set enum parameters only, from the user's words; the answer is kept
  only for listed parameters with listed values, never repaired; then
  `x-context` fills ids from the item in view
  (`security-engine:pkg/<core>/module/chat_skill_prefill.go:18`, `:39-85`, `:113-133`).
- Skill names, labels and enum values are reserved against the pseudonymizer
  so a tenant group called "Compliance" cannot rewrite them
  (`security-engine:pkg/mcp/tools_skills.go:85-125`).
- "Grants" are not a selection mechanism; they are run-scoped identity tokens
  (section 10).

### Argument validation

- The host does not validate input against JSON Schema: `skillschema` "is
  deliberately not a JSON Schema validator" and reads only properties,
  required, enum, default, x-context and simple allOf/if/then
  (`security-engine:pkg/skillschema/skillschema.go:7-12`). It computes `Missing`
  for guidance after a failure (`security-engine:pkg/mcp/tools_run_skill.go:133-139`).
- `run_skill` rejects unknown skill names with the list of valid ones
  (`security-engine:pkg/mcp/tools_run_skill.go:88-91`).
- Each skill checks its own required args and enums and answers `{"error": ...}`
  (e.g. compose-report: `format "pdf" is not one of [markdown email teams text]`,
  `skill-basics/pkg/skill/testdata/golden/compose_invalid_args.golden:4`;
  ar-execute: `skill-active-response/pkg/skill/execute.go:94-108`).
- Model output that becomes data is validated in code: slot-fill (above);
  hunt-cve indicators are parsed, capped and merged with the CVE id
  (`hunt_cve.go:543-560`); cra-triage enum schema
  (`skill-cra-triage/pkg/skill/classify.go:15-22`); osint
  identifiers are shape-checked per data class before the gate
  (`skill-osint/pkg/gdpr/validate.go:9-43`).

### Result shape and truncation

- Typical result: evidence keys + `instruction` (the task for the chat model)
  + optional `diagram`, `answer_check`, `a2ui`, `gaps`, `probes`
  (`skill-basics/pkg/skill/describe_asset.go:132-146`).
- Entities are wrapped as `<asset type="device" id="...">label</asset>` so the
  model preserves exact ids and the UI links them; label `<`/`>` escaped
  (`skill-basics/pkg/skill/shared.go:624-643`).
- Three budgets: hard cap 200,000 bytes per result
  (`shared.go:778`); the normal case should fit 16 KiB, the host's inline
  limit, above which the model gets a handle and a 2 KiB preview and reads the
  rest with `result_read` (`shared.go:780-785`,
  `security-engine:pkg/<core>/module/chat_skill_async.go:207-221`); and a
  per-model scale: `_result_budget` from the host widens caps up to 8x the
  64 KiB baseline, "never the ones that keep it correct" (`shared.go:62-78`).
- `boundedResult` degrades key by key: largest non-protected key first, lists
  halved keeping the head (lists are ordered most important first), others
  dropped; `instruction` is never trimmed; a `truncated_fields` record and a
  note tell the model to say so and which tool to call
  (`skill-basics/pkg/skill/shared.go:792-836`).
- Totals always travel next to capped lists (`rows_total`, `failed_total`,
  `Total/Shown/Truncated`) (`skill-osint/pkg/mcpserver/tools.go:56-65`,
  `skill-active-response/pkg/skill/shared.go:61-65`). detection-rule:
  "a silently truncated list reads as a complete one"
  (`skill-detection-rule/README.md:40-42`).
- No skill declares `OutputSchema` (grep over all repos: none), so every
  result is treated as free text by the host's flow guard
  (`security-engine:pkg/mcp/tools_skills.go:61-66`).

## 6. MCP

- Skills are clients of the host's MCP tool catalog, but over gRPC, not MCP
  transport: `CallTool(ctx, principal, name, args)` on `HostModule`
  (`skill-basics/pkg/skill/shared.go:26-34`).
- The host exposes skills to models and MCP clients as two MCP tools,
  `list_skills` and `run_skill` (`security-engine:pkg/mcp/tools_skills.go`,
  `security-engine:pkg/mcp/tools_run_skill.go:71-145`).
- osint runs its own MCP server (go-sdk, streamable HTTP, default
  `127.0.0.1:8399/mcp`) with three tools `sources`, `manifest`, `lookup`
  (`skill-osint/pkg/mcpserver/server.go:28-50`). Auth: a
  per-process random 32-byte bearer, constant-time compared, given only to the
  host through `HostModule.RegisterRemoteSource("osint", url, "streamable", token)`
  (`skill-osint/pkg/skill/server.go:140`, `:151-172`). The host
  federates it as `osint_*`, and the osint skills call `osint_lookup` back
  through the host (`skill-osint/pkg/skill/assess_exposure.go:174`).
  Secrets: HIBP key from env `<PRODUCT>_OSINT_HIBP_API_KEY` (`server.go:114`).

## 7. Knowledge and context

- No RAG, embeddings or vector store in these repos. Context is fetched live
  through host tools with task "profiles" instead of field lists ("a named
  subset silently DROPS every collection it does not mention")
  (`skill-basics/pkg/skill/shared.go:141-171`).
- Defense knowledge base via `search_defense`; unavailable index and
  unresolved pivots are distinguished from zero hits so "skill prompts never
  report an empty result as a fact about the world"
  (`skill-basics/pkg/skill/shared.go:663-672`).
- Embedded static knowledge: OCF control catalog vendored into
  compliance-report (`skill-compliance-report/README.md:14-17`),
  osquery/VQL table guidance in skill-active-response prompts.
- Citation and grounding, strongest in cve-enrich: facts are extracted per
  source as verbatim quotes, English sentences must cite those facts, German
  is a translation of the checked English, and "every check runs in code; the
  model's own claims about grounding are never trusted"; with no surviving
  sentence nothing is published (`skill-cve-enrich/pkg/skill/grounded.go:17-27`).
  Sources are fenced `<<<UNTRUSTED SOURCE n>>>` with marker sequences broken
  (`skill-cve-enrich/pkg/skill/synth.go:78-84`).
- Stale knowledge: cve-enrich refreshes when upstream `dateUpdated` is newer,
  KEV status changed or EPSS rose (`skill-cve-enrich/README.md:23-25`);
  `liveFactsNote` warns the model that inventory records scan-time state and
  `query_facts` checks the endpoint now (costly, ~30 s)
  (`skill-basics/pkg/skill/shared.go:895-915`).

## 8. Prompts

- Instructions live as localized JSON catalogs embedded in the binary,
  `pkg/skill/prompts/messages.{en,de}.json` (52 keys in basics), resolved by
  `promptT(id, locale, args...)` (`skill-basics/pkg/skill/prompt_i18n.go:14-55`).
  Kept apart from the generated i18n catalog because `gendoc` would overwrite
  them (`prompt_i18n.go:17-23`). A missing translation shows the raw id
  instead of an empty prompt (`prompt_i18n.go:42-47`).
- Reason for localizing: an English instruction pulls the answer toward
  English and register is language-specific (`prompt_i18n.go:24-30`).
- Some system prompts are Go constants (`huntSignatureSystemPrompt`,
  `skill-basics/pkg/skill/hunt_cve.go:96`;
  `classifySystemPrompt` in cra-triage; `reportSystemPrompt` in osint).
- Versioning = git + golden files. Tests: en/de parity and matching format
  verb counts (`skill-active-response/README.md:79`); external-chat
  instructions must name no tool from a pinned list of 132 host tool names
  (`skill-basics/pkg/skill/testdata/<core>_tool_names.txt:1-3`,
  `pkg/skill/external_test.go:203-208`).
- Learned rule recorded in code: naming forbidden words in the instruction
  made a model use them more; they moved into `answer_check`
  (`skill-basics/pkg/skill/remediate_asset.go:480-486`,
  `security-engine:pkg/<core>/module/chat_skill_async.go:167-169`).

## 9. Memory and state

- Skills are stateless per run. Per-run state is carried on values, never on
  the skill struct, because one instance serves concurrent runs
  (`skill-basics/pkg/skill/shared.go:936-939`,
  `skill-active-response/pkg/skill/shared.go:130-135`).
- Host keeps a run registry with recent history, progress, sub-tasks and
  files taken once (`security-engine:pkg/<core>/module/skillrun.go:163-188`, `:447-460`).
- Per-user separation comes from `_principal` (pseudonymization session) and
  the caller grant; chat history/memory are host concerns, not in these repos.
- Persistent outputs: cve-enrich ADP containers and compliance reports are
  ingested as documents; cve-enrich uses them as cache.

## 10. Safety and permissions

| Mechanism | What it does | Ref |
| --- | --- | --- |
| Caller grant | Host mints an opaque 32-byte token per run only from an identity it proved, only for skill types in a hard-coded table, valid only for the listed tools, revoked at run end, TTL 30 min, never recorded or shown to a model | `security-engine:pkg/<core>/module/skill_grants.go:14-44`, `:96-106`, `:135-161`; `chat_skill_async.go:99-101` |
| Grant lists by need | AR skills: 3 AR tools; detection-coverage: 5 read-only search tools, "Granting only what is called is what makes detection-coverage incapable of changing detection content"; compliance-docs: read + propose tools only | `skill_grants.go:51-77`; `skill-detection-rule/README.md:49-67` |
| AR scope | Per-skill action globs (`osquery.*`, ...); "a scope never grants an action" | `skill_grants.go:79-90` |
| Human approval | Elevated AR action proposed, approval card, re-run bound to approval id and identical params; skill never approves | `skill-active-response/pkg/skill/execute.go:13-23`, `shared.go:287-299` |
| Proposal-only writes | block-draft: model drafts, each section post-checked (open-fact markers, no invented values, no claimed approvals); failing sections rejected and listed; passing ones sent as `block_propose` with a rationale; "a person decides each proposal in the approval inbox" | `skill-compliance-docs/pkg/skill/block_draft.go:31-39`, `:287-336`; `README.md:9-11` |
| Exposure chain | Every CallTool carries `_tool_chain` exposure; basics marks its lookups internal (they resolve, a pseudonym would be a silent miss) but forwards unchanged for run_skill and llm_complete | `skill-basics/pkg/skill/shared.go:917-954`; `plugin-sdk@89de029af0b5:pkg/callchain/callchain.go:1-33` |
| Pseudonymization | The host's pseudonymisation layer pseudonymizes tool results on guarded turns and wraps them `<<pseudo>-anonymized>`; skills pass `_principal` so pseudonyms stay stable per session | `security-engine:pkg/<core>/module/chat_skill_async.go:202-215`; `skill-basics/pkg/skill/shared.go:52-56` |
| Prompt injection | Host normalizes every skill result (`injectguard`) before model/UI/recording and taints the turn with it; cve-enrich fences sources as UNTRUSTED | `security-engine:pkg/mcp/tools_run_skill.go:125-133`; `chat_skill_async.go:170-174`, `:229`; `skill-cve-enrich/pkg/skill/synth.go:78-84` |
| Answer check | Skill declares `forbid` regex + `rewrite` rule (+ optional `judge`); host removes it from what the model sees and applies it to the finished answer | `skill-basics/pkg/skill/investigate_window.go:2098-2160`; `security-engine:pkg/<core>/module/chat_answer_check.go:127` |
| GDPR egress gate (osint) | Rating derived from attributes, never hand-set; gate = operator-enabled AND rating ≤ deployment ceiling (default amber), unknown ceiling fails closed; class/value shape check before gate; pre-flight manifest; audit without raw value | `skill-osint/pkg/gdpr/rating.go:1-3`, `:68-119`; `manifest.go:1-30`; `validate.go:9-43`; `audit.go:5-36`; `pkg/skill/config.go:19` |
| Capability honesty | Skills recommend exploit engine / AR "as intelligence - but you have NOT run any of them" | `skill-basics/pkg/skill/shared.go:674` |

Observations:

- The OSINT gate is evaluated inside the plugin's own MCP server, so it
  holds whether the model or a skill calls `osint_lookup`
  (`skill-osint/pkg/mcpserver/tools.go:77-108`).
- The osint audit entry has a `Principal` field, but `handleLookup` never
  sets it (`skill-osint/pkg/mcpserver/tools.go:84-94`): the
  audit records data class, source, rating and decision, not who asked.
- Claim vs code: the README says a zero-config deployment gets OSINT "without
  an operator ever opting in to the personal-data source"
  (`skill-osint/README.md:47-52`). The embedded registry enables
  gravatar and libravatar (personal, third country, hash-minimized → Amber)
  and the default ceiling is amber (`config/sources.yaml:20-43`,
  `pkg/skill/config.go:19`), so hashed-email lookups are allowed by default.
  Only HIBP is off.
- The README's "LLM as a destination class" is not rated by the gate in code;
  the LLM egress is guarded host-side at `llm_complete` (comment,
  `skill-osint/pkg/skill/asset_skills.go:259-262`).
- A generalized personal-data approval gate is designed but "NOT
  code-landed" (`skill-osint/docs/slice3-approval-gate-spec.md:3-7`).
- Detection rule writes are absent on purpose, pending a decision on what
  gates a fleet-wide push (`skill-detection-rule/README.md:69-87`).

## 11. Evaluation and quality

- Golden tests pin "every tool call in order with its args, every progress
  update and the result, with Go types"; 110 golden files in basics;
  regenerate only with `-update-golden`
  (`skill-basics/pkg/skill/golden_test.go:18-22`).
  skill-active-response has a JSON golden of all invocations
  (`skill-active-response/pkg/skill/ar_invoke_golden_test.go:16`).
- Complexity "pin" tests (`complexity_rNN_pin_test.go`, rounds 16-29):
  characterization tests written in the commit before a refactor that splits a
  function flagged by Sonar `go:S3776` (cognitive complexity), so the split
  provably changes no output (git log `test(skill): pin ... output` followed
  by `refactor(skill): split ...`; baseline
  `skill-basics/.qa-workflow/baselines/latest.json`
  lists 19 `go:S3776` CRITICAL issues). They guard behaviour, not AI quality.
- `.qa-workflow/` is a static-analysis baseline (Sonar counts, gofmt/vet/lint
  state), not an AI eval (`.qa-workflow/state.json`).
- Answer-quality benchmark: investigate-window is replayed against a real
  outage with a human post-mortem as ground truth; the code records error
  rates of instruction-only fixes ("left 4/48 and 2/48 answers wrong")
  (`skill-basics/pkg/skill/investigate_window_benchmark_test.go:11-31`,
  `investigate_window.go:2105-2108`); remediate cites a "2026-11-04 eval"
  (`remediate_asset.go:483-486`).
- Gold set for LLM synthesis: build tag `goldset`, CVEs selected by fixed
  rules, run against a live vLLM endpoint or a replay directory of stored
  answers, recording outcome, dropped/repaired/unverified facts per CVE
  (`skill-cve-enrich/pkg/skill/goldset_test.go:35-50`, `:157-168`;
  `pkg/skill/testdata/goldset.tsv:1-3`).
- Contract tests: schema i18n completeness for every skill
  (`skill-basics/pkg/skill/schema_i18n_test.go:15-20`),
  external-mode declarations and no tool names in external instructions
  (`external_test.go:96`), internal-tools classification
  (`internal_tools_test.go:28-35`), result budget unchanged at baseline
  (`result_scale_test.go:19-21`).
- End-to-end bundle discovery is tested host-side only (integration tag)
  (`skill-basics/README.md:58-63`).

## 12. Observability and cost

- Host emits engine events `skill:start/done/error/cancelled` and Prometheus
  active gauge + runs counter per skill type
  (`security-engine:pkg/<core>/module/skillrun.go:117-160`, `:262-266`).
- Turn recording (`airecord`) stores skill name, args (before the grant is
  added), run id, status, whether pseudonymization was in the loop, sub-tasks,
  duration (`security-engine:pkg/<core>/module/chat_skill_async.go:74-86`).
- Tracing: `run_skill` spans (`security-engine:pkg/mcp/tools_run_skill.go:121-123`).
- Skills self-report what they did: hunt-cve `probes` (every query) and
  `gaps` (every unmeasured signal) in the result
  (`skill-basics/README.md:44-46`).
- Token/cost tracking or budgets: not present in these repos (host has an
  `ai_usage_report` tool, `security-engine:pkg/<core>/module/chat_skills.go:105`).
  Cost control is by byte budgets and by avoiding model calls
  (`prose=false`, `shared.go:719-723`).

## 13. Configuration and deployment

- Per-skill YAML config with `meta:` struct tags (group, label, type, enum,
  default, desc) rendered into config docs and a config-describe schema
  (`skill-osint/pkg/skill/config.go:16-23`,
  `skill-basics/pkg/skill/config_describe.go:19-32`).
  Most skills take no config, only per-invocation args.
- Zero-config start: osint defaults bind/port and falls back to an embedded
  source registry (`skill-osint/pkg/skill/server.go:188-203`).
- Secrets: env vars (HIBP key; vLLM key in tests). No secrets in config files
  of these repos (none read).
- Offline: skills themselves need only the host; model location is the host's
  choice (on-prem DGX Spark baseline). osint and cve-enrich need internet for
  their sources (osint supports a proxy, `server.go:71`).

## 14. UX

- Chat: skill picker, slash commands, flyout suggestions by `AppliesTo`,
  localized labels via `x-i18n`; live progress as SSE `task_start`,
  `task_progress` (with structured `data`), `task_end`
  (`security-engine:pkg/<core>/module/chat_skill_async.go:104-180`).
- Pre-fill status line says where each argument came from ("from your
  message", "the item in view") (`chat_skill_prefill.go:63-82`, `:160-169`).
- Uncertainty shown explicitly: `covered: yes|no|undetermined`, never "no"
  when a search failed (`skill-detection-rule/pkg/skill/coverage.go:71-77`,
  `:203-216`); hunt-cve four verdicts with signals/gaps; investigate-window
  `max_confidence` enforced by answer check.
- Review of proposals: approval card for AR, approval inbox for compliance
  proposals, `fact_hints` offered for a person to confirm rather than written
  into the draft (`skill-compliance-docs/README.md:41-46`).
- External chat mode: a skill can declare `x-external` and produce a
  self-contained block (`version`, `result`, `instruction`, `context`,
  `limitations`) for the customer's own chat assistant; the result
  (e.g. a verdict proposal) is imported back and applied through the platform's
  own pipeline with the user's permissions
  (`skill-basics/pkg/skill/triage_external.go:11-31`).
  12 skills declare mode `external`, 2 `native`, 6 declare `supported:false`.
- Generative UI (A2UI v1.0): compliance-report returns `result["a2ui"]` =
  `createSurface` messages on the platform's catalog (Column, Stat, Table, Chart,
  Row) with data bound via `{"@path": "/domains"}`
  (`skill-compliance-report/pkg/skill/report_a2ui.go:10-75`,
  `pkg/skill/skill.go:393-394`). The host validates, shows only if the client
  renders A2UI, and replaces it with a note to the model either way
  (`security-engine:pkg/<core>/module/chat_a2ui.go:215-245`). Details in the
  orchestrator summary (part E).

## 15. Reuse potential for Testudo (patterns only; no licence to copy)

Licence: none of the repos has a licence file; treat as proprietary. Only
reimplement ideas. visualize's notices concern MDI (Apache-2.0) and archify
(MIT), which Testudo could take from upstream directly if ever needed.

| Pattern | Effort | What Testudo must change |
| --- | --- | --- |
| Skill = code with a spec (description, JSON Schema input with `x-i18n`/`x-context`, label, applies-to tags) compiled into the binary, no plugin process | S | Single binary, no go-plugin; register skills in a Go table; add Testudo's `ai`/`ai_risk`/`perm` annotations to the spec and validate input with a real JSON Schema validator (engine does not) |
| Evidence + instruction result, entity tags `<asset type id>` | S | Use Testudo object UUIDs; tags map to console navigation targets (goal 1) |
| Byte budgets with key-wise degradation, `truncated_fields`, totals next to capped lists, result handles for large output | S | Size for the local model's context; keep "never trim the instruction" |
| Answer check: skill declares forbidden claims + rewrite rule, host applies to the final answer | M | Good for troubleshooting claims ("firewall is blocking" without evidence); needs a post-processing step in Testudo's loop; regex is brittle, keep it small |
| Run-scoped grant with an explicit tool list per skill | S | Testudo already has one authorisation function: express a skill's allowed tools as a set intersected with user rights × AI exposure; no bearer needed in-process |
| Proposal-only writes with deterministic post-checks, rejected parts listed, rationale attached | M | Map onto Testudo change sets: the assistant drafts firewall/NAC objects, code checks them (schema, references, policy lint, `nft -c` dry run), passing parts become a change set the user commits (60 s confirm) |
| Grounded synthesis with verbatim-quote facts and citation checks in code | M | For docs Q&A over the OKF bundle: chunk ids as fact ids, sentences must cite, drop uncited, publish nothing when nothing survives |
| Gold-set eval with replay of stored answers | M | Testudo's evaluation set for the OKF bundle and troubleshooting; replay keeps CI offline and deterministic |
| Egress gate with derived rating + pre-flight manifest + audit without raw values | M | Generalize to "cloud model opt-in": rate each destination, show what leaves, fail closed; record the principal (engine's osint audit does not) |
| A2UI surfaces from skills, validated against a fixed catalog, text fallback note | M | Testudo's catalog = dateo components; validator in Go; renderer in vanilla JS under strict CSP; same "shown / not shown / invalid" note to the model |

Avoid: per-skill subprocesses and OCI pulls (offline appliance, single
binary); a skill catalogue with full descriptions in every system prompt
(costly on small local models; use short lines or lazy loading); no
`OutputSchema` anywhere (everything becomes free text).

## Strengths, weaknesses, surprises

Strengths

- Deterministic guards around the model are first-class code with tests
  (budgets, answer checks, grounded checks, slot-fill whitelisting).
- Least privilege by grant list, pinned by host tests so a bug "cannot" write
  (`skill-detection-rule/README.md:49-67`).
- Honest uncertainty: failed reads give "undetermined", gaps and probes are
  part of the result, totals travel with capped lists.
- Design decisions are recorded in comments with incident and eval numbers.

Weaknesses

- No host-side JSON Schema validation of skill input; every skill rechecks.
- No `OutputSchema` in any skill; results are untyped maps.
- README drift: basics README still says three skills
  (`skill-basics/README.md:3-6`) while main.go serves 11;
  osint README overstates the zero-config posture.
- osint audit lacks the principal.
- Heavy complexity in single files (investigate_window.go 2,576 lines) and 19
  open S3776 issues in the baseline.

Surprises

- The "skills" are mostly not LLM callers: 6 of 9 repos call `llm_complete`
  somewhere, but the flagship bundle uses it once (hunt-cve).
- Answer checks with judge prompts tuned on real outage benchmarks.
- External-chat mode: skills can export a snapshot to the customer's own
  chatbot and import a proposal back.
- detection-rule does not generate rules.

## Relevance to Testudo's goals

| Goal | What to take | Ref |
| --- | --- | --- |
| Navigation | Entity tags in results that the UI turns into links; `AppliesTo` + `x-context` to bind a skill to the object in view | `skill-basics/pkg/skill/shared.go:624-643`; `security-engine:pkg/skillschema/skillschema.go:314-334` |
| Config proposals (firewall, NAC) | block-draft pattern (draft → checks in code → proposal object → human decides); AR two-run approval bound to params; grant lists that make write tools unreachable for read skills | `skill-compliance-docs/pkg/skill/block_draft.go:287-336`; `skill-active-response/pkg/skill/execute.go:13-23` |
| Docs Q&A with citations | Grounded synthesis, untrusted fences, gold set with replay | `skill-cve-enrich/pkg/skill/grounded.go:17-27`; `goldset_test.go:35-50` |
| Troubleshooting (read-only) | Evidence-first skills with probes/gaps, "undetermined" states, answer checks against unsupported causal claims, benchmark against post-mortems | `skill-basics/pkg/skill/investigate_window.go:2098-2160`; `investigate_window_benchmark_test.go:11-31` |
| A2UI | Skill-returned surfaces validated by the host against one catalog, text fallback, action → next-turn message | `skill-compliance-report/pkg/skill/report_a2ui.go:10-75`; `security-engine:pkg/<core>/module/chat_a2ui.go:215-300`; `security-engine:pkg/a2ui/validate.go:9-32` |
