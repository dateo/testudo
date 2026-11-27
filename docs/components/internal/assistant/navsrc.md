---
type: Component
title: "internal/assistant/navsrc"
description: "Package navsrc reads the console's navigation from index.html and config.js; navgen writes it to nav.json and a test checks it is current."
resource: "testudo:go/internal/assistant/navsrc"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/assistant/navsrc/"
generated: { by: process:docgen, at: 2026-11-27T13:58:14Z }
---

# internal/assistant/navsrc

## Responsibility

Package navsrc reads the console's navigation from index.html and config.js; navgen writes it to nav.json and a test checks it is current.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/assistant/navsrc` |
| Files | 1 |

## Used by

- [internal/assistant/navgen](navgen.md)

[^package]: The package in the repository
