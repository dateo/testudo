---
type: Reference
title: "AI research: summary"
description: "Summary of the AI research (part 1 of the AI integration): the files, the findings and the recommended direction."
status: draft
tags: [ai, research]
timestamp: "2026-11-26T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# AI research: summary

Part 1 of the AI-integration prompt, 2026-11-26. Read-only analysis of four
internal code bases; nothing in them was changed. No code is reused
(decision of 2026-11-26); everything is a pattern to reimplement.

## Files

| File | Content |
| --- | --- |
| [inventory.md](inventory.md) | What the four paths contain, reading plan |
| [security-engine.md](security-engine.md) | the platform's engine: the most mature AI stack (agent loop, ~200 MCP tools, A2UI, safety, pseudonymisation) |
| [skill-plugins.md](skill-plugins.md) | Nine skill plugins: format, selection, proposals, GDPR gate |
| [molekai.md](molekai.md) | molekai-web: the closest match to Testudo (Go binary, policy model, dateo, A2UI) |
| [ml.md](ml.md) | Python prototype and the vLLM model box |
| [comparison.md](comparison.md) | 15 topics × 4 code bases |
| [patterns.md](patterns.md) | Adopt / avoid, with recommendations where they disagree |
| [reuse.md](reuse.md) | Designs to reimplement, open-source parts to take, formats |
| [testudo-fit.md](testudo-fit.md) | Mapping onto Testudo's constraints and groundwork |
| [use-cases.md](use-cases.md) | Ranked use cases with data, permissions, risk |
| [questions.md](questions.md) | Decisions needed before Part 2 |

## Most important findings

1. **Nobody uses RAG; everyone verifies citations in code.** All four feed
   the model through tools only, and the UI links an id only if a tool
   returned it in this turn. For Testudo: answer from the OKF bundle by
   progressive loading, cite concept ids, verify them; no vector store.
2. **A2UI v1.0 is proven in Go twice, in two styles.** security-engine lets the
   model write envelopes and validates them all-or-nothing; molekai lets
   the model name a surface *kind* and ids, and the server builds and
   validates the UI as the caller. The second suits small local models and
   leaves no free-form UI to attack. The spec is "Current" (last updated
   2026-06-08), its SDKs are pre-1.0; pin a schema revision.
3. **The safety ideas worth taking are mechanical, not prompt-based:** a
   ceiling on what AI may see per purpose (molekai), a taint gate once
   untrusted text enters a turn, approvals bound to a hash of the exact
   change, a registry of every outbound model endpoint, credentials never
   sent to any model (security-engine). security-engine's weaknesses (AI with the
   user's full rights, fail-open gates, self-approval, full payloads
   recorded by default) are what Testudo's annotations and change sets
   already prevent.
4. **No one has built "AI proposes a configuration change set".** The
   nearest are security-engine's editor (draft → production validators → retry
   → the UI applies) and compliance-docs' part-by-part draft check. Testudo
   builds this new on its own change sets, with `nft -c` and impact preview.
5. **Testudo's groundwork is ahead of all four:** `authz.DecideAI`,
   `ai.json`, `model.Redact(ForAI)`, drafts with commit-confirm, Diagnose
   and policy lookup exist. Missing are the model client, generated tools,
   loop, A2UI both sides, store, audit wiring and evaluation; the docs
   slice depends on prompt 18's bundle.

## Directions for Testudo

| Option | Shape | For | Against |
| --- | --- | --- | --- |
| **A. Lean in-binary assistant, local-first (recommended)** | One Go service in the binary; OpenAI-compatible client to an operator-configured endpoint (off until configured); tools generated from `ai.json`; server-built A2UI surfaces from typed `render_*` calls, security-engine-style validator as safety net; vanilla renderer under the CSP; withhold-by-annotation for cloud opt-in | Fits single binary, offline, annotations; small attack surface; works with 7–14B models | Richer free-form UI later needs more catalog work; no pseudonymisation for cloud models (withholding instead) |
| B. Full security-engine-style stack | Model writes A2UI freely; large tool catalogue with disclosure; pseudonymise-and-restore for cloud models; skill recipes | Most expressive; cloud models can see more data safely | Large (security-engine's chat alone is ~29k lines plus 14k for pseudonymisation); needs strong models; more to evaluate and secure |
| C. External gateway | Testudo exposes an MCP server; an outside agent (LiteLLM, Open WebUI or a desktop agent) does the chat | Little to build in Testudo | Breaks the integrated UX, A2UI and offline goals; permissions and audit split across systems |

## Decisions

Answered on 2026-11-26; see [questions.md](questions.md#decisions-noah-2026-11-26).
In short: direction A; OpenAI-compatible client; cloud models never see
personal fields or secrets; works from a laptop-class device (no NVIDIA
GPU) through a DGX Spark to cloud; Testudo-only tool format; conversations
stored locally; audit required; local CI scripts as the gate; prompts 18
and 17 come first; a clean chat UI referencing A2UI, shadcn/ui and
Libraries.dev.

## Open questions as asked (details in [questions.md](questions.md))

1. Default model location: off until configured, local endpoint first?
2. Providers: one OpenAI-compatible client, or a native API first-class?
3. Data a cloud model may see: docs + non-personal configuration (no
   personal fields, no secrets)?
4. Target hardware and cost ceiling for local and cloud models.
5. dateo-wide agent/skill format, or none for Testudo now?
6. Conversation storage (node-local vs replicated), retention, admin access.
7. Audit: metadata always, text only by opt-in?
8. Evaluation gate: `make ci` with recorded responses + `make eval` on a
   fixed local model?
9. Order: finish prompts 18 (and 17) before Part 2?
10. Build the Assistant pattern on molekai's design-system change requests?
11. Pass the security findings in the analysed repos to their owners?
