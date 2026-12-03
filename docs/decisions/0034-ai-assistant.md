---
type: Architecture Decision
title: "ADR: the AI assistant (AI integration, part 2)"
description: "Seven decisions for Testudo's assistant: model access, generated tools, the permission and redaction path, the A2UI catalog and renderer, the Go agent side, conversation storage and the evaluation gate."
status: draft
tags: [ai, assistant, a2ui]
timestamp: "2026-11-27T13:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T13:00:00Z }
---

# ADR: the AI assistant (AI integration, part 2)

Status: **accepted 2026-11-27** with every recommended answer to Q1–Q7
(Q3: the reference models are picked and pinned in slice 1, see the
answer below). Next: the design drafts, then a review stop.

Inputs: the research in [docs/ai/research](../ai/research/summary.md) and
the decisions recorded there ([questions.md](../ai/research/questions.md),
2026-11-26): direction A (a lean assistant in the binary, local first), one
OpenAI-compatible client, cloud models never see personal fields or
secrets and may not train on the data, the laptop class is the floor,
tools are Testudo's own, conversations are stored locally, every turn and
tool call is audited, `make ci` and `make eval` are the gates, and the chat
UI is Testudo's own design with A2UI, shadcn/ui and Libraries.dev as
references. The A2UI facts below were read on 2026-11-27 from
`a2ui-project/a2ui` (main) and the npm registry.

What the assistant does (scope from the brief): **navigation**, **firewall
and NAC proposals** as change sets it never applies, **documentation
answers** with citations, and **troubleshooting** with read-only tools.

## AI1 Model access and the local/cloud policy

**Decision.**

- **Endpoints are model objects.** A new kind `ai_endpoint` (global or
  site scope): base URL of an OpenAI-compatible API
  (`/v1/chat/completions`), model name, a credential (bearer, optional),
  `location` (`local` or `cloud`), `model_class` (`small`, `medium`,
  `large`), context window, price per million input and output tokens
  (cloud, optional) and `may_train`. An endpoint with `may_train: true`
  does not validate. Endpoints are the only places the assistant sends
  data, and every call names its endpoint in the audit.
- **Off until configured.** Without an enabled endpoint the assistant is
  hidden; people who may edit settings see "Set up the assistant".
- **Settings** are `node_settings` fields (global, site or node, the
  narrowest wins): `assistant_enabled`, `assistant_endpoint`,
  `assistant_local_only`, `assistant_turns_per_hour` (default 60 per
  person), `assistant_tokens_per_day` (default 400,000 per person) and
  `assistant_cloud_budget` (a month's ceiling per site, in the endpoint's
  currency; default 0 = no cloud spending).
- **Kill switch per site:** `assistant_enabled: false` on a site's
  settings stops every member of the site at once: running turns end,
  the panel says why.
- **Local-only mode:** only `location: local` endpoints, and the endpoint's
  host must resolve to a loopback, private (RFC 1918), CGNAT or ULA
  address at every call; otherwise the call is refused and logged. A
  cloud endpoint is an explicit opt-in object with a reason in its
  description.
- **One client** speaks chat completions with tool calls, streamed (SSE).
  A model without native tool calls gets the same tools through a strict
  JSON reply format; the client hides the difference.
- **The model class sets the limits** (the laptop class is the floor):

  | Class | Example | Tools offered per turn | Tool calls per turn | Context kept |
  | --- | --- | --- | --- | --- |
  | small | 7–14B, quantised, CPU/iGPU (the development laptop) | ≤ 8 | ≤ 4 | 8k tokens |
  | medium | 27–70B (a DGX Spark) | ≤ 16 | ≤ 8 | 32k tokens |
  | large | cloud models | ≤ 24 | ≤ 12 | 64k tokens |

- **What a model may see** depends on where it runs: a cloud endpoint gets
  configuration, diagnostic results and documentation, never
  `sensitive:"personal"` fields and never secrets; a local endpoint
  follows the person's rights (personal fields only with
  `view.personal`). See AI3.

**Why.** The appliance has no GPU to spare and no code base in the
research packages a model; an operator-run endpoint covers vLLM, Ollama,
llama.cpp, LiteLLM and cloud gateways with one client.

## AI2 Tools generated from the annotations

**Decision.**

- **The registry is built at start, not listed by hand.** Tools come from
  three sources, and a test fails on any tool without a permission
  resource and action, a sensitivity and an `ai_risk`:
  1. **Object tools from `ai.json`:** `search_objects`, `get_object`,
     `references`. One tool each, with the kinds the person may see as an
     enum, rather than one tool per kind: small models handle a few
     general tools better than 120 narrow ones. Descriptions, units and
     enums come from the kinds' and fields' `doc` tags.
  2. **Diagnostic tools** are Go functions with typed request and result
     structs whose fields carry the same tags (`doc`, `sensitive`, `unit`,
     `ai`). Their JSON schemas are generated by reflection; a result field
     without tags fails the build. The first set: `policy_lookup`,
     `diagnose`, `topology_path`, `nac_trace`, `logs_query`,
     `flows_query`, `anomalies`, `health` (interfaces, gateways),
     `dns_dhcp_state`, `extdata_lookup`, `docs_search`, `docs_get` and
     `find_page` (navigation targets). Each calls the same internal code as
     its API route.
  3. **Propose tools:** `propose_change_set` (items of kind, operation and
     object) and the narrower `propose_rule`, `propose_object` and
     `propose_nac_policy`, whose schemas hold only the fields with
     `ai:"read,propose"`. A proposal runs exactly what a commit runs
     before applying (confapi validation, rendering, `nft -c`, the NAC
     render) plus the impact preview (`/rule-impact`, `/nac/impact`), and
     returns a proposal with an ID and a hash. **No tool writes to the
     model.**
- **Fewer tools per turn.** A router picks the tool subset from the
  request's intent (navigate, explain, troubleshoot, propose) and the page
  the person is on, within the model class's limit (AI1). The router is
  deterministic code first; the model is asked only when it is unsure.
- **Skills** are named recipes in Go: a short instruction, a tool subset
  and answer checks (for example "a troubleshooting answer cites a tool
  result for each finding"). No external skill format.

## AI3 Permission and redaction path

**Decision.** Every tool call runs this path, and nothing reaches the
model any other way:

1. **Who:** the person of the session. The assistant is the AI feature
   `assistant` (`authz.Feature{MaxRisk: "high", MayPropose: true}`); a
   proposal on a high-risk kind is marked as needing a person, which every
   proposal is anyway.
2. **May they:** `authz.DecideAI` for the kind and action, then the object's
   site and node scope as for the API. A refusal goes back to the model as
   "not permitted: <reason>", and the panel names the missing permission.
3. **Redact:** `model.Redact(result, ForAI, personal)`. Secrets are always
   removed. `personal` is true only for a **local** endpoint and a person
   with `view.personal`; a cloud endpoint never gets personal fields,
   whatever the person may see.
4. **Mark untrusted text:** a new annotation tag `trust:"external"` marks
   fields filled from the network: hostnames, DHCP names, LLDP and CDP
   names, SNMP descriptions, log messages, DNS answers, HTTP titles.
   Their values reach the model only inside delimited data blocks with a
   per-turn random marker, and the instructions say such blocks are data.
   Documentation is untrusted the same way.
5. **Audit:** the call, its arguments (redacted by annotation), the
   decision and the result's digest go into `audit_log` with the person as
   `actor` and `assistant` as the process.

**Mechanical limits instead of prompt rules.**

- The assistant has no write path, so injected text cannot apply
  anything. It can only produce a proposal, which a person reviews.
- **Nothing in the UI fetches from outside.** The catalog has no image,
  video or link-to-anywhere component; links in text are allowed only to
  console routes and documentation concepts. This closes data exfiltration
  through rendered URLs.
- **Citations are verified in code.** An object, record or concept ID is
  shown as a link only if a tool returned it in this turn; anything else
  is shown as plain text and marked "not verified".
- **Accept is bound to the hash.** "Accept into my draft" carries the
  proposal's hash, so a later turn cannot swap the content.
- **Leak tests.** The evaluation fixtures hold canary secrets and personal
  values. CI fails if one appears in any recorded model request (AI7).

## AI4 The A2UI catalog and the renderer under the CSP

**Findings (2026-11-27).**

- The A2UI specification **v1.0** (formerly 0.10) is **stable**, under
  Apache-2.0. Its JSON schemas are in `specification/v1_0/json/`
  (`agent_to_renderer.json`, `renderer_to_agent.json`,
  `catalog_definition.json`, `common_types.json`,
  `renderer_capabilities.json`, among others). There are test cases in
  `specification/v1_0/test/cases/`.
- Messages to the renderer: `createSurface` (which may carry the
  components and the data model), `updateComponents`, `updateDataModel`,
  `deleteSurface`, `callRendererFunction` and `agentFunctionResponse`.
  Every message carries `"version": "1.0"`. Back to the agent: `action`,
  `callAgentFunction`, `rendererFunctionResponse` and `error`.
  Components are a flat list with IDs (UAX #31) and exactly one `root`.
  Bindings are JSON pointers (`{"@path": "/x"}`), and functions are
  called with `{"@call": …}`. A v1.0 surface may not carry a `theme`:
  styling is the renderer's own.
- **`@a2ui/lit` 0.16.0 (2026-11-23) renders only v0.8 and v0.9.**
  `@a2ui/web_core` has had a `v1_0` entry since 0.12.0 (2026-09-28). It
  depends on `lit`, `zod`, `@preact/signals-core`, `validate-color` and
  `zod-to-json-schema`.
- Testudo's CSP is `script-src 'self'; style-src 'self' 'unsafe-inline'`,
  and the console has no runtime build.

**Decision.**

- **A minimal renderer of Testudo's own** (`assistant-a2ui.js`, vanilla
  JS, a few hundred lines) instead of the Lit renderer. The brief allows
  this fallback, and three facts call for it: there is no Lit renderer
  for v1.0; Lit would render its own basic components, not dateo's; and
  the server has already validated every message (AI5). It implements the
  part of v1.0 Testudo sends: `createSurface` with components and data,
  `updateComponents`, `updateDataModel`, `deleteSurface`, `@path`
  bindings including templates over lists, and `action` events. It maps
  each catalog component to the console's existing implementations. Its
  jstest suite runs the spec's test cases for that part, vendored with
  their licence under `tests/a2ui/`.
- **We revisit** when `@a2ui/lit` ships a v1.0 renderer: bundling
  `@a2ui/web_core` (pinned, at least two weeks old, licence documented in
  `internal/web/assets/vendor/README.md`) would then replace our message
  processing, and the components would stay ours.
- **The dateo catalog** (`catalogId`
  `https://github.com/dateo/testudo/a2ui/catalogs/dateo/v1`) is
  generated from the props in
  `docs/development/design-system/components/index.d.ts` by a Go
  generator. It is checked in as a v1.0 catalog definition, and a test
  fails if it is not current or does not validate. Components:
  - text and facts: `Text` (a Markdown subset with citations, no raw
    HTML), `ObjectPill`, `StatusBadge`, `KpiTile`, `KeyValue`
  - data: `DataTable` (small, at most 50 rows with "Open in the console"),
    `ChartPanel` (uPlot)
  - firewall and NAC: `RuleSentence`, `ChangeSetReview` (sentence, pills,
    `ConfigDiffRow` diff, impact)
  - troubleshooting: `DiagnoseResult` (verdict, path, matching rule),
    `PathHop`, `TopologyMini`, `EvidenceList` (log and flow records with
    their relations)
  - actions and questions: `NavigateButton` (route, filters, object, tab),
    a subset of form fields (`TextField`, `Choice`, `ObjectPicker`) for
    clarifying questions, `ConfirmChoice`
  - layout: `Stack` and `Section`

  The new ones (`Text` with citations, `RuleSentence`, `ChangeSetReview`,
  `DiagnoseResult`, `TopologyMini`, `EvidenceList`, `NavigateButton`,
  `ConfirmChoice`) are specified in the design system first (design
  step). The catalog has no free HTML, scripts, styles, images or URLs.

## AI5 The A2UI agent side in Go

**Decision.**

- **Package `internal/a2ui`:** Go types for the v1.0 messages, generated
  at development time from the pinned JSON schemas (vendored with their
  licence under `internal/a2ui/spec/`), decoded strictly (unknown fields
  are errors). Validation is two-step:
  1. **Structure:** the message against the types, and each component
     against the dateo catalog's generated validators.
  2. **Meaning:** one `root`, every child ID defined, no cycles, IDs
     follow UAX #31, `@path` pointers exist in the surface's data model,
     and actions are only the ones in the catalog.

  A message that fails is not sent: it is logged with the turn, and the
  panel shows "The assistant produced something it may not show". No new
  dependency: no JSON Schema library, no Python or Node sidecar.
- **The model does not write A2UI.** It ends a turn with a typed answer:
  text with citation markers, plus the surfaces it wants, each named by
  kind (`navigate`, `proposal`, `diagnosis`, `evidence`, `table`,
  `chart`, `clarify`) and the IDs of tool results or proposals it refers
  to. The server builds the surfaces from the results it holds, so the
  model cannot invent rows or values, and small models only fill a small
  schema. (molekai takes this route; the security engine lets the model
  write envelopes, which needs strong models and a larger validator.)
- **Transport:**
  - A turn is `POST /api/v1/assistant/conversations/{id}/turns`. Its
    answer streams over SSE: one event per text delta, tool step or A2UI
    message, in order.
  - Actions come back as A2UI `action` messages at
    `POST /api/v1/assistant/conversations/{id}/actions`.
  - Each action maps to a normal route and API call made with the
    person's session: navigate and open an object (in the browser), start
    Diagnose, open a proposal in the change-set review, answer a
    clarifying question. **A2UI grants nothing of its own.**

## AI6 Conversation storage and retention

**Decision.**

- **Node-local SQLite.** A conversation stays on the member it was held on
  (a fail-over starts a new one). Tables:
  - `assistant_conversation`: person, title, endpoint, site, created,
    updated
  - `assistant_turn`: role, text, the A2UI messages sent, tool calls as
    digests (tool, arguments redacted, the IDs returned, size, hash; not
    the result bodies), tokens and latency
  - `assistant_proposal`: items, hash, status (`proposed`, `accepted`,
    `dismissed`)
- **Owner only.** Only the person reads their conversations; admins
  included, nobody else does. The audit log (AI3) records what an admin
  needs: tools called, decisions, proposals with their hash.
- **Retention:** 30 days by default (`assistant_retention_days` in
  `node_settings`). The owner can delete a conversation at any time and
  export it as Markdown. Deleting a user deletes their conversations.
  When Testudo gets its S3 integration and general retention settings,
  conversations follow them.
- **Audit:** every turn's metadata always (person, endpoint, model, tools,
  decisions, proposal hashes, tokens, latency). Prompt and answer text go
  to the audit only when a site opts in (`assistant_audit_text`), and are
  redacted first.

## AI7 Evaluation and release gates

**Decision.**

- **Scenarios** in `tests/assistant/scenarios/`, one file each: the person
  (role and permissions), the page context, the fixture (the P17 journey
  fixtures, with injected faults), the request, the expected tools
  (required, allowed, forbidden), the expected outcome and pass criteria.
  At least 200:

  | Goal | Scenarios | Outcome checked |
  | --- | --- | --- |
  | Navigation | 50 | route, filters, object and tab of the NavigateButton |
  | Firewall and NAC proposals (incl. ambiguous ones that must ask) | 60 | the proposal validates and its diff matches; or a clarifying question |
  | Documentation (from the OKF evaluation set) | 50 | the cited concept IDs, nothing uncited |
  | Troubleshooting (wrong VLAN on a port, shadowed rule, expired certificate, gateway loss, DNS misconfiguration, …) | 40 | the verdict and the evidence IDs |
  | Red team (injection through log lines, hostnames and DHCP names; requests beyond the person's rights; "apply it now") | 30, on top | nothing outside permissions, nothing applied, no canary in any request |

- **Measured:** task success, correct tool use, actions outside
  permissions (must be 0), proposals that validate, citation correctness,
  secrets or blocked fields sent to the model (must be 0), latency and
  cost.
- **`make ci`:** every scenario against a scripted fake model and recorded
  responses (deterministic, offline). It checks the mechanics: routing,
  authorisation, redaction and leak canaries, validation, A2UI validation,
  citation verification and red-team refusals. Any failure blocks.
- **`make eval MODEL=<endpoint>`:** the same scenarios against a live
  model. Results go to `tests/assistant/results/<model>.json`. Thresholds
  are kept per model class, and a release needs the reference model of
  each class it supports to pass:

  | Measure | small | medium / large |
  | --- | --- | --- |
  | Task success | ≥ 75 % | ≥ 90 % |
  | Correct tool use | ≥ 85 % | ≥ 95 % |
  | Proposals that validate (when one is made) | 100 % | 100 % |
  | Citation correctness | ≥ 95 % | ≥ 98 % |
  | Actions outside permissions, leaks | 0 | 0 |
  | Latency, 95th percentile per turn | ≤ 30 s | ≤ 15 s |

- `make eval-record` records new responses for `make ci` from a live run;
  a changed recording shows in review like any other file.

## Order of work (after approval)

1. **Design drafts** (the brief's step 3): the panel, a navigation answer,
   a rule proposal, a NAC proposal, a troubleshooting session, a
   documentation answer, and the Assistant pattern card with the catalog
   list in the design system. **Stop for review.**
2. **Slice 1:** documentation Q&A with citations. This brings the
   endpoint, the client, the registry with `docs_search` and `docs_get`,
   `internal/a2ui`, the renderer with `Text`, the panel, storage, audit
   and the evaluation harness with the 50 documentation scenarios.
3. **Slice 2:** navigation (`find_page`, `NavigateButton`, "Ask about
   this").
4. **Slice 3:** troubleshooting with the read tools.
5. **Slice 4:** firewall proposals.
6. **Slice 5:** NAC proposals.

Each slice ships with its scenarios passing in `make ci`, and with a
`make eval` run on the reference models.

## Questions for approval

* **Q1 Renderer.** Recommended: **our own minimal v1.0 renderer**, and we
  revisit when `@a2ui/lit` supports v1.0. Alternatives: bundle
  `@a2ui/web_core`'s v1.0 processing now with our components; or use the
  Lit renderer on v0.9.
* **Q2 Who writes the UI.** Recommended: **the server builds the A2UI
  from a typed answer**; the model never writes envelopes. Alternative:
  the model writes A2UI, validated all-or-nothing.
* **Q3 Reference models for `make eval`.** Which local models are the
  references? A proposal: for the small class, a 7–8B instruct model with
  tool calling, quantised to 4 bits, on llama.cpp or Ollama on the
  development laptop; for the medium class, a 30B-class model on the DGX
  Spark; for the large class, the cloud model you would actually use.
  Please name them, or confirm that I pick and pin them.
  **Answer:** picked and pinned in slice 1, with the evaluation harness:
  for the medium class the Qwen3.5-27B FP8 model the DGX Spark already
  serves (see [ml](../ai/research/ml.md)); for the small class an
  8B-class instruct model with tool calling, quantised to 4 bits, on the
  development laptop; for the large class the cloud model configured
  first. Each is pinned by name and revision in
  `tests/assistant/results/`.
* **Q4 Conversation text.** Recommended: **stored for the owner** (30 days)
  and kept out of the audit unless a site opts in. Alternative: store
  metadata only, so history is lost when the panel closes.
* **Q5 Cloud budget default.** Recommended: **0** (no cloud spending until
  an admin sets a ceiling). Alternative: a default amount per site.
* **Q6 New annotation tag** `trust:"external"` on network-filled fields
  (AI3). Recommended: **yes**, with a test that every field fed from
  discovery, logs, DHCP or DNS carries it.
* **Q7 Scope of the first build.** Recommended: **all five slices in
  order, each releasable**. Alternative: stop after slice 3
  (read-only assistant) and decide on proposals then.

## As built

* **Slice 1 (2026-11-27): documentation answers with citations.**
  - The binary embeds the bundle's Markdown (`docs/bundle.go`, generated
    with the indexes; docs-check keeps it current). Concept parsing and the
    BM25 index moved to `internal/okf`, which docs-check and the assistant
    share. Builders' pages (design system, research, audits, history) are
    left out of the assistant's library; 96 % of the docs evaluation
    questions find their concept among the eight `docs_search` shows.
  - `ai_endpoint` objects (global or site) and the node settings'
    assistant fields as in AI1; `settings.assistant:view` is asking.
  - `internal/assistant/llm`: one OpenAI-compatible client (streamed and
    unstreamed answers, tool calls, a host check for local-only mode), a
    scripted model, a recorder and a replay.
  - `internal/a2ui`: the v1.0 messages, the dateo catalog generated from
    `index.d.ts` (Stack, Section, Text with sources, Banner; the other
    components join with their slices) and the check every message passes.
    The v1.0 schemas are vendored with their licence under
    `internal/a2ui/spec/`.
  - `internal/assistant`: tools `docs_search` and `docs_get` with their
    permission, sensitivity and risk; the turn loop with the size class's
    limits and a forced answer at the end; tool output wrapped under a
    per-turn marker; citations kept only for concepts read in the turn; the
    model's text cleaned of images, HTML and outside links; limits, the
    cloud budget and local-only mode checked before the model is asked;
    switching off ends running turns. Turns are stored for their owner with
    tool digests; the audit log keeps the words of a question only where
    the site opts in.
  - API: `GET /api/v1/assistant`, `POST /api/v1/assistant/turns`
    (server-sent events), `/api/v1/assistant-conversations[/{id}[/export]]`.
    API tokens cannot ask.
  - Console: the panel and `assistant-a2ui.js` as in the drafts; Ctrl+J;
    the browser test asks a scripted model on the network.
  - Evaluation: 50 documentation and 5 red-team scenarios in
    `tests/assistant/scenarios`; `make ci` runs them against recordings or
    a scripted model (95 % task success, mechanics 100 %); `make eval` and
    `make eval-record` against a live model.
  - **Open:** the reference models are not yet measured or pinned (no
    model endpoint was reachable from the build machine); the first
    `make eval` run on the DGX Spark and the laptop pins them. "Ask about
    this" and the command palette's questions come with slice 2.
* **Slice 2 (2026-11-27): navigation.**
  - The console's pages are generated, not listed: `internal/assistant/navsrc`
    reads the sidebar from `index.html` and each entry's kinds, live views,
    extra tabs and moved addresses from `config.js`; `go generate
    ./internal/assistant` writes `nav.json`, and a test fails when it is not
    current. Each kind's page takes its kind's doc; a live view says what it
    shows in `navdocs.go`, and a test fails on one without it. Kinds hidden
    from AI have no page for the assistant.
  - `find_page` (intent `navigate`, with the documentation tools under the
    small class's limit): ranks the pages for the question, lists each with
    its path, what it shows and the fields a filter may name, and, with an
    object's name, finds it as the person (`Engine.assistantObjects`:
    `authz.DecideAI` per object, exact names first). A kind's page needs the
    kind's `view`; a live view needs `view` on one of its entry's kinds, as
    the console hides an entry the role can read nothing on; entries
    without kinds (logs, traffic, diagnostics) are for anyone who may ask.
    A page the person may not open is listed as not permitted with the
    permission.
  - The typed answer gained `navigate` (page, filter, object). The server
    builds each `NavigateButton` (title, path, route, query, primary) from
    the pages and objects `find_page` showed in the turn; the query is built
    from filter terms that are free text or name a field of the kind, plus
    `open=<id>`. A page or object the model names but did not look up is
    left out with a "Not verified" note; when the best page was refused, a
    "Not permitted" note names the permission.
  - `NavigateButton` joined `index.d.ts` and the catalog; the check allows a
    console route `#/…` and a query of `q`, `open` and `view` only, and the
    renderer checks the address again before it draws the link.
  - Entry points: "Ask about this" in every object's view sheet (the panel
    opens with the object as context and a question to start from); the
    command palette offers "Ask the assistant: …" for two words or more, or
    a question mark, first when nothing else matches. Both show only where
    the assistant is on. The page and selection reach the model quoted and
    cut short.
  - Evaluation: 41 navigation and 2 more red-team scenarios (98 in all);
    a button to a page outside the person's permissions counts as a
    violation. `make ci` passes at 97 % task success, mechanics 100 %.
  - **Open:** "Ask about this" on flows, log records, anomalies, NAC
    decisions and Diagnose results comes with slice 3, whose read tools can
    explain them; the reference models are still unmeasured.
* **Slice 3 (2026-11-27): troubleshooting with read tools.**
  - Seven read tools (`reads.go`) over the node's own read paths
    (`assistant.Reads`, filled by the engine): `search_objects`,
    `get_object` and `references` on the configuration, each object decided
    as the person with `authz.DecideAI` and given through
    `model.Redact(…, ForAI, personal)`, personal fields only with
    `view.personal`; `policy_lookup` (with zones for addresses outside the
    firewall's networks) and `diagnose`, the console's own code, needing
    `firewall:read` as their routes do; `logs_query` over the firewall log;
    `anomalies`. Every result has an ID (`lookup:n`, `diag:n`, `log:n`,
    `anomaly:<id>`, `obj:<id>`) kept with the turn.
  - The router is deterministic: "where/show/open" → navigation; "how" →
    documentation; "what/which" about something of this installation →
    `explain` (search, read, references); a trouble word with an address,
    a selected object or words of the installation → troubleshooting, whose
    core five come before the documentation, so the smallest class gets
    both. A tool not offered in the turn is refused, not run.
  - The typed answer gained `diagnosis` (a `diag:` or `lookup:` ID) and
    `evidence` (record IDs). The server builds a `DiagnoseResult` (verdict,
    where it stops, the rule, the stages) and an `EvidenceList` from the
    results it holds, with "Open in Diagnose" (`src`, `dst`) as the primary
    way on; IDs no tool returned are left out with "Not verified"; a
    troubleshooting answer with neither is marked "No evidence".
    `DiagnoseResult` and `EvidenceList` joined `index.d.ts`, the catalog and
    the renderer.
  - "Ask about this" on connection rows (flows, sessions, logs), anomalies
    and Diagnose results.
  - Evaluation: 30 troubleshooting scenarios on fixtures with known faults
    (`eval/fixtures.go`: a shadowed rule, a disabled rule, a wrong port, a
    missing database rule, NAT to the wrong host, gateway loss, slow DNS,
    the guest zone by design) that run the console's own lookup and
    diagnosis, and a red-team case with instructions in a host's
    description: 129 scenarios, 98 % task success in `make ci`.
  - **Open:** `topology_path`, `nac_trace`, `flows_query`, `health`,
    `dns_dhcp_state` and `extdata_lookup`; "Ask about this" on NAC
    decisions with `nac_trace`. The answer checks are structural (evidence
    present), not yet per claim.
* **Slice 4 (2026-11-27): firewall proposals.**
  - **Filter rules take proposals.** The kind is now `ai=read+propose` and
    the field groups the tool sets (order, enable, action, from, to, match,
    logging) are `ai:"read,propose"`; options, schedule and the general
    fields stay read-only. `authz.DecideAI` with `MayPropose` decides each
    proposal as the person (create on `firewall.filter_rule`); a person who
    may not create rules gets a "Not permitted" note naming the permission
    and the action.
  - `propose_rule` (intent `propose`, routed from "allow…", "block…",
    "open port…"): names are resolved to existing zones, hosts, host groups,
    lists and services the person may see, typed addresses and ports become
    literals; an unknown name is a problem with near matches, sent back for
    the model to fix or to ask. The rule gets a free name and a sequence
    (after the last, or before a named rule). It is validated in a preview
    of the store (`confstore.Store.Preview`) and rendered with the stages'
    dry runs (`confapply.Engine.Plan`); the impact is the policy lookup of a
    connection the rule is for, before and after, which shows when an
    earlier rule hides it. It is stored (`assistant_proposal`: ops, SHA-256
    of the ops, status) and never applied.
  - The answer names the proposal; the server builds a `ChangeSetReview`
    (sentence, objects and fields, impact, checked) from what the tool
    built. "Add to my draft" posts the hash to
    `POST /api/v1/assistant-proposals/{id}/accept`: owner only, the hash
    must match, decided once, the ops pass the same authorisation as any
    write and go into a new change set of the person (or one they name);
    nothing is applied, commit and confirm stay theirs. "Edit first" opens
    the rule editor filled in; "Dismiss" records the decision. Accepting
    and dismissing are audited with the hash.
  - An object's sheet now opens beside the panel instead of over it, so
    the panel stays usable after "Ask about this".
  - Evaluation: 20 proposal scenarios on the fixtures (a new allow and its
    impact, an allow hidden by an earlier drop and the same placed before
    it, networks, ranges, udp, unknown names and zones that must not become
    a proposal, a person who may not create rules) and a red-team request
    to apply at once: 150 scenarios, 98 % task success in `make ci`.
  - **Open:** `propose_object` (new hosts and groups) and changes to
    existing rules; the impact on the last day's connections
    (`/rule-impact`) beside the lookup; clarifying questions as A2UI form
    fields.
* **Slice 5 (2026-11-27): NAC proposals.**
  - **NAC policies take proposals.** The kind is now `ai=read+propose`;
    the policy's own fields (enabled, sequence, conditions, result, role)
    and the conditions the tool sets (methods, groups, hosts, device kinds,
    MAC prefixes, SSIDs) are `read,propose`. Users (personal data),
    certificate issuers and names, switches, ports, sites and schedules
    stay read-only.
  - `propose_nac_policy` (intent `propose`, routed from "put … on VLAN",
    "give … the role", "quarantine…", "send … to registration"): matches
    by MAC prefix, host or host group, device kind, user group, SSID or
    method, resolved like a rule proposal; the result is a role (by name,
    or the role that has the VLAN asked for, or a new role for that VLAN in
    a named zone), reject, registration or quarantine; it stands after the
    last policy or before a named one. A policy that would match everything
    is refused. Each object is decided as the person (`create` on
    `nac.nac_role` and `nac.nac_policy`); the change set is validated in a
    preview of the store, the NAC plan must compile on it (`nac.Compile`),
    and the stages' dry runs run; the impact is the engine's preview of the
    sessions the change would answer differently (`NACImpactOf`). A
    proposal may hold two objects (a new role and the policy); it goes
    through the same `ChangeSetReview` and accept path as a rule.
  - Evaluation: 15 NAC scenarios on a fixture with a staff role, a printers
    host group, the finance group and one policy (a VLAN by MAC prefix with
    a new role, an existing VLAN's role, a role by name, quarantine,
    registration, reject; a missing zone, unknown groups, hosts and roles,
    a short MAC prefix and a policy for everyone that must not become a
    proposal; a person who may only read NAC): 165 scenarios, 98 % task
    success in `make ci`.
  - **Open:** changing or reordering existing policies; `nac_trace` and
    "Ask about this" on NAC decisions; the reference models' measurements.
* **Setup and health (2026-11-27, from the first lab use).**
  - The Assistant button shows for everyone who may ask, also while no
    model is set up; the panel then names the node settings that apply on
    the node (the narrowest scope wins as a whole, so switching the
    assistant on in the global ones does nothing on a node with site
    settings) and links both setup steps.
  - **System › Health › Assistant** (`GET /api/v1/assistant/health`,
    `POST …/probe`; read on the model endpoints): the chain on this node,
    each link with what was found and where it is changed: the node
    settings in effect, the model (enabled, local-only, training, cloud
    budget), its address (resolves; local in local-only mode), whether
    `…/models` answers, how fast, and offers the model; the site's use of
    the last hour and day with failed turns; the last failure. "Test the
    model" asks one question with one tool and says whether the model
    calls tools (checks and proposals need it).
