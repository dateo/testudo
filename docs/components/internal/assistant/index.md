# Component

* [internal/assistant/eval](eval.md) - Package eval runs the assistant's evaluation scenarios (docs/decisions/0034-ai-assistant.md, AI7): make ci against recorded answers or a scripted model, make eval against a live model with the thresholds of its size class.
* [internal/assistant/llm](llm.md) - Package llm talks to language models over the OpenAI-compatible chat completions API (docs/decisions/0034-ai-assistant.md, AI1): vLLM, Ollama, llama.cpp, LiteLLM and most providers speak it.
