---
type: Reference
title: "AI research: patterns to adopt and to avoid"
description: "Patterns from the four code bases that Testudo adopts, and the ones it avoids."
status: draft
tags: [ai, research]
timestamp: "2026-11-26T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# AI research: patterns to adopt and to avoid

What the four code bases teach, judged against Testudo's goals (navigation,
firewall and NAC proposals, documentation answers, troubleshooting) and
constraints (single Go binary, offline first, annotated model, one
authorisation function, change sets with commit-confirm, strict CSP).
Nothing here is copied code; each pattern is to be reimplemented.

## Adopt

### Permissions and data

1. **One tool surface, reached in-process, with the caller stamped on
   every call.** The chat and outside agents use the same tools; each call
   carries the authenticated person, so authorisation happens in one place.
   `molekai-web:internal/mcp/inprocess.go:34-85`. In Testudo: every tool
   call goes through `authz.DecideAI` with the session's principal.
2. **A ceiling on what AI may see, on top of the person's rights.**
   molekai narrows per AI purpose (internal vs external model,
   `molekai-web:internal/licensing/licensing.go:1-14`). Testudo already
   has the richer form: kind and field `ai` exposure, `ai_risk`, and a risk
   ceiling per feature (`internal/authz/ai.go`).
3. **Annotation-driven redaction, failing closed.** security-engine's
   pseudonymisation walks struct tags (`conf`, `attr`, `treat`;
   `security-engine:pkg/<pseudo>/doc.go:16-62`) and panics on an unclassified
   free-text field (`security-engine:pkg/mcp/freetext_fields.go:43-51`).
   Testudo's `model.Redact(…, ForAI)` and the reflection test are the same
   idea; keep "unannotated = build fails".
4. **Every outbound destination is registered.** Each model endpoint is
   declared as guarded or exempt with a written reason; an unregistered
   destination is an error, and a test scans for raw HTTP clients
   (`security-engine:pkg/egress/egress.go:24-28,129-142`). In Testudo: only the
   local model is registered by default; a cloud endpoint needs an explicit
   opt-in object with a reason, visible in the audit.
5. **Credentials never reach any model**, not even one cleared for real
   data (`security-engine:pkg/<core>/llm/guard.go:139-173`).

### Agent loop

6. **Bounded loop with refusal results.** Limits on rounds, calls per
   round, calls per turn and nesting; a call over the limit gets a refusal
   as its *result* (the model can adapt), then one final call without tools
   (`security-engine:pkg/<core>/module/chat.go:929-1321`,
   `molekai-web:internal/chat/loop.go:156-191`). Both settle on 24 calls per
   turn; small local models need lower numbers.
7. **Big results behind handles.** Results over a budget are stored and
   the model gets a preview plus a handle it can page
   (`security-engine:pkg/mcp/tools.go:622-640`). Budgets shrink the largest key
   first, keep the instruction, and list `truncated_fields`; totals travel
   next to capped lists (`skill-basics:pkg/skill/shared.go:778-836`).
8. **Progressive tool disclosure.** 76 tool schemas cost about 25.9k tokens
   every round in security-engine
   (`security-engine:docs/superpowers/specs/2026-10-01-progressive-tool-disclosure-research.md`).
   Attach a small core set and a `load_tools` tool; build the guidance only
   from what is attached. Essential for local models with 32k context.
9. **Results carry evidence plus an instruction**, with entity tags the
   UI turns into links (`skill-basics:pkg/skill/shared.go:624-643`).

### Answers and uncertainty

10. **Verified citations.** The UI links an id only if a tool returned it
    in this turn (`security-engine:pkg/<core>/module/chat_asset_verify.go`,
    `molekai-web:internal/chat/links.go:12-17`); grounded synthesis checks
    each sentence's citation in code and publishes nothing if nothing
    survives (`cve-enrich:pkg/skill/grounded.go:17-27`). For Testudo: OKF
    concept ids and object UUIDs.
11. **Answer checks the model never sees.** A skill declares claims that
    need evidence and the host checks the final answer
    (`remediate_asset.go:480-497`); naming forbidden words in the prompt made
    the model use them more. For troubleshooting: "the firewall blocks it"
    without a policy-lookup result is rewritten or flagged.
12. **Honest "undetermined".** When a read failed, say "undetermined", not
    "no", and report gaps (`detection-rule:pkg/skill/coverage.go:203-216`).

### Changes

13. **Draft → production validators → retry → the UI applies.**
    security-engine's editor drafts deterministically, runs the production
    validators, retries with the problems, and hands a draft to the UI
    (`security-engine:pkg/<core>/module/chat_editor.go:1-14`). compliance-docs
    checks each part of a model draft and rejects the failing ones with
    reasons (`compliance-docs:block_draft.go:287-336`). In Testudo: proposal
    → confapi validation → render + `nft -c` → impact preview → draft change
    set; commit-confirm stays with the person.
14. **The model never holds anything executable.** It gets an opaque id;
    an approval is bound to person, action and a hash of the exact
    parameters, single use, short-lived, and the card re-reads the stored
    record so injected text cannot disguise the target
    (`security-engine:pkg/mcp/approvals.go:33-49,120-128`,
    `security-engine:pkg/<core>/module/ar_approvals.go:108-128`).
15. **Taint flow gate.** Once untrusted content (logs, hostnames, DHCP
    names, web pages) enters a turn, anything beyond reading in that turn
    needs a person (`security-engine:pkg/<core>/module/chat_flowguard.go:61-103`).
    A tool whose output schema has no free text does not taint
    (`security-engine:pkg/flowguard/typed.go`). Testudo proposes only, so the
    gate guards *proposals* and navigation to destructive pages.

### A2UI

16. **The model asks for a surface; the server builds it.** molekai's
    `render_ui{surface kind, ids, …}`: the server re-reads every id as the
    caller, builds the components, validates the envelope against the
    catalog and drops what the caller cannot read
    (`molekai-web:internal/chat/a2ui/a2ui.go:153-281`). Small models stay
    reliable, and no free-form UI exists to attack.
17. **One catalog table drives validation, guidance and tests**, so the
    model is never offered what the check refuses
    (`security-engine:pkg/a2ui/catalog.go:217-258`).
18. **All or nothing, with located problems.** An invalid message shows
    nothing; the model gets up to 15 problems with paths and tries again or
    answers in text (`security-engine:pkg/<core>/module/chat_a2ui.go:106-118`).
19. **Actions are untrusted selectors.** A pressed button selects among
    options the server stored; the server writes the follow-up message
    itself and runs it with the normal gates
    (`molekai-web:internal/chat/a2ui/ui.go:530-647`).
20. **Store the surface's ids, rebuild on reload as the caller**
    (`molekai-web:internal/chat/a2ui/ui.go:639-690`): a stored conversation
    never shows data the person can no longer see.

### Quality

21. **Scripted fake model in CI** (an OpenAI-compatible httptest server)
    plus **leak tests** with a restricted user that check what is sent to
    the model, streamed and stored (`molekai-web:internal/llm/llmtest/fake.go`,
    `molekai-web:internal/chat/leaks_test.go:1-30`).
22. **Golden files pin every tool call** of a scenario
    (`skill-basics:pkg/skill/golden_test.go:18-22`); gold set with replay
    of stored answers (cve-enrich).
23. **Deterministic capability probe** to grade a configured model before
    use (`security-engine:pkg/<core>/llm/probe/eval.go:16-60`).
24. **Confidentiality gate in model selection, with a recorded decision**
    (`security-engine:pkg/<core>/llm/selector.go:189-240`).

## Avoid

| Pattern | Seen in | Why not |
| --- | --- | --- |
| AI acts with the person's full rights | security-engine `chat_tools.go:75-118` | Testudo's rule is rights ∩ AI exposure |
| Fail-open gates: unlisted tool = "trusted read", unstamped caller skips view gate | security-engine `flow_policy.go:10-14`, `view_gates.go:15-18` | A tool without annotations must not exist |
| Self-approval; approvals held in memory only | security-engine `approvals.go:342-368` | Testudo already forbids approving one's own request (PAM rule) |
| Writes without confirmation in a "clean" turn | security-engine `flow_policy.go:45-53` | Testudo: proposals only, always |
| Full prompt/response payloads recorded by default | security-engine `docs/ai-session-recording.md:3-12` | Conflicts with the secrets rule; metadata by default |
| Unsandboxed script tool with secret access | security-engine `pkg/mcp/workflow_tools.go:77-109` | No code execution tool at all |
| Plugin binaries pulled from a registry at runtime | engine skills `skill_plugin_discovery.go:50-80` | Breaks single binary and offline |
| All skill descriptions in every system prompt | security-engine `chat_capabilities.go:45-77` | Token cost; use disclosure |
| No host-side schema validation of tool input | `skillschema.go:7-12` | Validate every argument against the generated schema |
| Retries without backoff | security-engine `pkg/<core>/llm/retry.go:131-171` | Use bounded backoff, only before the first token (molekai) |
| Prompt-injection defence by instruction only | molekai `internal/chat/prompt.go:24` | Delimit untrusted text and gate on taint |
| Tool-argument summaries in an audit that claims no conversation text | molekai `internal/mcp/audit.go:51-110` | Audit must match what it claims; redact arguments by annotation |
| Unsanitised Markdown into `innerHTML` | ml `static/chat.html:155` | Testudo's CSP and A2UI catalog replace it |
| Credentials in a config URL | ml `litellm-config.yaml` | Secret store only |
| The same model judging its own answers | security-engine, ml | Separate, fixed judge or deterministic checks |
| Pseudonymise-and-restore round trip (81 files) as the main privacy tool | security-engine `pkg/<pseudo>` | Offline local model makes it unnecessary; for a cloud opt-in prefer *withholding* fields by annotation |

## Recommendations where the code bases disagree

* **A2UI authoring:** server-built surfaces from a typed `render_*` call
  (molekai) for every surface the four goals need; the security-engine-style
  free-form validator stays as the safety net and for later, richer
  surfaces. Reason: local models, smaller attack surface, and Testudo's
  surfaces (proposal review, diagnose result, navigate button) are
  structured anyway.
* **Skills:** in-process Go tools generated from the annotated model and
  the API (pattern 1), not plugin binaries. A skill, where needed, is a
  named recipe (prompt + tool subset + answer checks), not a process.
* **Privacy for cloud models:** withhold by annotation (`ai:"none"`,
  `sensitive`) and refuse, rather than pseudonymise and restore.
* **Recording:** structure and decisions always, content only by opt-in,
  in Testudo's hash-chained audit, never dropping records silently.
