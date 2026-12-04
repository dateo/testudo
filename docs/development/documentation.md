---
type: How-to
title: "Write and keep the documentation current"
description: "How the documentation bundle works for contributors: concept types and frontmatter, written and generated concepts, make docs, docs-check, the evaluation set, freshness and moving a concept."
status: draft
tags: [documentation, contributing]
sources:
  - id: docgen
    resource: "https://github.com/dateo/testudo/blob/main/internal/docgen/"
    title: "docgen"
  - id: makefile
    resource: "https://github.com/dateo/testudo/blob/main/Makefile"
    title: "The Makefile"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Write and keep the documentation current

`docs/` is an [Open Knowledge Format](https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md)
bundle kept by `docgen`.[^docgen] The conventions are in
[okf-types.md](../okf-types.md); this page is the workflow.

## Write a concept

1. Pick its type from [okf-types.md](../okf-types.md) and its directory
   (the directory's `index.md` says what belongs there).
2. One concept per file, about one thing, ideally under 1,500 words.
3. Frontmatter: `type`, `title`, a one-sentence `description` (what the
   retriever and the indexes show; say what the concept answers),
   `tags`, `status: draft` until a person has checked it, `timestamp`
   (ISO 8601 with offset, quoted), `generated: { by: human:<id>, at: … }`
   or `docs-agent/<n>` with the same time, and `sources` with the code
   paths it describes.
4. Every claim about behaviour cites a source as a footnote (`[^id]`,
   the id of its `sources` entry), and the concept ends with a
   `# Citations` section listing every source, before the footnote
   definitions. A diagram comes with a paragraph starting **In words**.
5. Links are relative.

When a person has checked a concept, they add
`verified: [{ by: human:<id>, at: <date> }]` and set `status: stable`.

## User guides

`docs/user/` holds the guides to the console, one per area, with
screenshots of a made-up company in `docs/user/images/`. A guide links
to the feature, how-to and FAQ concepts rather than repeating them. Take
its pictures with the demo console, never from a real network:
[Retake the screenshots of the user guides](docs-demo.md).

## Generated concepts

Model kinds, permissions, API routes, log categories, CLI commands, the
Go packages git tracks (`components/`) and the facts of the technologies are written
by `make docs`. Never edit them; change the code or its doc comment and run
`make docs`.

## Check

`make docs-check` (part of `make ci`) runs:[^makefile]

- `docgen check`: frontmatter (type, tags, status, timestamp,
  generated, a one-sentence description) and types, `# Citations` for
  every concept with sources, links, text equivalents, indexes
  current, generated concepts current, a concept for every feature,
  navigation entry, wizard and dependency, FAQ questions, and the
  [evaluation set](doc-eval.yaml): at least 150 questions, every
  technology asked about, and at least 90 % of the questions finding one
  of their concepts in a BM25 retriever's top five (`docgen eval -v` lists
  the misses);
- the Archify diagrams: valid, and the rendered HTML current;
- `docgen review -since origin/main`: what a pull request shows. Stale
  and long concepts are listed; a concept moved or deleted without a stub
  at its old path fails.

## Freshness

A written concept is **stale** when code in its `sources` changed after
the concept did. Commits whose subject starts with `docs` count as
documentation only and make nothing stale. `make docs-stale` writes
`stale_after` into stale concepts and removes it once a concept has
caught up. A pull request that changes behaviour updates the concepts it
lists.

## Move or rename a concept

Leave a stub at the old path for one release: `type: Reference`,
`title: "Moved: …"`, `status: deprecated`, and a link to the new place.
The review fails without it.

## Record the change

`make docs-log` adds the concepts changed since `origin/main` to
[log.md](../log.md).

# Citations

- `docgen`: [docgen](https://github.com/dateo/testudo/blob/main/internal/docgen/)
- `makefile`: [The Makefile](https://github.com/dateo/testudo/blob/main/Makefile)

[^docgen]: docgen
[^makefile]: The Makefile
