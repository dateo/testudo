---
type: Architecture Decision
title: "ADR 0010: An intel source is transport, credential, format and mapping"
description: "intelsource.importer is an enum of 14 Go parsers; a new feed format needs code, there is no upload, no CSV or JSON mapping, no STIX, TAXII or MISP, no preview and no export (audit)."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-23T07:34:39Z"
generated: { by: docs-agent/1, at: 2026-11-23T07:34:39Z }
---

# ADR 0010: An intel source is transport, credential, format and mapping

Status: accepted, 2026-11-22.

## Context

`intel_source.importer` is an enum of 14 Go parsers; a new feed format
needs code, there is no upload, no CSV or JSON mapping, no STIX, TAXII or
MISP, no preview and no export ([audit](../features/policy/threat-intel-import-export.md#audit)).

## Decision

* `intel_source` gets `transport` (`https`, `upload`, `taxii`, `misp`,
  `local`), `credential` (`Ref[Credential]`, [ADR 0007](0007-credentials.md)),
  `format` (`lines`, `csv`, `json`, `stix21`, `misp`, `mmdb`,
  `provider:<name>`), `mapping` (per target attribute: column, JSON path
  or constant), schedule and defaults. Each format is a Go parser behind
  one interface that yields `intel.Record`s and rejected lines with
  reasons; parsers are pure Go, licensed permissively or our own.
* The 14 importers become **presets** in the catalogue that fill these
  fields; `provider:aws|gcp|azure|m365|github|fastly` and `mmdb` keep
  their code. An Azure preset is added.
* STIX 2.1: bundles and TAXII 2.1 envelopes; indicators with patterns
  that are one comparison or an OR of comparisons on `ipv4-addr`,
  `ipv6-addr`, `domain-name`, `url`, `file:hashes.'SHA-256'`;
  observables of the same types. Anything else is rejected per object
  with the reason. Our own small parser for that subset (no STIX
  library needed). TAXII 2.1 client: discovery, collections, objects
  with `added_after` paging; `Accept: application/taxii+json;version=2.1`.
* MISP: feed manifests (`manifest.json` + event files) and the REST
  `attributes/restSearch` with `to_ids`, tags and `last`; attribute
  types mapped to record types.
* `upload`: a file sent with the source (`POST /api/v1/intel-sources/{id}/upload`)
  stored as a version under the source's directory (last 5 kept).
* `local`: entries maintained in the console, like an alias.
* `POST /api/v1/intel/preview` parses an unsaved source once and
  answers samples, counts, rejects, overlap and memory; nothing is kept.
* Export encoders (list, CSV, JSON, STIX 2.1) shared by sources, aliases,
  host and service groups and lookups; an `edl` object serves a list at
  `/edl/{id}` to clients presenting its credential.

## Migration

Each existing source gets `transport: https`, the preset's format and
mapping, and its `token` moved into a credential. The record format and
the on-disk records files do not change.

## Consequences

* A new feed is a form, not a commit; the preview shows what it would
  do before it does it.
* Testudo's lists can feed other firewalls, proxies and DNS filters.
* Five parsers and a TAXII client to write and fuzz.

## As built (2026-11-23)

* Additive, without the migration: `importer` stays the field's name and
  also takes the generic formats `lines` (each value's type told by its
  form), `csv`, `json` and `stix21`. The mapping is flat fields of the
  source in the Format group (`value_type`, `value_column`,
  `category_column`, `tags_column`, `delimiter` comma/semicolon/tab/pipe,
  `skip_header`, `json_path`) instead of one `mapping` object, because the
  form generator lays flat fields out well. Existing sources keep working
  as they are; their tokens moved into credentials earlier (ADR 0007).
* `transport`: `https` (empty), `upload` (`POST
  /api/v1/intel-sources/{id}/upload`, the last five files kept) and
  `local` (`entries`). A kind can now check what its tags cannot
  (`Rules()`): a fetched source needs its URL, a local one its entries.
  Uploads and local entries are not held to the providers' size bounds.
* STIX 2.1 as decided (bundles and TAXII envelopes; one comparison or an
  OR on ipv4-addr, ipv6-addr, domain-name, url; observables of those
  types; the rest rejected with the reason; revoked and expired
  indicators left out). `file:hashes` is rejected: the store keeps no
  hash records.
* `POST /api/v1/intel/preview` reads an unsaved source from pasted text
  or from where it says and answers counts by type, samples, rejects with
  the reason, overlap with the sources here and the memory; it needs
  write permission because it makes the node fetch.
* Export: `GET /api/v1/intel-sources/{id}/export?format=list|csv|json|stix21`
  with stable STIX IDs; what is exported as STIX reads back as the same
  records.
* Not yet: `taxii` and `misp` transports and the MISP format, the Azure
  preset, the `edl` object serving a list to clients with a credential,
  export of aliases and groups, and fuzzing of the parsers.
