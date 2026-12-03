---
type: Component
title: "internal/aliasfeed"
description: "Package aliasfeed keeps the content of aliases that are filled at run time: URL tables (a list of addresses and networks fetched over HTTP) and GeoIP aliases (the networks of a set of countries, from a MaxMind database)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:go/internal/aliasfeed"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/aliasfeed/"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# internal/aliasfeed

## Responsibility

Package aliasfeed keeps the content of aliases that are filled at run time: URL tables (a list of addresses and networks fetched over HTTP) and GeoIP aliases (the networks of a set of countries, from a MaxMind database).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/aliasfeed` |
| Files | 1 |

## Uses

- [internal/model](model.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/extdata](extdata.md)

## Technologies

- [maxmind](../../technologies/go/maxmind.md)

# Citations

- `package`: [internal/aliasfeed/](https://github.com/dateo/testudo/blob/main/internal/aliasfeed/)

[^package]: The package in the repository
