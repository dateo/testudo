---
type: Component
title: "internal/aliasfeed"
description: "Package aliasfeed keeps the content of aliases that are filled at run time: URL tables (a list of addresses and networks fetched over HTTP) and GeoIP aliases (the networks of a set of countries, from a MaxMind database)."
resource: "testudo:go/internal/aliasfeed"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/aliasfeed/"
generated: { by: process:docgen, at: 2026-11-27T06:58:01Z }
---

# internal/aliasfeed

## Responsibility

Package aliasfeed keeps the content of aliases that are filled at run time: URL tables (a list of addresses and networks fetched over HTTP) and GeoIP aliases (the networks of a set of countries, from a MaxMind database).[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/aliasfeed` |
| Files | 1 |

## Uses

- [internal/model](model.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/extdata](extdata.md)

## Technologies

- [maxmind](../../technologies/go/maxmind.md)

[^package]: The package in the repository
