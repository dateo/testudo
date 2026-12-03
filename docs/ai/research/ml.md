---
type: Reference
title: "ml: AI integration"
description: "How the ml code base integrates AI: models, serving and evaluation."
status: draft
tags: [ai, research]
timestamp: "2026-12-03T14:15:21Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# ml: AI integration

Snapshot 2026-11-26. Read-only analysis. The folder `ml` holds two Git repos:

- `openwebui-gdx-spark-setup`, commit 84ba631 (2026-11-16)
- `chat-prototype`, commit 7bff53f (2026-09-24)

Neither repo has a licence file. All findings are patterns to reimplement, not code to copy. Committed `.pyc` files and `.env*` contents were ignored. Config files were read for structure only.

## Summary

- `openwebui-gdx-spark-setup` is a self-hosting recipe for one NVIDIA DGX Spark (GB10, ~120 GiB unified memory). It runs vLLM containers that serve an OpenAI-compatible API.
- The recipe has three one-at-a-time models: Qwen3.5-27B FP8, gpt-oss-120b MXFP4 and Qwen3-Coder-30B-A3B NVFP4. Only one runs at a time because they share one port.
- Despite the repo name, the current compose file contains no Open WebUI and no LiteLLM service. The README and `start.sh` are stale.
- `chat-prototype` is a Python prototype: a FastAPI chat endpoint over a LlamaIndex `FunctionAgent`. It has 9 read-only OpenSearch tools (accounts, devices, CVEs), German answers with a source line, and in-memory sessions.
- Quality is checked by a DeepEval GEval "correctness" test run against 10 hard-coded Q&A pairs, judged by a local model. MLflow auto-logs the model calls.
- AI is the core of both repos. There is no safety layer: no approvals, no injection defence, no auth, no redaction.
- `decision_board.html` is a static mock-up. Nothing in it is generated or model-driven.

## 1. Purpose and users

- `chat-prototype` is an IT-support / asset / vulnerability assistant for system administrators (`chat-prototype:app/tool_calling_agent.py:17-35`, `chat-prototype:README.md:1-10`). AI is the whole product. Its data is a separate OpenSearch inventory.
- `openwebui-gdx-spark-setup` is internal infrastructure that hosts models for CVE enrichment and "engine skill-plugin regression" comparisons (`openwebui-gdx-spark-setup:docker-compose.yaml:79,178`).
- The README claims it is for Open WebUI + LiteLLM (`openwebui-gdx-spark-setup:README.md:7`). The compose file does not contain either. LiteLLM exists only as a config file.

## 2. Stack

| Aspect | `chat-prototype` | `openwebui-gdx-spark-setup` |
|---|---|---|
| Language / framework | Python 3.12, FastAPI, uvicorn, LlamaIndex 0.14 `FunctionAgent`, fastmcp and mcp in requirements (`requirements.txt`) | Docker Compose; vLLM image `nvcr.io/nvidia/vllm:26.04-py3`, `platform: linux/arm64` (`docker-compose.yaml:27-28`) |
| Deployment | One Docker image (`Dockerfile`), pushed to Harbor by GitLab CI templates (`.gitlab-ci.yml`) | Compose on the Spark host |
| Observability | MLflow | json-file logs with rotation |
| Licence | None | None |

- `requirements.txt` is a full `pip freeze` of about 190 pinned packages. It includes `mlflow`, `deepeval` (not listed), `scikit-learn` and `matplotlib`, so the image is heavy.
- `docker-compose.yml` in `chat-prototype` starts only a demo OpenSearch and its Dashboards, not the app.

## 3. Model access

**Hosting (code)**

- vLLM serves an OpenAI-compatible API on `${BIND_ADDRESS:-127.0.0.1}:${API_PORT:-8000}` (`docker-compose.yaml:45-46`).
- There are three models as compose services:

| Service | Model | Quantization | Notes (`docker-compose.yaml`) |
|---|---|---|---|
| `qwen` | `Qwen/Qwen3.5-27B-FP8`, served as `technical-de` | FP8 weights from the checkpoint | Default service, `--gpu-memory-utilization` 0.65, thinking off |
| `gpt-oss` (profile `oss`) | `openai/gpt-oss-120b` | MXFP4 | Weights ~61-65 GiB of ~120 GiB; needs 0.75 GPU memory |
| `qwen-coder` (profile `coder`) | `NVFP4/Qwen3-Coder-30B-A3B-Instruct-FP4` (community checkpoint; commit pin recommended) | NVFP4 | 0.65 GPU memory |

- The three share the same host port, so a second one fails to start. A comment calls this deliberate protection against OOM (`:23-25`).
- Shared knobs:
  - `--max-model-len` 32768, `--max-num-seqs` 2, `--max-num-batched-tokens` 4096
  - `--enable-chunked-prefill`, `--enable-prefix-caching`
  - `--enable-auto-tool-choice` with parsers `qwen3_coder` / `openai`
  - reasoning parsers `qwen3` / `openai_gptoss`
- `--no-enable-log-requests` is set, with the comment "prompts carry asset and vulnerability data; keep them out of the logs" (`:127`).
- The API key is required through `${VLLM_API_KEY:?...}` from `.env` (`:95`). `.env.example` lists three variable names: a Postgres password, a LiteLLM master key and a Hugging Face token. Values were not read.
- Offline-related settings are the HF cache volumes and `HF_HUB_DISABLE_TELEMETRY` / `VLLM_NO_USAGE_STATS`. There is no explicit offline mode. The first start downloads weights from Hugging Face, and the health-check `start_period` is 20 minutes.
- The README claims vLLM with NVFP4 gives ~50 tokens/s versus ~20 tokens/s for BF16 on Ollama (`README.md:3-5`). This is a claim only; no benchmark is in the repo.

**Provider abstraction**

- `chat-prototype` talks to any OpenAI-compatible endpoint through `OpenAILike`. The URL, key and model name come from the env vars `OPENAI_BASE_URL`, `OPENAI_API_KEY` and `AGENT_MODEL_NAME` (`tool_calling_agent.py:131-141`). The defaults are a LAN IP and `kaitchup/Qwen3-4B-NVFP4`.
- `litellm-config.yaml` has a `model_list` with one model, an `openai/...` route to the vLLM container, with 600 s timeouts. It also holds a dotprompt system prompt and an MCP server entry. The MCP URL contains inline basic-auth credentials (structure noted, not read). This is a bad pattern.
- Not present: retries, fallbacks, rate limits and streaming. `/chat` is a blocking JSON call (`chat-prototype:app/app.py:273-285`).

## 4. Agent loop

- **Delegated to the framework.** `FunctionAgent(tools=[...], llm, system_prompt)` and `agent.run(user_msg, ctx)` (`tool_calling_agent.py:150-163,214-215`).
- **No own code for these:** planning, iteration cap, stop criteria and approvals.
- **Threading.** The agent runs on its own asyncio loop in a daemon thread. FastAPI worker threads submit work through `run_coroutine_threadsafe` (`:166-232`). The workaround exists because `Context` needs a running loop.
- **Legacy loop.** `basic_chat_handler.py:326-395` is a hand-written, two-step loop:
  1. One chat call with `tools`.
  2. Run only the first tool call.
  3. A second call with the result pasted into the user message.
- That file is dead code. It imports `app.opensearch_tools`, which does not exist in the repo.
- **Tool-calling setup.** The vLLM tool parser (`qwen3_coder`) and `is_function_calling_model=True` do the work. A 4B NVFP4 model is the default, so reliability is probably limited (guess).

## 5. Tools

- **Format.** Plain Python functions with docstrings, passed straight to `FunctionAgent` (LlamaIndex builds the schema from the signature and docstring). There is no manifest, no versioning and no discovery. The tool list is hard-coded (`tool_calling_agent.py:150-160`).
- **Docstring style.** Each docstring ends with "Use this tool when asked for: ...". It works as routing text for the model (`all_tools.py:76-90`).
- **Tools.**
  - Accounts and devices (`all_tools.py`): `get_entries_by_display_name`, `get_entries_by_hostname`, `get_all_assets`, `get_stale_accounts`.
  - Vulnerabilities (`vuln_tools.py`): `get_devices_with_vulnerabilities`, `get_vulnerabilities_for_hostname`, `get_cve_details`, `get_cve_references`, `get_top_exposures`. `get_vulnerability_summary` is commented out.
  - All 9 registered tools are read-only OpenSearch queries.
- **Validation.** None beyond Python types. `get_top_exposures` takes `size` as a string and falls back to 20 on a bad value (`vuln_tools.py:656-690`).
- **Result shape.** Mixed.
  - Some tools return raw OpenSearch hits as pretty JSON (`all_tools.py:106,128`).
  - Others return finished German text that ends with "Quelle: LDAP/AD" or "Quelle: Netzwerk-Inventar" (`all_tools.py:17-18,264`).
- **Truncation.** Only by `size` / `max_examples`. `get_all_assets` can return up to 10,000 names (`DEFAULT_SIZE`).
- **Errors.** Returned as plain strings to the model.
- **Mock data.** `data/vuln_mock_data.json` has the shape of an OpenSearch response: `took`, `timed_out`, `_shards`, and `hits.hits[]` with `_index`, `_id`, `_score`, `_source`, `fields` and `inner_hits`.

## 6. MCP

- `chat-prototype` declares `fastmcp` and `mcp` in requirements, but no code in the repo uses them.
- `litellm-config.yaml` registers one MCP server named `<product>` over HTTP at `/mcp`, with a 30 s timeout. The dotprompt tells the model to "use the platform mcp tool calls". The server itself is not in these repos.
- Auth is inline in the URL (see section 3), which is a pattern to avoid.

## 7. Knowledge and context

- No RAG, embeddings, vector store or chunking. The `llama-index-embeddings-openai` and `llama-parse` packages are installed but unused.
- "Knowledge" is the live OpenSearch query results. Citation is a coarse source label (system name) in the answer text, forced by the system prompt (`tool_calling_agent.py:25-27`) and by the tools' text output.
- A CVE tool is asked questions about the vendor and mitigations. The README example questions imply the model fills in from training data (guess). There is no stale-knowledge handling.

## 8. Prompts

- The system prompt is a German Python string constant in `tool_calling_agent.py:17-122`.
  - It has 7 rules, including "answer only from tools", a fixed fallback sentence, and a two-part answer format (answer + source).
  - It also has about 12 few-shot examples and formatting hints.
  - It is versioned only through Git. There are no templates.
- A second prompt lives in `litellm-config.yaml` as a LiteLLM dotprompt (English, temperature 0.2, a "Tier-3 IT Support Agent" persona, rules for code blocks and one clarifying question).
- Prompt tests: the eval set only (section 11).

## 9. Memory and state

- Per-session `Context` objects live in a process-local dict keyed by `session_id` (`tool_calling_agent.py:188-209`). There is no persistence, no expiry and no cap, so memory grows without bound. A restart loses everything.
- The browser makes a random session ID, keeps it in `localStorage`, and a "new chat" button makes a new one (`static/chat.html:142-190`).
- The session ID is client-supplied and unauthenticated. Anyone who guesses an ID gets that session's context. There is no user or tenant separation.
- No long-term memory.

## 10. Safety and permissions

Nothing is implemented. Details from the code:

- **Auth.** None on `/chat`. CORS allows all origins with credentials (`app/app.py:246-252`).
- **Rights.** The agent has one global OpenSearch connection with no per-user rights. The result is tool-level read-only by construction, since the 9 tools only query.
- **Confirmation.** Not needed today because there are no write tools.
- **Prompt injection.** No defence. Raw documents (hits) go straight into the model context. The `/chat` input is unvalidated beyond "not empty".
- **Wildcard queries.** User text is placed into an OpenSearch wildcard (`*value*`, `all_tools.py:55-65`). This is query-parameter injection and a potential heavy query (guess).
- **Redaction.** None.
- **Audit.** Only MLflow autolog of OpenAI calls (`tool_calling_agent.py:125-127`).
- **Positive points.** The vLLM setup bans request logging for sensitive prompts, and the system prompt demands a fixed refusal ("I cannot answer this with the available tools").
- **Reported risk, not code.** The optional `autoheal` service mounts the Docker socket, which the compose file itself flags as root on the box (`docker-compose.yaml:224-226`).
- **Hard-coded mock data.** `decision_board.html` and the eval expectations contain real-looking names and device names (not reproduced here).

## 11. Evaluation

- `evals/correctness.py` is a script, not a test suite. At import time it runs the agent on each question, then scores everything with DeepEval.
- **Data set.** 10 hard-coded items with `inputs.question` and `expectations.expected_response` (`:46-121`). Topics:
  - small talk
  - a person's job title, account status, phone, last logon
  - devices of a person
  - device count
  - an IP address
  - iPhones in the network
  - stale accounts
- The expected answers include the source line and exact figures, so they are tied to one snapshot of the data (device count, dates). The test needs the live OpenSearch and breaks when the data changes.
- **Metric.** One GEval "correctness" criterion in German. It says to be correct if meaning and facts match and to ignore wording and format. The threshold is 0.5 (`:144-157`).
- **Judge.** A wrapper `LocalOpenAICompatLLM(DeepEvalBaseLLM)` points at the same OpenAI-compatible endpoint, `temperature=0`. Judge and subject can be the same model, which is a weak setup (default model name `llama3.1`, `:11`).
- **Not covered.**
  - Tool selection and argument checks. There is no trace assertion on which tool was called.
  - Refusal and unanswerable cases.
  - Injection cases.
  - Latency, cost and variance across runs.
  - Pass/fail gating in CI. The CI file runs only Sonar and the Harbor release (`.gitlab-ci.yml`).

## 12. Observability and cost

- MLflow with `mlflow.openai.autolog()`. Tracking URI from `MLFLOW_TRACKING_URI`, experiment "obsaniochat-3" (`tool_calling_agent.py:125-127`). The legacy handler creates a run per request.
- Whether prompts and answers are redacted is not stated. MLflow autolog stores them by default (guess).
- No budgets, no token accounting, no cost tracking. The cost is zero per token because the hardware is local.

## 13. Configuration and deployment

- All config comes from env vars and defaults. Some defaults hard-code LAN IPs.
- **Spark hardware needs (code and comments).**
  - ARM64, Blackwell GB10, ~120 GiB unified memory (`docker-compose.yaml:134-136`).
  - Qwen3.5-27B FP8 is the default and runs at 0.65 of GPU memory.
  - gpt-oss-120b needs ~61-65 GiB for weights alone.
  - Qwen3-Coder-30B-A3B NVFP4 runs at 0.65.
  - Two concurrent sequences and a 32k context.
  - Host IPv6 is off in the container to avoid download stalls.
  - Stop grace is 90 s.
- Runtimes: vLLM (compose) and Ollama (chat-prototype README quick start). The chat README says "vLLM/Ollama" at the same endpoint, but the default port `11434` is Ollama's and `8000` is vLLM's (`tool_calling_agent.py:132` versus `README.md:8`).
- The Dockerfile is a single `python:3.12-slim` image served by uvicorn on port 8000. No health endpoint, no non-root user.
- **Stale or inconsistent items.** `start.sh` starts `vllm-review`, `vllm-tester`, `vllm-summarizer` and `litellm`, none of which exist in the compose file. The litellm config points at a `vllm-Qwen3-Coder` host that does not match the compose container name `vllm-qwen-coder`. The README says `pip install fastapi uvicorn ollama` and `python app.py`, which does not match the real layout (`app/app.py`, imported as a package).

## 14. UX

- `static/chat.html` is a plain chat page. It posts `{message, session_id}` to `/chat` and renders the reply with `marked.parse` into `innerHTML` (`chat.html:155-158`). The marked library comes from a CDN. Because the model output is rendered as HTML without sanitising, this is an XSS risk through injected content (guess; no sanitiser seen in the lines read).
- Source is shown only as the text line "Quelle: ...". No uncertainty display and no streaming.
- `static/decision_board.html` is a static Tailwind mock-up:
  - A left column of "3 critical decisions" cards (severity badge, host, bullets, action button, "Why?" link) and an "ignored risks" list.
  - A right column with a chat panel.
  - It loads Tailwind and Google Fonts from CDNs.
  - It has no script, no data binding and no schema.
  - So there is no generative UI and no JSON-to-UI layer in these repos. It is a design sketch of what a board next to the chat could look like.

## 15. Reuse potential for Testudo (patterns only)

Patterns to reimplement:

- S: a vLLM-style serving profile for the optional local model (explicit parsers, request-log suppression, pinned revision, single-port guard). The appliance would document it as a reference config.
- S: tool descriptions that say "use when asked for ...".
- S/M: an eval runner with a judge model, but with tool-trace assertions and an OKF-bound gold set.
- Avoid: inline credentials, unauthenticated chat, client-chosen session IDs, unsanitised HTML render.

Licence situation: no licence in either repo, which means all rights are reserved by default. Copying code into an MPL-2.0 project (Testudo is Apache-2.0 since 2026-12-03) is not allowed. Reimplement the ideas only.

## Strengths, weaknesses, surprises

**Strengths**

- The vLLM compose file is a good, documented recipe with concrete lessons (shared-port OOM guard, KV-cache dtype, tool and reasoning parsers, request-log suppression, pinned revisions, health check with long start period).
- The tool docstrings carry routing hints ("use when asked for ...").
- A forced source line is a cheap citation approach.
- The German system prompt includes a fixed refusal sentence.

**Weaknesses**

- No auth, no sanitising of rendered output, no tool-call validation, no limits on memory or result size.
- The eval is a script with data-bound expectations and a self-judging model.
- Stale README and `start.sh`; a dead legacy handler; credentials inline in an MCP URL; a full pip freeze as requirements.

**Surprises**

- Hosting is far better engineered than the app on top of it.
- An unused MCP and embedding stack is installed.
- The "decision board" is only static HTML.

## Relevance to Testudo's goals

| Goal | Relevance |
|---|---|
| Navigate the console | None in the code. |
| Config proposals (change sets) | None. Only read tools exist, and there is no proposal or approval concept. |
| Docs Q&A with citations | Weak: a source label per tool result. Testudo needs real OKF citations. |
| Troubleshooting with read-only tools | The read-only tool pattern with routing docstrings applies. |
| A2UI | Not present. The decision board is a mock-up of a possible target look only. |
| Local hosting | Most useful part: the vLLM flags and sizing for a 120 GiB unified-memory box, the OpenAI-compatible endpoint, and the one-model-at-a-time guard. |
