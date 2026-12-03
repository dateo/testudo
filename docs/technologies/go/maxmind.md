---
type: Technology
title: "MaxMind DB"
description: "GeoIP: country and ASN data for aliases, flows and threat lists, read from MaxMind DB files."
tech: go:github.com/oschwald/maxminddb-golang, go:github.com/maxmind/mmdbwriter
status: draft
tags: [geoip, intel]
sources:
  - id: maxmind
    resource: "https://github.com/dateo/testudo/blob/main/internal/intel/formats.go"
    title: "The mmdb importer"
  - id: aliasfeed
    resource: "https://github.com/dateo/testudo/blob/main/internal/aliasfeed/"
    title: "Alias feeds"
  - id: intel
    resource: "https://github.com/dateo/testudo/blob/main/internal/intel/"
    title: "Intelligence"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# MaxMind DB

The MaxMind DB format is a binary search tree of networks to records, used by GeoLite2, GeoIP2, DB-IP and IPinfo databases. maxminddb-golang reads it; mmdbwriter writes it (the tests build their own databases with it).

## Why Testudo uses it

GeoIP aliases ("block these countries") and the country of a flow need a fast, offline lookup.

## How Testudo uses it

An intelligence source of the importer `mmdb` downloads a database (MaxMind's with the account ID and licence key as a basic credential, IPinfo's with its token) and reads its countries, networks and hosting flags; the enrichment merges them with the other reference sources, and alias feeds expand country aliases from it.[^maxmind][^aliasfeed][^intel] Until ADR 0032 (Q4) MaxMind was a separate integration in the node settings; its settings became mmdb sources on the first start of the build that removed it.

## Debugging

- An empty GeoIP alias: the mmdb source's last update and its error on its page under External data.
- `mmdblookup --file <db> --ip <address>` (libmaxminddb) checks a lookup by hand.

## Upstream

- [MaxMind DB format](https://maxmind.github.io/MaxMind-DB/)
- [geoip2-golang](https://github.com/oschwald/geoip2-golang)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/oschwald/maxminddb-golang` | v1.13.0 | ISC | `go.mod` |
| `github.com/maxmind/mmdbwriter` | v1.0.0 | Apache-2.0 | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `maxmind`: [The mmdb importer](https://github.com/dateo/testudo/blob/main/internal/intel/formats.go)
- `aliasfeed`: [Alias feeds](https://github.com/dateo/testudo/blob/main/internal/aliasfeed/)
- `intel`: [Intelligence](https://github.com/dateo/testudo/blob/main/internal/intel/)

[^maxmind]: The MaxMind integration
[^aliasfeed]: Alias feeds
[^intel]: Intelligence
