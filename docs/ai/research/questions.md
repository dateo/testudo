---
type: Reference
title: "AI research: open questions"
description: "The open questions of the AI research and the decisions taken on them."
status: draft
tags: [ai, research]
timestamp: "2026-11-26T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# AI research: open questions

Decisions Part 2 needs before the ADRs can be written. Each has a
recommendation; "Why" points to the evidence.

Already decided (2026-11-26): no further repositories to read; **no code
reuse** from the four code bases, patterns only.

## Decisions (Noah, 2026-11-26)

| # | Decision |
| --- | --- |
| Direction | **A: a lean assistant inside the binary, local first** |
| Q1 | Off until a model is configured; local endpoint first, cloud by explicit opt-in (recommended option taken with direction A) |
| Q2 | **One OpenAI-compatible client** |
| Q3 | **Yes:** a cloud model sees documentation, configuration and diagnostic results, never `sensitive:"personal"` fields or secrets; endpoints that may train on the data are refused |
| Q4 | **Must work across the whole range:** from local devices such as the development laptop (AMD Ryzen AI 7 PRO 350, 16 threads, 29 GiB RAM shared with a Radeon 860M iGPU, an NPU, no NVIDIA GPU) through an NVIDIA DGX Spark to cloud models. The laptop class is the floor: CPU/iGPU inference, small quantised models, so typed surfaces, few tools per turn and short contexts are required, and each evaluation threshold is recorded per model class |
| Q5 | **No dateo-wide format**; Testudo-only, tools generated in the binary |
| Q6 | **Stored locally** (node-local). Testudo will later get an S3 integration and retention settings in general; conversations follow those then |
| Q7 | **Audit required** for every turn and tool call. Default kept from the recommendation: metadata always, prompt and answer text only by opt-in |
| Q8 | **Yes:** local CI scripts (`make ci` with recorded responses and the fake model, `make eval` against a fixed local model) |
| Q9 | **Yes:** finish prompts 18 and 17 before Part 2 |
| Q10 | **No** alignment with molekai's change requests. A clean AI chat of its own, taking its references from A2UI (https://github.com/a2ui-project/a2ui), shadcn/ui (https://ui.shadcn.com/) and Libraries.dev (https://github.com/Jakubantalik/Libraries.dev). Notes: shadcn/ui and the Libraries.dev UI libraries are MIT; the Libraries.dev on-device models and kits are under a separate commercial model licence and are not used. Both are React/npm; Testudo takes them as design references or dev-time ports under the CSP, decided in the Part 2 design step |
| Q11 | Already handled by Noah |

## Q1. Where does the model run by default?

| Option | What it means | Trade-off |
| --- | --- | --- |
| **A. Off until a model is configured; local endpoint first** (recommended) | The assistant is disabled out of the box. The operator points it at an OpenAI-compatible endpoint on their LAN (vLLM, Ollama, llama.cpp server, LiteLLM). Cloud endpoints are a separate, explicit opt-in | No hardware burden on the appliance; works air-gapped with a model box; nothing leaves by accident |
| B. A local runtime on the appliance | Testudo ships or manages a small runtime (llama.cpp/Ollama) and a 3–8B model | Works out of the box offline, but needs RAM/GPU a firewall appliance usually lacks; quality of small models for proposals is unproven |
| C. Cloud by default | | Contradicts the offline-first rule; not recommended |

Why: all four code bases reach models over an OpenAI-compatible API and run
the model outside the application; none packages one. The only measured
local setup is a DGX Spark with ~120 GiB unified memory running 27–120B
models ([ml](ml.md)).

## Q2. Which providers?

Recommended: **one OpenAI-compatible client** (covers vLLM, Ollama,
llama.cpp, LiteLLM, and most cloud providers through their compatible
endpoints or a LiteLLM gateway). Native vendor APIs
only if you name one you want first-class. Is there a provider the company
already contracts with (molekai's probe used a Scaleway-hosted Qwen model)?

## Q3. What data may leave the appliance when a cloud model is enabled?

| Level | Sent to a cloud model |
| --- | --- |
| 1 | Documentation questions only; no installation data |
| **2 (recommended)** | Plus configuration objects and diagnostic results, **never** `sensitive:"personal"` fields (names, mail, usernames, MAC↔person links), never secrets |
| 3 | Plus personal data for people with `view.personal`, per a configured policy |

Recommendation: level 2 as the ceiling for cloud models, enforced as a
second ceiling in `authz.Feature`; withhold rather than pseudonymise (the
pseudonymise-and-restore machinery in security-engine is 81 files). Local
models follow the person's rights (level 3 behaviour) by default. Also: may
a cloud provider train on the data (molekai's `may_train` flag)? Default
recommendation: endpoints with `may_train` are refused.

## Q4. Budget and hardware for local models

What hardware should the assistant be designed and evaluated for?

* a) a separate GPU box on the LAN (which class: 24 GB, 48 GB, 120 GB?);
* b) the appliance itself (how much RAM, any GPU?);
* c) only cloud models in practice, local as a fallback.

This sets the reference model for the evaluation gates and the loop limits
(a 7–14B model needs fewer tools per turn and typed surfaces only). Please
also name a monthly cost ceiling if cloud use is expected, so per-user
quotas get sensible defaults.

## Q5. Which agent/skill format becomes the dateo standard?

Three exist: engine gRPC skill plugins, molekai's gRPC skill contract (host
not built), and agent `SKILL.md` folders for developer skills.
Recommendation: **none for Testudo now**; tools are generated in-binary from
the annotated model; a "skill" is a named recipe (prompt + tool subset +
answer checks) in Go. A shared standard is worth deciding only when a
second product needs to run the same skills. Do you want Testudo to
follow a dateo-wide standard, and if so who owns it?

## Q6. Conversation storage and retention

* Where: node-local SQLite (simple; a conversation is lost on fail-over) or
  the replicated store (follows the person across cluster members)?
  Recommended: **node-local**, owner-only, with tool digests instead of
  result bodies (molekai).
* Retention: recommended **30 days** default, configurable; export as
  Markdown by the owner.
* May admins read other people's conversations? molekai says no (owner
  only, admins included). Recommended: no; the audit log records tool calls
  and proposals, which is what an admin needs.

## Q7. What is recorded in the audit?

Recommended: every turn's **metadata** (person, model, tools called,
arguments redacted by annotation, decisions, proposals with their hash,
tokens, latency) in Testudo's hash-chained audit; prompt and answer
**text only by explicit opt-in** per site, redacted. security-engine records
full payloads by default; molekai metadata only.

## Q8. Evaluation gate without CI runners

There are no GitHub Actions runners (`make ci` locally is the gate). Part 2
asks for an evaluation that blocks a release. Recommended:

* `make ci`: the scripted fake model and recorded responses (deterministic,
  offline, every scenario's tool calls and validations), leak tests, red-team
  cases;
* `make eval`: the same ≥ 200 scenarios against a fixed local model, run
  before a release; thresholds recorded per model in the repo.

Is a fixed local model available to run `make eval` on (see Q4)?

## Q9. Order relative to prompts 16, 17, 18

Slice 1 (documentation Q&A) needs the OKF bundle from prompt 18, which is
approved but not built; troubleshooting evaluation needs prompt 17's
journey fixtures. Options: (a) finish P18 (and P17) first, then Part 2
**(recommended)**; (b) start Part 2's ADRs and design now in parallel,
implement slice 1 once the bundle exists; (c) build slice 1 on today's
`docs/` and migrate.

## Q10. Design system alignment with molekai

molekai already filed chat components (ConversationThread, Message, Trace
and others) as change requests to the shared dateo design system. Should
Testudo's Assistant pattern build on those requests (recommended, one set
for both products), or define its own first?

## Q11. Findings in the analysed repositories

Not decisions for Testudo, but worth passing to their owners:

* `ml/openwebui-gdx-spark-setup/litellm-config.yaml` has
  credentials inline in an MCP URL (committed);
  `security-engine:deploy/litellm-<pseudo>/config.yaml` has one literal
  `Authorization` header (not inspected).
* security-engine: the MCP `script_run` tool runs unsandboxed with access to
  secrets (`pkg/mcp/workflow_tools.go:77-109`); the proposer of an endpoint
  action can approve it themselves (`pkg/mcp/approvals.go:342-368`); some
  gates fail open (`pkg/mcp/flow_policy.go:10-14`, `view_gates.go:15-18`).
* skill-osint: the audit never records who asked
  (`pkg/mcpserver/tools.go:84-94`); hashed-email lookups to personal
  sources run by default despite the README.

Should these go to the platform team, and through which channel?
