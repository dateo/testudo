---
type: Component
title: "internal/ddns"
description: "Package ddns keeps host names at a DNS provider pointed at the address a site has now (docs/decisions/0035-dynamic-dns.md)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/ddns"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/ddns/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/ddns

## Responsibility

Package ddns keeps host names at a DNS provider pointed at the address a site has now (docs/decisions/0035-dynamic-dns.md).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/ddns` |
| Files | 10 |

## Uses

- [internal/model](model.md)

## Used by

- [internal/assistant/eval](assistant/eval.md)
- [internal/assistant](assistant.md)
- [internal/confapi](confapi.md)
- [internal/engine](engine.md)

## Technologies

- [miekg-dns](../../technologies/go/miekg-dns.md)

# Citations

- `package`: [internal/ddns/](https://github.com/dateo/testudo/blob/main/internal/ddns/)

[^package]: The package in the repository
