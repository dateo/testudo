---
type: Reference
title: "Concept types"
description: "The OKF type values this bundle uses, what each is for, and whether it is written or generated; the docs check accepts no other."
status: stable
tags: [overview, reference]
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Concept types

Every concept of this bundle (one Markdown file with YAML frontmatter;
[Open Knowledge Format v0.2](https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md))
has a `type` from this table. `make docs-check` fails on any other.

| `type` | Purpose | Written or generated |
| --- | --- | --- |
| `Overview` | What an area is and why it exists | written |
| `Architecture` | Components, boundaries, data and control flows | written, with diagrams |
| `Architecture Decision` | An ADR: the question, the options, the decision and why | written |
| `Feature` | What a feature does, why, how to use it, limits, permissions, related features | written |
| `How-to` | The steps of one task | written |
| `Tutorial` | A guided learning path from zero to a result | written |
| `Explanation` | Background for learning: the networking and security concepts Testudo builds on | written |
| `Technology` | An external technology or tool: what it is, why Testudo uses it, version, licence, integration, configuration, debugging | written, with generated facts |
| `Component` | A Go package or service: responsibility, inputs, outputs, dependencies | generated skeleton plus written |
| `Data Model Kind` | A kind of the configuration model: fields, validation, references, permissions, sensitivity, AI exposure | generated |
| `API Endpoint` | A route of the API: parameters, responses, errors, permissions | generated |
| `Permission` | A resource of the permission catalogue and its actions | generated |
| `Log Category` | A category of the log store: its fields and examples | generated plus written |
| `CLI Command` | A command of the CLI or the TUI | generated plus examples |
| `Runbook` | Troubleshooting and incident steps | written |
| `FAQ` | One question (`question:` in the frontmatter), a short answer and its sources | written |
| `Glossary Term` | One term, matching the design system's Vocabulary | written |
| `Reference` | Material the docs rely on: mirrors under `references/`, audits, history, generated reports | curated |
| `Design Rule` | A rule of the design system or the specification of a UI component | written |

## Conventions

- **Required frontmatter.** Every concept, deprecated stubs included,
  has `type`, `title`, a one-sentence `description`, `tags`, `status`,
  `timestamp` and `generated` (`by`, `at`), as the dateo conventions ask.
  OKF requires only `type`; this bundle requires more, and `docgen check`
  fails on a concept that lacks one:
  - `description`: one sentence (the check counts a full stop, question
    or exclamation mark followed by a capital, a digit or a quote as the
    start of another one, except after e.g., i.e., etc.);
  - `tags`: a non-empty YAML list of short lowercase words, for example
    `[firewall, nat]`; generated concepts carry their directory and what
    they describe, stubs carry `[moved]`;
  - `status`: `draft` (not reviewed yet), `stable` (ready) or `deprecated`
    (kept for links), the values of OKF §5.4; an ADR's decision state
    (accepted, approved) goes in its body;
  - `timestamp`: an ISO 8601 time with its offset, quoted
    (`"2026-11-27T12:00:00Z"`), the last meaningful change; it equals
    `generated.at`. OKF v0.2 reads `generated.at` and keeps `timestamp` as
    the legacy key; the dateo conventions require both.
- **Sources and citations.** A concept derived from code lists it in
  `sources` (`id`, `resource`, optional `title`) and ends with a
  `# Citations` section that names every entry: one list item per
  source, its id in backticks and a link to its resource, titled with its
  `title`. Claims in the body cite a source
  as a footnote keyed by its id (`[^id]`, OKF §5.1); the footnote
  definitions follow the `# Citations` list. The check fails on a concept
  with `sources` and no `# Citations`, or a source the section does not
  link. `docgen` writes the section of the generated concepts.
- **Who wrote it:**
  - `process:docgen` for generated concepts;
  - `docs-agent/<n>` for concepts an agent wrote. The actor names the
    role, not the model.
  - `human:<id>` for concepts a person wrote.

  A person who has reviewed a concept adds
  `verified: [{ by: human:<id>, at: … }]`.
- **Links are relative** (`../architecture/firewall.md`), not
  bundle-absolute. GitHub resolves a leading `/` against the repository
  root, which would break every link there. The docs check fails on a
  link to a file that does not exist.
- **`index.md` and `log.md`.** `index.md` in every directory and the root
  `log.md` are written by `docgen`, never by hand.
- **Technologies** name what they cover in `tech:` (`go:<module>`,
  `deb:<package>`, `vendor:<package>`, `run:<binary>`, `build:<name>`,
  `tool:<name>`, comma-separated; `other:<name>` for one the repository
  declares nowhere). `make docs` writes the version, licence and where it
  is declared between `<!-- facts -->` and `<!-- /facts -->`; the docs
  check fails when a dependency of go.mod, the package control files, the
  vendor table, the test tooling or a binary the code runs has no concept.
- **Freshness.** A written concept is stale when code in its `sources`
  changed after it (commits whose subject starts with `docs` excepted);
  `make docs-stale` sets `stale_after`, `docgen review` lists them. See
  [Write and keep the documentation current](development/documentation.md).
- **Moved concepts** leave a stub at their old path (`status:
  deprecated`, `tags: [moved]`) for one release. A stub has `timestamp`
  and `generated` like any concept: who moved it and when.
- **Frontmatter-only commits.** A commit whose subject starts with
  `docs(okf):` changes only frontmatter and `# Citations`; the freshness
  check does not count it as a change of the concepts it touches.
