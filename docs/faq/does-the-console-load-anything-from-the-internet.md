---
type: FAQ
title: "Does the console load anything from the internet?"
question: "Does the console load anything from the internet?"
description: "No: every library, icon and font is embedded into the binary."
status: draft
tags: [faq]
sources:
  - id: vendor
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md"
    title: "The vendored front-end libraries"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Does the console load anything from the internet?

**Short answer:** No: every library, icon and font is embedded into the binary.

The console's libraries, its icon sprite and its fonts are vendored and served by Testudo itself, so it works on isolated networks and its Content-Security-Policy stays `script-src 'self'`.[^vendor]

**Read more:** [Front-end libraries](../technologies/frontend/index.md).

# Citations

- `vendor`: [The vendored front-end libraries](https://github.com/dateo/testudo/blob/main/internal/web/assets/vendor/README.md)

[^vendor]: The vendored front-end libraries
