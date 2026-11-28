---
type: Component
title: "internal/ddns"
description: "Package ddns keeps host names at a DNS provider pointed at the address a site has now (docs/decisions/0035-dynamic-dns.md)."
resource: "testudo:go/internal/ddns"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/ddns/"
generated: { by: process:docgen, at: 2026-11-28T10:48:27Z }
---

# internal/ddns

## Responsibility

Package ddns keeps host names at a DNS provider pointed at the address a site has now (docs/decisions/0035-dynamic-dns.md).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/ddns` |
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

[^package]: The package in the repository
