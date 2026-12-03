---
type: FAQ
title: "How do I run the tests before pushing?"
question: "How do I run the tests before pushing?"
description: "make ci: vet, the documentation check, the real-kernel suite with coverage and the browser tests."
status: draft
tags: [faq]
sources:
  - id: makefile
    resource: "https://github.com/dateo/testudo/blob/main/Makefile"
    title: "The Makefile"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# How do I run the tests before pushing?

**Short answer:** make ci: vet, the documentation check, the real-kernel suite with coverage and the browser tests.

The repository has no hosted CI runners; `make ci` is the gate, run locally. It needs Go, Docker (for the netns image) and Node (for Playwright).[^makefile]

**Read more:** [GNU Make](../technologies/tools/make.md).

# Citations

- `makefile`: [The Makefile](https://github.com/dateo/testudo/blob/main/Makefile)

[^makefile]: The Makefile
