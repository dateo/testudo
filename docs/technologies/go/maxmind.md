---
type: Technology
title: "MaxMind DB"
description: "GeoIP: country and ASN data for aliases, flows and threat lists, read from MaxMind DB files."
tech: go:github.com/oschwald/geoip2-golang, go:github.com/oschwald/maxminddb-golang, go:github.com/maxmind/mmdbwriter
status: draft
tags: [geoip, intel]
sources:
  - id: maxmind
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/integrations/maxmind/"
    title: "The MaxMind integration"
  - id: aliasfeed
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/aliasfeed/"
    title: "Alias feeds"
  - id: intel
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/intel/"
    title: "Intelligence"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# MaxMind DB

The MaxMind DB format is a binary search tree of networks to records, used by GeoLite2 and GeoIP2. geoip2-golang and maxminddb-golang read it; mmdbwriter writes it (the tests build their own databases with it).

## Why Testudo uses it

GeoIP aliases ("block these countries") and the country of a flow need a fast, offline lookup.

## How Testudo uses it

The MaxMind integration downloads the databases with the account's licence key; alias feeds expand country aliases into networks; intelligence reads the same files for flows.[^maxmind][^aliasfeed][^intel]

## Debugging

- An empty GeoIP alias: the database's age and the integration's last download in Settings.
- `mmdblookup --file <db> --ip <address>` (libmaxminddb) checks a lookup by hand.

## Upstream

- [MaxMind DB format](https://maxmind.github.io/MaxMind-DB/)
- [geoip2-golang](https://github.com/oschwald/geoip2-golang)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/oschwald/geoip2-golang` | v1.13.0 | ISC | `go.mod` |
| `github.com/oschwald/maxminddb-golang` | v1.13.0 | ISC | `go.mod` |
| `github.com/maxmind/mmdbwriter` | v1.0.0 | Apache-2.0 | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

[^maxmind]: The MaxMind integration
[^aliasfeed]: Alias feeds
[^intel]: Intelligence
