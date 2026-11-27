# Documentation log

## 2026-11-27
* **Update**: the root README answers why, what, who, how and where in about a thousand words, with one diagram; its former content is kept as [history](references/history/readme-before-prompt-18.md) until its parts move into concepts. `llms.txt` maps the bundle for tools (step 2.3).
* **Creation**: the generated concepts (step 2.2): one per [model kind](model/index.md), [permission resource](permissions/index.md), [API path](api/index.md) (the configuration API from openapi.json, the console's routes from its route table), [log category](logs/index.md) and [CLI command](cli/index.md); `make docs-check` fails when one no longer matches the code.
* **Initialization**: docs/ became an OKF v0.2 bundle (prompt 18, step 2.1): every document has frontmatter with a type from [okf-types.md](okf-types.md), the layout of [the audit](development/documentation-audit.md) (architecture, features, decisions, references, development, operations, technologies), an index.md in every directory, and a deprecated stub at the old path of each moved document.
