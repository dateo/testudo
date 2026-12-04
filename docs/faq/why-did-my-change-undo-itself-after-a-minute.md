---
type: FAQ
title: "Why did my change undo itself after a minute?"
question: "Why did my change undo itself after a minute?"
description: "Every change rolls back after 60 seconds unless it is confirmed."
status: draft
tags: [faq]
sources:
  - id: web
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/config.go"
    title: "Apply and confirm"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Why did my change undo itself after a minute?

**Short answer:** A change that alters what runs rolls back after 60 seconds unless it is confirmed.

Testudo applies a change at once. If it alters what runs, Testudo rolls it back unless you confirm it within 60 seconds (the banner, or `POST /api/v1/apply/confirm`).[^web] That way a change that cuts you off undoes itself. Confirm it once you have checked it works.

**Read more:** [Locked out by a change](../operations/runbooks/locked-out.md).

# Citations

- `web`: [Apply and confirm](https://github.com/dateo/testudo/blob/main/internal/web/config.go)

[^web]: Apply and confirm
